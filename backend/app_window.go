// Package backend provides core application services and state management for Vinta.
//
// app_window.go manages Win32 window state, multi-monitor layout caching, and Z-order
// rules so Vinta behaves like a native desktop overlay. It keeps the window topmost
// during normal use, steps behind Windows Snipping Tool and native menus when active,
// and moves Vinta to a free display (or hides it on single-monitor setups) when a
// fullscreen game or presentation takes over the current screen. It also opts out of
// Windows EcoQoS power throttling and trims WebView2 working-set memory on demand.
package backend

import (
	"math"
	"os"
	goruntime "runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows"

	"Vinta/backend/services"
)

var (
	user32                       = syscall.NewLazyDLL("user32.dll")
	shcore                       = syscall.NewLazyDLL("shcore.dll")
	procGetDpiForMonitor         = shcore.NewProc("GetDpiForMonitor")
	procGetWindowLong            = user32.NewProc("GetWindowLongW")
	procSetWindowLong            = user32.NewProc("SetWindowLongW")
	procShowWindow               = user32.NewProc("ShowWindow")
	procFindWindow               = user32.NewProc("FindWindowW")
	procGetDesktopWindow         = user32.NewProc("GetDesktopWindow")
	procGetWindow                = user32.NewProc("GetWindow")
	procGetWindowThreadProcessID = user32.NewProc("GetWindowThreadProcessId")
	procGetClassName             = user32.NewProc("GetClassNameW")
	procGetWindowTextW           = user32.NewProc("GetWindowTextW")
	procSetWinEventHook          = user32.NewProc("SetWinEventHook")
	procEnumDisplayMonitors      = user32.NewProc("EnumDisplayMonitors")
	procGetMonitorInfoW          = user32.NewProc("GetMonitorInfoW")
	procGetWindowRect            = user32.NewProc("GetWindowRect")
	procMonitorFromWindow        = user32.NewProc("MonitorFromWindow")
	procEnumWindows              = user32.NewProc("EnumWindows")
	procSetWindowPos             = user32.NewProc("SetWindowPos")
	procIsWindowVisible          = user32.NewProc("IsWindowVisible")
	procIsIconic                 = user32.NewProc("IsIconic")
	procGetAncestor              = user32.NewProc("GetAncestor")
	procGetCursorPos             = user32.NewProc("GetCursorPos")
	procGetCursorInfo            = user32.NewProc("GetCursorInfo")
	procScreenToClient           = user32.NewProc("ScreenToClient")
	procIsWindow                 = user32.NewProc("IsWindow")
	procSetWindowRgn             = user32.NewProc("SetWindowRgn")
	procGetForegroundWindow      = user32.NewProc("GetForegroundWindow")
	procSetForegroundWindow      = user32.NewProc("SetForegroundWindow")
	procWindowFromPoint          = user32.NewProc("WindowFromPoint")
	procEnumChildWindows         = user32.NewProc("EnumChildWindows")
	procGetAsyncKeyState         = user32.NewProc("GetAsyncKeyState")
	procSetLayeredWindowAttrs    = user32.NewProc("SetLayeredWindowAttributes")
	procGetSystemMetrics         = user32.NewProc("GetSystemMetrics")
	procGetMessage               = user32.NewProc("GetMessageW")
	procDispatchMessage          = user32.NewProc("DispatchMessageW")
	procTranslateMessage         = user32.NewProc("TranslateMessage")
	procUnhookWinEvent           = user32.NewProc("UnhookWinEvent")
	procRegisterClassEx          = user32.NewProc("RegisterClassExW")
	procCreateWindowEx           = user32.NewProc("CreateWindowExW")
	procDefWindowProc            = user32.NewProc("DefWindowProcW")
	procRegisterRawInputDevices  = user32.NewProc("RegisterRawInputDevices")

	shell32                          = syscall.NewLazyDLL("shell32.dll")
	procSHQueryUserNotificationState = shell32.NewProc("SHQueryUserNotificationState")

	ole32              = syscall.NewLazyDLL("ole32.dll")
	procCoInitializeEx = ole32.NewProc("CoInitializeEx")
	procCoUninitialize = ole32.NewProc("CoUninitialize")

	gdi32                             = syscall.NewLazyDLL("gdi32.dll")
	procD3DKMTCheckExclusiveOwnership = gdi32.NewProc("D3DKMTCheckExclusiveOwnership")

	psapi               = syscall.NewLazyDLL("psapi.dll")
	procEmptyWorkingSet = psapi.NewProc("EmptyWorkingSet")

	kernel32                      = syscall.NewLazyDLL("kernel32.dll")
	procGetCurrentProcess         = kernel32.NewProc("GetCurrentProcess")
	procSetProcessInformation     = kernel32.NewProc("SetProcessInformation")
	procOpenProcess               = kernel32.NewProc("OpenProcess")
	procCloseHandle               = kernel32.NewProc("CloseHandle")
	procQueryFullProcessImageName = kernel32.NewProc("QueryFullProcessImageNameW")

	dwmapi                    = syscall.NewLazyDLL("dwmapi.dll")
	procDwmSetWindowAttribute = dwmapi.NewProc("DwmSetWindowAttribute")
)

