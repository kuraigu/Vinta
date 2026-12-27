/**
 * @file keyboard_sound_service.cpp
 * @brief Event-driven WASAPI 32-voice polyphonic mixer for mechanical keyboard sounds.
 *
 * Implements lock-free MPSC event ingestion, auto-suspending WASAPI shared-mode
 * rendering (0% idle CPU), RIFF/WAVE decoding with time-slice resampling, and
 * four multi-layer synthesized switch sound profiles.
 */

#include "keyboard_sound_service.h"
#include "winrt_common.h"

#include <audioclient.h>
#include <ksmedia.h>
#include <mmdeviceapi.h>
#include <mmreg.h>

#include <algorithm>
#include <array>
#include <atomic>
#include <cmath>
#include <cstdint>
#include <cstring>
#include <memory>
#include <mutex>
#include <thread>
#include <unordered_map>
#include <vector>

namespace {

constexpr uint32_t kSampleRate = 48000;
constexpr uint32_t kChannels = 2;
constexpr int kMaxVoices = 32;
constexpr uint32_t kRingSize = 64;
constexpr uint32_t kRingMask = kRingSize - 1;
constexpr uint32_t kIdleSuspendFrames = kSampleRate * 2;
constexpr size_t kMaxWavFileBytes = 64 * 1024 * 1024;
constexpr size_t kMaxClipSamples = kSampleRate * 2;
constexpr size_t kMaxCustomBankSamples = 8 * 1024 * 1024;
constexpr float kTwoPi = 6.28318530717958647692f;

constexpr GUID kSubtypePcm = {0x00000001u, 0x0000u, 0x0010u, {0x80u, 0x00u, 0x00u, 0xaau, 0x00u, 0x38u, 0x9bu, 0x71u}};
constexpr GUID kSubtypeIeeeFloat = {
    0x00000003u, 0x0000u, 0x0010u, {0x80u, 0x00u, 0x00u, 0xaau, 0x00u, 0x38u, 0x9bu, 0x71u}};

struct AudioClip {
    std::vector<float> samples;
};

struct ClipBank {
    std::unordered_map<int, std::vector<std::shared_ptr<const AudioClip>>> keyDownClips;
    std::unordered_map<int, std::vector<std::shared_ptr<const AudioClip>>> keyUpClips;
    std::vector<std::shared_ptr<const AudioClip>> defaultKeyDownPool;
    std::vector<std::shared_ptr<const AudioClip>> defaultKeyUpPool;
    size_t totalSamples{0};
};

struct TriggerEvent {
    int32_t makeCode{0};
    uint8_t isKeyUp{0};
};

struct RingSlot {
    std::atomic<uint32_t> seq{0};
    int32_t makeCode{0};
    uint8_t isKeyUp{0};
};

struct Voice {
    std::shared_ptr<const AudioClip> clip;
    double position{0.0};
    double step{1.0};
    float gain{1.0f};
    float panL{1.0f};
    float panR{1.0f};
    uint64_t age{0};
    bool active{false};
};

static std::mutex g_lifecycleMutex;
static std::atomic<bool> g_running{false};
static std::atomic<bool> g_streamActive{false};
static std::atomic<bool> g_deviceDirty{false};
static std::thread g_renderThread;
static std::atomic<HANDLE> g_wakeEvent{nullptr};

static std::atomic<bool> g_enabled{false};
static std::atomic<float> g_volume{0.6f};
static std::atomic<float> g_pitchVariance{0.03f};

static std::array<RingSlot, kRingSize> g_ring{};
static std::atomic<uint32_t> g_ringTail{0};
static std::atomic<uint32_t> g_ringHead{0};

static std::mutex g_bankMutex;
static std::shared_ptr<const ClipBank> g_activeBank;
static std::shared_ptr<ClipBank> g_customBankBuilder;
static std::atomic<uint64_t> g_bankVersion{0};

/**
 * @brief Lightweight IMMNotificationClient that triggers WASAPI reinitialization on default endpoint changes.
 */
class KbdEndpointNotifier final : public IMMNotificationClient {
public:
    ULONG STDMETHODCALLTYPE AddRef() override { return 1; }
    ULONG STDMETHODCALLTYPE Release() override { return 1; }

    HRESULT STDMETHODCALLTYPE QueryInterface(REFIID riid, VOID** ppvInterface) override {
        if (!ppvInterface)
            return E_POINTER;
        if (riid == __uuidof(IUnknown) || riid == __uuidof(IMMNotificationClient)) {
            *ppvInterface = static_cast<IMMNotificationClient*>(this);
            return S_OK;
        }
        *ppvInterface = nullptr;
        return E_NOINTERFACE;
    }

    HRESULT STDMETHODCALLTYPE OnDefaultDeviceChanged(EDataFlow flow, ERole role, LPCWSTR) override {
        if (flow == eRender && (role == eMultimedia || role == eConsole)) {
            g_deviceDirty.store(true, std::memory_order_release);
            HANDLE wake = g_wakeEvent.load(std::memory_order_acquire);
            if (wake) {
                SetEvent(wake);
            }
        }
        return S_OK;
    }

    HRESULT STDMETHODCALLTYPE OnDeviceAdded(LPCWSTR) override { return S_OK; }

    HRESULT STDMETHODCALLTYPE OnDeviceRemoved(LPCWSTR) override {
        g_deviceDirty.store(true, std::memory_order_release);
        HANDLE wake = g_wakeEvent.load(std::memory_order_acquire);
        if (wake) {
            SetEvent(wake);
        }
        return S_OK;
    }

    HRESULT STDMETHODCALLTYPE OnDeviceStateChanged(LPCWSTR, DWORD) override {
        g_deviceDirty.store(true, std::memory_order_release);
        HANDLE wake = g_wakeEvent.load(std::memory_order_acquire);
        if (wake) {
            SetEvent(wake);
        }
        return S_OK;
    }

