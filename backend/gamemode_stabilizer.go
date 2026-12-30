package backend

import (
	"os"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	processPowerThrottlingCurrentVer    = 1
	processPowerThrottlingExecSpeed     = 0x1
	belowNormalPriorityClass            = 0x00004000
	processSetInformationAndQueryAccess = windows.PROCESS_SET_INFORMATION | windows.PROCESS_QUERY_LIMITED_INFORMATION
)

type savedProcessState struct {
	priority uint32
	hadPrio  bool
}

var (
	powrprof                 = syscall.NewLazyDLL("powrprof.dll")
	procPowerGetActiveScheme = powrprof.NewProc("PowerGetActiveScheme")
	procPowerSetActiveScheme = powrprof.NewProc("PowerSetActiveScheme")
	procGetPriorityClass     = syscall.NewLazyDLL("kernel32.dll").NewProc("GetPriorityClass")
	procSetPriorityClass     = syscall.NewLazyDLL("kernel32.dll").NewProc("SetPriorityClass")
	procLocalFree            = syscall.NewLazyDLL("kernel32.dll").NewProc("LocalFree")

	highPerfSchemeGUID = windows.GUID{
		Data1: 0x8c5e7fda,
		Data2: 0xe8bf,
		Data3: 0x4a96,
		Data4: [8]byte{0x9a, 0x85, 0xa6, 0xe2, 0x3a, 0x8c, 0x63, 0x5c},
	}

	stabMu             sync.Mutex
	stabActive         bool
	stabStopCh         chan struct{}
	stabSavedProcs     = make(map[uint32]savedProcessState)
	stabSavedPowerGUID *windows.GUID
	stabBackgroundExes []string
	stabUseEcoQoS      bool
	stabUseBelowNormal bool
	stabAutoPowerPlan  bool
	stabActiveGameExes = make(map[string]struct{})

	// Never throttle critical Windows compositor, audio, or kernel processes.
	criticalSystemExes = map[string]struct{}{
		"dwm.exe":         {},
		"audiodg.exe":     {},
		"csrss.exe":       {},
		"explorer.exe":    {},
		"services.exe":    {},
		"lsass.exe":       {},
		"smss.exe":        {},
		"wininit.exe":     {},
		"winlogon.exe":    {},
		"svchost.exe":     {},
		"system":          {},
		"fontdrvhost.exe": {},
		"conhost.exe":     {},
	}
)

// GameModeStabilizerConfig configures safe, non-injecting background stabilization during gameplay.
type GameModeStabilizerConfig struct {
	BackgroundApps []string `json:"backgroundApps"`
	EcoQoS         bool     `json:"ecoQoS"`
	BelowNormal    bool     `json:"belowNormal"`
	AutoPowerPlan  bool     `json:"autoPowerPlan"`
}

// ConfigureGameModeStabilizer stores user opt-in stabilizer settings.
func (a *App) ConfigureGameModeStabilizer(cfg GameModeStabilizerConfig) {
	cleaned := make([]string, 0, len(cfg.BackgroundApps))
	for _, app := range cfg.BackgroundApps {
		norm := strings.ToLower(strings.TrimSpace(app))
		if norm == "" {
			continue
		}
		if _, blocked := criticalSystemExes[norm]; blocked {
			continue
		}
		cleaned = append(cleaned, norm)
	}
	stabMu.Lock()
	stabBackgroundExes = cleaned
	stabUseEcoQoS = cfg.EcoQoS
	stabUseBelowNormal = cfg.BelowNormal
	stabAutoPowerPlan = cfg.AutoPowerPlan
	stabMu.Unlock()
}

// SetGameModeStabilizerActive enables or restores background EcoQoS, priority, and power plan tuning.
func (a *App) SetGameModeStabilizerActive(active bool, activeGameExe string) {
	if !active {
		restoreGameModeStabilizer()
		return
	}

	stabMu.Lock()
	if activeGameExe != "" {
		stabActiveGameExes[strings.ToLower(strings.TrimSpace(activeGameExe))] = struct{}{}
	}
	targetApps := append([]string(nil), stabBackgroundExes...)
	useEco := stabUseEcoQoS
	useBelow := stabUseBelowNormal
	usePower := stabAutoPowerPlan
	alreadyActive := stabActive
	stabActive = true
	var stopCh chan struct{}
	if !alreadyActive && (useEco || useBelow) && len(targetApps) > 0 {
		stopCh = make(chan struct{})
		stabStopCh = stopCh
	}
	stabMu.Unlock()

	if usePower && !alreadyActive {
		switchToHighPerformancePlan()
	}
	if (!useEco && !useBelow) || len(targetApps) == 0 {
		return
	}

	applyStabilizerPass(targetApps, useEco, useBelow)

	if stopCh != nil {
		go runStabilizerWatchLoop(stopCh)
	}
}

func runStabilizerWatchLoop(stopCh chan struct{}) {
	ticker := time.NewTicker(12 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-stopCh:
			return
		case <-ticker.C:
			stabMu.Lock()
			if !stabActive {
				stabMu.Unlock()
				return
			}
			targetApps := append([]string(nil), stabBackgroundExes...)
			useEco := stabUseEcoQoS
			useBelow := stabUseBelowNormal
			stabMu.Unlock()
			if (!useEco && !useBelow) || len(targetApps) == 0 {
				continue
			}
			applyStabilizerPass(targetApps, useEco, useBelow)
		}
	}
}