const (
	//nolint:revive // Windows API constants
	DWMWA_NCRENDERING_POLICY = 2
	//nolint:revive // Windows API constants
	DWMNCRP_DISABLED = 1
	//nolint:revive // Windows API constants
	DWMWA_TRANSITIONS_FORCEDISABLED = 3
	//nolint:revive // Windows API constants
	WS_SYSMENU = 0x00080000
	//nolint:revive // Windows API constants
	GWL_EXSTYLE = -20
	//nolint:revive // Windows API constants
	GWLP_WNDPROC = -4
	//nolint:revive // Windows API constants
	WM_ACTIVATE = 0x0006
	//nolint:revive // Windows API constants
	WM_MOUSEACTIVATE = 0x0021
	//nolint:revive // Windows API constants
	WM_NCACTIVATE = 0x0086
	//nolint:revive // Windows API constants
	WM_PARENTNOTIFY = 0x0210
	//nolint:revive // Windows API constants
	MA_ACTIVATE = 1
	//nolint:revive // Windows API constants
	MA_NOACTIVATE = 3
	//nolint:revive // Windows API constants
	WS_EX_TOPMOST = 0x00000008
	//nolint:revive // Windows API constants
	WS_EX_LAYERED = 0x00080000
	//nolint:revive // Windows API constants
	WS_EX_APPWINDOW = 0x00040000
	//nolint:revive // Windows API constants
	WS_EX_TOOLWINDOW = 0x00000080
	//nolint:revive // Windows API constants
	WS_EX_NOACTIVATE = 0x08000000
	//nolint:revive // Windows API constants
	WS_EX_TRANSPARENT = 0x00000020
	rgnOr             = 2

	//nolint:revive // Windows API constants
	GW_CHILD = 5
	//nolint:revive // Windows API constants
	GW_HWNDNEXT = 2
	//nolint:revive // Windows API constants
	GW_HWNDPREV = 3
	//nolint:revive // Windows API constants
	EVENT_SYSTEM_FOREGROUND = 0x0003
	//nolint:revive // Windows API constants
	EVENT_SYSTEM_MOVESIZEEND = 0x000B
	//nolint:revive // Windows API constants
	WINEVENT_OUTOFCONTEXT = 0x0000

	//nolint:revive // Windows API constants
	MONITOR_DEFAULTTONEAREST = 2
	//nolint:revive // Windows API constants
	GA_ROOT = 2
	//nolint:revive // Windows API constants
	GWL_STYLE = -16
	//nolint:revive // Windows API constants
	WS_POPUP = 0x80000000
	//nolint:revive // Windows API constants
	WS_CAPTION = 0x00C00000
	//nolint:revive // Windows API constants
	WS_MAXIMIZE = 0x01000000
	//nolint:revive // Windows API constants
	WS_THICKFRAME = 0x00040000
	//nolint:revive // Windows API constants
	SW_HIDE = 0
	//nolint:revive // Windows API constants
	SW_SHOWNA = 8

	//nolint:revive // Windows API constants
	SWP_NOSIZE = 0x0001
	//nolint:revive // Windows API constants
	SWP_NOMOVE = 0x0002
	//nolint:revive // Windows API constants
	SWP_NOZORDER = 0x0004
	//nolint:revive // Windows API constants
	SWP_NOACTIVATE = 0x0010
	//nolint:revive // Windows API constants
	SWP_FRAMECHANGED = 0x0020
	//nolint:revive // Windows API constants
	SWP_SHOWWINDOW = 0x0040
	//nolint:revive // Windows API constants
	SWP_HIDEWINDOW = 0x0080
	//nolint:revive // Windows API constants
	SWP_NOCOPYBITS = 0x0100
	//nolint:revive // Windows API constants
	SWP_NOOWNERZORDER = 0x0200
	//nolint:revive // Windows API constants
	SWP_NOSENDCHANGING = 0x0400
	//nolint:revive // Windows API constants
	SWP_DEFERERASE = 0x2000

	//nolint:revive // Windows API constants
	QUNS_NOT_PRESENT = 1
	//nolint:revive // Windows API constants
	QUNS_BUSY = 2
	//nolint:revive // Windows API constants
	QUNS_RUNNING_D3D_FULL_SCREEN = 3
	//nolint:revive // Windows API constants
	QUNS_PRESENTATION_MODE = 4
	//nolint:revive // Windows API constants
	QUNS_ACCEPTS_NOTIFICATIONS = 5
	//nolint:revive // Windows API constants
	QUNS_QUIET_TIME = 6
	//nolint:revive // Windows API constants
	QUNS_APP = 7

	//nolint:revive // Windows API constants
	SM_CXSCREEN = 0
	//nolint:revive // Windows API constants
	SM_CYSCREEN = 1
	//nolint:revive // Windows API constants
	SM_XVIRTUALSCREEN = 76
	//nolint:revive // Windows API constants
	SM_YVIRTUALSCREEN = 77
	//nolint:revive // Windows API constants
	SM_CXVIRTUALSCREEN = 78
	//nolint:revive // Windows API constants
	SM_CYVIRTUALSCREEN = 79

	//nolint:revive // Windows API constants
	processPowerThrottling = 4
	//nolint:revive // Windows API constants
	processPowerThrottlingCurrentVersion = 1
	//nolint:revive // Windows API constants
	processPowerThrottlingExecutionSpeed = 0x1
	//nolint:revive // Windows API constants
	processPowerThrottlingIgnoreTimerResolution = 0x4
)

