// Package backend provides multi-monitor layout caching, DPI scaling, and overlay sizing helpers.
package backend

import (
	"fmt"
	"math"
	"os"
	"syscall"
	"time"
	"unsafe"
)

func (a *App) effectiveScale() float64 {
	a.pillHitMu.RLock()
	s := a.scale
	a.pillHitMu.RUnlock()
	if s > 0 {
		return s
	}
	return 1.0
}

func (a *App) monitorTargetOffset(m MonitorInfo, vLeft, pCenter int) int {
	centerScreenX := m.Left + (m.Width / 2)
	return int(float64(centerScreenX-(vLeft+pCenter)) / a.effectiveScale())
}

// ComputeOverlayHeight returns the virtual overlay height covering the lowest monitor top edge.
func ComputeOverlayHeight(vTop, vHeight int, monitors []MonitorInfo) int {
	return ComputeOverlayHeightForScale(vTop, vHeight, monitors, 1.0, 1.0)
}

// ComputeOverlayHeightForScale returns the virtual overlay height scaled for the active UI scale
// and display DPI, capped below vHeight so Windows never treats the overlay as fullscreen exclusive.
func ComputeOverlayHeightForScale(vTop, vHeight int, monitors []MonitorInfo, uiScale, windowDpr float64) int {
	maxTopOffset := 0
	for _, mon := range monitors {
		if offset := mon.Top - vTop; offset > maxTopOffset {
			maxTopOffset = offset
		}
	}
	if uiScale < 1.0 {
		uiScale = 1.0
	}
	if windowDpr <= 0 {
		windowDpr = 1.0
	}
	effectiveDpr := windowDpr
	if uiScale <= 1.0 {
		for _, mon := range monitors {
			if mon.DpiScale > effectiveDpr {
				effectiveDpr = mon.DpiScale
			}
		}
	}
	scaledHeight := int(math.Ceil(960.0 * uiScale * effectiveDpr))
	overlayHeight := maxTopOffset + scaledHeight
	if vHeight > 0 && overlayHeight >= vHeight {
		overlayHeight = vHeight - 1
	}
	return overlayHeight
}

// SetUndockedMode updates undocked tracking and shrinks/trims the overlay when docking back.

// InvalidateDisplayCache clears the cached display metrics so the next query re-enumerates monitors.
func InvalidateDisplayCache() {
	cachedDisplayMu.Lock()
	lastDisplayFetch = time.Time{}
	cachedDisplayMu.Unlock()
}

// GetDisplayMetrics returns virtual screen bounds and connected monitors, caching results for 1s unless geometry or monitor count changes.
func GetDisplayMetrics() (vLeft, vTop, vWidth, vHeight, pCenter int, monitors []MonitorInfo) {
	const smCMonitors = 80
	vx, _, _ := procGetSystemMetrics.Call(SM_XVIRTUALSCREEN)
	vy, _, _ := procGetSystemMetrics.Call(SM_YVIRTUALSCREEN)
	vw, _, _ := procGetSystemMetrics.Call(SM_CXVIRTUALSCREEN)
	vh, _, _ := procGetSystemMetrics.Call(SM_CYVIRTUALSCREEN)
	mc, _, _ := procGetSystemMetrics.Call(smCMonitors)

	currVx, currVy, currVw, currVh, currMc := int(int32(vx)), int(int32(vy)), int(vw), int(vh), int(mc)

	isCacheValid := func() bool {
		return time.Since(lastDisplayFetch) < time.Second &&
			cachedDisplayLayout.VirtualWidth > 0 &&
			cachedDisplayLayout.VirtualWidth == currVw &&
			cachedDisplayLayout.VirtualHeight == currVh &&
			cachedDisplayLayout.VirtualLeft == currVx &&
			cachedDisplayLayout.VirtualTop == currVy &&
			(currMc <= 0 || len(cachedDisplayLayout.Monitors) == currMc)
	}

	cachedDisplayMu.RLock()
	if isCacheValid() {
		l := cachedDisplayLayout
		cachedDisplayMu.RUnlock()
		return l.VirtualLeft, l.VirtualTop, l.VirtualWidth, l.VirtualHeight, l.PrimaryCenter, l.Monitors
	}
	cachedDisplayMu.RUnlock()

	cachedDisplayMu.Lock()
	defer cachedDisplayMu.Unlock()

	if isCacheValid() {
		l := cachedDisplayLayout
		return l.VirtualLeft, l.VirtualTop, l.VirtualWidth, l.VirtualHeight, l.PrimaryCenter, l.Monitors
	}

	vLeft, vTop, vWidth, vHeight = currVx, currVy, currVw, currVh
	pw, _, _ := procGetSystemMetrics.Call(SM_CXSCREEN)
	ph, _, _ := procGetSystemMetrics.Call(SM_CYSCREEN)
	primaryW := int(pw)
	if primaryW <= 0 {
		primaryW = 1920
	}
	if vWidth <= 0 {
		vWidth = primaryW
	}
	if vHeight <= 0 {
		if vHeight = int(ph); vHeight <= 0 {
			vHeight = 1080
		}
	}
	pCenter = -vLeft + (primaryW / 2)

	if procEnumDisplayMonitors.Find() == nil && procGetMonitorInfoW.Find() == nil {
		enumMonitorsMu.Lock()
		enumMonitorsID = 0
		enumMonitorsList = nil
		_, _, _ = procEnumDisplayMonitors.Call(0, 0, getEnumMonitorsCallback(), 0)
		monitors = enumMonitorsList
		enumMonitorsMu.Unlock()
	}

	if len(monitors) == 0 {
		monitors = []MonitorInfo{{
			ID: 1, Name: "Primary Display", Width: primaryW, Height: vHeight,
			WorkWidth: primaryW, WorkHeight: vHeight,
			IsPrimary: true, IsPortrait: vHeight > primaryW, DpiScale: 1.0,
		}}
	}

	cachedDisplayLayout = DisplayLayout{
		VirtualLeft: vLeft, VirtualTop: vTop, VirtualWidth: vWidth, VirtualHeight: vHeight,
		PrimaryCenter: pCenter, Monitors: monitors,
	}
	lastDisplayFetch = time.Now()
	return
}

