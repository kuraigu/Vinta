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

	"github.com/wailsapp/wails/v3/pkg/application"
)

type pinnedCaptureData struct {
	dibBytes []byte
	width    int32
	height   int32
}

const (
	pinCloseBtnSize   int32 = 24
	pinCloseBtnMargin int32 = 8
)

func pinCloseBtnRect(clientW int32) capRect {
	right := clientW - pinCloseBtnMargin
	left := right - pinCloseBtnSize
	if left < 4 {
		left = 4
		right = left + pinCloseBtnSize
	}
	return capRect{
		Left:   left,
		Top:    pinCloseBtnMargin,
		Right:  right,
		Bottom: pinCloseBtnMargin + pinCloseBtnSize,
	}
}

func pointInCapRect(x, y int32, r capRect) bool {
	return x >= r.Left && x < r.Right && y >= r.Top && y < r.Bottom
}

func drawPinCloseButton(hdc uintptr, clientW int32) {
	r := pinCloseBtnRect(clientW)
	bgBrush, _, _ := capProcCreateSolidBrush.Call(0x001E1E1E)
	if bgBrush != 0 {
		_, _, _ = capProcFillRect.Call(hdc, uintptr(unsafe.Pointer(&r)), bgBrush)
		_, _, _ = procDeleteObject.Call(bgBrush)
	}
	borderBrush, _, _ := capProcCreateSolidBrush.Call(0x00666666)
	if borderBrush != 0 {
		_, _, _ = capProcFrameRect.Call(hdc, uintptr(unsafe.Pointer(&r)), borderBrush)
		_, _, _ = procDeleteObject.Call(borderBrush)
	}
	pen, _, _ := capProcCreatePen.Call(0, 2, 0x00FFFFFF)
	if pen != 0 {
		oldPen, _, _ := procSelectObject.Call(hdc, pen)
		pad := int32(7)
		_, _, _ = capProcMoveToEx.Call(hdc, uintptr(r.Left+pad), uintptr(r.Top+pad), 0)
		_, _, _ = capProcLineTo.Call(hdc, uintptr(r.Right-pad), uintptr(r.Bottom-pad))
		_, _, _ = capProcMoveToEx.Call(hdc, uintptr(r.Right-pad), uintptr(r.Top+pad), 0)
		_, _, _ = capProcLineTo.Call(hdc, uintptr(r.Left+pad), uintptr(r.Bottom-pad))
		_, _, _ = procSelectObject.Call(hdc, oldPen)
		_, _, _ = procDeleteObject.Call(pen)
	}
}

func pinCaptureWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch msg {
	case capWmNcHitTest:
		var clientRect capRect
		_, _, _ = capProcGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&clientRect)))
		pt := struct{ x, y int32 }{
			x: int32(int16(lParam & 0xFFFF)),
			y: int32(int16((lParam >> 16) & 0xFFFF)),
		}
		_, _, _ = procScreenToClient.Call(hwnd, uintptr(unsafe.Pointer(&pt)))
		if pointInCapRect(pt.x, pt.y, pinCloseBtnRect(clientRect.Right-clientRect.Left)) {
			return capHtClient
		}
		return capHtCaption
	case capWmLButtonUp:
		var clientRect capRect
		_, _, _ = capProcGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&clientRect)))
		x := int32(int16(lParam & 0xFFFF))
		y := int32(int16((lParam >> 16) & 0xFFFF))
		if pointInCapRect(x, y, pinCloseBtnRect(clientRect.Right-clientRect.Left)) {
			_, _, _ = procDestroyWindow.Call(hwnd)
			return 0
		}
		return 0
	case wmCloseMsg, capWmRButtonUp, capWmNcRButtonUp, capWmLButtonDblClk, capWmNcLButtonDblClk:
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
		captureID := pinIDByHwnd[hwnd]
		if captureID != "" {
			delete(pinIDByHwnd, hwnd)
			if pinWindowsByID[captureID] == hwnd {
				delete(pinWindowsByID, captureID)
			}
		}
		pinWinMu.Unlock()
		if captureID != "" {
			if app := application.Get(); app != nil {
				app.Event.Emit("capture:pin-closed", map[string]string{"id": captureID})
			}
		}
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
			drawPinCloseButton(hdc, dstW)
		}
		_, _, _ = capProcEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	}
	ret, _, _ := procDefWindowProc.Call(hwnd, msg, wParam, lParam)
	return ret
}

// PinCapturedScreenshot opens an always-on-top draggable reference window for the captured image.
func (a *App) PinCapturedScreenshot(id string, dataURL string) error {
	captureID := strings.TrimSpace(id)
	if captureID != "" {
		pinWinMu.Lock()
		_, alreadyPinned := pinWindowsByID[captureID]
		pinWinMu.Unlock()
		if alreadyPinned {
			return nil
		}
	}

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

	createdCh := make(chan error, 1)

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
			createdCh <- fmt.Errorf("failed to create pinned capture window")
			return
		}

		pinWinMu.Lock()
		pinWindows[hwnd] = &pinnedCaptureData{
			dibBytes: bgra,
			width:    int32(w),
			height:   int32(h),
		}
		if captureID != "" {
			pinWindowsByID[captureID] = hwnd
			pinIDByHwnd[hwnd] = captureID
		}
		pinWinMu.Unlock()
		createdCh <- nil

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

	return <-createdCh
}

// UnpinCapturedScreenshot closes the always-on-top reference window tracked for the given capture ID.
func (a *App) UnpinCapturedScreenshot(id string) error {
	captureID := strings.TrimSpace(id)
	if captureID == "" {
		return nil
	}
	pinWinMu.Lock()
	hwnd, ok := pinWindowsByID[captureID]
	pinWinMu.Unlock()
	if !ok || hwnd == 0 {
		return nil
	}
	_, _, _ = procPostMessageW.Call(hwnd, wmCloseMsg, 0, 0)
	return nil
}

// IsCapturePinned reports whether a capture ID currently has an open pinned reference window.
func (a *App) IsCapturePinned(id string) bool {
	captureID := strings.TrimSpace(id)
	if captureID == "" {
		return false
	}
	pinWinMu.Lock()
	_, ok := pinWindowsByID[captureID]
	pinWinMu.Unlock()
	return ok
}