type processPowerThrottlingState struct {
	Version     uint32
	ControlMask uint32
	StateMask   uint32
}

type rect32 struct{ Left, Top, Right, Bottom int32 }
type point32 struct{ X, Y int32 }

type monitorInfoW struct {
	CbSize    uint32
	RcMonitor rect32
	RcWork    rect32
	DwFlags   uint32
}

// MonitorInfo holds physical display bounds, work area bounds, orientation flags, and Windows DPI scale.
type MonitorInfo struct {
	ID         int     `json:"id"`
	Name       string  `json:"name"`
	Left       int     `json:"left"`
	Top        int     `json:"top"`
	Width      int     `json:"width"`
	Height     int     `json:"height"`
	WorkLeft   int     `json:"workLeft"`
	WorkTop    int     `json:"workTop"`
	WorkWidth  int     `json:"workWidth"`
	WorkHeight int     `json:"workHeight"`
	IsPrimary  bool    `json:"isPrimary"`
	IsPortrait bool    `json:"isPortrait"`
	DpiScale   float64 `json:"dpiScale"`
}

// DisplayLayout represents the combined virtual desktop and all connected monitors.
type DisplayLayout struct {
	VirtualLeft    int           `json:"virtualLeft"`
	VirtualTop     int           `json:"virtualTop"`
	VirtualWidth   int           `json:"virtualWidth"`
	VirtualHeight  int           `json:"virtualHeight"`
	PrimaryCenter  int           `json:"primaryCenter"`
	CurrentMonitor MonitorInfo   `json:"currentMonitor"`
	Monitors       []MonitorInfo `json:"monitors"`
}

