// Package services provides native in-process WinRT integration for media and notifications.
package services

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows"
)

var (
	dllHandle                          syscall.Handle
	procStartNativeWinRTServices       uintptr
	procStopNativeWinRTServices        uintptr
	procSendNativeMediaCommand         uintptr
	procSetNativeRadioState            uintptr
	procGetNativeRadiosStatus          uintptr
	procSelectNativeMediaSession       uintptr
	procFocusNativeMediaApp            uintptr
	procFocusNativeApp                 uintptr
	procExtractAppIconToFile           uintptr
	procClearNativeMediaArtCache       uintptr
	procRequeryNativeMediaArtwork      uintptr
	procForceEmitNativeMediaState      uintptr
	procSendNativeToast                uintptr
	procGetNativeAudioSessions         uintptr
	procSetNativeSessionVolume         uintptr
	procSetNativeSessionMute           uintptr
	procGetNativeAudioEndpoints        uintptr
	procGetNativeAudioCaptureEndpoints uintptr
	procSetNativeDefaultAudioEndpoint  uintptr
	procGetNativeMasterAudioVolume     uintptr
	procSetNativeMasterAudioVolume     uintptr
	procToggleNativeMasterAudioMute    uintptr
	procGetNativeMicState              uintptr
	procToggleNativeMicMute            uintptr
	procKbdSoundInit                   uintptr
	procKbdSoundShutdown               uintptr
	procKbdSoundSetConfig              uintptr
	procKbdSoundLoadBuiltInProfile     uintptr
	procKbdSoundClearCustomClips       uintptr
	procKbdSoundLoadWavClip            uintptr
	procKbdSoundTrigger                uintptr

	callbacksOnce    sync.Once
	mediaCallbackPtr uintptr
	notifCallbackPtr uintptr
	peakCallbackPtr  uintptr

	serviceMu sync.RWMutex
	isStarted bool

	isFrontendReady atomic.Bool

	cachedMediaState   map[string]interface{}
	cachedMediaStateMu sync.Mutex

	pendingNotifs   []map[string]interface{}
	pendingNotifsMu sync.Mutex

	notifBatchMu          sync.Mutex
	notifBatch            []map[string]interface{}
	notifBatchTimer       *time.Timer
	notifBurstWindowStart time.Time
	notifBurstCount       int
)

// SetFrontendReady updates the readiness status of the frontend WebView runtime.
// When transitioning to ready, buffered initial media updates and pending notifications
// received during window initialization are dispatched immediately.
func SetFrontendReady(ready bool) {
	wasReady := isFrontendReady.Swap(ready)
	if !ready || wasReady {
		return
	}

	pendingNotifsMu.Lock()
	bufferedNotifs := pendingNotifs
	pendingNotifs = nil
	pendingNotifsMu.Unlock()

	if app := application.Get(); app != nil && len(bufferedNotifs) > 0 {
		var batch []map[string]interface{}
		for _, item := range bufferedNotifs {
			msgType, _ := item["type"].(string)
			if msgType == "" || msgType == "notification" {
				batch = append(batch, item)
			} else {
				app.Event.Emit(msgType, item)
			}
		}
		if len(batch) > 0 {
			emitNotificationBatch(app, batch)
		}
	}

	cachedMediaStateMu.Lock()
	media := cachedMediaState
	cachedMediaStateMu.Unlock()

	if media != nil {
		if app := application.Get(); app != nil {
			app.Event.Emit("media-update", media)
		}
	}
}

// IsFrontendReady reports whether the frontend WebView is active and accepting events.
func IsFrontendReady() bool {
	return isFrontendReady.Load()
}