    HRESULT STDMETHODCALLTYPE OnPropertyValueChanged(LPCWSTR, const PROPERTYKEY) override { return S_OK; }
};

static inline uint32_t XorShift32(uint32_t& state) noexcept {
    uint32_t x = state;
    if (x == 0) {
        x = 0x9E3779B9u;
    }
    x ^= x << 13;
    x ^= x >> 17;
    x ^= x << 5;
    state = x;
    return x;
}

static inline float RandSigned(uint32_t& state) noexcept {
    return (static_cast<float>(XorShift32(state) & 0x00FFFFFFu) / 8388608.0f) - 1.0f;
}

static void ResetRingBuffer() noexcept {
    for (uint32_t i = 0; i < kRingSize; ++i) {
        g_ring[i].seq.store(i, std::memory_order_relaxed);
        g_ring[i].makeCode = 0;
        g_ring[i].isKeyUp = 0;
    }
    g_ringHead.store(0, std::memory_order_relaxed);
    g_ringTail.store(0, std::memory_order_release);
}

static bool TryPushTrigger(int makeCode, bool isKeyUp) noexcept {
    uint32_t pos = g_ringTail.load(std::memory_order_relaxed);
    for (;;) {
        RingSlot& slot = g_ring[pos & kRingMask];
        uint32_t seq = slot.seq.load(std::memory_order_acquire);
        int32_t dif = static_cast<int32_t>(seq - pos);
        if (dif == 0) {
            if (g_ringTail.compare_exchange_weak(pos, pos + 1, std::memory_order_relaxed)) {
                slot.makeCode = static_cast<int32_t>(makeCode);
                slot.isKeyUp = isKeyUp ? 1u : 0u;
                slot.seq.store(pos + 1, std::memory_order_release);
                return true;
            }
        } else if (dif < 0) {
            return false;
        } else {
            pos = g_ringTail.load(std::memory_order_relaxed);
        }
    }
}

static bool TryPopTrigger(TriggerEvent& out) noexcept {
    uint32_t pos = g_ringHead.load(std::memory_order_relaxed);
    RingSlot& slot = g_ring[pos & kRingMask];
    uint32_t seq = slot.seq.load(std::memory_order_acquire);
    int32_t dif = static_cast<int32_t>(seq - (pos + 1));
    if (dif != 0) {
        return false;
    }
    out.makeCode = slot.makeCode;
    out.isKeyUp = slot.isKeyUp;
    slot.seq.store(pos + kRingSize, std::memory_order_release);
    g_ringHead.store(pos + 1, std::memory_order_relaxed);
    return true;
}

static void PublishBankLocked(std::shared_ptr<const ClipBank> bank) {
    g_activeBank = std::move(bank);
    g_bankVersion.fetch_add(1, std::memory_order_release);
}

struct BiquadFilter {
    float b0{1.0f}, b1{0.0f}, b2{0.0f}, a1{0.0f}, a2{0.0f};
    float z1{0.0f}, z2{0.0f};

    void ConfigureBandPass(float freqHz, float q) {
        float w0 = kTwoPi * freqHz / static_cast<float>(kSampleRate);
        float alpha = std::sinf(w0) / (2.0f * q);
        float cosW0 = std::cosf(w0);
        float a0 = 1.0f + alpha;
        b0 = alpha / a0;
        b1 = 0.0f;
        b2 = -alpha / a0;
        a1 = (-2.0f * cosW0) / a0;
        a2 = (1.0f - alpha) / a0;
        z1 = 0.0f;
        z2 = 0.0f;
    }

    void ConfigureLowPass(float freqHz, float q) {
        float w0 = kTwoPi * freqHz / static_cast<float>(kSampleRate);
        float alpha = std::sinf(w0) / (2.0f * q);
        float cosW0 = std::cosf(w0);
        float a0 = 1.0f + alpha;
        b0 = ((1.0f - cosW0) * 0.5f) / a0;
        b1 = (1.0f - cosW0) / a0;
        b2 = b0;
        a1 = (-2.0f * cosW0) / a0;
        a2 = (1.0f - alpha) / a0;
        z1 = 0.0f;
        z2 = 0.0f;
    }

    float Process(float x) {
        float y = b0 * x + z1;
        z1 = b1 * x - a1 * y + z2;
        z2 = b2 * x - a2 * y;
        return y;
    }
};

struct SynthSpec {
    float durationMs{55.0f};
    float bodyStartHz{220.0f};
    float bodyEndHz{120.0f};
    float bodyDecayMs{18.0f};
    float bodyGain{0.7f};

    float housingHz{680.0f};
    float housingQ{3.5f};
    float housingDecayMs{10.0f};
    float housingGain{0.45f};

    float transientHz{2400.0f};
    float transientQ{2.2f};
    float transientDecayMs{3.5f};
    float transientGain{0.35f};

    float secondSnapDelayMs{0.0f};
    float secondSnapHz{3600.0f};
    float secondSnapQ{4.0f};
    float secondSnapDecayMs{3.0f};
    float secondSnapGain{0.0f};

    float bellHz{0.0f};
    float bellDecayMs{65.0f};
    float bellGain{0.0f};