var (
	cachedDisplayLayout DisplayLayout
	cachedDisplayMu     sync.RWMutex
	lastDisplayFetch    time.Time

	cachedWindowHwnd uintptr
	cachedHwndMu     sync.Mutex

	// Caches PID to exe basename for 30s to avoid repeated OpenProcess calls during 150ms polling.
	pidExeCacheMu   sync.RWMutex
	pidExeCache     = make(map[uint32]string, 64)
	pidExeLastClear = time.Now()

	// Blocks stale frontend SetWidgetBounds calls from reverting backend monitor relocations.
	relocateGraceUntil time.Time
	relocateTargetX    int

	enumSnipMu         sync.Mutex
	enumSnipTargetHwnd uintptr
	cbEnumSnipOnce     sync.Once
	cbEnumSnipPtr      uintptr

	enumMonitorsMu     sync.Mutex
	enumMonitorsList   []MonitorInfo
	enumMonitorsID     int
	cbEnumMonitorsOnce sync.Once
	cbEnumMonitorsPtr  uintptr

	lastTrimTime          time.Time
	trimRunning           bool
	trimPending           bool
	trimTimer             *time.Timer
	trimMu                sync.Mutex
	enumChildWebviewOnce  sync.Once
	enumChildWebviewPtr   uintptr
	enumChildWebviewMu    sync.Mutex
	discoveredWebviewPIDs []uint32
	cachedWebviewPIDs     []uint32
	lastWebviewScanTime   time.Time
)

// SetUndockedMode updates undocked tracking and shrinks/trims the overlay when docking back.
func (a *App) SetUndockedMode(undocked bool) {
	a.pillHitMu.Lock()
	if a.undockedMode == undocked {
		a.pillHitMu.Unlock()
		return
	}
	a.undockedMode = undocked
	a.pillHitMu.Unlock()

	if !undocked {
		a.resizeOverlayHeight(0)
		go a.TrimMemory()
	}
}

// SetUIScale updates the active UI scale and resizes the Win32 overlay height proportionally
// so scaled pages are never clipped by the bottom edge of the WebView2 window.
func (a *App) SetUIScale(scale float64) {
	if scale < 1.0 {
		scale = 1.0
	}

	a.pillHitMu.Lock()
	if math.Abs(a.uiScale-scale) < 0.001 && a.overlayHeight > 0 {
		a.pillHitMu.Unlock()
		return
	}
	a.uiScale = scale
	a.pillHitMu.Unlock()

	a.resizeOverlayHeight(0)
}

func (a *App) ensureOverlayHeight(minHeight int) {
	if minHeight <= 0 {
		return
	}
	a.pillHitMu.RLock()
	currHeight := a.overlayHeight
	a.pillHitMu.RUnlock()
	if currHeight > 0 && minHeight <= currHeight {
		return
	}
	a.resizeOverlayHeight(minHeight)
}

func (a *App) resizeOverlayHeight(minHeight int) {
	vintaHwnd := a.getHwnd()
	if vintaHwnd == 0 {
		return
	}

	vLeft, vTop, vWidth, vHeight, _, monitors := GetDisplayMetrics()
	a.pillHitMu.RLock()
	uiScale := a.uiScale
	currHeight := a.overlayHeight
	a.pillHitMu.RUnlock()

	overlayHeight := ComputeOverlayHeightForScale(vTop, vHeight, monitors, uiScale, a.effectiveScale())
	if minHeight > overlayHeight {
		overlayHeight = minHeight
		if vHeight > 0 && overlayHeight >= vHeight {
			overlayHeight = vHeight - 1
		}
	}
	if overlayHeight == currHeight {
		return
	}

	targetW := vWidth
	if targetW <= 0 {
		targetW = 1920
	}

	a.pillHitMu.Lock()
	a.overlayHeight = overlayHeight
	a.pillHitMu.Unlock()

	const swpNoZOrder = 0x0004
	_, _, _ = procSetWindowPos.Call(
		vintaHwnd, 0,
		uintptr(vLeft), uintptr(vTop), uintptr(targetW), uintptr(overlayHeight),
		swpNoZOrder|SWP_NOACTIVATE,
	)
}

// InvalidateDisplayCache clears the cached display metrics so the next query re-enumerates monitors.