func ensureDLLLoadedLocked() bool {
	if dllHandle != 0 {
		return true
	}
	dllPath := findDLLPath()
	if dllPath == "" {
		return false
	}
	handle, err := syscall.LoadLibrary(dllPath)
	if err != nil {
		return false
	}
	dllHandle = handle
	procStartNativeWinRTServices, _ = syscall.GetProcAddress(dllHandle, "StartNativeWinRTServices")
	procStopNativeWinRTServices, _ = syscall.GetProcAddress(dllHandle, "StopNativeWinRTServices")
	procSendNativeMediaCommand, _ = syscall.GetProcAddress(dllHandle, "SendNativeMediaCommand")
	procSetNativeRadioState, _ = syscall.GetProcAddress(dllHandle, "SetNativeRadioState")
	procGetNativeRadiosStatus, _ = syscall.GetProcAddress(dllHandle, "GetNativeRadiosStatus")
	procSelectNativeMediaSession, _ = syscall.GetProcAddress(dllHandle, "SelectNativeMediaSession")
	procFocusNativeMediaApp, _ = syscall.GetProcAddress(dllHandle, "FocusNativeMediaApp")
	procFocusNativeApp, _ = syscall.GetProcAddress(dllHandle, "FocusNativeApp")
	procExtractAppIconToFile, _ = syscall.GetProcAddress(dllHandle, "ExtractAppIconToFile")
	procClearNativeMediaArtCache, _ = syscall.GetProcAddress(dllHandle, "ClearNativeMediaArtCache")
	procRequeryNativeMediaArtwork, _ = syscall.GetProcAddress(dllHandle, "RequeryNativeMediaArtwork")
	procForceEmitNativeMediaState, _ = syscall.GetProcAddress(dllHandle, "ForceEmitNativeMediaState")
	procSendNativeToast, _ = syscall.GetProcAddress(dllHandle, "SendNativeToast")
	procGetNativeAudioSessions, _ = syscall.GetProcAddress(dllHandle, "GetNativeAudioSessions")
	procSetNativeSessionVolume, _ = syscall.GetProcAddress(dllHandle, "SetNativeSessionVolume")
	procSetNativeSessionMute, _ = syscall.GetProcAddress(dllHandle, "SetNativeSessionMute")
	procGetNativeAudioEndpoints, _ = syscall.GetProcAddress(dllHandle, "GetNativeAudioEndpoints")
	procGetNativeAudioCaptureEndpoints, _ = syscall.GetProcAddress(dllHandle, "GetNativeAudioCaptureEndpoints")
	procSetNativeDefaultAudioEndpoint, _ = syscall.GetProcAddress(dllHandle, "SetNativeDefaultAudioEndpoint")
	procGetNativeMasterAudioVolume, _ = syscall.GetProcAddress(dllHandle, "GetNativeMasterAudioVolume")
	procSetNativeMasterAudioVolume, _ = syscall.GetProcAddress(dllHandle, "SetNativeMasterAudioVolume")
	procToggleNativeMasterAudioMute, _ = syscall.GetProcAddress(dllHandle, "ToggleNativeMasterAudioMute")
	procGetNativeMicState, _ = syscall.GetProcAddress(dllHandle, "GetNativeMicState")
	procToggleNativeMicMute, _ = syscall.GetProcAddress(dllHandle, "ToggleNativeMicMute")
	procKbdSoundInit, _ = syscall.GetProcAddress(dllHandle, "KbdSoundInit")
	procKbdSoundShutdown, _ = syscall.GetProcAddress(dllHandle, "KbdSoundShutdown")
	procKbdSoundSetConfig, _ = syscall.GetProcAddress(dllHandle, "KbdSoundSetConfig")
	procKbdSoundLoadBuiltInProfile, _ = syscall.GetProcAddress(dllHandle, "KbdSoundLoadBuiltInProfile")
	procKbdSoundClearCustomClips, _ = syscall.GetProcAddress(dllHandle, "KbdSoundClearCustomClips")
	procKbdSoundLoadWavClip, _ = syscall.GetProcAddress(dllHandle, "KbdSoundLoadWavClip")
	procKbdSoundTrigger, _ = syscall.GetProcAddress(dllHandle, "KbdSoundTrigger")
	return true
}

// acquireDLLRLock ensures the native DLL is loaded and returns with serviceMu.RLock() held.
func acquireDLLRLock() bool {
	serviceMu.RLock()
	if dllHandle != 0 {
		return true
	}
	serviceMu.RUnlock()

	serviceMu.Lock()
	ok := ensureDLLLoadedLocked()
	serviceMu.Unlock()
	if !ok {
		return false
	}

	serviceMu.RLock()
	if dllHandle == 0 {
		serviceMu.RUnlock()
		return false
	}
	return true
}

func resetDLLProcsLocked() {
	procStartNativeWinRTServices = 0
	procStopNativeWinRTServices = 0
	procSendNativeMediaCommand = 0
	procSetNativeRadioState = 0
	procGetNativeRadiosStatus = 0
	procSelectNativeMediaSession = 0
	procFocusNativeMediaApp = 0
	procFocusNativeApp = 0
	procExtractAppIconToFile = 0
	procClearNativeMediaArtCache = 0
	procRequeryNativeMediaArtwork = 0
	procForceEmitNativeMediaState = 0
	procSendNativeToast = 0
	procGetNativeAudioSessions = 0
	procSetNativeSessionVolume = 0
	procSetNativeSessionMute = 0
	procGetNativeAudioEndpoints = 0
	procGetNativeAudioCaptureEndpoints = 0
	procSetNativeDefaultAudioEndpoint = 0
	procGetNativeMasterAudioVolume = 0
	procSetNativeMasterAudioVolume = 0
	procToggleNativeMasterAudioMute = 0
	procGetNativeMicState = 0
	procToggleNativeMicMute = 0
	procKbdSoundInit = 0
	procKbdSoundShutdown = 0
	procKbdSoundSetConfig = 0
	procKbdSoundLoadBuiltInProfile = 0
	procKbdSoundClearCustomClips = 0
	procKbdSoundLoadWavClip = 0
	procKbdSoundTrigger = 0
}