// resolveCurrentMonitor matches a horizontal screen coordinate to its containing monitor.
func resolveCurrentMonitor(screenCenterX int, monitors []MonitorInfo) MonitorInfo {
	for _, mon := range monitors {
		if screenCenterX >= mon.Left && screenCenterX < mon.Left+mon.Width {
			return mon
		}
	}
	for _, mon := range monitors {
		if mon.IsPrimary {
			return mon
		}
	}
	if len(monitors) > 0 {
		return monitors[0]
	}
	return MonitorInfo{ID: 1, Name: "Primary Display", Width: 1920, Height: 1080, WorkWidth: 1920, WorkHeight: 1080, IsPrimary: true, DpiScale: 1.0}
}

// getMyWindowHwnd finds and caches the HWND for Vinta when Wails native handle lookup is unavailable.
func getMyWindowHwnd() uintptr {
	cachedHwndMu.Lock()
	if cachedWindowHwnd != 0 {
		if ret, _, _ := procIsWindow.Call(cachedWindowHwnd); ret != 0 {
			h := cachedWindowHwnd
			cachedHwndMu.Unlock()
			return h
		}
		cachedWindowHwnd = 0
	}
	cachedHwndMu.Unlock()

	myPid := uint32(os.Getpid())
	titlePtr, _ := syscall.UTF16PtrFromString("Vinta")
	if hwnd, _, _ := procFindWindow.Call(0, uintptr(unsafe.Pointer(titlePtr))); hwnd != 0 && winPID(hwnd) == myPid {
		cachedHwndMu.Lock()
		cachedWindowHwnd = hwnd
		cachedHwndMu.Unlock()
		return hwnd
	}

	desktop, _, _ := procGetDesktopWindow.Call()
	for child, _, _ := procGetWindow.Call(desktop, GW_CHILD); child != 0; child, _, _ = procGetWindow.Call(child, GW_HWNDNEXT) {
		if winPID(child) == myPid && winTitle(child) == "Vinta" {
			cachedHwndMu.Lock()
			cachedWindowHwnd = child
			cachedHwndMu.Unlock()
			return child
		}
	}
	return 0
}

func (a *App) getHwnd() uintptr {
	if a.window != nil {
		if h := uintptr(a.window.NativeWindow()); h != 0 {
			return h
		}
	}
	return getMyWindowHwnd()
}

func getMonitorDpiScale(hMonitor uintptr) float64 {
	if hMonitor != 0 && procGetDpiForMonitor.Find() == nil {
		var dpiX, dpiY uint32
		// MDT_EFFECTIVE_DPI = 0
		ret, _, _ := procGetDpiForMonitor.Call(hMonitor, 0, uintptr(unsafe.Pointer(&dpiX)), uintptr(unsafe.Pointer(&dpiY)))
		if ret == 0 && dpiX > 0 {
			return float64(dpiX) / 96.0
		}
	}
	return 1.0
}

func getEnumMonitorsCallback() uintptr {
	cbEnumMonitorsOnce.Do(func() {
		cbEnumMonitorsPtr = syscall.NewCallback(func(hMonitor, _, _, _ uintptr) uintptr {
			var mi monitorInfoW
			mi.CbSize = uint32(unsafe.Sizeof(mi))
			if ret, _, _ := procGetMonitorInfoW.Call(hMonitor, uintptr(unsafe.Pointer(&mi))); ret != 0 {
				enumMonitorsID++
				w := int(mi.RcMonitor.Right - mi.RcMonitor.Left)
				h := int(mi.RcMonitor.Bottom - mi.RcMonitor.Top)
				ww := int(mi.RcWork.Right - mi.RcWork.Left)
				wh := int(mi.RcWork.Bottom - mi.RcWork.Top)
				enumMonitorsList = append(enumMonitorsList, MonitorInfo{
					ID: enumMonitorsID, Name: fmt.Sprintf("Display %d", enumMonitorsID),
					Left: int(mi.RcMonitor.Left), Top: int(mi.RcMonitor.Top),
					Width: w, Height: h,
					WorkLeft: int(mi.RcWork.Left), WorkTop: int(mi.RcWork.Top),
					WorkWidth: ww, WorkHeight: wh,
					IsPrimary: (mi.DwFlags & 1) != 0, IsPortrait: h > w,
					DpiScale: getMonitorDpiScale(hMonitor),
				})
			}
			return 1
		})
	})
	return cbEnumMonitorsPtr
}

// setupForegroundEventHook watches foreground changes via WinEventHook and a 150ms ticker
// to manage topmost Z-order, Snipping Tool subordination, and fullscreen relocation.