// GetDisplayLayout returns the virtual desktop geometry and current monitor state.
func (a *App) GetDisplayLayout() DisplayLayout {
	vLeft, vTop, vWidth, vHeight, pCenter, monitors := GetDisplayMetrics()
	a.fullscreenRelocatedMu.Lock()
	offsetX := a.offsetX
	a.fullscreenRelocatedMu.Unlock()

	screenCenterX := vLeft + pCenter + int(float64(offsetX)*a.effectiveScale())
	return DisplayLayout{
		VirtualLeft: vLeft, VirtualTop: vTop, VirtualWidth: vWidth, VirtualHeight: vHeight,
		PrimaryCenter: pCenter, CurrentMonitor: resolveCurrentMonitor(screenCenterX, monitors), Monitors: monitors,
	}
}

// GetCurrentMonitor returns the display where Vinta is currently positioned.
func (a *App) GetCurrentMonitor() MonitorInfo {
	return a.GetDisplayLayout().CurrentMonitor
}

// CancelFullscreenRelocate resets relocation state and clears the offset grace timer.
func (a *App) CancelFullscreenRelocate() {
	a.fullscreenRelocatedMu.Lock()
	a.isFullscreenRelocated = false
	a.fullscreenTriggerHwnd = 0
	a.fullscreenTriggerMonID = 0
	relocateGraceUntil = time.Time{}
	a.fullscreenRelocatedMu.Unlock()
}

// FocusWindow gives OS input focus to Vinta if it is not already focused.
func (a *App) FocusWindow() {
	if hwnd := a.getHwnd(); hwnd != 0 {
		curFg, _, _ := procGetForegroundWindow.Call()
		root, _, _ := procGetAncestor.Call(curFg, GA_ROOT)
		if curFg != hwnd && root != hwnd {
			_, _, _ = procSetForegroundWindow.Call(hwnd)
		}
	}
}

// SetDragCapture is a no-op stub kept for Wails binding compatibility.
func (a *App) SetDragCapture(enable bool) {
	_ = enable
}

type glideController struct {
	mu         sync.Mutex
	stopCh     chan struct{}
	generation uint64
}

var activeGlideController glideController

// StartInertiaGlide increments the glide generation token and notifies the frontend.
func (a *App) StartInertiaGlide(startOffset, velocity, minOffset, maxOffset float64) {
	_, _, _, _ = startOffset, velocity, minOffset, maxOffset
	activeGlideController.mu.Lock()
	if activeGlideController.stopCh != nil {
		close(activeGlideController.stopCh)
		activeGlideController.stopCh = nil
	}
	activeGlideController.generation++
	myGen := activeGlideController.generation
	activeGlideController.mu.Unlock()

	if app := application.Get(); app != nil {
		app.Event.Emit("inertia-started", myGen)
	}
}

// StopInertiaGlide cancels any active glide and returns the current horizontal offset.
func (a *App) StopInertiaGlide() float64 {
	activeGlideController.mu.Lock()
	if activeGlideController.stopCh != nil {
		close(activeGlideController.stopCh)
		activeGlideController.stopCh = nil
	}
	activeGlideController.generation++
	a.fullscreenRelocatedMu.Lock()
	offset := float64(a.offsetX)
	a.fullscreenRelocatedMu.Unlock()
	activeGlideController.mu.Unlock()
	return offset
}

// SetIgnoreMouseEvents is retained for binding compatibility and does nothing. The hit-testing
// loop is the single owner of WS_EX_TRANSPARENT; use SetForceInteractive to keep the window clickable.
func (a *App) SetIgnoreMouseEvents(_ bool) {}

func getEnumChildWebviewCallback() uintptr {
	enumChildWebviewOnce.Do(func() {
		enumChildWebviewPtr = syscall.NewCallback(func(h, _ uintptr) uintptr {
			if pid := winPID(h); pid != 0 {
				discoveredWebviewPIDs = append(discoveredWebviewPIDs, pid)
			}
			return 1
		})
	})
	return enumChildWebviewPtr
}