// StartServicesListener initializes the native C++/WinRT in-process bridge.
func StartServicesListener() {
	serviceMu.Lock()
	defer serviceMu.Unlock()

	if isStarted {
		return
	}

	if !ensureDLLLoadedLocked() {
		logMsg("vintaservices.dll not found; native WinRT services disabled")
		return
	}

	if procStartNativeWinRTServices == 0 {
		logMsg("Failed to find StartNativeWinRTServices proc")
		return
	}

	callbacksOnce.Do(func() {
		mediaCallbackPtr = syscall.NewCallback(onNativeMedia)
		notifCallbackPtr = syscall.NewCallback(onNativeNotification)
		peakCallbackPtr = syscall.NewCallback(onNativeAudioPeak)
	})

	ret, _, _ := syscall.SyscallN(
		procStartNativeWinRTServices,
		mediaCallbackPtr,
		notifCallbackPtr,
		peakCallbackPtr,
	)

	if ret == 1 {
		isStarted = true
		startHardwareWatch()
		logMsg("Native C++/WinRT in-process bridge started successfully")
	} else {
		logMsg("Failed to initialize native WinRT services")
	}
}

// StopServicesListener halts the native WinRT worker threads and unloads the bridge.
func StopServicesListener() {
	SetFrontendReady(false)
	stopHardwareWatch()
	SetAudioMixerWatch(false)
	KbdSoundShutdown()

	serviceMu.Lock()
	if !isStarted {
		serviceMu.Unlock()
		cancelNotifBatchTimer()
		return
	}

	if procStopNativeWinRTServices != 0 {
		_, _, _ = syscall.SyscallN(procStopNativeWinRTServices)
	}

	if dllHandle != 0 {
		_ = syscall.FreeLibrary(dllHandle)
		dllHandle = 0
		resetDLLProcsLocked()
	}

	isStarted = false
	serviceMu.Unlock()

	cancelNotifBatchTimer()
	logMsg("Native WinRT services stopped")
}

func cancelNotifBatchTimer() {
	notifBatchMu.Lock()
	if notifBatchTimer != nil {
		notifBatchTimer.Stop()
		notifBatchTimer = nil
	}
	notifBatch = nil
	notifBatchMu.Unlock()
}

// SendMediaControl dispatches an action directly to the native GSMTC media controller.
func SendMediaControl(action string) {
	if action == "" || !acquireDLLRLock() {
		return
	}
	proc := procSendNativeMediaCommand
	if proc != 0 {
		cmdBytes := append([]byte(action), 0)
		_, _, _ = syscall.SyscallN(proc, uintptr(unsafe.Pointer(&cmdBytes[0])))
	}
	serviceMu.RUnlock()

	if proc == 0 {
		return
	}

	if strings.HasPrefix(action, "set_volume:") || strings.HasPrefix(action, "toggle_mute") ||
		action == "volume_up" || action == "volume_down" || action == "mute" {
		RequestAudioMixerRefresh()
	}
}

// SetNativeRadioState sends radio state request to vintaservices.dll.
// radioKind: 1 = WiFi, 2 = MobileBroadband, 3 = Bluetooth, 255 = All (Airplane Mode)
// targetState: 1 = On, 2 = Off
func SetNativeRadioState(radioKind int, targetState int) bool {
	if !acquireDLLRLock() {
		return false
	}
	defer serviceMu.RUnlock()

	if procSetNativeRadioState == 0 {
		return false
	}

	ret, _, _ := syscall.SyscallN(procSetNativeRadioState, uintptr(radioKind), uintptr(targetState))
	return ret == 1
}