func applyStabilizerPass(targetApps []string, useEco bool, useBelow bool) {
	targetSet := make(map[string]struct{}, len(targetApps))
	for _, exe := range targetApps {
		if _, blocked := criticalSystemExes[exe]; blocked {
			continue
		}
		targetSet[exe] = struct{}{}
	}
	if len(targetSet) == 0 {
		return
	}
	selfPID := uint32(os.Getpid())

	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return
	}
	defer func() { _ = windows.CloseHandle(snap) }()

	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	if err := windows.Process32First(snap, &entry); err != nil {
		return
	}

	alivePIDs := make(map[uint32]struct{}, 128)
	for {
		pid := entry.ProcessID
		alivePIDs[pid] = struct{}{}
		exe := strings.ToLower(windows.UTF16ToString(entry.ExeFile[:]))
		_, isTarget := targetSet[exe]
		_, isBlocked := criticalSystemExes[exe]
		stabMu.Lock()
		_, isGame := stabActiveGameExes[exe]
		stabMu.Unlock()
		if isTarget && !isBlocked && !isGame && pid != selfPID && pid > 4 {
			applyStabilizerToPID(pid, useEco, useBelow)
		}
		if err := windows.Process32Next(snap, &entry); err != nil {
			break
		}
	}

	stabMu.Lock()
	for pid := range stabSavedProcs {
		if _, alive := alivePIDs[pid]; !alive {
			delete(stabSavedProcs, pid)
		}
	}
	stabMu.Unlock()
}

func applyStabilizerToPID(pid uint32, useEco bool, useBelow bool) {
	h, err := windows.OpenProcess(processSetInformationAndQueryAccess, false, pid)
	if err != nil {
		return
	}
	defer func() { _ = windows.CloseHandle(h) }()

	stabMu.Lock()
	saved, exists := stabSavedProcs[pid]
	stabMu.Unlock()

	if !exists && useBelow {
		prio, _, _ := procGetPriorityClass.Call(uintptr(h))
		if prio != 0 {
			saved.priority = uint32(prio)
			saved.hadPrio = true
		}
	}

	if useEco {
		state := processPowerThrottlingState{
			Version:     processPowerThrottlingCurrentVer,
			ControlMask: processPowerThrottlingExecSpeed,
			StateMask:   processPowerThrottlingExecSpeed,
		}
		_, _, _ = procSetProcessInformation.Call(
			uintptr(h),
			processPowerThrottling,
			uintptr(unsafe.Pointer(&state)),
			unsafe.Sizeof(state),
		)
	}

	if useBelow {
		_, _, _ = procSetPriorityClass.Call(uintptr(h), belowNormalPriorityClass)
	}

	stabMu.Lock()
	stabSavedProcs[pid] = saved
	stabMu.Unlock()
}

func restoreGameModeStabilizer() {
	stabMu.Lock()
	wasActive := stabActive
	stabActive = false
	stopCh := stabStopCh
	stabStopCh = nil
	procs := stabSavedProcs
	stabSavedProcs = make(map[uint32]savedProcessState)
	savedPlan := stabSavedPowerGUID
	stabSavedPowerGUID = nil
	stabActiveGameExes = make(map[string]struct{})
	stabMu.Unlock()

	if stopCh != nil {
		close(stopCh)
	}

	if !wasActive && len(procs) == 0 && savedPlan == nil {
		return
	}

	for pid, saved := range procs {
		h, err := windows.OpenProcess(processSetInformationAndQueryAccess, false, pid)
		if err != nil {
			continue
		}
		state := processPowerThrottlingState{
			Version:     processPowerThrottlingCurrentVer,
			ControlMask: processPowerThrottlingExecSpeed,
			StateMask:   0,
		}
		_, _, _ = procSetProcessInformation.Call(
			uintptr(h),
			processPowerThrottling,
			uintptr(unsafe.Pointer(&state)),
			unsafe.Sizeof(state),
		)
		if saved.hadPrio && saved.priority != 0 {
			_, _, _ = procSetPriorityClass.Call(uintptr(h), uintptr(saved.priority))
		}
		_ = windows.CloseHandle(h)
	}

	if savedPlan != nil {
		_, _, _ = procPowerSetActiveScheme.Call(0, uintptr(unsafe.Pointer(savedPlan)))
	}
}

func switchToHighPerformancePlan() {
	var curPtr *windows.GUID
	ret, _, _ := procPowerGetActiveScheme.Call(0, uintptr(unsafe.Pointer(&curPtr)))
	if ret != 0 || curPtr == nil {
		return
	}
	prev := *curPtr
	_, _, _ = procLocalFree.Call(uintptr(unsafe.Pointer(curPtr)))

	if prev == highPerfSchemeGUID {
		return
	}
	stabMu.Lock()
	if stabSavedPowerGUID == nil {
		cp := prev
		stabSavedPowerGUID = &cp
	}
	stabMu.Unlock()

	_, _, _ = procPowerSetActiveScheme.Call(0, uintptr(unsafe.Pointer(&highPerfSchemeGUID)))
}
