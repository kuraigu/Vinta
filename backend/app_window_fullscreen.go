// Package backend provides fullscreen detection, Snipping Tool subordination, and foreground event hooks.
package backend

import (
	"fmt"
	"os"
	"path/filepath"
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
	procGetCurrentThreadID = kernel32.NewProc("GetCurrentThreadId")
	procPostThreadMessageW = user32.NewProc("PostThreadMessageW")
	procGetRawInputData    = user32.NewProc("GetRawInputData")
)

const (
	wmAppToggleKbdRawInput = 0x8001 // WM_APP + 1
	ridInput               = 0x10000003
	rimTypeMouse           = 0
	rimTypeKeyboard        = 1
	riKeyBreak             = 0x0001
	ridevRemove            = 0x00000001
	ridevInputSinkFlag     = 0x00000100
)

type rawInputHeader struct {
	Type   uint32
	Size   uint32
	Device uintptr
	WParam uintptr
}

type rawKeyboard struct {
	MakeCode         uint16
	Flags            uint16
	Reserved         uint16
	VKey             uint16
	Message          uint32
	ExtraInformation uint32
}

type rawInputKeyboard struct {
	Header   rawInputHeader
	Keyboard rawKeyboard
}

func registerKeyboardRawInput(hwnd uintptr, enabled bool) {
	if procRegisterRawInputDevices.Find() != nil {
		return
	}
	type rawInputDevice struct {
		UsagePage uint16
		Usage     uint16
		Flags     uint32
		Target    uintptr
	}
	rid := rawInputDevice{
		UsagePage: 0x01,
		Usage:     0x06,
	}
	if enabled {
		if hwnd == 0 {
			return
		}
		rid.Flags = ridevInputSinkFlag
		rid.Target = hwnd
	} else {
		rid.Flags = ridevRemove
		rid.Target = 0
	}
	_, _, _ = procRegisterRawInputDevices.Call(
		uintptr(unsafe.Pointer(&rid)), 1, unsafe.Sizeof(rid),
	)
}

func (a *App) setKeyboardRawInputEnabled(enabled bool) {
	hwnd := a.displayListenerHwnd.Load()
	if hwnd == 0 || procPostMessageW.Find() != nil {
		return
	}
	var wp uintptr
	if enabled {
		wp = 1
	}
	_, _, _ = procPostMessageW.Call(hwnd, wmAppToggleKbdRawInput, wp, 0)
}

func isDesktopOrShell(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	switch winClass(hwnd) {
	case "WorkerW", "Progman", "Shell_TrayWnd", "Shell_SecondaryTrayWnd", "Windows.UI.Core.CoreWindow":
		return true
	}
	switch strings.ToLower(getProcessExe(winPID(hwnd))) {
	case "explorer.exe", "shellexperiencehost.exe", "startmenuexperiencehost.exe", "searchhost.exe", "searchui.exe", "lockapp.exe":
		return true
	}
	return false
}

func isScreenClippingHost(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	cls := winClass(hwnd)
	if cls == "ScreenClippingWindow" || strings.Contains(cls, "ScreenClipping") {
		return true
	}
	_, exStyle := winStyle(hwnd)
	return (exStyle&WS_EX_TOPMOST) != 0 && getProcessExe(winPID(hwnd)) == "screenclippinghost.exe"
}

// isSnippingTool detects screen clipping overlays and native/XAML context menus that need to sit above Vinta.
func isSnippingTool(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	check := func(h uintptr) bool {
		if isScreenClippingHost(h) {
			return true
		}
		cls := winClass(h)
		if cls == "#32768" {
			return true
		}
		style, exStyle := winStyle(h)
		if (exStyle&WS_EX_TOPMOST) == 0 && (style&WS_POPUP) == 0 && (style&WS_CAPTION) != 0 {
			return false
		}
		switch getProcessExe(winPID(h)) {
		case "screenclippinghost.exe", "screensketch.exe", "snippingtoolapp.exe", "snippingtool.exe":
			return true
		case "explorer.exe", "shellexperiencehost.exe":
			if (cls == "Xaml_WindowedPopupClass" || cls == "Microsoft.UI.Content.PopupWindowSiteBridge") && (exStyle&WS_EX_TOPMOST) != 0 {
				return true
			}
		}
		title := strings.ToLower(winTitle(h))
		return strings.Contains(title, "snipping tool") || strings.Contains(title, "screen snipping") ||
			strings.Contains(title, "snip & sketch") || strings.Contains(title, "screen clipping")
	}

	if check(hwnd) {
		return true
	}
	root, _, _ := procGetAncestor.Call(hwnd, GA_ROOT)
	return root != 0 && root != hwnd && check(root)
}

func isWindowAbove(target, ref uintptr) bool {
	if target == 0 || ref == 0 || target == ref {
		return false
	}
	for prev, _, _ := procGetWindow.Call(ref, GW_HWNDPREV); prev != 0; prev, _, _ = procGetWindow.Call(prev, GW_HWNDPREV) {
		if prev == target {
			return true
		}
	}
	return false
}

func getWindowAppName(hwnd uintptr) string {
	if title := strings.TrimSpace(winTitle(hwnd)); title != "" {
		return title
	}
	if base := getProcessExe(winPID(hwnd)); base != "" {
		return strings.TrimSpace(strings.TrimSuffix(base, filepath.Ext(base)))
	}
	return ""
}