// GetNativeRadiosStatus queries radio states from vintaservices.dll.
func GetNativeRadiosStatus() (string, bool) {
	if !acquireDLLRLock() {
		return "", false
	}
	defer serviceMu.RUnlock()

	if procGetNativeRadiosStatus == 0 {
		return "", false
	}

	buf := make([]byte, 1024)
	ret, _, _ := syscall.SyscallN(procGetNativeRadiosStatus, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if ret == 1 {
		return windows.BytePtrToString(&buf[0]), true
	}
	return "", false
}

// SelectMediaSession asks vintaservices.dll to switch active playback session to sessionID.
func SelectMediaSession(sessionID string) bool {
	if !acquireDLLRLock() {
		return false
	}
	defer serviceMu.RUnlock()

	if procSelectNativeMediaSession == 0 {
		return false
	}

	idBytes := append([]byte(sessionID), 0)
	ret, _, _ := syscall.SyscallN(procSelectNativeMediaSession, uintptr(unsafe.Pointer(&idBytes[0])))
	return ret == 1
}

// FocusMediaApp asks vintaservices.dll to find and focus the source application's window.
func FocusMediaApp(sourceApp string) bool {
	if sourceApp == "" || !acquireDLLRLock() {
		return false
	}
	defer serviceMu.RUnlock()

	if procFocusNativeMediaApp == 0 {
		return false
	}

	appBytes := append([]byte(sourceApp), 0)
	ret, _, _ := syscall.SyscallN(procFocusNativeMediaApp, uintptr(unsafe.Pointer(&appBytes[0])))
	return ret == 1
}

// SendNativeToast asks vintaservices.dll to post a native Windows toast notification via WinRT.
func SendNativeToast(title, message string) bool {
	wTitle, errTitle := windows.UTF16PtrFromString(title)
	if errTitle != nil {
		return false
	}
	wMsg, errMsg := windows.UTF16PtrFromString(message)
	if errMsg != nil {
		return false
	}

	if !acquireDLLRLock() {
		return false
	}
	defer serviceMu.RUnlock()

	if procSendNativeToast == 0 {
		return false
	}

	ret, _, _ := syscall.SyscallN(procSendNativeToast, uintptr(unsafe.Pointer(wTitle)), uintptr(unsafe.Pointer(wMsg)))
	return ret == 1
}

// FocusNotificationApp asks vintaservices.dll to focus the window matching either
// the sourceApp process name or the App User Model ID (aumid).
func FocusNotificationApp(sourceApp, aumid string) bool {
	if !acquireDLLRLock() {
		return false
	}
	defer serviceMu.RUnlock()

	if procFocusNativeApp == 0 {
		return false
	}

	appBytes := append([]byte(sourceApp), 0)
	aumidBytes := append([]byte(aumid), 0)
	ret, _, _ := syscall.SyscallN(
		procFocusNativeApp,
		uintptr(unsafe.Pointer(&appBytes[0])),
		uintptr(unsafe.Pointer(&aumidBytes[0])),
	)
	return ret == 1
}

// ExtractAppIconToFile invokes vintaservices.dll to extract the native icon for sourceApp/aumid to destFilePath.
func ExtractAppIconToFile(sourceApp, aumid, destFilePath string, size int) bool {
	if destFilePath == "" {
		return false
	}
	destPathW, err := syscall.UTF16PtrFromString(destFilePath)
	if err != nil {
		return false
	}

	if !acquireDLLRLock() {
		return false
	}
	defer serviceMu.RUnlock()

	if procExtractAppIconToFile == 0 {
		return false
	}

	appBytes := append([]byte(sourceApp), 0)
	aumidBytes := append([]byte(aumid), 0)
	ret, _, _ := syscall.SyscallN(
		procExtractAppIconToFile,
		uintptr(unsafe.Pointer(&appBytes[0])),
		uintptr(unsafe.Pointer(&aumidBytes[0])),
		uintptr(unsafe.Pointer(destPathW)),
		uintptr(size),
	)
	return ret == 1
}

var (
	mediaMu             sync.Mutex
	lastTrackKey        string
	lastPlayState       bool
	lastArtSentTrackKey string
	lastSentArt         string
	isAppHidden         bool
	hiddenMu            sync.RWMutex
)

// SetAppHidden informs the native services whether Vinta is currently hidden to throttle high-frequency events.
func SetAppHidden(hidden bool) {
	hiddenMu.Lock()
	wasHidden := isAppHidden
	isAppHidden = hidden
	hiddenMu.Unlock()
	if wasHidden && !hidden {
		go RequestMediaUpdate()
	}
}

// IsAppHidden reports whether Vinta is currently hidden.
func IsAppHidden() bool {
	hiddenMu.RLock()
	hidden := isAppHidden
	hiddenMu.RUnlock()
	return hidden
}

// ResetMediaArtCacheState flushes in-memory media artwork deduplication state.
func ResetMediaArtCacheState() {
	mediaMu.Lock()
	defer mediaMu.Unlock()
	lastArtSentTrackKey = ""
	lastSentArt = ""
	lastTrackKey = ""
}

// ClearNativeMediaArtCache calls into the native WinRT bridge to wipe cached media artwork.
func ClearNativeMediaArtCache() {
	serviceMu.RLock()
	if dllHandle != 0 && procClearNativeMediaArtCache != 0 {
		_, _, _ = syscall.SyscallN(procClearNativeMediaArtCache)
	}
	serviceMu.RUnlock()
	ResetMediaArtCacheState()
}

// RequeryMediaArt instructs the native WinRT bridge to re-extract the thumbnail
// for the current session and forces an immediate IPC push.
func RequeryMediaArt() {
	ResetMediaArtCacheState()
	serviceMu.RLock()
	if dllHandle != 0 && procRequeryNativeMediaArtwork != 0 {
		_, _, _ = syscall.SyscallN(procRequeryNativeMediaArtwork)
	}
	serviceMu.RUnlock()
}

// RequestMediaUpdate resets the cached delivered artwork state and requests
// the native bridge to immediately emit the current media snapshot.
// This is called when the frontend mounts or reconnects to avoid stale blank state.
func RequestMediaUpdate() {
	SetFrontendReady(true)
	ResetMediaArtCacheState()
	serviceMu.RLock()
	if dllHandle != 0 && procForceEmitNativeMediaState != 0 {
		_, _, _ = syscall.SyscallN(procForceEmitNativeMediaState)
	}
	serviceMu.RUnlock()
}

func onNativeMedia(cStr *byte) uintptr {
	if cStr == nil {
		return 0
	}

	str := windows.BytePtrToString(cStr)
	if str == "" {
		return 0
	}

	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(str), &payload); err == nil {
		title, _ := payload["title"].(string)
		artist, _ := payload["artist"].(string)
		sourceApp, _ := payload["sourceApp"].(string)
		isPlaying, _ := payload["isPlaying"].(bool)

		trackKey := strings.TrimSpace(sourceApp) + "::" + strings.TrimSpace(title) + "::" + strings.TrimSpace(artist)

		hiddenMu.RLock()
		hidden := isAppHidden
		hiddenMu.RUnlock()

		mediaMu.Lock()
		trackChanged := (trackKey != lastTrackKey)
		playStateChanged := (isPlaying != lastPlayState)
		lastPlayState = isPlaying

		art, _ := payload["albumArt"].(string)
		if art != "" {
			isNewOrDifferentArt := (lastArtSentTrackKey != trackKey) || (art != lastSentArt)
			if isNewOrDifferentArt {
				lastArtSentTrackKey = trackKey
				lastSentArt = art
			} else if !trackChanged {
				// Once delivered, suppress multi-megabyte base64 on subsequent routine position updates
				payload["albumArt"] = ""
			}
		} else if !trackChanged && lastArtSentTrackKey == trackKey {
			payload["albumArt"] = ""
		}

		if trackChanged {
			lastTrackKey = trackKey
			if art == "" {
				lastArtSentTrackKey = ""
				lastSentArt = ""
			}
		}
		mediaMu.Unlock()

		cachedMediaStateMu.Lock()
		if art != "" {
			cachedMediaState = payload
		} else if cachedMediaState != nil && !trackChanged {
			if existingArt, ok := cachedMediaState["albumArt"].(string); ok && existingArt != "" {
				stateCopy := make(map[string]interface{}, len(payload))
				for k, v := range payload {
					stateCopy[k] = v
				}
				stateCopy["albumArt"] = existingArt
				cachedMediaState = stateCopy
			} else {
				cachedMediaState = payload
			}
		} else {
			cachedMediaState = payload
		}
		cachedMediaStateMu.Unlock()

		// When the island is in hidden mode, avoid emitting high-frequency timeline
		// scrub ticks into WebView2. Only notify when track changes or play state toggles.
		if hidden && !trackChanged && !playStateChanged {
			return 0
		}

		if !isFrontendReady.Load() {
			return 0
		}

		if app := application.Get(); app != nil {
			app.Event.Emit("media-update", payload)
		}
	}

	return 0
}

