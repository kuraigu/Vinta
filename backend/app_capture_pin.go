// Package backend provides always-on-top pinned screenshot reference cards.
package backend

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image/png"
	goruntime "runtime"
	"strings"
	"syscall"
	"unsafe"
)

type pinnedCaptureData struct {
	dibBytes []byte
	width    int32
	height   int32
}


func pinCaptureWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch msg {
	case capWmNcHitTest:
		return capHtCaption
	case wmCloseMsg, capWmRButtonUp, capWmLButtonDblClk:
		_, _, _ = procDestroyWindow.Call(hwnd)
		return 0
	case capWmKeyDown:
		if wParam == capVkEscape {
			_, _, _ = procDestroyWindow.Call(hwnd)
		}
		return 0
	case wmDestroyMsg:
		pinWinMu.Lock()
		delete(pinWindows, hwnd)
		pinWinMu.Unlock()
		_, _, _ = procPostQuitMessage.Call(0)
		return 0
	case capWmPaint:
		pinWinMu.Lock()
		data := pinWindows[hwnd]
		pinWinMu.Unlock()
		var ps capPaintStruct
		hdc, _, _ := capProcBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		if hdc != 0 && data != nil && len(data.dibBytes) > 0 {
			var bmi capBitmapInfo
			bmi.BmiHeader.BiSize = uint32(unsafe.Sizeof(capBitmapInfoHeader{}))
			bmi.BmiHeader.BiWidth = data.width
			bmi.BmiHeader.BiHeight = -data.height
			bmi.BmiHeader.BiPlanes = 1
			bmi.BmiHeader.BiBitCount = 32
			dstW := ps.RcPaint.Right - ps.RcPaint.Left
			dstH := ps.RcPaint.Bottom - ps.RcPaint.Top
			if dstW <= 0 {
				dstW = data.width
			}
			if dstH <= 0 {
				dstH = data.height
			}
			_, _, _ = capProcSetStretchBltMode.Call(hdc, capHalftone)
			_, _, _ = capProcStretchDIBits.Call(
				hdc,
				0, 0, uintptr(dstW), uintptr(dstH),
				0, 0, uintptr(data.width), uintptr(data.height),
				uintptr(unsafe.Pointer(&data.dibBytes[0])),
				uintptr(unsafe.Pointer(&bmi)),
				capDibRGBColors,
				capSrcCopy,
			)
		}
		_, _, _ = capProcEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	}
	ret, _, _ := procDefWindowProc.Call(hwnd, msg, wParam, lParam)
	return ret
}

// PinCapturedScreenshot opens an always-on-top draggable reference window for the captured image.
func (a *App) PinCapturedScreenshot(dataURL string) error {
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(dataURL, prefix) {
		return fmt.Errorf("unsupported screenshot format")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(dataURL, prefix))
	if err != nil {
		return err
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return err
	}

	bounds := img.Bounds()
	w := bounds.Dx()
	h := bounds.Dy()
	if w <= 0 || h <= 0 {
		return fmt.Errorf("invalid image dimensions")
	}

	bgra := make([]byte, w*h*4)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r32, g32, b32, a32 := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			off := (y*w + x) * 4
			bgra[off] = uint8(b32 >> 8)
			bgra[off+1] = uint8(g32 >> 8)
			bgra[off+2] = uint8(r32 >> 8)
			bgra[off+3] = uint8(a32 >> 8)
		}
	}

	// Scale down huge captures so the floating reference card fits comfortably on screen.
	winW, winH := w, h
	maxDim := 460
	if winW > maxDim || winH > maxDim {
		if winW >= winH {
			winH = max(48, winH*maxDim/winW)
			winW = maxDim
		} else {
			winW = max(48, winW*maxDim/winH)
			winH = maxDim
		}
	}

	go func() {
		goruntime.LockOSThread()
		defer goruntime.UnlockOSThread()

		hInst, _, _ := procGetModuleHandleW.Call(0)
		hArrow, _, _ := procLoadCursorW.Call(0, capIdcArrow)
		pinClassOnce.Do(func() {
			type wndClassExW struct {
				cbSize        uint32
				style         uint32
				lpfnWndProc   uintptr
				cbClsExtra    int32
				cbWndExtra    int32
				hInstance     uintptr
				hIcon         uintptr
				hCursor       uintptr
				hbrBackground uintptr
				lpszMenuName  *uint16
				lpszClassName *uint16
				hIconSm       uintptr
			}
			wc := wndClassExW{
				cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
				style:         0x0008, // CS_DBLCLKS
				lpfnWndProc:   syscall.NewCallback(pinCaptureWndProc),
				hInstance:     hInst,
				hCursor:       hArrow,
				lpszClassName: pinClassName,
			}
			_, _, _ = procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
		})

		hwnd, _, _ := procCreateWindowEx.Call(
			capWsExTopmost|capWsExToolWindow,
			uintptr(unsafe.Pointer(pinClassName)),
			0,
			capWsPopup|capWsVisible,
			80, 80, uintptr(winW), uintptr(winH),
			0, 0, hInst, 0,
		)
		if hwnd == 0 {
			return
		}

		pinWinMu.Lock()
		pinWindows[hwnd] = &pinnedCaptureData{
			dibBytes: bgra,
			width:    int32(w),
			height:   int32(h),
		}
		pinWinMu.Unlock()

		_, _, _ = capProcInvalidateRect.Call(hwnd, 0, 1)

		type msgStruct struct {
			hwnd    uintptr
			message uint32
			wParam  uintptr
			lParam  uintptr
			time    uint32
			pt      struct{ x, y int32 }
		}
		var m msgStruct
		for {
			ret, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(ret) <= 0 {
				break
			}
			_, _, _ = procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
			_, _, _ = procDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
		}
	}()

	return nil
}

