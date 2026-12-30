// Package backend provides safe, non-injecting Windows mouse parameter optimization for Game Mode.
package backend

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"unsafe"
)

const (
	spiGetMouse      = 0x0003
	spiSetMouse      = 0x0004
	spiGetMouseSpeed = 0x0070
	spiSetMouseSpeed = 0x0071
	spifSendChange   = 0x0002

	defaultRawPointerSpeed = int32(10) // Exact Windows 6/11 (1:1 raw pixel scaling)
)

var (
	procSystemParametersInfoW = user32.NewProc("SystemParametersInfoW")
	mouseOptMu                sync.Mutex
	mouseOptActive            bool
)

// MouseOptimizerStatus describes current Windows pointer parameters and active Game Mode overrides.
type MouseOptimizerStatus struct {
	AccelEnabled   bool  `json:"accelEnabled"`
	PointerSpeed   int32 `json:"pointerSpeed"`
	OverrideActive bool  `json:"overrideActive"`
}

type mouseBackupSnapshot struct {
	MouseParams  [3]int32 `json:"mouseParams"`
	PointerSpeed int32    `json:"pointerSpeed"`
	ChangedAccel bool     `json:"changedAccel"`
	ChangedSpeed bool     `json:"changedSpeed"`
}

func getMouseBackupPath() string {
	return filepath.Join(GetAppDataDir(), "mouse_backup.json")
}

func getSystemMouseParams() ([3]int32, bool) {
	var params [3]int32
	ret, _, _ := procSystemParametersInfoW.Call(
		spiGetMouse,
		0,
		uintptr(unsafe.Pointer(&params[0])),
		0,
	)
	return params, ret != 0
}

func setSystemMouseParams(params [3]int32) bool {
	ret, _, _ := procSystemParametersInfoW.Call(
		spiSetMouse,
		0,
		uintptr(unsafe.Pointer(&params[0])),
		spifSendChange,
	)
	return ret != 0
}

func getSystemMouseSpeed() (int32, bool) {
	var speed int32
	ret, _, _ := procSystemParametersInfoW.Call(
		spiGetMouseSpeed,
		0,
		uintptr(unsafe.Pointer(&speed)),
		0,
	)
	return speed, ret != 0
}

func setSystemMouseSpeed(speed int32) bool {
	if speed < 1 {
		speed = 1
	} else if speed > 20 {
		speed = 20
	}
	ret, _, _ := procSystemParametersInfoW.Call(
		spiSetMouseSpeed,
		0,
		uintptr(speed),
		spifSendChange,
	)
	return ret != 0
}

func loadMouseBackupSnapshot() (*mouseBackupSnapshot, bool) {
	data, err := os.ReadFile(getMouseBackupPath())
	if err != nil || len(data) == 0 {
		return nil, false
	}
	var snap mouseBackupSnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return nil, false
	}
	return &snap, true
}

func saveMouseBackupSnapshot(snap *mouseBackupSnapshot) {
	data, err := json.Marshal(snap)
	if err != nil {
		return
	}
	_ = writeFileAtomic(getMouseBackupPath(), data, 0600)
}

func restoreMouseSnapshotLocked(snap *mouseBackupSnapshot) {
	if snap == nil {
		return
	}
	if snap.ChangedAccel {
		setSystemMouseParams(snap.MouseParams)
	}
	if snap.ChangedSpeed && snap.PointerSpeed >= 1 && snap.PointerSpeed <= 20 {
		setSystemMouseSpeed(snap.PointerSpeed)
	}
	_ = os.Remove(getMouseBackupPath())
	mouseOptActive = false
}

// restoreMouseSettingsIfOrphaned restores original Windows mouse parameters if a prior session crashed while gaming.
func restoreMouseSettingsIfOrphaned() {
	mouseOptMu.Lock()
	defer mouseOptMu.Unlock()
	if snap, ok := loadMouseBackupSnapshot(); ok {
		restoreMouseSnapshotLocked(snap)
	}
}

// GetMouseOptimizerStatus returns the current Windows mouse acceleration and pointer speed state.
func (a *App) GetMouseOptimizerStatus() MouseOptimizerStatus {
	mouseOptMu.Lock()
	active := mouseOptActive
	mouseOptMu.Unlock()

	params, okParams := getSystemMouseParams()
	speed, okSpeed := getSystemMouseSpeed()
	if !okSpeed {
		speed = defaultRawPointerSpeed
	}
	return MouseOptimizerStatus{
		AccelEnabled:   okParams && params[2] != 0,
		PointerSpeed:   speed,
		OverrideActive: active,
	}
}

// SetGameModeMouseState applies or reverts Vanguard-safe Win32 mouse settings for the active game profile.
func (a *App) SetGameModeMouseState(disableAccel bool, lockSpeed611 bool) MouseOptimizerStatus {
	mouseOptMu.Lock()
	defer mouseOptMu.Unlock()

	snap, hasSnap := loadMouseBackupSnapshot()
	if !disableAccel && !lockSpeed611 {
		if hasSnap {
			restoreMouseSnapshotLocked(snap)
		} else {
			mouseOptActive = false
		}
		params, okParams := getSystemMouseParams()
		speed, _ := getSystemMouseSpeed()
		return MouseOptimizerStatus{
			AccelEnabled:   okParams && params[2] != 0,
			PointerSpeed:   speed,
			OverrideActive: false,
		}
	}

	curParams, okParams := getSystemMouseParams()
	curSpeed, okSpeed := getSystemMouseSpeed()
	if !hasSnap {
		snap = &mouseBackupSnapshot{
			MouseParams:  curParams,
			PointerSpeed: curSpeed,
		}
	}

	if disableAccel {
		if okParams && (curParams[0] != 0 || curParams[1] != 0 || curParams[2] != 0) {
			if !snap.ChangedAccel {
				snap.MouseParams = curParams
				snap.ChangedAccel = true
			}
			setSystemMouseParams([3]int32{0, 0, 0})
		}
	} else if snap.ChangedAccel {
		setSystemMouseParams(snap.MouseParams)
		snap.ChangedAccel = false
	}

	if lockSpeed611 {
		if okSpeed && curSpeed != defaultRawPointerSpeed {
			if !snap.ChangedSpeed {
				snap.PointerSpeed = curSpeed
				snap.ChangedSpeed = true
			}
			setSystemMouseSpeed(defaultRawPointerSpeed)
		}
	} else if snap.ChangedSpeed && snap.PointerSpeed >= 1 && snap.PointerSpeed <= 20 {
		setSystemMouseSpeed(snap.PointerSpeed)
		snap.ChangedSpeed = false
	}

	if snap.ChangedAccel || snap.ChangedSpeed {
		saveMouseBackupSnapshot(snap)
		mouseOptActive = true
	} else {
		_ = os.Remove(getMouseBackupPath())
		mouseOptActive = false
	}

	nextParams, nextOkParams := getSystemMouseParams()
	nextSpeed, _ := getSystemMouseSpeed()
	return MouseOptimizerStatus{
		AccelEnabled:   nextOkParams && nextParams[2] != 0,
		PointerSpeed:   nextSpeed,
		OverrideActive: mouseOptActive,
	}
}

// RestoreGameModeMouseState restores original Windows mouse parameters and clears any backup snapshot.
func (a *App) RestoreGameModeMouseState() {
	restoreMouseSettingsIfOrphaned()
}