func emitNotificationBatch(app *application.App, batch []map[string]interface{}) {
	if app == nil || len(batch) == 0 {
		return
	}
	seenLogos := make(map[string]bool, 8)
	for _, item := range batch {
		aumid, _ := item["aumid"].(string)
		appName, _ := item["appName"].(string)
		logoKey := strings.ToLower(strings.TrimSpace(aumid))
		if logoKey == "" {
			logoKey = strings.ToLower(strings.TrimSpace(appName))
		}
		appLogo, _ := item["appLogo"].(string)
		icon, _ := item["icon"].(string)
		if icon != "" && icon == appLogo {
			delete(item, "icon")
		}
		if logoKey != "" && appLogo != "" {
			if seenLogos[logoKey] {
				delete(item, "appLogo")
			} else {
				seenLogos[logoKey] = true
			}
		}
	}
	app.Event.Emit("notification_batch", map[string]interface{}{
		"items": batch,
	})
}

func flushNotifBatchLocked() {
	if len(notifBatch) == 0 {
		return
	}
	batch := notifBatch
	notifBatch = nil
	if notifBatchTimer != nil {
		notifBatchTimer.Stop()
		notifBatchTimer = nil
	}
	if app := application.Get(); app != nil {
		go emitNotificationBatch(app, batch)
	}
}

func onNativeNotification(cStr *byte) uintptr {
	if cStr == nil {
		return 0
	}

	str := windows.BytePtrToString(cStr)
	if str == "" {
		return 0
	}

	var payload map[string]interface{}
	if err := json.Unmarshal([]byte(str), &payload); err == nil {
		if !isFrontendReady.Load() {
			pendingNotifsMu.Lock()
			if len(pendingNotifs) < 50 {
				pendingNotifs = append(pendingNotifs, payload)
			}
			pendingNotifsMu.Unlock()
			return 0
		}

		msgType, _ := payload["type"].(string)
		if msgType == "" {
			msgType = "notification"
		}

		if msgType != "notification" {
			if app := application.Get(); app != nil {
				app.Event.Emit(msgType, payload)
			}
			return 0
		}

		notifBatchMu.Lock()
		now := time.Now()
		if now.Sub(notifBurstWindowStart) > 3*time.Second {
			notifBurstWindowStart = now
			notifBurstCount = 0
		}
		notifBurstCount++
		notifBatch = append(notifBatch, payload)

		if len(notifBatch) >= 30 {
			flushNotifBatchLocked()
		} else if notifBatchTimer == nil {
			delay := 120 * time.Millisecond
			if notifBurstCount > 6 {
				delay = 350 * time.Millisecond
			}
			notifBatchTimer = time.AfterFunc(delay, func() {
				notifBatchMu.Lock()
				flushNotifBatchLocked()
				notifBatchMu.Unlock()
			})
		}
		notifBatchMu.Unlock()
	}

	return 0
}

