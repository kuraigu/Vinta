// Package backend provides core application services and state management for Vinta.
package backend

import (
	"sync"
	"syscall"
	"time"
	"unsafe"
)

const (
	// wnfShelQuietHoursActiveProfileChanged is WNF_SHEL_QUIETHOURS_ACTIVE_PROFILE_CHANGED.
	wnfShelQuietHoursActiveProfileChanged uint64 = 0x0D83063EA3BF1C75
	qunsQuietTime                         uint32 = 7
)

var (
	ntdllMod                        = syscall.NewLazyDLL("ntdll.dll")
	procRtlQueryWnfStateData        = ntdllMod.NewProc("RtlQueryWnfStateData")
	procRtlSubscribeWnfNotification = ntdllMod.NewProc("RtlSubscribeWnfStateChangeNotification")
	procRtlUnsubscribeWnfNotif      = ntdllMod.NewProc("RtlUnsubscribeWnfStateChangeNotification")
	winDndCallbackOnce              sync.Once
	winDndCallbackPtr               uintptr
	activeWinDndWatcherMu           sync.Mutex
	activeWinDndSignalCh            chan struct{}
)

func getWinDndCallback() uintptr {
	winDndCallbackOnce.Do(func() {
		winDndCallbackPtr = syscall.NewCallback(func(
			_ uint64,
			_ uint32,
			_ uintptr,
			_ uintptr,
			_ unsafe.Pointer,
			_ uint32,
		) uintptr {
			activeWinDndWatcherMu.Lock()
			ch := activeWinDndSignalCh
			activeWinDndWatcherMu.Unlock()
			if ch != nil {
				select {
				case ch <- struct{}{}:
				default:
				}
			}
			return 0
		})
	})
	return winDndCallbackPtr
}

func queryWindowsDNDActive() bool {
	if procRtlQueryWnfStateData.Find() == nil {
		stateName := wnfShelQuietHoursActiveProfileChanged
		var changeStamp uint32
		var profile uint32
		bufSize := uint32(unsafe.Sizeof(profile))
		ret, _, _ := procRtlQueryWnfStateData.Call(
			uintptr(unsafe.Pointer(&stateName)),
			0,
			0,
			uintptr(unsafe.Pointer(&changeStamp)),
			uintptr(unsafe.Pointer(&profile)),
			uintptr(unsafe.Pointer(&bufSize)),
		)
		if ret == 0 && bufSize >= 4 {
			return profile != 0
		}
	}

	var qState uint32
	ret, _, _ := procSHQueryUserNotificationState.Call(uintptr(unsafe.Pointer(&qState)))
	return ret == 0 && qState == qunsQuietTime
}

// IsWindowsDNDActive reports whether Windows Do Not Disturb / Focus Assist is currently active.
func (a *App) IsWindowsDNDActive() bool {
	return queryWindowsDNDActive()
}

// SetFollowWindowsDND enables or disables event-driven monitoring of Windows Do Not Disturb.
// When enabled, it immediately emits the current Windows DND state and listens for changes.
func (a *App) SetFollowWindowsDND(enabled bool) bool {
	a.winDndMu.Lock()
	if !enabled {
		a.stopWindowsDNDLocked()
		a.winDndMu.Unlock()
		return false
	}

	current := queryWindowsDNDActive()
	if a.winDndWatching {
		a.winDndMu.Unlock()
		a.emitWindowsDNDState(current)
		return current
	}

	stopCh := make(chan struct{})
	signalCh := make(chan struct{}, 1)
	a.winDndStopCh = stopCh
	a.winDndWatching = true

	activeWinDndWatcherMu.Lock()
	activeWinDndSignalCh = signalCh
	activeWinDndWatcherMu.Unlock()

	var subHandle uintptr
	subscribed := false
	if procRtlSubscribeWnfNotification.Find() == nil {
		ret, _, _ := procRtlSubscribeWnfNotification.Call(
			uintptr(unsafe.Pointer(&subHandle)),
			uintptr(wnfShelQuietHoursActiveProfileChanged),
			0,
			getWinDndCallback(),
			0,
			0,
			0,
			0,
		)
		if ret == 0 && subHandle != 0 {
			subscribed = true
			a.winDndSubHandle = subHandle
		}
	}
	a.winDndMu.Unlock()

	a.emitWindowsDNDState(current)

	go func(lastState bool, useFallbackPoll bool) {
		var ticker *time.Ticker
		var tickCh <-chan time.Time
		if useFallbackPoll {
			ticker = time.NewTicker(3 * time.Second)
			tickCh = ticker.C
			defer ticker.Stop()
		}

		for {
			select {
			case <-stopCh:
				return
			case <-signalCh:
			case <-tickCh:
			}
			next := queryWindowsDNDActive()
			if next != lastState {
				lastState = next
				a.emitWindowsDNDState(next)
			}
		}
	}(current, !subscribed)

	return current
}

func (a *App) stopWindowsDNDLocked() {
	if !a.winDndWatching {
		return
	}
	a.winDndWatching = false
	if a.winDndStopCh != nil {
		close(a.winDndStopCh)
		a.winDndStopCh = nil
	}
	activeWinDndWatcherMu.Lock()
	activeWinDndSignalCh = nil
	activeWinDndWatcherMu.Unlock()

	if a.winDndSubHandle != 0 && procRtlUnsubscribeWnfNotif.Find() == nil {
		_, _, _ = procRtlUnsubscribeWnfNotif.Call(a.winDndSubHandle)
		a.winDndSubHandle = 0
	}
}

func (a *App) stopWindowsDND() {
	a.winDndMu.Lock()
	a.stopWindowsDNDLocked()
	a.winDndMu.Unlock()
}

func (a *App) emitWindowsDNDState(active bool) {
	if a.wailsApp != nil {
		a.wailsApp.Event.Emit("windows-dnd-changed", active)
	}
}
