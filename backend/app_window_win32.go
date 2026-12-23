// Package backend provides Win32 window inspection and process-lookup helpers.
package backend

import (
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

func winClass(hwnd uintptr) string {
	if hwnd == 0 {
		return ""
	}
	var buf [256]uint16
	n, _, _ := procGetClassName.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), 256)
	if n == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:n])
}

func winTitle(hwnd uintptr) string {
	if hwnd == 0 {
		return ""
	}
	var buf [256]uint16
	n, _, _ := procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), 256)
	if n == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:n])
}

func winPID(hwnd uintptr) uint32 {
	var pid uint32
	if hwnd != 0 {
		_, _, _ = procGetWindowThreadProcessID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	}
	return pid
}

func winStyle(hwnd uintptr) (style, exStyle uint32) {
	gwlStyle, gwlExStyle := int32(GWL_STYLE), int32(GWL_EXSTYLE)
	s, _, _ := procGetWindowLong.Call(hwnd, uintptr(gwlStyle))
	ex, _, _ := procGetWindowLong.Call(hwnd, uintptr(gwlExStyle))
	return uint32(s), uint32(ex)
}

func getProcessFullPath(pid uint32) string {
	if pid == 0 {
		return ""
	}
	hProc, _, _ := procOpenProcess.Call(0x1000, 0, uintptr(pid))
	if hProc == 0 {
		hProc, _, _ = procOpenProcess.Call(0x0400, 0, uintptr(pid))
	}
	if hProc == 0 {
		return ""
	}
	var buf [1024]uint16
	size := uint32(len(buf))
	res, _, _ := procQueryFullProcessImageName.Call(hProc, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if res == 0 {
		size = uint32(len(buf))
		res, _, _ = procQueryFullProcessImageName.Call(hProc, 1, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	}
	_, _, _ = procCloseHandle.Call(hProc)
	if res == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:size])
}

func getProcessExe(pid uint32) string {
	if pid == 0 {
		return ""
	}
	pidExeCacheMu.RLock()
	if time.Since(pidExeLastClear) < 30*time.Second {
		if exe, ok := pidExeCache[pid]; ok {
			pidExeCacheMu.RUnlock()
			return exe
		}
	}
	pidExeCacheMu.RUnlock()

	fullPath := getProcessFullPath(pid)
	if fullPath == "" {
		return ""
	}

	baseName := strings.ToLower(filepath.Base(fullPath))
	pidExeCacheMu.Lock()
	if time.Since(pidExeLastClear) >= 30*time.Second || len(pidExeCache) > 256 {
		clear(pidExeCache)
		pidExeLastClear = time.Now()
	}
	pidExeCache[pid] = baseName
	pidExeCacheMu.Unlock()
	return baseName
}

func rectCoversBounds(rc rect32, left, top, right, bottom int) bool {
	return int(rc.Left) <= left+4 && int(rc.Top) <= top+4 &&
		int(rc.Right) >= right-4 && int(rc.Bottom) >= bottom-4
}

// isFullscreenStyle returns false for standard maximized windows that still have a titlebar.
func isFullscreenStyle(style uint32) bool {
	if (style&WS_CAPTION == WS_CAPTION) && (style&WS_MAXIMIZE != 0) {
		return false
	}
	return (style&(WS_CAPTION|WS_THICKFRAME)) == 0 || (style&WS_POPUP) != 0
}