var (
	lastAudioPeak     float32 = -1.0
	lastAudioPeakTime time.Time
	peakMu            sync.Mutex
)

func onNativeAudioPeak(peakBits uintptr) uintptr {
	if !isFrontendReady.Load() {
		return 0
	}

	hiddenMu.RLock()
	appHidden := isAppHidden
	hiddenMu.RUnlock()
	if appHidden {
		return 0
	}

	peak := math.Float32frombits(uint32(peakBits))

	peakMu.Lock()
	now := time.Now()
	if peak > 0 && now.Sub(lastAudioPeakTime) < 80*time.Millisecond {
		peakMu.Unlock()
		return 0
	}
	if peak == 0 && lastAudioPeak == 0 {
		peakMu.Unlock()
		return 0
	}
	if math.Abs(float64(peak-lastAudioPeak)) < 0.012 && peak > 0 {
		peakMu.Unlock()
		return 0
	}
	lastAudioPeak = peak
	lastAudioPeakTime = now
	peakMu.Unlock()

	payload := map[string]interface{}{
		"type": "audio_peak",
		"peak": float64(peak),
	}
	if app := application.Get(); app != nil {
		app.Event.Emit("audio-peak", payload)
	}
	return 0
}

func findDLLPath() string {
	exePath, err := os.Executable()
	if err == nil {
		dir := filepath.Dir(exePath)
		candidates := []string{
			filepath.Join(dir, "vintaservices.dll"),
			filepath.Join(dir, "build", "bin", "vintaservices.dll"),
			filepath.Join(dir, "backend", "services", "vintaservices.dll"),
			filepath.Join(dir, "..", "..", "backend", "services", "vintaservices.dll"),
			filepath.Join(dir, "..", "..", "build", "bin", "vintaservices.dll"),
		}
		for _, candidate := range candidates {
			if fileExists(candidate) {
				return candidate
			}
		}
	}

	// Working directory fallbacks
	wdCandidates := []string{
		"build\\bin\\vintaservices.dll",
		"backend\\services\\vintaservices.dll",
		"vintaservices.dll",
	}
	for _, c := range wdCandidates {
		if abs, err := filepath.Abs(c); err == nil && fileExists(abs) {
			return abs
		}
	}

	return ""
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func logMsg(msg string) {
	fmt.Printf("[VintaServices] %s\n", msg)
}

// AppAudioSession represents an active Windows CoreAudio per-application session.
type AppAudioSession struct {
	PID         uint32  `json:"pid"`
	Name        string  `json:"name"`
	ProcessName string  `json:"processName"`
	Path        string  `json:"path"`
	Volume      float32 `json:"volume"`
	IsMuted     bool    `json:"isMuted"`
	Peak        float32 `json:"peak"`
	IsActive    bool    `json:"isActive"`
}

// AudioEndpoint represents an active audio playback or capture device.
// AudioEndpoint represents a playback or capture audio device.
type AudioEndpoint struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	IsDefault bool   `json:"isDefault"`
	Flow      string `json:"flow"`
}

// MasterVolumeState represents the system master output volume (0-100) and mute state.
type MasterVolumeState struct {
	Volume  int  `json:"volume"`
	IsMuted bool `json:"isMuted"`
}

// MicState represents the default microphone mute state and live peak level.
type MicState struct {
	IsMuted bool    `json:"isMuted"`
	Peak    float32 `json:"peak"`
}

// GetNativeAudioSessions retrieves active per-app audio sessions from the CoreAudio bridge.
func GetNativeAudioSessions() ([]AppAudioSession, error) {
	if !acquireDLLRLock() {
		return nil, fmt.Errorf("audio service unavailable")
	}
	proc := procGetNativeAudioSessions
	if proc == 0 {
		serviceMu.RUnlock()
		return nil, fmt.Errorf("audio service unavailable")
	}

	buf := make([]byte, 65536)
	ret, _, _ := syscall.SyscallN(
		proc,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
	)
	serviceMu.RUnlock()
	if ret == 0 {
		return []AppAudioSession{}, nil
	}

	n := 0
	for n < len(buf) && buf[n] != 0 {
		n++
	}

	var sessions []AppAudioSession
	if err := json.Unmarshal(buf[:n], &sessions); err != nil {
		return []AppAudioSession{}, err
	}
	return sessions, nil
}

// SetNativeSessionVolume sets the volume (0-100) for an app by PID.
func SetNativeSessionVolume(pid uint32, volume float32) bool {
	if !acquireDLLRLock() {
		return false
	}
	defer serviceMu.RUnlock()

	if procSetNativeSessionVolume == 0 {
		return false
	}

	volInt := int(math.Round(float64(volume)))
	if volInt < 0 {
		volInt = 0
	}
	if volInt > 100 {
		volInt = 100
	}

	ret, _, _ := syscall.SyscallN(
		procSetNativeSessionVolume,
		uintptr(pid),
		uintptr(volInt),
	)
	return ret > 0
}