func isHwndFullscreenOnMonitor(hwnd uintptr, m MonitorInfo, vintaHwnd uintptr) bool {
	if hwnd == 0 || hwnd == vintaHwnd {
		return false
	}
	if root, _, _ := procGetAncestor.Call(hwnd, GA_ROOT); root != 0 {
		hwnd = root
	}
	if hwnd == vintaHwnd || isDesktopOrShell(hwnd) || isSnippingTool(hwnd) {
		return false
	}
	vis, _, _ := procIsWindowVisible.Call(hwnd)
	iconic, _, _ := procIsIconic.Call(hwnd)
	if vis == 0 || iconic != 0 {
		return false
	}
	var rc rect32
	if res, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rc))); res == 0 {
		return false
	}
	if !rectCoversBounds(rc, m.Left, m.Top, m.Left+m.Width, m.Top+m.Height) {
		return false
	}
	style, exStyle := winStyle(hwnd)
	if (exStyle & WS_EX_TRANSPARENT) != 0 {
		return false
	}
	if (style&WS_CAPTION == WS_CAPTION) && (style&WS_MAXIMIZE != 0) {
		return false
	}
	if isFullscreenStyle(style) {
		return true
	}
	return isUnsupportedOverlayApp(hwnd, getWindowAppName(hwnd))
}

// isMonitorCoveredByFullscreen checks the foreground window and 3 sample points on monitor m
// so a centered dialog or notification does not hide an underlying fullscreen game.
func isMonitorCoveredByFullscreen(m MonitorInfo, vintaHwnd uintptr) bool {
	if curFg, _, _ := procGetForegroundWindow.Call(); isHwndFullscreenOnMonitor(curFg, m, vintaHwnd) {
		return true
	}
	pts := [3][2]int{
		{m.Left + m.Width/2, m.Top + m.Height/2},
		{m.Left + m.Width/4, m.Top + m.Height/4},
		{m.Left + (m.Width*3)/4, m.Top + (m.Height*3)/4},
	}
	for _, pt := range pts {
		packed := (uintptr(uint32(pt[0])) & 0xFFFFFFFF) | ((uintptr(uint32(pt[1])) & 0xFFFFFFFF) << 32)
		if top, _, _ := procWindowFromPoint.Call(packed); isHwndFullscreenOnMonitor(top, m, vintaHwnd) {
			return true
		}
	}
	return false
}

// windowCoversMonitor checks if fgHwnd is on Vinta's current monitor and spans its full bounds.
func windowCoversMonitor(fgHwnd uintptr, vintaMon MonitorInfo) (bool, monitorInfoW) {
	var mi monitorInfoW
	if fgHwnd == 0 || isDesktopOrShell(fgHwnd) || isSnippingTool(fgHwnd) {
		return false, mi
	}
	hMonFg, _, _ := procMonitorFromWindow.Call(fgHwnd, MONITOR_DEFAULTTONEAREST)
	if hMonFg == 0 {
		return false, mi
	}
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	if res, _, _ := procGetMonitorInfoW.Call(hMonFg, uintptr(unsafe.Pointer(&mi))); res == 0 {
		return false, mi
	}
	if int(mi.RcMonitor.Left) != vintaMon.Left || int(mi.RcMonitor.Top) != vintaMon.Top {
		return false, mi
	}
	var rc rect32
	if res, _, _ := procGetWindowRect.Call(fgHwnd, uintptr(unsafe.Pointer(&rc))); res == 0 {
		return false, mi
	}
	return rectCoversBounds(rc, int(mi.RcMonitor.Left), int(mi.RcMonitor.Top), int(mi.RcMonitor.Right), int(mi.RcMonitor.Bottom)), mi
}

func hasExclusiveDisplayOwnership() bool {
	if procD3DKMTCheckExclusiveOwnership.Find() != nil {
		return false
	}
	res, _, _ := procD3DKMTCheckExclusiveOwnership.Call()
	return (res & 0xFF) != 0
}

func getEnumSnipCallback() uintptr {
	cbEnumSnipOnce.Do(func() {
		cbEnumSnipPtr = syscall.NewCallback(func(h, _ uintptr) uintptr {
			vis, _, _ := procIsWindowVisible.Call(h)
			iconic, _, _ := procIsIconic.Call(h)
			if vis == 0 || iconic != 0 {
				return 1
			}
			var rc rect32
			res, _, _ := procGetWindowRect.Call(h, uintptr(unsafe.Pointer(&rc)))
			// Keep iterating after a match so enumSnipTargetHwnd lands on the lowest Z-order snipping overlay.
			if res != 0 && rc.Left > -10000 && rc.Right > rc.Left && rc.Bottom > rc.Top && isSnippingTool(h) {
				enumSnipTargetHwnd = h
			}
			return 1
		})
	})
	return cbEnumSnipPtr
}