// TrimMemory flushes unused working-set pages from Vinta and its child WebView2 processes asynchronously.
// Requests arriving during the 500ms cooldown or while a trim is running are coalesced into a single timer
// so they never drop silently or spawn recursive timer loops.
func (a *App) TrimMemory() {
	trimMu.Lock()
	if trimRunning {
		trimPending = true
		trimMu.Unlock()
		return
	}
	elapsed := time.Since(lastTrimTime)
	if elapsed < 500*time.Millisecond {
		if !trimPending {
			trimPending = true
			delay := 500*time.Millisecond - elapsed
			if trimTimer != nil {
				trimTimer.Stop()
			}
			trimTimer = time.AfterFunc(delay, a.TrimMemory)
		}
		trimMu.Unlock()
		return
	}
	if trimTimer != nil {
		trimTimer.Stop()
		trimTimer = nil
	}
	trimRunning = true
	trimPending = false
	lastTrimTime = time.Now()
	trimMu.Unlock()

	go a.executeTrimMemory()
}

func (a *App) executeTrimMemory() {
	defer func() {
		trimMu.Lock()
		trimRunning = false
		rerun := trimPending
		trimPending = false
		if rerun {
			if trimTimer != nil {
				trimTimer.Stop()
			}
			trimTimer = time.AfterFunc(500*time.Millisecond, a.TrimMemory)
		}
		trimMu.Unlock()
	}()

	if procEmptyWorkingSet.Find() != nil {
		return
	}

	currentPID := uint32(os.Getpid())

	enumChildWebviewMu.Lock()
	// Reuse discovered WebView2 process IDs for 30s so TrimMemory avoids walking every OS
	// process via CreateToolhelp32Snapshot on every state transition.
	if len(cachedWebviewPIDs) == 0 || time.Since(lastWebviewScanTime) >= 30*time.Second {
		targetPIDs := make(map[uint32]bool)
		discoveredWebviewPIDs = discoveredWebviewPIDs[:0]
		cb := getEnumChildWebviewCallback()
		if hwnd := a.getHwnd(); hwnd != 0 && procEnumChildWindows.Find() == nil {
			_, _, _ = procEnumChildWindows.Call(hwnd, cb, 0)
		}
		if a.devWindow != nil && procEnumChildWindows.Find() == nil {
			if devHwnd := uintptr(a.devWindow.NativeWindow()); devHwnd != 0 {
				_, _, _ = procEnumChildWindows.Call(devHwnd, cb, 0)
			}
		}
		for _, pid := range discoveredWebviewPIDs {
			if pid != currentPID {
				targetPIDs[pid] = true
			}
		}

		if snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0); err == nil {
			var pe windows.ProcessEntry32
			pe.Size = uint32(unsafe.Sizeof(pe))

			type procItem struct{ pid, parentPID uint32 }
			allProcs := make([]procItem, 0, 64)
			for err = windows.Process32First(snapshot, &pe); err == nil; err = windows.Process32Next(snapshot, &pe) {
				if strings.Contains(strings.ToLower(windows.UTF16ToString(pe.ExeFile[:])), "msedgewebview2") {
					allProcs = append(allProcs, procItem{pid: pe.ProcessID, parentPID: pe.ParentProcessID})
				}
			}
			_ = windows.CloseHandle(snapshot)

			for _, p := range allProcs {
				if p.parentPID == currentPID {
					targetPIDs[p.pid] = true
				}
			}
			for added := true; added; {
				added = false
				for _, p := range allProcs {
					if targetPIDs[p.parentPID] && !targetPIDs[p.pid] {
						targetPIDs[p.pid] = true
						added = true
					}
				}
			}
		}

		cachedWebviewPIDs = cachedWebviewPIDs[:0]
		for pid := range targetPIDs {
			if pid != currentPID {
				cachedWebviewPIDs = append(cachedWebviewPIDs, pid)
			}
		}
		lastWebviewScanTime = time.Now()
	}
	pidsToTrim := make([]uint32, len(cachedWebviewPIDs))
	copy(pidsToTrim, cachedWebviewPIDs)
	enumChildWebviewMu.Unlock()

	for _, pid := range pidsToTrim {
		if hChild, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid); err == nil {
			_, _, _ = procEmptyWorkingSet.Call(uintptr(hChild))
			_ = windows.CloseHandle(hChild)
		}
	}

	// Flush OS working-set pages without forcing synchronous Go GC (debug.FreeOSMemory).
	if hProcess, _, _ := procGetCurrentProcess.Call(); hProcess != 0 {
		_, _, _ = procEmptyWorkingSet.Call(hProcess)
	}
}