// SetNativeSessionMute sets the mute state for an app by PID.
func SetNativeSessionMute(pid uint32, mute bool) bool {
	if !acquireDLLRLock() {
		return false
	}
	defer serviceMu.RUnlock()

	if procSetNativeSessionMute == 0 {
		return false
	}

	var muteVal uintptr
	if mute {
		muteVal = 1
	}

	ret, _, _ := syscall.SyscallN(
		procSetNativeSessionMute,
		uintptr(pid),
		muteVal,
	)
	return ret > 0
}

// GetNativeAudioEndpoints retrieves active playback endpoints.
func GetNativeAudioEndpoints() ([]AudioEndpoint, error) {
	if !acquireDLLRLock() {
		return nil, fmt.Errorf("audio service unavailable")
	}
	proc := procGetNativeAudioEndpoints
	if proc == 0 {
		serviceMu.RUnlock()
		return nil, fmt.Errorf("audio service unavailable")
	}

	buf := make([]byte, 16384)
	ret, _, _ := syscall.SyscallN(
		proc,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
	)
	serviceMu.RUnlock()
	if ret == 0 {
		return []AudioEndpoint{}, nil
	}

	n := 0
	for n < len(buf) && buf[n] != 0 {
		n++
	}

	var endpoints []AudioEndpoint
	if err := json.Unmarshal(buf[:n], &endpoints); err != nil {
		return []AudioEndpoint{}, err
	}
	return endpoints, nil
}

// SetNativeDefaultAudioEndpoint changes the default audio output device.
func SetNativeDefaultAudioEndpoint(endpointID string) bool {
	wID, err := windows.UTF16PtrFromString(endpointID)
	if err != nil {
		return false
	}

	if !acquireDLLRLock() {
		return false
	}
	defer serviceMu.RUnlock()

	if procSetNativeDefaultAudioEndpoint == 0 {
		return false
	}

	ret, _, _ := syscall.SyscallN(
		procSetNativeDefaultAudioEndpoint,
		uintptr(unsafe.Pointer(wID)),
	)
	return ret > 0
}

// GetNativeMasterVolumeState reads the actual system master output volume (0-100) and mute state.
func GetNativeMasterVolumeState() (MasterVolumeState, bool) {
	if !acquireDLLRLock() {
		return MasterVolumeState{}, false
	}
	defer serviceMu.RUnlock()

	if procGetNativeMasterAudioVolume == 0 {
		return MasterVolumeState{}, false
	}

	var percent int32
	var muted int32
	ret, _, _ := syscall.SyscallN(
		procGetNativeMasterAudioVolume,
		uintptr(unsafe.Pointer(&percent)),
		uintptr(unsafe.Pointer(&muted)),
	)
	if ret == 0 {
		return MasterVolumeState{}, false
	}
	return MasterVolumeState{
		Volume:  int(percent),
		IsMuted: muted != 0,
	}, true
}

// SetNativeMasterVolume changes the master playback volume.
func SetNativeMasterVolume(percent float32) bool {
	if !acquireDLLRLock() {
		return false
	}
	defer serviceMu.RUnlock()

	if procSetNativeMasterAudioVolume == 0 {
		return false
	}

	volInt := int(math.Round(float64(percent)))
	if volInt < 0 {
		volInt = 0
	}
	if volInt > 100 {
		volInt = 100
	}

	ret, _, _ := syscall.SyscallN(
		procSetNativeMasterAudioVolume,
		uintptr(volInt),
	)
	return ret > 0
}

// ToggleNativeMasterMute toggles master mute.
func ToggleNativeMasterMute() bool {
	if !acquireDLLRLock() {
		return false
	}
	defer serviceMu.RUnlock()

	if procToggleNativeMasterAudioMute == 0 {
		return false
	}

	ret, _, _ := syscall.SyscallN(procToggleNativeMasterAudioMute)
	return ret > 0
}

// GetNativeAudioCaptureEndpoints retrieves active capture (microphone) endpoints.
func GetNativeAudioCaptureEndpoints() ([]AudioEndpoint, error) {
	if !acquireDLLRLock() {
		return nil, fmt.Errorf("audio capture service unavailable")
	}
	proc := procGetNativeAudioCaptureEndpoints
	if proc == 0 {
		serviceMu.RUnlock()
		return nil, fmt.Errorf("audio capture service unavailable")
	}

	buf := make([]byte, 16384)
	ret, _, _ := syscall.SyscallN(
		proc,
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
	)
	serviceMu.RUnlock()
	if ret == 0 {
		return []AudioEndpoint{}, nil
	}

	n := 0
	for n < len(buf) && buf[n] != 0 {
		n++
	}

	var endpoints []AudioEndpoint
	if err := json.Unmarshal(buf[:n], &endpoints); err != nil {
		return []AudioEndpoint{}, err
	}
	return endpoints, nil
}

