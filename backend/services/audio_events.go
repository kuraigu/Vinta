package services

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var (
	audioWatchMu      sync.Mutex
	audioWatchCancel  chan struct{}
	audioWatchRefresh chan struct{}
	audioWatchWG      sync.WaitGroup
)

// emitFrontendEvent sends a Wails event to the frontend when it is ready.
func emitFrontendEvent(name string, payload interface{}) {
	if !isFrontendReady.Load() {
		return
	}
	if app := application.Get(); app != nil {
		app.Event.Emit(name, payload)
	}
}

// SetAudioMixerWatch starts or stops change-driven audio mixer updates for the frontend.
func SetAudioMixerWatch(active bool) {
	audioWatchMu.Lock()
	if active {
		if audioWatchCancel == nil {
			cancel := make(chan struct{})
			refresh := make(chan struct{}, 1)
			audioWatchCancel = cancel
			audioWatchRefresh = refresh
			audioWatchWG.Add(1)
			go func() {
				defer audioWatchWG.Done()
				runAudioMixerWatch(cancel, refresh)
			}()
		}
		audioWatchMu.Unlock()
		return
	}
	cancel := audioWatchCancel
	audioWatchCancel = nil
	audioWatchRefresh = nil
	audioWatchMu.Unlock()
	if cancel != nil {
		close(cancel)
		audioWatchWG.Wait()
	}
}

// RequestAudioMixerRefresh asks the active mixer watch to sample and emit state immediately.
func RequestAudioMixerRefresh() {
	audioWatchMu.Lock()
	refresh := audioWatchRefresh
	audioWatchMu.Unlock()
	if refresh == nil {
		return
	}
	select {
	case refresh <- struct{}{}:
	default:
	}
}

// runAudioMixerWatch samples active sessions and microphone state, emitting an event only on change.
func runAudioMixerWatch(cancel <-chan struct{}, refresh <-chan struct{}) {
	ticker := time.NewTicker(1200 * time.Millisecond)
	defer ticker.Stop()

	var lastSessions string
	var lastMic string

	sample := func() {
		if IsAppHidden() {
			return
		}

		payload := make(map[string]interface{})
		changed := false

		if sessions, err := GetNativeAudioSessions(); err == nil {
			encoded, _ := json.Marshal(sessions)
			key := string(encoded)
			if key != lastSessions {
				lastSessions = key
				payload["sessions"] = sessions
				changed = true
			}
		}

		mic := GetNativeMicState()
		encodedMic, _ := json.Marshal(mic)
		if string(encodedMic) != lastMic {
			lastMic = string(encodedMic)
			payload["mic"] = mic
			changed = true
		}

		if changed {
			emitFrontendEvent("audio-mixer-update", payload)
		}
	}

	sample()
	for {
		select {
		case <-cancel:
			return
		case <-refresh:
			sample()
		case <-ticker.C:
			sample()
		}
	}
}