// disableProcessPowerThrottling opts out of Windows 11 Efficiency Mode and timer coalescing.
func disableProcessPowerThrottling() {
	if procSetProcessInformation.Find() != nil {
		return
	}
	if hProcess, _, _ := procGetCurrentProcess.Call(); hProcess != 0 {
		state := processPowerThrottlingState{
			Version:     processPowerThrottlingCurrentVersion,
			ControlMask: processPowerThrottlingExecutionSpeed | processPowerThrottlingIgnoreTimerResolution,
		}
		_, _, _ = procSetProcessInformation.Call(
			hProcess, processPowerThrottling, uintptr(unsafe.Pointer(&state)), uintptr(unsafe.Sizeof(state)),
		)
	}
}

// ShowFromTray restores window visibility, clears hidden state, clamps off-screen offsets, and emits show-pill.
func (a *App) ShowFromTray() {
	vLeft, _, _, _, pCenter, monitors := GetDisplayMetrics()
	a.fullscreenRelocatedMu.Lock()
	curOffsetX := a.offsetX
	screenCenterX := vLeft + pCenter + int(float64(curOffsetX)*a.effectiveScale())
	onActiveMonitor := false
	for _, mon := range monitors {
		if screenCenterX >= mon.Left && screenCenterX < mon.Left+mon.Width {
			onActiveMonitor = true
			break
		}
	}
	if !onActiveMonitor && len(monitors) > 0 {
		fallbackMon := resolveCurrentMonitor(screenCenterX, monitors)
		targetOffsetX := a.monitorTargetOffset(fallbackMon, vLeft, pCenter)
		relocateGraceUntil = time.Now().Add(1500 * time.Millisecond)
		relocateTargetX = targetOffsetX
		a.offsetX = targetOffsetX
		if app := application.Get(); app != nil && services.IsFrontendReady() {
			app.Event.Emit("active-monitor-follow", map[string]interface{}{
				"targetMonitor": fallbackMon, "targetOffset": targetOffsetX,
			})
		}
	}
	a.fullscreenRelocatedMu.Unlock()

	a.pillHitMu.Lock()
	a.isHidden = false
	a.pillHitMu.Unlock()
	services.SetAppHidden(false)
	a.resizeOverlayHeight(0)
	if win := a.window; win != nil {
		win.Show()
	}
	if hwnd := a.getHwnd(); hwnd != 0 {
		const swpAsyncWindowPos = 0x4000
		_, _, _ = procSetWindowPos.Call(
			hwnd, ^uintptr(0), 0, 0, 0, 0,
			SWP_NOSIZE|SWP_NOMOVE|SWP_NOACTIVATE|SWP_SHOWWINDOW|swpAsyncWindowPos,
		)
	}
	a.updateWindowRegion()
	a.requestHitTestReconcile()
	if app := application.Get(); app != nil {
		app.Event.Emit("show-pill")
	}
}

// SetIsHidden updates the hidden state, shrinks/restores the overlay height, and notifies background services to throttle IPC.
func (a *App) SetIsHidden(hidden bool) {
	a.pillHitMu.Lock()
	a.isHidden = hidden
	a.pillHitMu.Unlock()
	services.SetAppHidden(hidden)
	a.resizeOverlayHeight(0)
	a.updateWindowRegion()
	if hidden {
		go a.TrimMemory()
	} else if a.hitTestSignal != nil {
		select {
		case a.hitTestSignal <- struct{}{}:
		default:
		}
	}
}

// SetAutoHideBorderless toggles auto-hide when borderless fullscreen windows cover Vinta's monitor.
func (a *App) SetAutoHideBorderless(enabled bool) {
	a.autoHideMu.Lock()
	a.autoHideBorderless = enabled
	a.autoHideMu.Unlock()
}

// SetRelocateOnFullscreen toggles whether Vinta moves to a free monitor instead of hiding during fullscreen apps.
func (a *App) SetRelocateOnFullscreen(enabled bool) {
	a.autoHideMu.Lock()
	a.relocateOnFullscreen = enabled
	a.autoHideMu.Unlock()
}

// SetReturnOnFullscreenExit toggles whether Vinta returns to its previous display after a fullscreen app exits.
func (a *App) SetReturnOnFullscreenExit(enabled bool) {
	a.autoHideMu.Lock()
	a.returnOnFullscreenExit = enabled
	a.autoHideMu.Unlock()
}