    float lowpassCutHz{9000.0f};
    float targetPeak{0.78f};
};

static std::shared_ptr<AudioClip> SynthesizeSwitchClip(const SynthSpec& spec, uint32_t seed) {
    size_t numSamples = static_cast<size_t>(std::max(8.0f, spec.durationMs) * static_cast<float>(kSampleRate) / 1000.0f);
    numSamples = std::min(numSamples, kMaxClipSamples);

    auto clip = std::make_shared<AudioClip>();
    clip->samples.assign(numSamples, 0.0f);

    // Excitation: physical micro-impulse + ultra-short filtered noise burst (no tonal sine kick)
    BiquadFilter bodyFilter;
    bodyFilter.ConfigureBandPass(spec.bodyStartHz, 1.8f);

    BiquadFilter housingFilter;
    housingFilter.ConfigureBandPass(spec.housingHz, spec.housingQ);

    BiquadFilter transientFilter;
    transientFilter.ConfigureBandPass(spec.transientHz, spec.transientQ);

    BiquadFilter snapFilter;
    if (spec.secondSnapGain > 0.0f) {
        snapFilter.ConfigureBandPass(spec.secondSnapHz, spec.secondSnapQ);
    }

    BiquadFilter masterLp;
    masterLp.ConfigureLowPass(std::min(spec.lowpassCutHz, 18000.0f), 0.707f);

    uint32_t rng = seed ? seed : 0x12345678u;
    float bellPhase1 = 0.0f;
    float bellPhase2 = 0.0f;

    const float invSr = 1.0f / static_cast<float>(kSampleRate);
    const float bodyTau = std::max(0.0008f, spec.bodyDecayMs * 0.001f);
    const float housingTau = std::max(0.0006f, spec.housingDecayMs * 0.001f);
    const float transientTau = std::max(0.0003f, spec.transientDecayMs * 0.001f);
    const float snapDelaySec = spec.secondSnapDelayMs * 0.001f;
    const float snapTau = std::max(0.0003f, spec.secondSnapDecayMs * 0.001f);
    const float bellTau = std::max(0.005f, spec.bellDecayMs * 0.001f);
    const float impulseSec = 0.00045f;
    const float attackSec = 0.00018f;

    float maxAbs = 0.0001f;

    for (size_t i = 0; i < numSamples; ++i) {
        float t = static_cast<float>(i) * invSr;
        float attackEnv = (t < attackSec) ? (t / attackSec) : 1.0f;
        float noise = RandSigned(rng);

        // Short mechanical impact spike excites the modal resonators cleanly
        float impact1 = (t < impulseSec) ? std::sinf((t / impulseSec) * 3.14159265f) : 0.0f;
        float bodyExcite = (noise * std::expf(-t / bodyTau)) + (impact1 * 0.65f);
        float bodySample = bodyFilter.Process(bodyExcite) * spec.bodyGain * 2.6f;

        float housingEnv = std::expf(-t / housingTau);
        float housingExcite = (noise * housingEnv) + (impact1 * 0.45f);
        float housingSample = housingFilter.Process(housingExcite) * spec.housingGain * 2.4f;

        float transientEnv = std::expf(-t / transientTau);
        float transientExcite = (noise * transientEnv) + (impact1 * 0.85f);
        float transientSample = transientFilter.Process(transientExcite) * spec.transientGain * 2.8f;

        float snapSample = 0.0f;
        if (spec.secondSnapGain > 0.0f && t >= snapDelaySec) {
            float dt = t - snapDelaySec;
            float impact2 = (dt < impulseSec) ? std::sinf((dt / impulseSec) * 3.14159265f) : 0.0f;
            float snapEnv = std::expf(-dt / snapTau);
            float snapExcite = (noise * snapEnv) + (impact2 * 0.90f);
            snapSample = snapFilter.Process(snapExcite) * spec.secondSnapGain * 3.0f;
        }

        float bellSample = 0.0f;
        if (spec.bellGain > 0.0f && spec.bellHz > 0.0f) {
            bellPhase1 += kTwoPi * spec.bellHz * invSr;
            bellPhase2 += kTwoPi * (spec.bellHz * 2.756f) * invSr;
            float bellEnv = std::expf(-t / bellTau);
            bellSample = (0.72f * std::sinf(bellPhase1) + 0.28f * std::sinf(bellPhase2)) * bellEnv * spec.bellGain;
        }

        float combined = (bodySample + housingSample + transientSample + snapSample + bellSample) * attackEnv;
        float filtered = masterLp.Process(combined);

        if (i + 128 > numSamples) {
            float fade = static_cast<float>(numSamples - i) / 128.0f;
            filtered *= fade;
        }

        clip->samples[i] = filtered;
        float a = std::fabsf(filtered);
        if (a > maxAbs) {
            maxAbs = a;
        }
    }

    float norm = spec.targetPeak / maxAbs;
    for (float& s : clip->samples) {
        s *= norm;
    }

    return clip;
}

static SynthSpec ScaleSynthPitch(SynthSpec base, float pitchMult, float durMult, float peakMult) {
    base.bodyStartHz *= pitchMult;
    base.bodyEndHz *= pitchMult;
    base.housingHz *= pitchMult;
    base.durationMs *= durMult;
    base.bodyDecayMs *= durMult;
    base.targetPeak *= peakMult;
    return base;
}

static std::shared_ptr<const ClipBank> BuildProfileBank(int profileId) {
    auto bank = std::make_shared<ClipBank>();

    SynthSpec alphaSpec{};
    SynthSpec keyUpSpec{};
    bool typewriterEnterBell = false;

    switch (profileId) {
    case 0: // Deep Thock (Lubed Linear / PBT + Foam)
        alphaSpec.durationMs = 36.0f;
        alphaSpec.bodyStartHz = 270.0f;
        alphaSpec.bodyEndHz = 240.0f;
        alphaSpec.bodyDecayMs = 7.5f;
        alphaSpec.bodyGain = 0.85f;
        alphaSpec.housingHz = 650.0f;
        alphaSpec.housingQ = 2.4f;
        alphaSpec.housingDecayMs = 5.0f;
        alphaSpec.housingGain = 0.72f;
        alphaSpec.transientHz = 1480.0f;
        alphaSpec.transientQ = 1.6f;
        alphaSpec.transientDecayMs = 1.6f;
        alphaSpec.transientGain = 0.45f;
        alphaSpec.secondSnapDelayMs = 2.6f;
        alphaSpec.secondSnapHz = 920.0f;
        alphaSpec.secondSnapQ = 2.2f;
        alphaSpec.secondSnapDecayMs = 3.2f;
        alphaSpec.secondSnapGain = 0.48f;
        alphaSpec.lowpassCutHz = 2900.0f;
        alphaSpec.targetPeak = 0.82f;
        break;

    case 1: // Crisp Tactile (Holy Panda / Boba U4T)
        alphaSpec.durationMs = 32.0f;
        alphaSpec.bodyStartHz = 440.0f;
        alphaSpec.bodyEndHz = 380.0f;
        alphaSpec.bodyDecayMs = 5.5f;
        alphaSpec.bodyGain = 0.70f;
        alphaSpec.housingHz = 1260.0f;
        alphaSpec.housingQ = 2.8f;
        alphaSpec.housingDecayMs = 4.5f;
        alphaSpec.housingGain = 0.78f;
        alphaSpec.transientHz = 2650.0f;
        alphaSpec.transientQ = 2.0f;
        alphaSpec.transientDecayMs = 1.3f;
        alphaSpec.transientGain = 0.65f;
        alphaSpec.secondSnapDelayMs = 2.5f;
        alphaSpec.secondSnapHz = 1520.0f;
        alphaSpec.secondSnapQ = 2.6f;
        alphaSpec.secondSnapDecayMs = 2.8f;
        alphaSpec.secondSnapGain = 0.62f;
        alphaSpec.lowpassCutHz = 5600.0f;
        alphaSpec.targetPeak = 0.80f;
        break;

    case 2: // Clicky Switch (MX Blue / Box Jade)
        alphaSpec.durationMs = 28.0f;
        alphaSpec.bodyStartHz = 520.0f;
        alphaSpec.bodyEndHz = 480.0f;
        alphaSpec.bodyDecayMs = 4.2f;
        alphaSpec.bodyGain = 0.48f;
        alphaSpec.housingHz = 1620.0f;
        alphaSpec.housingQ = 2.6f;
        alphaSpec.housingDecayMs = 3.8f;
        alphaSpec.housingGain = 0.62f;
        alphaSpec.transientHz = 4600.0f;
        alphaSpec.transientQ = 3.2f;
        alphaSpec.transientDecayMs = 1.2f;
        alphaSpec.transientGain = 0.95f;
        alphaSpec.secondSnapDelayMs = 2.9f;
        alphaSpec.secondSnapHz = 2850.0f;
        alphaSpec.secondSnapQ = 3.0f;
        alphaSpec.secondSnapDecayMs = 1.8f;
        alphaSpec.secondSnapGain = 0.68f;
        alphaSpec.lowpassCutHz = 9500.0f;
        alphaSpec.targetPeak = 0.78f;
        break;

    case 3: // Vintage Typewriter
    default:
        alphaSpec.durationMs = 52.0f;
        alphaSpec.bodyStartHz = 340.0f;
        alphaSpec.bodyEndHz = 300.0f;
        alphaSpec.bodyDecayMs = 9.0f;
        alphaSpec.bodyGain = 0.74f;
        alphaSpec.housingHz = 1950.0f;
        alphaSpec.housingQ = 4.2f;
        alphaSpec.housingDecayMs = 8.0f;
        alphaSpec.housingGain = 0.82f;
        alphaSpec.transientHz = 3500.0f;
        alphaSpec.transientQ = 2.8f;
        alphaSpec.transientDecayMs = 1.8f;
        alphaSpec.transientGain = 0.85f;
        alphaSpec.secondSnapDelayMs = 4.2f;
        alphaSpec.secondSnapHz = 2350.0f;
        alphaSpec.secondSnapQ = 3.8f;
        alphaSpec.secondSnapDecayMs = 4.2f;
        alphaSpec.secondSnapGain = 0.72f;
        alphaSpec.lowpassCutHz = 10800.0f;
        alphaSpec.targetPeak = 0.82f;
        typewriterEnterBell = true;
        break;
    }

    keyUpSpec = ScaleSynthPitch(alphaSpec, 1.15f, 0.6f, 0.3f);

    uint32_t baseSeed = 0x51A70001u + static_cast<uint32_t>(profileId) * 0x10101u;

    // Default alpha pool with 3 subtle tonal variations
    const float alphaPitchOffsets[3] = {0.97f, 1.00f, 1.035f};
    for (int i = 0; i < 3; ++i) {
        SynthSpec v = ScaleSynthPitch(alphaSpec, alphaPitchOffsets[i], 1.0f, 1.0f);
        bank->defaultKeyDownPool.push_back(SynthesizeSwitchClip(v, baseSeed + static_cast<uint32_t>(i) * 17u));
    }

    // Default key-up release pool
    for (int i = 0; i < 2; ++i) {
        SynthSpec u = ScaleSynthPitch(keyUpSpec, (i == 0) ? 0.98f : 1.03f, 1.0f, 1.0f);
        bank->defaultKeyUpPool.push_back(SynthesizeSwitchClip(u, baseSeed + 101u + static_cast<uint32_t>(i) * 19u));
    }

    // Spacebar (0x39): deeper cavity + longer damped resonance
    SynthSpec spaceDown = ScaleSynthPitch(alphaSpec, 0.72f, 1.28f, 1.06f);
    spaceDown.bodyGain *= 1.15f;
    bank->keyDownClips[0x39].push_back(SynthesizeSwitchClip(spaceDown, baseSeed + 211u));
    SynthSpec spaceUp = ScaleSynthPitch(keyUpSpec, 0.76f, 1.20f, 1.08f);
    bank->keyUpClips[0x39].push_back(SynthesizeSwitchClip(spaceUp, baseSeed + 223u));

    // Enter (0x1C): fuller stabilized return key (with subtle carriage bell for Vintage Typewriter)
    SynthSpec enterDown = ScaleSynthPitch(alphaSpec, 0.84f, 1.18f, 1.04f);
    if (typewriterEnterBell) {
        enterDown.durationMs = 240.0f;
        enterDown.bellHz = 2180.0f;
        enterDown.bellDecayMs = 95.0f;
        enterDown.bellGain = 0.28f;
    }
    bank->keyDownClips[0x1C].push_back(SynthesizeSwitchClip(enterDown, baseSeed + 307u));
    bank->keyUpClips[0x1C].push_back(SynthesizeSwitchClip(ScaleSynthPitch(keyUpSpec, 0.86f, 1.12f, 1.02f), baseSeed + 313u));

    // Backspace (0x0E)
    SynthSpec bsDown = ScaleSynthPitch(alphaSpec, 0.87f, 1.12f, 1.02f);
    bank->keyDownClips[0x0E].push_back(SynthesizeSwitchClip(bsDown, baseSeed + 401u));
    bank->keyUpClips[0x0E].push_back(SynthesizeSwitchClip(ScaleSynthPitch(keyUpSpec, 0.88f, 1.08f, 1.0f), baseSeed + 409u));

    // Left Shift (0x2A) and Right Shift (0x36)
    auto shiftDown = SynthesizeSwitchClip(ScaleSynthPitch(alphaSpec, 0.90f, 1.10f, 0.96f), baseSeed + 503u);
    auto shiftUp = SynthesizeSwitchClip(ScaleSynthPitch(keyUpSpec, 0.90f, 1.05f, 0.95f), baseSeed + 509u);
    bank->keyDownClips[0x2A].push_back(shiftDown);
    bank->keyDownClips[0x36].push_back(shiftDown);
    bank->keyUpClips[0x2A].push_back(shiftUp);
    bank->keyUpClips[0x36].push_back(shiftUp);

    return bank;
}

static inline uint16_t ReadU16LE(const uint8_t* p) noexcept {
    return static_cast<uint16_t>(p[0]) | (static_cast<uint16_t>(p[1]) << 8);
}

static inline uint32_t ReadU32LE(const uint8_t* p) noexcept {
    return static_cast<uint32_t>(p[0]) | (static_cast<uint32_t>(p[1]) << 8) | (static_cast<uint32_t>(p[2]) << 16) |
           (static_cast<uint32_t>(p[3]) << 24);
}

static std::shared_ptr<AudioClip> DecodeWavClip(const wchar_t* wavPath, int offsetMs, int durationMs) {
    if (!wavPath || wavPath[0] == L'\0') {
        return nullptr;
    }

    HANDLE hFile = CreateFileW(wavPath, GENERIC_READ, FILE_SHARE_READ | FILE_SHARE_WRITE | FILE_SHARE_DELETE, nullptr,
                               OPEN_EXISTING, FILE_ATTRIBUTE_NORMAL, nullptr);
    if (hFile == INVALID_HANDLE_VALUE) {
        return nullptr;
    }

    LARGE_INTEGER fileSize{};
    if (!GetFileSizeEx(hFile, &fileSize) || fileSize.QuadPart < 44 ||
        static_cast<size_t>(fileSize.QuadPart) > kMaxWavFileBytes) {
        CloseHandle(hFile);
        return nullptr;
    }

    std::vector<uint8_t> raw(static_cast<size_t>(fileSize.QuadPart));
    DWORD totalRead = 0;
    while (totalRead < raw.size()) {
        DWORD chunkRead = 0;
        if (!ReadFile(hFile, raw.data() + totalRead, static_cast<DWORD>(raw.size() - totalRead), &chunkRead,
                      nullptr) ||
            chunkRead == 0) {
            break;
        }
        totalRead += chunkRead;
    }
    CloseHandle(hFile);

    if (totalRead < 44) {
        return nullptr;
    }

    if (std::memcmp(raw.data(), "RIFF", 4) != 0 || std::memcmp(raw.data() + 8, "WAVE", 4) != 0) {
        return nullptr;
    }

    bool hasFmt = false;
    bool hasData = false;
    uint16_t formatTag = 0;
    uint16_t channels = 0;
    uint32_t sampleRate = 0;
    uint16_t bitsPerSample = 0;
    bool isFloat = false;
    size_t dataOffset = 0;
    size_t dataSize = 0;

    size_t pos = 12;
    while (pos + 8 <= totalRead) {
        const uint8_t* hdr = raw.data() + pos;
        uint32_t chunkSize = ReadU32LE(hdr + 4);
        pos += 8;
        if (pos + chunkSize > totalRead) {
            if (std::memcmp(hdr, "data", 4) == 0) {
                chunkSize = static_cast<uint32_t>(totalRead - pos);
            } else {
                break;
            }
        }

        if (std::memcmp(hdr, "fmt ", 4) == 0 && chunkSize >= 16) {
            formatTag = ReadU16LE(raw.data() + pos);
            channels = ReadU16LE(raw.data() + pos + 2);
            sampleRate = ReadU32LE(raw.data() + pos + 4);
            bitsPerSample = ReadU16LE(raw.data() + pos + 14);
            isFloat = (formatTag == WAVE_FORMAT_IEEE_FLOAT);

            if (formatTag == WAVE_FORMAT_EXTENSIBLE && chunkSize >= 40) {
                GUID subFormat{};
                std::memcpy(&subFormat, raw.data() + pos + 24, sizeof(GUID));
                if (IsEqualGUID(subFormat, kSubtypeIeeeFloat)) {
                    isFloat = true;
                } else if (IsEqualGUID(subFormat, kSubtypePcm)) {
                    isFloat = false;
                } else {
                    return nullptr;
                }
            } else if (formatTag != WAVE_FORMAT_PCM && formatTag != WAVE_FORMAT_IEEE_FLOAT) {
                return nullptr;
            }
            hasFmt = true;
        } else if (std::memcmp(hdr, "data", 4) == 0) {
            dataOffset = pos;
            dataSize = chunkSize;
            hasData = true;
        }

        pos += chunkSize + (chunkSize & 1u);
    }

    if (!hasFmt || !hasData || channels == 0 || channels > 8 || sampleRate < 8000 || sampleRate > 192000) {
        return nullptr;
    }

    const uint32_t bytesPerSample = bitsPerSample / 8;
    if (isFloat) {
        if (bitsPerSample != 32) {
            return nullptr;
        }
    } else {
        if (bitsPerSample != 8 && bitsPerSample != 16 && bitsPerSample != 24 && bitsPerSample != 32) {
            return nullptr;
        }
    }

    const size_t frameStride = static_cast<size_t>(channels) * bytesPerSample;
    if (frameStride == 0 || dataSize < frameStride) {
        return nullptr;
    }

    const size_t totalFrames = dataSize / frameStride;
    const size_t startFrame =
        (offsetMs > 0) ? static_cast<size_t>((static_cast<uint64_t>(offsetMs) * sampleRate) / 1000ULL) : 0;
    if (startFrame >= totalFrames) {
        return nullptr;
    }

    size_t sliceFrames = totalFrames - startFrame;
    if (durationMs > 0) {
        size_t reqFrames = static_cast<size_t>((static_cast<uint64_t>(durationMs) * sampleRate) / 1000ULL);
        if (reqFrames == 0) {
            return nullptr;
        }
        sliceFrames = std::min(sliceFrames, reqFrames);
    }

    const size_t maxSrcFrames =
        static_cast<size_t>((static_cast<uint64_t>(kMaxClipSamples) * sampleRate) / kSampleRate) + 2;
    sliceFrames = std::min(sliceFrames, maxSrcFrames);
    if (sliceFrames == 0) {
        return nullptr;
    }

    std::vector<float> monoSrc(sliceFrames, 0.0f);
    const float invCh = 1.0f / static_cast<float>(channels);
    const uint8_t* basePtr = raw.data() + dataOffset + startFrame * frameStride;

    for (size_t f = 0; f < sliceFrames; ++f) {
        const uint8_t* fp = basePtr + f * frameStride;
        float sum = 0.0f;
        for (uint16_t ch = 0; ch < channels; ++ch) {
            const uint8_t* sp = fp + static_cast<size_t>(ch) * bytesPerSample;
            float sample = 0.0f;
            if (isFloat) {
                std::memcpy(&sample, sp, sizeof(float));
                if (!std::isfinite(sample)) {
                    sample = 0.0f;
                }
            } else if (bitsPerSample == 8) {
                sample = (static_cast<float>(sp[0]) - 128.0f) / 128.0f;
            } else if (bitsPerSample == 16) {
                int16_t v = static_cast<int16_t>(ReadU16LE(sp));
                sample = static_cast<float>(v) / 32768.0f;
            } else if (bitsPerSample == 24) {
                int32_t v = static_cast<int32_t>(sp[0]) | (static_cast<int32_t>(sp[1]) << 8) |
                            (static_cast<int32_t>(static_cast<int8_t>(sp[2])) << 16);
                sample = static_cast<float>(v) / 8388608.0f;
            } else if (bitsPerSample == 32) {
                int32_t v = static_cast<int32_t>(ReadU32LE(sp));
                sample = static_cast<float>(v) / 2147483648.0f;
            }
            sum += sample;
        }
        monoSrc[f] = std::clamp(sum * invCh, -1.0f, 1.0f);
    }

    auto clip = std::make_shared<AudioClip>();
    if (sampleRate == kSampleRate) {
        if (monoSrc.size() > kMaxClipSamples) {
            monoSrc.resize(kMaxClipSamples);
        }
        clip->samples = std::move(monoSrc);
    } else {
        double ratio = static_cast<double>(sampleRate) / static_cast<double>(kSampleRate);
        size_t outFrames = static_cast<size_t>(std::ceil(static_cast<double>(sliceFrames) / ratio));
        outFrames = std::min(outFrames, kMaxClipSamples);
        if (outFrames == 0) {
            return nullptr;
        }
        clip->samples.resize(outFrames);
        for (size_t i = 0; i < outFrames; ++i) {
            double srcPos = static_cast<double>(i) * ratio;
            size_t idx = static_cast<size_t>(srcPos);
            if (idx >= sliceFrames) {
                clip->samples[i] = 0.0f;
            } else {
                float frac = static_cast<float>(srcPos - static_cast<double>(idx));
                float s0 = monoSrc[idx];
                float s1 = (idx + 1 < sliceFrames) ? monoSrc[idx + 1] : 0.0f;
                clip->samples[i] = s0 + (s1 - s0) * frac;
            }
        }
    }

    // Apply brief edge fades on sliced sprites to prevent click artifacts
    if ((offsetMs > 0 || durationMs > 0) && clip->samples.size() > 64) {
        size_t fadeIn = std::min<size_t>(48, clip->samples.size() / 4);
        for (size_t i = 0; i < fadeIn; ++i) {
            clip->samples[i] *= static_cast<float>(i) / static_cast<float>(fadeIn);
        }
        size_t fadeOut = std::min<size_t>(144, clip->samples.size() / 4);
        for (size_t i = 0; i < fadeOut; ++i) {
            size_t idx = clip->samples.size() - 1 - i;
            clip->samples[idx] *= static_cast<float>(i) / static_cast<float>(fadeOut);
        }
    }

    return clip;
}

static std::shared_ptr<const AudioClip> PickClip(const ClipBank& bank, int makeCode, bool isKeyUp, uint32_t& rng) {
    const auto& mapRef = isKeyUp ? bank.keyUpClips : bank.keyDownClips;
    auto it = mapRef.find(makeCode);
    if (it != mapRef.end() && !it->second.empty()) {
        const auto& pool = it->second;
        return pool[XorShift32(rng) % pool.size()];
    }

    const auto& defaultPool = isKeyUp ? bank.defaultKeyUpPool : bank.defaultKeyDownPool;
    if (!defaultPool.empty()) {
        return defaultPool[XorShift32(rng) % defaultPool.size()];
    }
    return nullptr;
}

static void SpawnVoice(std::array<Voice, kMaxVoices>& voices, uint64_t& ageCounter,
                       const std::shared_ptr<const AudioClip>& clip, int makeCode, float pitchVariance,
                       uint32_t& rng) {
    if (!clip || clip->samples.empty()) {
        return;
    }

    int targetIdx = -1;
    uint64_t oldestAge = UINT64_MAX;
    for (int i = 0; i < kMaxVoices; ++i) {
        if (!voices[i].active) {
            targetIdx = i;
            break;
        }
        if (voices[i].age < oldestAge) {
            oldestAge = voices[i].age;
            targetIdx = i;
        }
    }
    if (targetIdx < 0) {
        targetIdx = 0;
    }

    Voice& v = voices[targetIdx];
    v.clip = clip;
    v.position = 0.0;
    float clampedPitch = std::clamp(pitchVariance, 0.0f, 0.15f);
    float rateJitter = 1.0f + RandSigned(rng) * clampedPitch;
    v.step = static_cast<double>(std::clamp(rateJitter, 0.5f, 1.5f));
    v.gain = 1.0f + RandSigned(rng) * 0.03f;

    // Subtle stereo micro-spread so polyphonic typing feels natural
    float pan = (static_cast<float>(makeCode & 0x0F) / 15.0f - 0.5f) * 0.08f + RandSigned(rng) * 0.02f;
    v.panL = 1.0f - pan;
    v.panR = 1.0f + pan;
    v.age = ++ageCounter;
    v.active = true;
}

static int MixFrames(std::array<Voice, kMaxVoices>& voices, float* outStereo, uint32_t frameCount, float masterVol) {
    int activeCount = 0;
    for (int i = 0; i < kMaxVoices; ++i) {
        if (voices[i].active) {
            ++activeCount;
        }
    }

    if (activeCount == 0 || masterVol <= 0.0001f) {
        std::memset(outStereo, 0, static_cast<size_t>(frameCount) * kChannels * sizeof(float));
        for (int i = 0; i < kMaxVoices; ++i) {
            if (!voices[i].active) {
                continue;
            }
            voices[i].position += voices[i].step * static_cast<double>(frameCount);
            if (!voices[i].clip || static_cast<size_t>(voices[i].position) >= voices[i].clip->samples.size()) {
                voices[i].active = false;
                voices[i].clip.reset();
                --activeCount;
            }
        }
        return activeCount;
    }

    for (uint32_t f = 0; f < frameCount; ++f) {
        float mixL = 0.0f;
        float mixR = 0.0f;

        for (int i = 0; i < kMaxVoices; ++i) {
            Voice& v = voices[i];
            if (!v.active) {
                continue;
            }
            const auto& samples = v.clip->samples;
            const size_t len = samples.size();
            const size_t idx = static_cast<size_t>(v.position);
            if (idx >= len) {
                v.active = false;
                v.clip.reset();
                continue;
            }
            const float frac = static_cast<float>(v.position - static_cast<double>(idx));
            const float s0 = samples[idx];
            const float s1 = (idx + 1 < len) ? samples[idx + 1] : 0.0f;
            const float s = (s0 + (s1 - s0) * frac) * v.gain;
            mixL += s * v.panL;
            mixR += s * v.panR;
            v.position += v.step;
            if (static_cast<size_t>(v.position) >= len) {
                v.active = false;
                v.clip.reset();
            }
        }

        outStereo[f * 2] = std::tanhf(mixL * masterVol);
        outStereo[f * 2 + 1] = std::tanhf(mixR * masterVol);
    }

    int remaining = 0;
    for (int i = 0; i < kMaxVoices; ++i) {
        if (voices[i].active) {
            ++remaining;
        }
    }
    return remaining;
}

static void RenderWorker() {
    ComInitScope com;

    IMMDeviceEnumerator* pEnumerator = nullptr;
    HRESULT hr = CoCreateInstance(__uuidof(MMDeviceEnumerator), nullptr, CLSCTX_INPROC_SERVER,
                                  __uuidof(IMMDeviceEnumerator), reinterpret_cast<void**>(&pEnumerator));
    if (FAILED(hr) || !pEnumerator) {
        return;
    }

    KbdEndpointNotifier notifier;
    bool notifyRegistered = SUCCEEDED(pEnumerator->RegisterEndpointNotificationCallback(&notifier));

    HANDLE hAudioEvent = CreateEventW(nullptr, FALSE, FALSE, nullptr);
    if (!hAudioEvent) {
        if (notifyRegistered) {
            pEnumerator->UnregisterEndpointNotificationCallback(&notifier);
        }
        pEnumerator->Release();
        return;
    }

    IMMDevice* pDevice = nullptr;
    IAudioClient* pAudioClient = nullptr;
    IAudioRenderClient* pRenderClient = nullptr;
    uint32_t bufferFrameCount = 0;
    bool streamStarted = false;

    auto releaseAudio = [&]() {
        if (pAudioClient && streamStarted) {
            pAudioClient->Stop();
        }
        streamStarted = false;
        g_streamActive.store(false, std::memory_order_release);
        if (pRenderClient) {
            pRenderClient->Release();
            pRenderClient = nullptr;
        }
        if (pAudioClient) {
            pAudioClient->Release();
            pAudioClient = nullptr;
        }
        if (pDevice) {
            pDevice->Release();
            pDevice = nullptr;
        }
        bufferFrameCount = 0;
    };

    auto initAudio = [&]() -> bool {
        releaseAudio();
        g_deviceDirty.store(false, std::memory_order_release);

        HRESULT res = pEnumerator->GetDefaultAudioEndpoint(eRender, eMultimedia, &pDevice);
        if (FAILED(res) || !pDevice) {
            return false;
        }

        res = pDevice->Activate(__uuidof(IAudioClient), CLSCTX_ALL, nullptr, reinterpret_cast<void**>(&pAudioClient));
        if (FAILED(res) || !pAudioClient) {
            releaseAudio();
            return false;
        }

        WAVEFORMATEXTENSIBLE wfx{};
        wfx.Format.wFormatTag = WAVE_FORMAT_EXTENSIBLE;
        wfx.Format.nChannels = static_cast<WORD>(kChannels);
        wfx.Format.nSamplesPerSec = kSampleRate;
        wfx.Format.wBitsPerSample = 32;
        wfx.Format.nBlockAlign = static_cast<WORD>(kChannels * sizeof(float));
        wfx.Format.nAvgBytesPerSec = kSampleRate * wfx.Format.nBlockAlign;
        wfx.Format.cbSize = sizeof(WAVEFORMATEXTENSIBLE) - sizeof(WAVEFORMATEX);
        wfx.Samples.wValidBitsPerSample = 32;
        wfx.dwChannelMask = SPEAKER_FRONT_LEFT | SPEAKER_FRONT_RIGHT;
        wfx.SubFormat = kSubtypeIeeeFloat;

        constexpr DWORD kStreamFlags = AUDCLNT_STREAMFLAGS_EVENTCALLBACK | AUDCLNT_STREAMFLAGS_AUTOCONVERTPCM |
                                       AUDCLNT_STREAMFLAGS_SRC_DEFAULT_QUALITY;
        constexpr REFERENCE_TIME kRequestedDuration = 100000; // 10 ms

        res = pAudioClient->Initialize(AUDCLNT_SHAREMODE_SHARED, kStreamFlags, kRequestedDuration, 0,
                                       reinterpret_cast<const WAVEFORMATEX*>(&wfx), nullptr);
        if (FAILED(res)) {
            releaseAudio();
            return false;
        }

        res = pAudioClient->SetEventHandle(hAudioEvent);
        if (FAILED(res)) {
            releaseAudio();
            return false;
        }

        res = pAudioClient->GetBufferSize(&bufferFrameCount);
        if (FAILED(res) || bufferFrameCount == 0) {
            releaseAudio();
            return false;
        }

        res = pAudioClient->GetService(__uuidof(IAudioRenderClient), reinterpret_cast<void**>(&pRenderClient));
        if (FAILED(res) || !pRenderClient) {
            releaseAudio();
            return false;
        }

        return true;
    };

    std::array<Voice, kMaxVoices> voices{};
    uint64_t ageCounter = 0;
    uint32_t rng = 0xC0FFEE11u ^ static_cast<uint32_t>(GetTickCount64());
    uint32_t idleFrames = 0;

    std::shared_ptr<const ClipBank> localBank;
    uint64_t localBankVersion = 0;

    auto syncBank = [&]() {
        uint64_t ver = g_bankVersion.load(std::memory_order_acquire);
        if (ver != localBankVersion) {
            std::lock_guard<std::mutex> lock(g_bankMutex);
            localBank = g_activeBank;
            localBankVersion = g_bankVersion.load(std::memory_order_relaxed);
        }
    };

    auto drainTriggers = [&]() -> bool {
        syncBank();
        bool spawnedAny = false;
        TriggerEvent ev{};
        float pv = g_pitchVariance.load(std::memory_order_relaxed);
        while (TryPopTrigger(ev)) {
            if (!localBank) {
                continue;
            }
            auto clip = PickClip(*localBank, ev.makeCode, ev.isKeyUp != 0, rng);
            if (clip) {
                SpawnVoice(voices, ageCounter, clip, ev.makeCode, pv, rng);
                spawnedAny = true;
            }
        }
        return spawnedAny;
    };

    while (g_running.load(std::memory_order_acquire)) {
        HANDLE wakeHandle = g_wakeEvent.load(std::memory_order_acquire);
        if (!wakeHandle) {
            break;
        }
        if (!streamStarted) {
            // Sleep at 0% CPU until a trigger or shutdown arrives
            WaitForSingleObject(wakeHandle, INFINITE);
            if (!g_running.load(std::memory_order_acquire)) {
                break;
            }

            bool spawned = drainTriggers();
            if (!spawned) {
                continue;
            }

            if (!pAudioClient || g_deviceDirty.load(std::memory_order_acquire)) {
                if (!initAudio()) {
                    for (auto& v : voices) {
                        v.active = false;
                        v.clip.reset();
                    }
                    continue;
                }
            }

            // Pre-fill initial buffer before Start() for minimal wakeup latency
            BYTE* pData = nullptr;
            HRESULT bufHr = pRenderClient->GetBuffer(bufferFrameCount, &pData);
            if (SUCCEEDED(bufHr) && pData) {
                float vol = g_volume.load(std::memory_order_relaxed);
                int active = MixFrames(voices, reinterpret_cast<float*>(pData), bufferFrameCount, vol);
                pRenderClient->ReleaseBuffer(bufferFrameCount, 0);
                idleFrames = (active == 0) ? bufferFrameCount : 0;
            } else if (bufHr == AUDCLNT_E_DEVICE_INVALIDATED) {
                releaseAudio();
                continue;
            }

            if (SUCCEEDED(pAudioClient->Start())) {
                streamStarted = true;
                g_streamActive.store(true, std::memory_order_release);
            } else {
                releaseAudio();
            }
            continue;
        }

        HANDLE waits[2] = {hAudioEvent, wakeHandle};
        WaitForMultipleObjects(2, waits, FALSE, 100);
        if (!g_running.load(std::memory_order_acquire)) {
            break;
        }

        if (g_deviceDirty.load(std::memory_order_acquire)) {
            if (!initAudio()) {
                continue;
            }
            if (SUCCEEDED(pAudioClient->Start())) {
                streamStarted = true;
                g_streamActive.store(true, std::memory_order_release);
            }
            continue;
        }

        if (drainTriggers()) {
            idleFrames = 0;
        }

        UINT32 padding = 0;
        HRESULT padHr = pAudioClient->GetCurrentPadding(&padding);
        if (padHr == AUDCLNT_E_DEVICE_INVALIDATED) {
            releaseAudio();
            continue;
        }
        if (FAILED(padHr) || padding >= bufferFrameCount) {
            continue;
        }

        UINT32 framesAvailable = bufferFrameCount - padding;
        BYTE* pData = nullptr;
        HRESULT bufHr = pRenderClient->GetBuffer(framesAvailable, &pData);
        if (bufHr == AUDCLNT_E_DEVICE_INVALIDATED) {
            releaseAudio();
            continue;
        }
        if (FAILED(bufHr) || !pData) {
            continue;
        }

        float vol = g_volume.load(std::memory_order_relaxed);
        int active = MixFrames(voices, reinterpret_cast<float*>(pData), framesAvailable, vol);
        pRenderClient->ReleaseBuffer(framesAvailable, 0);

        if (active == 0) {
            idleFrames += framesAvailable;
            if (idleFrames >= kIdleSuspendFrames) {
                pAudioClient->Stop();
                pAudioClient->Reset();
                streamStarted = false;
                g_streamActive.store(false, std::memory_order_release);
                idleFrames = 0;
            }
        } else {
            idleFrames = 0;
        }
    }

    releaseAudio();
    CloseHandle(hAudioEvent);
    if (notifyRegistered) {
        pEnumerator->UnregisterEndpointNotificationCallback(&notifier);
    }
    pEnumerator->Release();
}

} // namespace

