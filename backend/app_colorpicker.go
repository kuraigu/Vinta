// Package backend provides a native Win32 screen eyedropper for the built-in color picker utility.
package backend

import (
	"fmt"
	goruntime "runtime"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

type colorPickSession struct {
	dibBytes []byte
	width    int32
	height   int32
	originX  int32
	originY  int32
	curX     int32
	curY     int32
	hasCur   bool
	picked   string
	done     chan string
}

var (
	colorPickClassOnce sync.Once
	colorPickClassName = windows.StringToUTF16Ptr("VintaColorPickClass")
	colorPickMu        sync.Mutex
	activeColorPick    *colorPickSession
)

func sampleBGRAPixel(session *colorPickSession, clientX, clientY int32) (r, g, b uint8, ok bool) {
	if session == nil || len(session.dibBytes) == 0 {
		return 0, 0, 0, false
	}
	if clientX < 0 || clientY < 0 || clientX >= session.width || clientY >= session.height {
		return 0, 0, 0, false
	}
	off := (int(clientY)*int(session.width) + int(clientX)) * 4
	if off+3 >= len(session.dibBytes) {
		return 0, 0, 0, false
	}
	return session.dibBytes[off+2], session.dibBytes[off+1], session.dibBytes[off], true
}

func drawColorPickPreview(hdc uintptr, s *colorPickSession) {
	if !s.hasCur {
		return
	}
	r, g, b, ok := sampleBGRAPixel(s, s.curX, s.curY)
	if !ok {
		return
	}

	// 9x9 zoomed pixel loupe (12px per sampled pixel = 108x108px) plus a bottom color bar.
	const gridCells int32 = 9
	const halfCells int32 = 4
	const cellSize int32 = 12
	const loupeSize int32 = gridCells * cellSize
	const barHeight int32 = 22
	const offset int32 = 18

	left := s.curX + offset
	top := s.curY + offset
	if left+loupeSize+6 > s.width {
		left = s.curX - offset - loupeSize
	}
	if top+loupeSize+barHeight+6 > s.height {
		top = s.curY - offset - loupeSize - barHeight
	}
	if left < 4 {
		left = 4
	}
	if top < 4 {
		top = 4
	}

	outer := capRect{
		Left:   left - 2,
		Top:    top - 2,
		Right:  left + loupeSize + 2,
		Bottom: top + loupeSize + barHeight + 2,
	}
	bgBrush, _, _ := capProcCreateSolidBrush.Call(0x00181818)
	if bgBrush != 0 {
		_, _, _ = capProcFillRect.Call(hdc, uintptr(unsafe.Pointer(&outer)), bgBrush)
		_, _, _ = procDeleteObject.Call(bgBrush)
	}

	// Paint zoomed 9x9 pixel cells around cursor.
	for dy := -halfCells; dy <= halfCells; dy++ {
		for dx := -halfCells; dx <= halfCells; dx++ {
			pr, pg, pb, valid := sampleBGRAPixel(s, s.curX+dx, s.curY+dy)
			if !valid {
				continue
			}
			cellRect := capRect{
				Left:   left + (dx+halfCells)*cellSize,
				Top:    top + (dy+halfCells)*cellSize,
				Right:  left + (dx+halfCells+1)*cellSize,
				Bottom: top + (dy+halfCells+1)*cellSize,
			}
			cRef := uintptr(uint32(pr) | (uint32(pg) << 8) | (uint32(pb) << 16))
			cellBrush, _, _ := capProcCreateSolidBrush.Call(cRef)
			if cellBrush != 0 {
				_, _, _ = capProcFillRect.Call(hdc, uintptr(unsafe.Pointer(&cellRect)), cellBrush)
				_, _, _ = procDeleteObject.Call(cellBrush)
			}
		}
	}

	// Paint bottom solid swatch bar showing the exact picked color.
	barRect := capRect{
		Left:   left,
		Top:    top + loupeSize,
		Right:  left + loupeSize,
		Bottom: top + loupeSize + barHeight,
	}
	colorRef := uintptr(uint32(r) | (uint32(g) << 8) | (uint32(b) << 16))
	swatchBrush, _, _ := capProcCreateSolidBrush.Call(colorRef)
	if swatchBrush != 0 {
		_, _, _ = capProcFillRect.Call(hdc, uintptr(unsafe.Pointer(&barRect)), swatchBrush)
		_, _, _ = procDeleteObject.Call(swatchBrush)
	}

	// Draw center target pixel reticle (high contrast black + white double frame).
	centerRect := capRect{
		Left:   left + halfCells*cellSize,
		Top:    top + halfCells*cellSize,
		Right:  left + (halfCells+1)*cellSize,
		Bottom: top + (halfCells+1)*cellSize,
	}
	darkFrame, _, _ := capProcCreateSolidBrush.Call(0x00000000)
	if darkFrame != 0 {
		_, _, _ = capProcFrameRect.Call(hdc, uintptr(unsafe.Pointer(&centerRect)), darkFrame)
		_, _, _ = procDeleteObject.Call(darkFrame)
	}
	innerCenter := capRect{
		Left:   centerRect.Left + 1,
		Top:    centerRect.Top + 1,
		Right:  centerRect.Right - 1,
		Bottom: centerRect.Bottom - 1,
	}
	whiteFrame, _, _ := capProcCreateSolidBrush.Call(0x00FFFFFF)
	if whiteFrame != 0 {
		_, _, _ = capProcFrameRect.Call(hdc, uintptr(unsafe.Pointer(&innerCenter)), whiteFrame)
		_, _, _ = capProcFrameRect.Call(hdc, uintptr(unsafe.Pointer(&outer)), whiteFrame)
		_, _, _ = procDeleteObject.Call(whiteFrame)
	}
}

func colorPickWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	colorPickMu.Lock()
	s := activeColorPick
	colorPickMu.Unlock()

	switch msg {
	case capWmMouseMove:
		if s != nil {
			s.curX = int32(int16(lParam & 0xFFFF))
			s.curY = int32(int16((lParam >> 16) & 0xFFFF))
			s.hasCur = true
			_, _, _ = capProcInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	case capWmLButtonDown:
		if s != nil {
			x := int32(int16(lParam & 0xFFFF))
			y := int32(int16((lParam >> 16) & 0xFFFF))
			if r, g, b, ok := sampleBGRAPixel(s, x, y); ok {
				s.picked = fmt.Sprintf("#%02X%02X%02X", r, g, b)
			}
		}
		_, _, _ = procDestroyWindow.Call(hwnd)
		return 0
	case capWmRButtonUp, wmCloseMsg:
		_, _, _ = procDestroyWindow.Call(hwnd)
		return 0
	case capWmKeyDown:
		if wParam == capVkEscape {
			_, _, _ = procDestroyWindow.Call(hwnd)
		}
		return 0
	case wmDestroyMsg:
		_, _, _ = procPostQuitMessage.Call(0)
		return 0
	case capWmPaint:
		var ps capPaintStruct
		hdc, _, _ := capProcBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		if hdc != 0 && s != nil && len(s.dibBytes) > 0 {
			var bmi capBitmapInfo
			bmi.BmiHeader.BiSize = uint32(unsafe.Sizeof(capBitmapInfoHeader{}))
			bmi.BmiHeader.BiWidth = s.width
			bmi.BmiHeader.BiHeight = -s.height
			bmi.BmiHeader.BiPlanes = 1
			bmi.BmiHeader.BiBitCount = 32
			_, _, _ = capProcStretchDIBits.Call(
				hdc,
				0, 0, uintptr(s.width), uintptr(s.height),
				0, 0, uintptr(s.width), uintptr(s.height),
				uintptr(unsafe.Pointer(&s.dibBytes[0])),
				uintptr(unsafe.Pointer(&bmi)),
				capDibRGBColors,
				capSrcCopy,
			)
			drawColorPickPreview(hdc, s)
		}
		_, _, _ = capProcEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	}
	ret, _, _ := procDefWindowProc.Call(hwnd, msg, wParam, lParam)
	return ret
}

// PickScreenColor opens a fullscreen crosshair overlay to sample a single pixel from anywhere on screen.
// Returns an uppercase #RRGGBB hex string, or an empty string if cancelled with Esc or right-click.
func (a *App) PickScreenColor() (string, error) {
	vx, _, _ := capProcGetSystemMetrics.Call(capSmXVirtualScreen)
	vy, _, _ := capProcGetSystemMetrics.Call(capSmYVirtualScreen)
	vw, _, _ := capProcGetSystemMetrics.Call(capSmCxVirtualScreen)
	vh, _, _ := capProcGetSystemMetrics.Call(capSmCyVirtualScreen)

	originX := int(int32(vx))
	originY := int(int32(vy))
	width := int(int32(vw))
	height := int(int32(vh))
	if width <= 0 || height <= 0 {
		return "", fmt.Errorf("invalid virtual screen dimensions")
	}

	bgra, err := captureScreenRectToBGRA(originX, originY, width, height)
	if err != nil {
		return "", err
	}

	session := &colorPickSession{
		dibBytes: bgra,
		width:    int32(width),
		height:   int32(height),
		originX:  int32(originX),
		originY:  int32(originY),
		done:     make(chan string, 1),
	}

	colorPickMu.Lock()
	if activeColorPick != nil {
		colorPickMu.Unlock()
		return "", fmt.Errorf("color picker session already active")
	}
	activeColorPick = session
	colorPickMu.Unlock()

	go func() {
		goruntime.LockOSThread()
		defer goruntime.UnlockOSThread()
		defer func() {
			colorPickMu.Lock()
			if activeColorPick == session {
				activeColorPick = nil
			}
			colorPickMu.Unlock()
			session.done <- session.picked
		}()

		hInst, _, _ := procGetModuleHandleW.Call(0)
		hCross, _, _ := procLoadCursorW.Call(0, capIdcCross)
		colorPickClassOnce.Do(func() {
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
				lpfnWndProc:   syscall.NewCallback(colorPickWndProc),
				hInstance:     hInst,
				hCursor:       hCross,
				lpszClassName: colorPickClassName,
			}
			_, _, _ = procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
		})

		hwnd, _, _ := procCreateWindowEx.Call(
			capWsExTopmost|capWsExToolWindow,
			uintptr(unsafe.Pointer(colorPickClassName)),
			0,
			capWsPopup|capWsVisible,
			uintptr(int32(originX)),
			uintptr(int32(originY)),
			uintptr(width),
			uintptr(height),
			0, 0, hInst, 0,
		)
		if hwnd == 0 {
			return
		}
		_, _, _ = capProcSetFocus.Call(hwnd)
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

	return <-session.done, nil
}