// SetWidgetBounds updates the pill dimensions, scale, and horizontal offset from the frontend.
func (a *App) SetWidgetBounds(width, height, radius int, scale float64, offsetX int) {
	a.pillHitMu.Lock()
	isHidden := a.isHidden
	a.pillHitMu.Unlock()

	if radius < 0 {
		switch {
		case radius != -999:
			radius = -radius
		case isHidden || height <= 24:
			radius = 6
		case height > 52:
			radius = 30
		case a.restingR > 0:
			radius = a.restingR
		default:
			radius = 20
		}
	}
	a.pillW, a.pillH, a.pillR = width, height, radius
	if (width >= 130 || height >= 24) && isHidden {
		a.pillHitMu.Lock()
		a.isHidden = false
		a.pillHitMu.Unlock()
		isHidden = false
		services.SetAppHidden(false)
	}
	if !isHidden && (width >= 130 || height >= 24) && height <= 52 {
		a.restingW, a.restingH, a.restingR = width, height, radius
	}

	a.fullscreenRelocatedMu.Lock()
	a.hasSyncedBounds = true
	if time.Now().Before(relocateGraceUntil) && offsetX != relocateTargetX {
		offsetX = relocateTargetX
	} else if offsetX == relocateTargetX {
		relocateGraceUntil = time.Time{}
	}
	a.offsetX = offsetX
	a.fullscreenRelocatedMu.Unlock()

	if scale > 0 {
		a.pillHitMu.Lock()
		a.scale = scale
		a.pillHitMu.Unlock()
	}
	a.updateWindowRegion()
}

// SetDevPillBounds updates the developer menu dimensions and recalculates the window region.
func (a *App) SetDevPillBounds(width, height, extraH int, scale float64) {
	a.devW, a.devH, a.devExtra = width, height, extraH
	if scale > 0 {
		a.pillHitMu.Lock()
		a.scale = scale
		a.pillHitMu.Unlock()
	}
	a.updateWindowRegion()
}

var (
	enumShareMu     sync.Mutex
	enumShareFound  bool
	cbEnumShareOnce sync.Once
	cbEnumSharePtr  uintptr
)

func getEnumShareCallback() uintptr {
	cbEnumShareOnce.Do(func() {
		cbEnumSharePtr = syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
			vis, _, _ := procIsWindowVisible.Call(hwnd)
			if vis == 0 {
				return 1
			}
			var clsBuf [128]uint16
			n, _, _ := procGetClassName.Call(hwnd, uintptr(unsafe.Pointer(&clsBuf[0])), uintptr(len(clsBuf)))
			if n == 0 {
				return 1
			}
			cls := syscall.UTF16ToString(clsBuf[:n])
			if cls == "ScreenSharingToolbar" || cls == "ZPFloatToolbarClass" || cls == "ZPToolBarParentWndClass" {
				enumShareFound = true
				return 0
			}
			return 1
		})
	})
	return cbEnumSharePtr
}

// IsPrivacySensitiveDisplayActive reports whether Windows is in presentation mode
// or a known screen-sharing toolbar (Teams/Zoom) is currently visible.
func (a *App) IsPrivacySensitiveDisplayActive() bool {
	var qState uint32
	goruntime.LockOSThread()
	coRes, _, _ := procCoInitializeEx.Call(0, 0)
	ret, _, _ := procSHQueryUserNotificationState.Call(uintptr(unsafe.Pointer(&qState)))
	if coRes == 0 || coRes == 1 {
		_, _, _ = procCoUninitialize.Call()
	}
	goruntime.UnlockOSThread()

	// Only treat explicit presentation mode as privacy-sensitive; QUNS_BUSY is set for
	// ordinary fullscreen games (e.g. Valorant) and should not trigger screen-share privacy.
	if ret == 0 && qState == QUNS_PRESENTATION_MODE {
		return true
	}

	enumShareMu.Lock()
	enumShareFound = false
	_, _, _ = procEnumWindows.Call(getEnumShareCallback(), 0)
	foundShareToolbar := enumShareFound
	enumShareMu.Unlock()
	return foundShareToolbar
}