int InitKeyboardSoundService() {
    std::lock_guard<std::mutex> lock(g_lifecycleMutex);
    if (g_running.load(std::memory_order_acquire)) {
        return 1;
    }

    ResetRingBuffer();

    {
        std::lock_guard<std::mutex> bankLock(g_bankMutex);
        if (!g_activeBank) {
            PublishBankLocked(BuildProfileBank(0));
        }
    }

    HANDLE wake = CreateEventW(nullptr, FALSE, FALSE, nullptr);
    if (!wake) {
        return 0;
    }
    g_wakeEvent.store(wake, std::memory_order_release);

    g_deviceDirty.store(false, std::memory_order_release);
    g_streamActive.store(false, std::memory_order_release);
    g_running.store(true, std::memory_order_release);
    g_renderThread = std::thread(RenderWorker);
    return 1;
}

void ShutdownKeyboardSoundService() {
    std::lock_guard<std::mutex> lock(g_lifecycleMutex);
    if (!g_running.exchange(false, std::memory_order_acq_rel)) {
        return;
    }

    HANDLE wake = g_wakeEvent.load(std::memory_order_acquire);
    if (wake) {
        SetEvent(wake);
    }
    if (g_renderThread.joinable()) {
        g_renderThread.join();
    }
    wake = g_wakeEvent.exchange(nullptr, std::memory_order_acq_rel);
    if (wake) {
        CloseHandle(wake);
    }

    std::lock_guard<std::mutex> bankLock(g_bankMutex);
    g_activeBank.reset();
    g_customBankBuilder.reset();
    g_bankVersion.fetch_add(1, std::memory_order_release);
}

