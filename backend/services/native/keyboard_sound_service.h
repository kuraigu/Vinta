/**
 * @file keyboard_sound_service.h
 * @brief Native C++20 WASAPI polyphonic mechanical keyboard sound mixer.
 *
 * Provides a lock-free trigger interface safe to invoke from a WM_INPUT thread,
 * backed by an event-driven WASAPI shared-mode render thread with 32-voice
 * polyphony, automatic idle suspension, WAV sprite/clip loading, and four
 * built-in physically modeled switch profiles.
 */

#ifndef KEYBOARD_SOUND_SERVICE_H
#define KEYBOARD_SOUND_SERVICE_H

#include <cstdint>

/** @brief Initializes the keyboard sound mixer and starts the WASAPI render thread. */
int InitKeyboardSoundService();

/** @brief Stops the WASAPI render thread and releases all audio and COM resources. */
void ShutdownKeyboardSoundService();

/** @brief Updates playback enable state, master volume [0.0, 1.0], and pitch variance [0.0, 0.15]. */
int SetKeyboardSoundConfig(bool enabled, float volume, float pitchVariance);

/** @brief Synthesizes and activates one of the built-in switch profiles (0-3). */
int LoadBuiltInKeyboardProfile(int profileId);

/** @brief Clears all loaded custom WAV clips from the active custom bank. */
int ClearCustomKeyboardClips();

/** @brief Loads a WAV file (or millisecond slice) for a scancode (-1 for default pool). */
int LoadCustomKeyboardWavClip(int makeCode, bool isKeyUp, const wchar_t* wavPath, int offsetMs, int durationMs);

/** @brief Enqueues a sound trigger onto the lock-free ring buffer without blocking. */
int TriggerKeyboardSound(int makeCode, bool isKeyUp) noexcept;

#endif // KEYBOARD_SOUND_SERVICE_H