func (a *App) setupForegroundEventHook(vintaHwnd uintptr) {
	if vintaHwnd == 0 {
		return
	}
	myPid := uint32(os.Getpid())

	isVintaForeground := func(fg uintptr) bool {
		if fg == 0 {
			return false
		}
		if fg == vintaHwnd {
			return true
		}
		root, _, _ := procGetAncestor.Call(fg, GA_ROOT)
		return root == vintaHwnd || winPID(fg) == myPid
	}

	findActiveSnippingWindow := func(curFg uintptr) uintptr {
		enumSnipMu.Lock()
		enumSnipTargetHwnd = 0
		_, _, _ = procEnumWindows.Call(getEnumSnipCallback(), 0)
		found := enumSnipTargetHwnd
		enumSnipMu.Unlock()
		if found != 0 {
			return found
		}
		if curFg != 0 && isSnippingTool(curFg) {
			return curFg
		}
		return 0
	}

	monitorsSignature := func(mons []MonitorInfo) string {
		var sb strings.Builder
		for _, m := range mons {
			fmt.Fprintf(&sb, "%d:%d,%d,%dx%d,%v;", m.ID, m.Left, m.Top, m.Width, m.Height, m.IsPrimary)
		}
		return sb.String()
	}

	type monEvalCache struct {
		fg             uintptr
		style          uint32
		exStyle        uint32
		winRect        rect32
		hideBorderless bool
		shouldHide     bool
		isGaming       bool
		reason         string
		appName        string
		evalTime       time.Time
	}

	const swpAsyncWindowPos = 0x4000

	// Serialize async Wails window Show/Hide calls so rapid Alt+Tab transitions
	// never reorder Hide after Show and never block fgEvalMu on the UI thread.
	visibilityCh := make(chan bool, 1)
	enqueueVisibility := func(show bool) {
		select {
		case visibilityCh <- show:
		default:
			select {
			case <-visibilityCh:
			default:
			}
			select {
			case visibilityCh <- show:
			default:
			}
		}
	}
	go func() {
		stopCtx := a.lifecycleContext()
		for {
			select {
			case <-stopCtx.Done():
				return
			case show := <-visibilityCh:
				win := a.window
				if win == nil {
					continue
				}
				if show && !services.IsAppHidden() {
					win.Show()
				} else if !show && services.IsAppHidden() {
					win.Hide()
				}
			}
		}
	}()

	initVLeft, initVTop, initVWidth, initVHeight, _, initMonitors := GetDisplayMetrics()
	var (
		autoHiddenByFullscreen bool
		autoHiddenMu           sync.Mutex
		fgEvalMu               sync.Mutex
		wasSubordinatedToSnip  bool
		lastSnipCheckFg        uintptr
		lastSnipEnumTime       time.Time
		// Cache fullscreen evaluations per monitor ID; sharing one slot across monitors causes
		// Monitor B (covers=false) to overwrite Monitor A and bounce Vinta back onto a game.
		evalCacheByMon   = make(map[int]monEvalCache, 4)
		lastVLeft        = initVLeft
		lastVTop         = initVTop
		lastVWidth       = initVWidth
		lastVHeight      = initVHeight
		lastMonitorCount = len(initMonitors)
		lastMonitorsSig  = monitorsSignature(initMonitors)
	)

	exitFullscreenHide := func() {
		autoHiddenMu.Lock()
		wasHidden := autoHiddenByFullscreen
		if wasHidden {
			autoHiddenByFullscreen = false
			services.SetAppHidden(false)
		}
		autoHiddenMu.Unlock()

		if wasHidden {
			_, _, _ = procSetWindowPos.Call(
				vintaHwnd, ^uintptr(0), 0, 0, 0, 0,
				SWP_NOSIZE|SWP_NOMOVE|SWP_NOACTIVATE|SWP_SHOWWINDOW|swpAsyncWindowPos,
			)
			enqueueVisibility(true)
			a.requestHitTestReconcile()
			if services.IsFrontendReady() {
				if app := application.Get(); app != nil {
					app.Event.Emit("game-mode-exit")
				}
			}
		}
	}

	reassertTopmost := func(curFg, snipHwnd uintptr, snipKnown bool) {
		if a.IsOutboundDragging() {
			return
		}
		// Skip SetWindowPos while LMB is held to avoid breaking OS drag-and-drop visuals.
		if lmb, _, _ := procGetAsyncKeyState.Call(0x01); (lmb & 0x8000) != 0 {
			return
		}
		if !snipKnown {
			if curFg != lastSnipCheckFg || isSnippingTool(curFg) || wasSubordinatedToSnip || time.Since(lastSnipEnumTime) >= 3*time.Second {
				lastSnipCheckFg = curFg
				lastSnipEnumTime = time.Now()
				snipHwnd = findActiveSnippingWindow(curFg)
			}
		}
		if snipHwnd != 0 {
			wasSubordinatedToSnip = true
			_, _, _ = procSetWindowPos.Call(vintaHwnd, snipHwnd, 0, 0, 0, 0, 0x0001|0x0002|0x0010|0x0400|0x4000)
			return
		}
		autoHiddenMu.Lock()
		hidden := autoHiddenByFullscreen
		autoHiddenMu.Unlock()
		if hidden {
			return
		}
		_, exStyle := winStyle(vintaHwnd)
		fgTopmost := false
		if curFg != 0 {
			_, fgExStyle := winStyle(curFg)
			fgTopmost = (fgExStyle & WS_EX_TOPMOST) != 0
		}
		coveredByTopmost := false
		for prev, _, _ := procGetWindow.Call(vintaHwnd, GW_HWNDPREV); prev != 0; prev, _, _ = procGetWindow.Call(prev, GW_HWNDPREV) {
			vis, _, _ := procIsWindowVisible.Call(prev)
			if vis == 0 || winPID(prev) == myPid {
				continue
			}
			if isSnippingTool(prev) {
				coveredByTopmost = false
				break
			}
			var rc rect32
			if res, _, _ := procGetWindowRect.Call(prev, uintptr(unsafe.Pointer(&rc))); res != 0 && rc.Right > rc.Left && rc.Bottom > rc.Top {
				coveredByTopmost = true
				break
			}
		}
		if !wasSubordinatedToSnip && !fgTopmost && !coveredByTopmost && (exStyle&WS_EX_TOPMOST) != 0 {
			return
		}
		wasSubordinatedToSnip = false
		_, _, _ = procSetWindowPos.Call(vintaHwnd, ^uintptr(0), 0, 0, 0, 0, SWP_NOSIZE|SWP_NOMOVE|SWP_NOACTIVATE|swpAsyncWindowPos)
	}

	type activeGameInfo struct {
		appName string
		exeName string
		reason  string
		monID   int
	}

	var (
		gamingActive       bool
		gamingSig          string
		gamingCfgVersion   uint64
		activeGames        = make(map[uintptr]activeGameInfo)
		activeGameOrder    []uintptr
		lastListedProcScan time.Time
		cachedListedGames  []InstalledGame
	)
	syncGamingState := func() {
		curCfgVersion := gameModeConfigVersion.Load()
		if curCfgVersion != gamingCfgVersion || time.Since(lastListedProcScan) >= 2*time.Second {
			gamingCfgVersion = curCfgVersion
			lastListedProcScan = time.Now()
			cachedListedGames = findRunningListedGames()
		}

		games := make([]map[string]string, 0, len(activeGameOrder)+len(cachedListedGames))
		seenExes := make(map[string]struct{}, len(activeGameOrder)+len(cachedListedGames))
		var sigBuilder strings.Builder
		var primaryAppName, primaryExeName, primaryReason string
		appendGame := func(appName, exeName, reason string) {
			key := strings.ToLower(strings.TrimSpace(exeName))
			if key != "" {
				if _, dup := seenExes[key]; dup {
					return
				}
				seenExes[key] = struct{}{}
			}
			if primaryAppName == "" && primaryExeName == "" {
				primaryAppName = appName
				primaryExeName = exeName
				primaryReason = reason
			}
			games = append(games, map[string]string{
				"appName": appName,
				"exeName": exeName,
				"reason":  reason,
			})
			sigBuilder.WriteString(appName)
			sigBuilder.WriteByte('|')
			sigBuilder.WriteString(exeName)
			sigBuilder.WriteByte('|')
			sigBuilder.WriteString(reason)
			sigBuilder.WriteByte(';')
		}

		for _, hwnd := range activeGameOrder {
			info, ok := activeGames[hwnd]
			if !ok {
				continue
			}
			appendGame(info.appName, info.exeName, info.reason)
		}
		for _, g := range cachedListedGames {
			appendGame(g.Name, g.ExeName, "listed_game_process")
		}

		active := len(games) > 0
		sig := sigBuilder.String()
		a.gamingActive.Store(active)
		app := application.Get()
		if app == nil || !services.IsFrontendReady() {
			return
		}
		if active == gamingActive && sig == gamingSig {
			return
		}
		gamingActive = active
		gamingSig = sig
		app.Event.Emit("vinta:gaming-state", map[string]interface{}{
			"active":  active,
			"appName": primaryAppName,
			"exeName": primaryExeName,
			"reason":  primaryReason,
			"games":   games,
		})
	}

	evaluateForegroundState := func() {
		fgEvalMu.Lock()
		defer fgEvalMu.Unlock()
		if !services.IsFrontendReady() {
			return
		}
		a.fullscreenRelocatedMu.Lock()
		boundsReady := a.hasSyncedBounds
		a.fullscreenRelocatedMu.Unlock()
		if !boundsReady {
			return
		}

		vLeft, vTop, vWidth, vHeight, pCenter, monitors := GetDisplayMetrics()
		currSig := monitorsSignature(monitors)
		if vLeft != lastVLeft || vTop != lastVTop || vWidth != lastVWidth || vHeight != lastVHeight || len(monitors) != lastMonitorCount || currSig != lastMonitorsSig {
			lastVLeft, lastVTop, lastVWidth, lastVHeight = vLeft, vTop, vWidth, vHeight
			lastMonitorCount = len(monitors)
			lastMonitorsSig = currSig
			a.pillHitMu.RLock()
			uiScale := a.uiScale
			a.pillHitMu.RUnlock()
			overlayHeight := ComputeOverlayHeightForScale(vTop, vHeight, monitors, uiScale, a.effectiveScale())
			a.pillHitMu.Lock()
			a.overlayHeight = overlayHeight
			a.pillHitMu.Unlock()
			targetW := vWidth
			if targetW <= 0 {
				targetW = 1920
			}
			const swpNoZOrder = 0x0004
			clear(evalCacheByMon)
			_, _, _ = procSetWindowPos.Call(
				vintaHwnd, 0,
				uintptr(vLeft), uintptr(vTop), uintptr(targetW), uintptr(overlayHeight),
				swpNoZOrder|SWP_NOACTIVATE|swpAsyncWindowPos,
			)

			// If Vinta was on a disconnected monitor (e.g. during Windows lock/sleep), snap back onto an active monitor
			// while preserving the pre-disconnect offset so it can restore when that monitor returns.
			a.fullscreenRelocatedMu.Lock()
			curOffsetX := a.offsetX
			wasDiscRelocated := a.isDisconnectedRelocated
			savedDiscOffset := a.savedDisconnectOffset
			if len(monitors) <= 1 {
				a.isFullscreenRelocated = false
				a.fullscreenTriggerHwnd = 0
				a.fullscreenTriggerMonID = 0
			}
			a.fullscreenRelocatedMu.Unlock()

			isOnAnyMonitor := func(offX int) (bool, MonitorInfo) {
				scX := vLeft + pCenter + int(float64(offX)*a.effectiveScale())
				for _, mon := range monitors {
					if scX >= mon.Left && scX < mon.Left+mon.Width {
						return true, mon
					}
				}
				return false, MonitorInfo{}
			}

			if wasDiscRelocated {
				if restored, restoredMon := isOnAnyMonitor(savedDiscOffset); restored {
					a.fullscreenRelocatedMu.Lock()
					a.isDisconnectedRelocated = false
					relocateGraceUntil = time.Now().Add(1500 * time.Millisecond)
					relocateTargetX = savedDiscOffset
					a.offsetX = savedDiscOffset
					a.fullscreenRelocatedMu.Unlock()
					if app := application.Get(); app != nil && services.IsFrontendReady() {
						app.Event.Emit("active-monitor-follow", map[string]interface{}{
							"targetMonitor": restoredMon, "targetOffset": savedDiscOffset,
						})
					}
					curOffsetX = savedDiscOffset
				}
			}

			onActiveMonitor, _ := isOnAnyMonitor(curOffsetX)
			if !onActiveMonitor && len(monitors) > 0 {
				screenCenterX := vLeft + pCenter + int(float64(curOffsetX)*a.effectiveScale())
				fallbackMon := resolveCurrentMonitor(screenCenterX, monitors)
				targetOffsetX := a.monitorTargetOffset(fallbackMon, vLeft, pCenter)
				a.fullscreenRelocatedMu.Lock()
				if !a.isDisconnectedRelocated {
					a.savedDisconnectOffset = curOffsetX
					a.isDisconnectedRelocated = true
				}
				relocateGraceUntil = time.Now().Add(1500 * time.Millisecond)
				relocateTargetX = targetOffsetX
				a.offsetX = targetOffsetX
				a.fullscreenRelocatedMu.Unlock()
				if app := application.Get(); app != nil && services.IsFrontendReady() {
					app.Event.Emit("active-monitor-follow", map[string]interface{}{
						"targetMonitor": fallbackMon, "targetOffset": targetOffsetX,
					})
				}
			}

			a.updateWindowRegion()
			if app := application.Get(); app != nil {
				app.Event.Emit("display-layout-changed", nil)
			}
		}

		if a.IsOutboundDragging() {
			return
		}
		if lmb, _, _ := procGetAsyncKeyState.Call(0x01); (lmb & 0x8000) != 0 {
			return
		}
		curFg, _, _ := procGetForegroundWindow.Call()
		if curFg == 0 || isVintaForeground(curFg) {
			reassertTopmost(curFg, 0, false)
			return
		}

		if curFg != lastSnipCheckFg || isSnippingTool(curFg) || wasSubordinatedToSnip || time.Since(lastSnipEnumTime) >= 3*time.Second {
			lastSnipCheckFg = curFg
			lastSnipEnumTime = time.Now()
			if snipHwnd := findActiveSnippingWindow(curFg); snipHwnd != 0 {
				exitFullscreenHide()
				reassertTopmost(curFg, snipHwnd, true)
				return
			}
		}

		vintaMon := a.GetCurrentMonitor()

		a.autoHideMu.RLock()
		hideBorderless := a.autoHideBorderless
		relocateOnFullscreen := a.relocateOnFullscreen
		returnOnExit := a.returnOnFullscreenExit
		a.autoHideMu.RUnlock()

		shouldHideForMonitor := func(mon MonitorInfo) (bool, bool, string, string) {
			covers, _ := windowCoversMonitor(curFg, mon)
			if !covers {
				delete(evalCacheByMon, mon.ID)
				return false, false, "", ""
			}
			style, fgExStyle := winStyle(curFg)
			if (fgExStyle & WS_EX_TRANSPARENT) != 0 {
				delete(evalCacheByMon, mon.ID)
				return false, false, "", ""
			}
			isMaximizedStandard := (style&WS_CAPTION == WS_CAPTION) && (style&WS_MAXIMIZE != 0)
			if isMaximizedStandard {
				delete(evalCacheByMon, mon.ID)
				return false, false, "", ""
			}
			var fgWinRect rect32
			_, _, _ = procGetWindowRect.Call(curFg, uintptr(unsafe.Pointer(&fgWinRect)))
			if cached, ok := evalCacheByMon[mon.ID]; ok &&
				curFg == cached.fg &&
				style == cached.style &&
				fgExStyle == cached.exStyle &&
				fgWinRect == cached.winRect &&
				hideBorderless == cached.hideBorderless &&
				(cached.shouldHide || !isWindowAbove(curFg, vintaHwnd)) &&
				time.Since(cached.evalTime) < 2400*time.Millisecond {
				return cached.shouldHide, cached.isGaming, cached.reason, cached.appName
			}
			isFramelessOrPopup := isFullscreenStyle(style)
			appName := getWindowAppName(curFg)
			isUnsupportedApp := isUnsupportedOverlayApp(curFg, appName)

			var qState uint32
			goruntime.LockOSThread()
			coRes, _, _ := procCoInitializeEx.Call(0, 0)
			ret, _, _ := procSHQueryUserNotificationState.Call(uintptr(unsafe.Pointer(&qState)))
			if coRes == 0 || coRes == 1 {
				_, _, _ = procCoUninitialize.Call()
			}
			goruntime.UnlockOSThread()

			var hideRes bool
			var reasonRes string
			switch {
			case ret == 0 && qState == QUNS_PRESENTATION_MODE:
				hideRes, reasonRes = true, "presentation_mode"
			case isUnsupportedApp:
				hideRes, reasonRes = true, "unsupported_app"
			case hasExclusiveDisplayOwnership() && isFramelessOrPopup:
				hideRes, reasonRes = true, "exclusive_fullscreen"
			case ret == 0 && qState == QUNS_RUNNING_D3D_FULL_SCREEN && isFramelessOrPopup:
				hideRes, reasonRes = true, "fullscreen_busy"
			case isFramelessOrPopup && hideBorderless:
				hideRes, reasonRes = true, "borderless_fullscreen"
			default:
				hideRes, reasonRes = false, ""
			}
			isGamingRes := reasonRes != "presentation_mode" && (hideRes ||
				(isFramelessOrPopup && ret == 0 && (qState == QUNS_RUNNING_D3D_FULL_SCREEN || qState == QUNS_BUSY)) ||
				isUnsupportedApp)
			evalCacheByMon[mon.ID] = monEvalCache{
				fg:             curFg,
				style:          style,
				exStyle:        fgExStyle,
				winRect:        fgWinRect,
				hideBorderless: hideBorderless,
				shouldHide:     hideRes,
				isGaming:       isGamingRes,
				reason:         reasonRes,
				appName:        appName,
				evalTime:       time.Now(),
			}
			return hideRes, isGamingRes, reasonRes, appName
		}

		// Only trigger fullscreen hide/relocation if the foreground app actually covers Vinta's current monitor.
		shouldHide, isGaming, reason, appName := shouldHideForMonitor(vintaMon)

		exeName := strings.TrimSpace(getProcessExe(winPID(curFg)))
		isWhitelistedGame := isListedGameExe(exeName)
		_, allowFullscreenFallback := getGameModeConfig()

		if isWhitelistedGame || (isGaming && allowFullscreenFallback) {
			gamingReason := reason
			if isWhitelistedGame {
				gamingReason = "listed_game"
			} else if gamingReason == "" {
				gamingReason = "gaming_fullscreen"
			}
			activeGames[curFg] = activeGameInfo{
				appName: appName,
				exeName: exeName,
				reason:  gamingReason,
				monID:   vintaMon.ID,
			}
			nextOrder := make([]uintptr, 0, len(activeGameOrder)+1)
			nextOrder = append(nextOrder, curFg)
			for _, h := range activeGameOrder {
				if h != curFg {
					nextOrder = append(nextOrder, h)
				}
			}
			activeGameOrder = nextOrder
		}

		if len(activeGameOrder) > 0 {
			prunedOrder := activeGameOrder[:0]
			for _, hwnd := range activeGameOrder {
				info, ok := activeGames[hwnd]
				if !ok {
					continue
				}
				alive := false
				if ret, _, _ := procIsWindow.Call(hwnd); ret != 0 {
					vis, _, _ := procIsWindowVisible.Call(hwnd)
					iconic, _, _ := procIsIconic.Call(hwnd)
					if vis != 0 || iconic != 0 {
						alive = true
						if curFg == hwnd && vis != 0 && iconic == 0 && !isGaming {
							for _, m := range monitors {
								if m.ID == info.monID {
									if _, trigGaming, _, _ := shouldHideForMonitor(m); !trigGaming {
										alive = false
									}
									break
								}
							}
						}
					}
				}
				if alive {
					prunedOrder = append(prunedOrder, hwnd)
				} else {
					delete(activeGames, hwnd)
				}
			}
			activeGameOrder = prunedOrder
		}
		syncGamingState()

		if shouldHide {
			a.pillHitMu.RLock()
			manuallyHidden := a.isHidden
			a.pillHitMu.RUnlock()
			autoHiddenMu.Lock()
			wasAutoHidden := autoHiddenByFullscreen
			autoHiddenMu.Unlock()

			if relocateOnFullscreen && (!manuallyHidden || wasAutoHidden) {
				for _, m := range monitors {
					if m.ID != vintaMon.ID && !isMonitorCoveredByFullscreen(m, vintaHwnd) {
						targetOffsetX := a.monitorTargetOffset(m, vLeft, pCenter)

						a.fullscreenRelocatedMu.Lock()
						if returnOnExit && !a.isFullscreenRelocated {
							a.originalFullscreenOffset = a.offsetX
							a.isFullscreenRelocated = true
						}
						a.fullscreenTriggerHwnd = curFg
						a.fullscreenTriggerMonID = vintaMon.ID
						relocateGraceUntil = time.Now().Add(1500 * time.Millisecond)
						relocateTargetX = targetOffsetX
						a.offsetX = targetOffsetX
						a.fullscreenRelocatedMu.Unlock()

						exitFullscreenHide()
						a.updateWindowRegion()
						enqueueVisibility(true)
						exePath := strings.TrimSpace(getProcessFullPath(winPID(curFg)))
						if app := application.Get(); app != nil && services.IsFrontendReady() {
							app.Event.Emit("game-mode-relocate", map[string]interface{}{
								"appName":         appName,
								"exeName":         exeName,
								"exePath":         exePath,
								"targetMonitor":   m,
								"targetOffset":    targetOffsetX,
								"originalMonitor": vintaMon,
								"reason":          reason,
							})
						}
						return
					}
				}
			}

			a.fullscreenRelocatedMu.Lock()
			a.fullscreenTriggerHwnd = curFg
			a.fullscreenTriggerMonID = vintaMon.ID
			a.fullscreenRelocatedMu.Unlock()

			autoHiddenMu.Lock()
			enteredHide := !autoHiddenByFullscreen
			if enteredHide {
				autoHiddenByFullscreen = true
				services.SetAppHidden(true)
			}
			autoHiddenMu.Unlock()

			if enteredHide {
				_, _, _ = procSetWindowPos.Call(
					vintaHwnd, ^uintptr(1), 0, 0, 0, 0,
					SWP_NOSIZE|SWP_NOMOVE|SWP_NOACTIVATE|SWP_HIDEWINDOW|swpAsyncWindowPos,
				)
				enqueueVisibility(false)
				exePath := strings.TrimSpace(getProcessFullPath(winPID(curFg)))
				if app := application.Get(); app != nil && services.IsFrontendReady() {
					app.Event.Emit("game-mode-enter", map[string]interface{}{
						"reason":  reason,
						"appName": appName,
						"exeName": exeName,
						"exePath": exePath,
					})
				}
			}
			return
		}

		exitFullscreenHide()
		reassertTopmost(curFg, 0, true)

		a.fullscreenRelocatedMu.Lock()
		wasRelocated := a.isFullscreenRelocated
		triggerHwnd := a.fullscreenTriggerHwnd
		triggerMonID := a.fullscreenTriggerMonID
		restoreOffset := a.originalFullscreenOffset
		a.fullscreenRelocatedMu.Unlock()

		triggerAppActive := false
		if triggerHwnd != 0 {
			if ret, _, _ := procIsWindow.Call(triggerHwnd); ret != 0 {
				vis, _, _ := procIsWindowVisible.Call(triggerHwnd)
				iconic, _, _ := procIsIconic.Call(triggerHwnd)
				if vis != 0 || iconic != 0 {
					triggerAppActive = true
					// If the trigger app itself is focused, visible, and no longer fullscreen (e.g. F11 exited), re-enable.
					if curFg == triggerHwnd && vis != 0 && iconic == 0 {
						for _, m := range monitors {
							if m.ID == triggerMonID {
								if trigHide, _, _, _ := shouldHideForMonitor(m); !trigHide {
									triggerAppActive = false
								}
								break
							}
						}
					}
				}
			}
			if !triggerAppActive {
				a.fullscreenRelocatedMu.Lock()
				a.fullscreenTriggerHwnd = 0
				a.fullscreenTriggerMonID = 0
				a.fullscreenRelocatedMu.Unlock()
			}
		}

		if wasRelocated {
			if !returnOnExit {
				a.fullscreenRelocatedMu.Lock()
				a.isFullscreenRelocated = false
				a.fullscreenRelocatedMu.Unlock()
			} else if !triggerAppActive {
				a.fullscreenRelocatedMu.Lock()
				a.isFullscreenRelocated = false
				relocateGraceUntil = time.Now().Add(1500 * time.Millisecond)
				relocateTargetX = restoreOffset
				a.offsetX = restoreOffset
				a.fullscreenRelocatedMu.Unlock()

				a.updateWindowRegion()
				if app := application.Get(); app != nil && services.IsFrontendReady() {
					app.Event.Emit("game-mode-exit-relocate", map[string]interface{}{
						"restoreOffset": restoreOffset,
					})
				}
				return
			}
		}
	}

	go func() {
		stopCtx := a.lifecycleContext()
		ticker := time.NewTicker(2000 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-stopCtx.Done():
				return
			case <-ticker.C:
				autoHiddenMu.Lock()
				currentlyAutoHidden := autoHiddenByFullscreen
				autoHiddenMu.Unlock()
				if !services.IsAppHidden() || currentlyAutoHidden {
					evaluateForegroundState()
				}
			}
		}
	}()

	go func() {
		goruntime.LockOSThread()
		defer goruntime.UnlockOSThread()

		tid, _, _ := procGetCurrentThreadID.Call()
		stopCtx := a.lifecycleContext()

		cb := syscall.NewCallback(func(_ uintptr, event uint32, fgHwnd uintptr, _, _ int32, _, _ uint32) uintptr {
			if event == EVENT_SYSTEM_FOREGROUND && fgHwnd != 0 && !isVintaForeground(fgHwnd) {
				time.AfterFunc(40*time.Millisecond, evaluateForegroundState)
				time.AfterFunc(250*time.Millisecond, evaluateForegroundState)
			}
			return 0
		})
		hHook, _, _ := procSetWinEventHook.Call(
			EVENT_SYSTEM_FOREGROUND, EVENT_SYSTEM_FOREGROUND, 0, cb, 0, 0, WINEVENT_OUTOFCONTEXT,
		)

		// Hidden top-level listener window for WM_DISPLAYCHANGE, WM_SETTINGCHANGE, and
		// event-driven mouse Raw Input (WM_INPUT via RIDEV_INPUTSINK) so WS_EX_TRANSPARENT
		// reconciles in <1ms without 60Hz polling or global mouse hooks.
		const (
			wmQuit          = 0x0012
			wmDisplayChange = 0x007E
			wmSettingChange = 0x001A
			wmInput         = 0x00FF
			spiSetWorkArea  = 0x002F
			wsPopup         = 0x80000000
			ridevInputSink  = 0x00000100
		)
		classNamePtr, _ := windows.UTF16PtrFromString("VintaDisplayEventListener")
		wndProc := syscall.NewCallback(func(h uintptr, msg uint32, wParam, lParam uintptr) uintptr {
			switch msg {
			case wmInput:
				if procGetRawInputData.Find() == nil {
					var rawBuf [8]uint64
					cbSize := uint32(unsafe.Sizeof(rawBuf))
					ret, _, _ := procGetRawInputData.Call(
						lParam,
						ridInput,
						uintptr(unsafe.Pointer(&rawBuf[0])),
						uintptr(unsafe.Pointer(&cbSize)),
						unsafe.Sizeof(rawInputHeader{}),
					)
					if ret != ^uintptr(0) && ret >= unsafe.Sizeof(rawInputHeader{}) {
						hdr := (*rawInputHeader)(unsafe.Pointer(&rawBuf[0]))
						switch hdr.Type {
						case rimTypeMouse:
							a.requestHitTestReconcile()
						case rimTypeKeyboard:
							if ret >= unsafe.Sizeof(rawInputKeyboard{}) {
								rk := (*rawInputKeyboard)(unsafe.Pointer(&rawBuf[0]))
								isKeyUp := (rk.Keyboard.Flags & riKeyBreak) != 0
								a.handleRawKeyboardSound(int(rk.Keyboard.MakeCode), isKeyUp)
							}
						}
					}
				} else {
					a.requestHitTestReconcile()
				}
			case wmAppToggleKbdRawInput:
				registerKeyboardRawInput(h, wParam != 0)
				return 0
			case wmDisplayChange:
				InvalidateDisplayCache()
				time.AfterFunc(120*time.Millisecond, evaluateForegroundState)
			case wmSettingChange:
				if wParam == spiSetWorkArea {
					InvalidateDisplayCache()
					time.AfterFunc(120*time.Millisecond, evaluateForegroundState)
				}
			}
			r, _, _ := procDefWindowProc.Call(h, uintptr(msg), wParam, lParam)
			return r
		})
		type wndClassExW struct {
			CbSize        uint32
			Style         uint32
			LpfnWndProc   uintptr
			CbClsExtra    int32
			CbWndExtra    int32
			HInstance     uintptr
			HIcon         uintptr
			HCursor       uintptr
			HbrBackground uintptr
			LpszMenuName  *uint16
			LpszClassName *uint16
			HIconSm       uintptr
		}
		wc := wndClassExW{
			CbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
			LpfnWndProc:   wndProc,
			LpszClassName: classNamePtr,
		}
		var listenerHwnd uintptr
		atom, _, _ := procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
		if atom != 0 {
			listenerHwnd, _, _ = procCreateWindowEx.Call(
				0, uintptr(unsafe.Pointer(classNamePtr)), 0, wsPopup,
				0, 0, 0, 0, 0, 0, 0, 0,
			)
			if listenerHwnd != 0 && procRegisterRawInputDevices.Find() == nil {
				a.displayListenerHwnd.Store(listenerHwnd)
				type rawInputDevice struct {
					UsagePage uint16
					Usage     uint16
					Flags     uint32
					Target    uintptr
				}
				rid := rawInputDevice{
					UsagePage: 0x01,
					Usage:     0x02,
					Flags:     ridevInputSink,
					Target:    listenerHwnd,
				}
				if ok, _, _ := procRegisterRawInputDevices.Call(
					uintptr(unsafe.Pointer(&rid)), 1, unsafe.Sizeof(rid),
				); ok != 0 {
					a.pillHitMu.Lock()
					a.rawInputRegistered = true
					a.pillHitMu.Unlock()
				}
				if a.isKeyboardSoundEnabled() {
					registerKeyboardRawInput(listenerHwnd, true)
				}
			}
		}

		defer func() {
			a.displayListenerHwnd.Store(0)
			if listenerHwnd != 0 {
				registerKeyboardRawInput(0, false)
				_, _, _ = procDestroyWindow.Call(listenerHwnd)
			}
			if hHook != 0 {
				_, _, _ = procUnhookWinEvent.Call(hHook)
			}
		}()

		if stopCtx.Err() != nil {
			return
		}

		loopDone := make(chan struct{})
		defer close(loopDone)
		go func() {
			select {
			case <-stopCtx.Done():
				if tid != 0 {
					_, _, _ = procPostThreadMessageW.Call(tid, wmQuit, 0, 0)
				}
			case <-loopDone:
			}
		}()

		var msg struct {
			Hwnd    uintptr
			Message uint32
			WParam  uintptr
			LParam  uintptr
			Time    uint32
			Pt      [2]int32
		}
		for {
			ret, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if ret == 0 || ret == ^uintptr(0) {
				break
			}
			_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
			_, _, _ = procDispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
		}
	}()
}

// GetDisplayLayout returns the virtual desktop geometry and current monitor state.