int SetKeyboardSoundConfig(bool enabled, float volume, float pitchVariance) {
    g_enabled.store(enabled, std::memory_order_release);
    g_volume.store(std::clamp(volume, 0.0f, 1.0f), std::memory_order_relaxed);
    g_pitchVariance.store(std::clamp(pitchVariance, 0.0f, 0.15f), std::memory_order_relaxed);
    return 1;
}

int LoadBuiltInKeyboardProfile(int profileId) {
    if (profileId < 0 || profileId > 3) {
        profileId = 0;
    }
    auto bank = BuildProfileBank(profileId);
    std::lock_guard<std::mutex> lock(g_bankMutex);
    g_customBankBuilder.reset();
    PublishBankLocked(std::move(bank));
    return 1;
}

int ClearCustomKeyboardClips() {
    std::lock_guard<std::mutex> lock(g_bankMutex);
    g_customBankBuilder = std::make_shared<ClipBank>();
    PublishBankLocked(g_customBankBuilder);
    return 1;
}

int LoadCustomKeyboardWavClip(int makeCode, bool isKeyUp, const wchar_t* wavPath, int offsetMs, int durationMs) {
    auto clip = DecodeWavClip(wavPath, offsetMs, durationMs);
    if (!clip || clip->samples.empty()) {
        return 0;
    }

    std::lock_guard<std::mutex> lock(g_bankMutex);
    auto nextBank = std::make_shared<ClipBank>();
    if (g_customBankBuilder) {
        *nextBank = *g_customBankBuilder;
    }

    if (nextBank->totalSamples + clip->samples.size() > kMaxCustomBankSamples) {
        return 0;
    }
    nextBank->totalSamples += clip->samples.size();

    if (makeCode == -1) {
        if (isKeyUp) {
            nextBank->defaultKeyUpPool.push_back(clip);
        } else {
            nextBank->defaultKeyDownPool.push_back(clip);
        }
    } else {
        if (isKeyUp) {
            nextBank->keyUpClips[makeCode].push_back(clip);
        } else {
            nextBank->keyDownClips[makeCode].push_back(clip);
        }
    }

    g_customBankBuilder = nextBank;
    PublishBankLocked(nextBank);
    return 1;
}

int TriggerKeyboardSound(int makeCode, bool isKeyUp) noexcept {
    if (!g_running.load(std::memory_order_relaxed) || !g_enabled.load(std::memory_order_relaxed)) {
        return 0;
    }
    if (!TryPushTrigger(makeCode, isKeyUp)) {
        return 0;
    }
    if (!g_streamActive.load(std::memory_order_acquire)) {
        HANDLE wake = g_wakeEvent.load(std::memory_order_acquire);
        if (wake) {
            SetEvent(wake);
        }
    }
    return 1;
}
