package services

import (
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var (
	audioWatchMu      sync.Mutex
	audioWatchCancel  chan struct{}
	audioWatchDone    chan struct{}
	audioWatchRefresh chan struct{}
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
			done := make(chan struct{})
			refresh := make(chan struct{}, 1)
			audioWatchCancel = cancel
			audioWatchDone = done
			audioWatchRefresh = refresh
			go func() {
				defer close(done)
				runAudioMixerWatch(cancel, refresh)
			}()
		}
		audioWatchMu.Unlock()
		return
	}
	cancel := audioWatchCancel
	done := audioWatchDone
	audioWatchCancel = nil
	audioWatchDone = nil
	audioWatchRefresh = nil
	audioWatchMu.Unlock()
	if cancel != nil {
		close(cancel)
		if done != nil {
			<-done
		}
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

func audioSessionsEqual(a, b []AppAudioSession) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// runAudioMixerWatch samples active sessions and microphone state, emitting an event only on change.
func runAudioMixerWatch(cancel <-chan struct{}, refresh <-chan struct{}) {
	ticker := time.NewTicker(1200 * time.Millisecond)
	defer ticker.Stop()

	var lastSessions []AppAudioSession
	var hasLastSessions bool
	var lastMic MicState
	var hasLastMic bool

	sample := func() {
		if IsAppHidden() {
			return
		}

		var payload map[string]interface{}

		if sessions, err := GetNativeAudioSessions(); err == nil {
			if !hasLastSessions || !audioSessionsEqual(lastSessions, sessions) {
				lastSessions = sessions
				hasLastSessions = true
				payload = map[string]interface{}{"sessions": sessions}
			}
		}

		mic := GetNativeMicState()
		if !hasLastMic || mic != lastMic {
			lastMic = mic
			hasLastMic = true
			if payload == nil {
				payload = map[string]interface{}{"mic": mic}
			} else {
				payload["mic"] = mic
			}
		}

		if payload != nil {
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