// GetNativeMicState reads the default microphone mute state and live peak meter value.
func GetNativeMicState() MicState {
	if !acquireDLLRLock() {
		return MicState{}
	}
	defer serviceMu.RUnlock()

	if procGetNativeMicState == 0 {
		return MicState{}
	}

	var muted int32
	var peak float32
	ret, _, _ := syscall.SyscallN(
		procGetNativeMicState,
		uintptr(unsafe.Pointer(&muted)),
		uintptr(unsafe.Pointer(&peak)),
	)
	if ret == 0 {
		return MicState{}
	}
	return MicState{
		IsMuted: muted != 0,
		Peak:    peak,
	}
}

// ToggleNativeMicMute toggles the default microphone mute state.
func ToggleNativeMicMute() bool {
	if !acquireDLLRLock() {
		return false
	}
	defer serviceMu.RUnlock()

	if procToggleNativeMicMute == 0 {
		return false
	}

	ret, _, _ := syscall.SyscallN(procToggleNativeMicMute)
	return ret > 0
}

// KbdSoundInit initializes the native WASAPI polyphonic keyboard sound mixer.
func KbdSoundInit() bool {
	if !acquireDLLRLock() {
		return false
	}
	defer serviceMu.RUnlock()

	if procKbdSoundInit == 0 {
		return false
	}

	ret, _, _ := syscall.SyscallN(procKbdSoundInit)
	return ret == 1
}

// KbdSoundShutdown stops the native keyboard sound mixer and releases WASAPI resources.
func KbdSoundShutdown() {
	serviceMu.RLock()
	if dllHandle != 0 && procKbdSoundShutdown != 0 {
		_, _, _ = syscall.SyscallN(procKbdSoundShutdown)
	}
	serviceMu.RUnlock()
}

// KbdSoundSetConfig configures keyboard sound playback state, master volume (0.0..1.0), and pitch variance (0.0..0.15).
func KbdSoundSetConfig(enabled bool, volume, pitchVariance float32) bool {
	if !acquireDLLRLock() {
		return false
	}
	defer serviceMu.RUnlock()

	if procKbdSoundSetConfig == 0 {
		return false
	}

	var enabledVal uintptr
	if enabled {
		enabledVal = 1
	}

	ret, _, _ := syscall.SyscallN(
		procKbdSoundSetConfig,
		enabledVal,
		uintptr(math.Float32bits(volume)),
		uintptr(math.Float32bits(pitchVariance)),
	)
	return ret == 1
}

// KbdSoundLoadBuiltInProfile loads one of the built-in synthesized keyboard switch profiles (0..3).
func KbdSoundLoadBuiltInProfile(profileID int) bool {
	if !acquireDLLRLock() {
		return false
	}
	defer serviceMu.RUnlock()

	if procKbdSoundLoadBuiltInProfile == 0 {
		return false
	}

	ret, _, _ := syscall.SyscallN(procKbdSoundLoadBuiltInProfile, uintptr(profileID))
	return ret == 1
}

// KbdSoundClearCustomClips clears all custom loaded WAV clips from the keyboard sound mixer.
func KbdSoundClearCustomClips() bool {
	if !acquireDLLRLock() {
		return false
	}
	defer serviceMu.RUnlock()

	if procKbdSoundClearCustomClips == 0 {
		return false
	}

	ret, _, _ := syscall.SyscallN(procKbdSoundClearCustomClips)
	return ret == 1
}

// KbdSoundLoadWavClip loads a WAV file (or millisecond slice) into the mixer for the given scancode (-1 for default pool).
func KbdSoundLoadWavClip(makeCode int, isKeyUp bool, wavPath string, offsetMs, durationMs int) bool {
	if wavPath == "" {
		return false
	}
	wPath, err := windows.UTF16PtrFromString(wavPath)
	if err != nil {
		return false
	}

	if !acquireDLLRLock() {
		return false
	}
	defer serviceMu.RUnlock()

	if procKbdSoundLoadWavClip == 0 {
		return false
	}

	var keyUpVal uintptr
	if isKeyUp {
		keyUpVal = 1
	}

	ret, _, _ := syscall.SyscallN(
		procKbdSoundLoadWavClip,
		uintptr(int32(makeCode)),
		keyUpVal,
		uintptr(unsafe.Pointer(wPath)),
		uintptr(int32(offsetMs)),
		uintptr(int32(durationMs)),
	)
	return ret == 1
}

// KbdSoundTrigger enqueues a keyboard sound voice onto the native lock-free ring buffer.
func KbdSoundTrigger(makeCode int, isKeyUp bool) bool {
	serviceMu.RLock()
	proc := procKbdSoundTrigger
	if dllHandle == 0 || proc == 0 {
		serviceMu.RUnlock()
		return false
	}

	var keyUpVal uintptr
	if isKeyUp {
		keyUpVal = 1
	}

	ret, _, _ := syscall.SyscallN(proc, uintptr(int32(makeCode)), keyUpVal)
	serviceMu.RUnlock()
	return ret == 1
}
