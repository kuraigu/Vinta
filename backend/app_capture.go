// Package backend provides DPI-aware native screen capture, pinned reference cards, and recording state.
package backend

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows"
)

var (
	capProcGetDC             = user32.NewProc("GetDC")
	capProcReleaseDC         = user32.NewProc("ReleaseDC")
	capProcMonitorFromPoint  = user32.NewProc("MonitorFromPoint")
	capProcGetSystemMetrics  = user32.NewProc("GetSystemMetrics")
	capProcBeginPaint        = user32.NewProc("BeginPaint")
	capProcEndPaint          = user32.NewProc("EndPaint")
	capProcInvalidateRect    = user32.NewProc("InvalidateRect")
	capProcSetCapture        = user32.NewProc("SetCapture")
	capProcReleaseCapture    = user32.NewProc("ReleaseCapture")
	capProcBitBlt            = gdi32.NewProc("BitBlt")
	capProcStretchDIBits     = gdi32.NewProc("StretchDIBits")
	capProcSetStretchBltMode = gdi32.NewProc("SetStretchBltMode")
	capProcCreateSolidBrush  = gdi32.NewProc("CreateSolidBrush")
	capProcFillRect          = user32.NewProc("FillRect")
	capProcFrameRect         = user32.NewProc("FrameRect")
	capProcCreatePen         = gdi32.NewProc("CreatePen")
	capProcGetStockObject    = gdi32.NewProc("GetStockObject")
	capProcSetFocus          = user32.NewProc("SetFocus")
	capProcDwmFlush          = syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmFlush")
)

const (
	capSrcCopy             = 0x00CC0020
	capCaptureBlt          = 0x40000000
	capSmXVirtualScreen    = 76
	capSmYVirtualScreen    = 77
	capSmCxVirtualScreen   = 78
	capSmCyVirtualScreen   = 79
	capMonitorDefaultToCur = 2
	capHalftone            = 4
	capDibRGBColors        = 0
	capIdcCross            = 32515
	capIdcArrow            = 32512
	capWsPopup             = 0x80000000
	capWsVisible           = 0x10000000
	capWsExTopmost         = 0x00000008
	capWsExToolWindow      = 0x00000080
	capWmPaint             = 0x000F
	capWmLButtonDown       = 0x0201
	capWmLButtonUp         = 0x0202
	capWmMouseMove         = 0x0200
	capWmRButtonUp         = 0x0205
	capWmKeyDown           = 0x0100
	capWmNcHitTest         = 0x0084
	capWmLButtonDblClk     = 0x0203
	capHtCaption           = 2
	capVkEscape            = 0x1B
	capNullBrush           = 5
)

// CaptureResult holds an in-memory PNG screenshot preview and its pixel dimensions.
type CaptureResult struct {
	ID         string `json:"id"`
	DataURL    string `json:"dataUrl"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	CapturedAt int64  `json:"capturedAt"`
}

// RecordingState describes the active island recording indicator state.
type RecordingState struct {
	Active         bool   `json:"active"`
	Paused         bool   `json:"paused"`
	Muted          bool   `json:"muted"`
	ElapsedSeconds int    `json:"elapsedSeconds"`
	Source         string `json:"source"`
}

type capBitmapInfoHeader struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

type capBitmapInfo struct {
	BmiHeader capBitmapInfoHeader
	BmiColors [1]uint32
}

type capRect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

type capMonitorInfo struct {
	CbSize    uint32
	RcMonitor capRect
	RcWork    capRect
	DwFlags   uint32
}

type capPaintStruct struct {
	Hdc         uintptr
	FErase      int32
	RcPaint     capRect
	FRestore    int32
	FIncUpdate  int32
	RgbReserved [32]byte
}

var (
	recMu     sync.Mutex
	recState  RecordingState
	recStopCh chan struct{}

	pinClassOnce sync.Once
	pinClassName = windows.StringToUTF16Ptr("VintaPinnedCaptureClass")
	pinWinMu     sync.Mutex
	pinWindows   = make(map[uintptr]*pinnedCaptureData)

	regionClassOnce sync.Once
	regionClassName = windows.StringToUTF16Ptr("VintaRegionSnipClass")
)

type pinnedCaptureData struct {
	dibBytes []byte
	width    int32
	height   int32
}

func captureScreenRectToBGRA(x, y, w, h int) ([]byte, error) {
	if w <= 0 || h <= 0 {
		return nil, fmt.Errorf("invalid capture dimensions")
	}
	hdcScreen, _, _ := capProcGetDC.Call(0)
	if hdcScreen == 0 {
		return nil, fmt.Errorf("GetDC failed")
	}
	defer func() {
		_, _, _ = capProcReleaseDC.Call(0, hdcScreen)
	}()

	hdcMem, _, _ := procCreateCompatibleDC.Call(hdcScreen)
	if hdcMem == 0 {
		return nil, fmt.Errorf("CreateCompatibleDC failed")
	}
	defer func() {
		_, _, _ = procDeleteDC.Call(hdcMem)
	}()

	var bmi capBitmapInfo
	bmi.BmiHeader.BiSize = uint32(unsafe.Sizeof(capBitmapInfoHeader{}))
	bmi.BmiHeader.BiWidth = int32(w)
	bmi.BmiHeader.BiHeight = -int32(h) // top-down DIB
	bmi.BmiHeader.BiPlanes = 1
	bmi.BmiHeader.BiBitCount = 32
	bmi.BmiHeader.BiCompression = 0

	var bitsPtr unsafe.Pointer
	hBitmap, _, _ := procCreateDIBSection.Call(
		hdcMem,
		uintptr(unsafe.Pointer(&bmi)),
		capDibRGBColors,
		uintptr(unsafe.Pointer(&bitsPtr)),
		0,
		0,
	)
	if hBitmap == 0 || bitsPtr == nil {
		return nil, fmt.Errorf("CreateDIBSection failed")
	}
	defer func() {
		_, _, _ = procDeleteObject.Call(hBitmap)
	}()

	oldObj, _, _ := procSelectObject.Call(hdcMem, hBitmap)
	defer func() {
		_, _, _ = procSelectObject.Call(hdcMem, oldObj)
	}()

	ret, _, _ := capProcBitBlt.Call(
		hdcMem,
		0, 0, uintptr(w), uintptr(h),
		hdcScreen,
		uintptr(x), uintptr(y),
		capSrcCopy|capCaptureBlt,
	)
	if ret == 0 {
		return nil, fmt.Errorf("BitBlt failed")
	}

	byteLen := w * h * 4
	raw := unsafe.Slice((*byte)(bitsPtr), byteLen)
	out := make([]byte, byteLen)
	copy(out, raw)
	return out, nil
}

func bgraToPNGDataURL(bgra []byte, w, h int) (string, error) {
	if w <= 0 || h <= 0 || len(bgra) < w*h*4 {
		return "", fmt.Errorf("invalid pixel buffer")
	}
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h; i++ {
		off := i * 4
		img.Pix[off] = bgra[off+2]   // R
		img.Pix[off+1] = bgra[off+1] // G
		img.Pix[off+2] = bgra[off]   // B
		img.Pix[off+3] = 255         // Opaque desktop capture
	}
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&buf, img); err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

func withIslandHiddenForCapture(a *App, fn func()) {
	wasVisible := false
	if a.window != nil && a.window.IsVisible() {
		wasVisible = true
		a.window.Hide()
		time.Sleep(140 * time.Millisecond)
		_, _, _ = capProcDwmFlush.Call()
	}
	fn()
	if wasVisible && a.window != nil {
		a.window.Show()
	}
}

// CaptureMonitorScreenshot captures the active monitor under the cursor and returns a PNG preview.
func (a *App) CaptureMonitorScreenshot() (*CaptureResult, error) {
	type pt struct{ x, y int32 }
	var cur pt
	_, _, _ = procGetCursorPos.Call(uintptr(unsafe.Pointer(&cur)))
	hMon, _, _ := capProcMonitorFromPoint.Call(
		uintptr(uint32(cur.x))|(uintptr(uint32(cur.y))<<32),
		capMonitorDefaultToCur,
	)

	var mi capMonitorInfo
	mi.CbSize = uint32(unsafe.Sizeof(mi))
	x, y, w, h := 0, 0, 0, 0
	if hMon != 0 {
		ret, _, _ := procGetMonitorInfoW.Call(hMon, uintptr(unsafe.Pointer(&mi)))
		if ret != 0 {
			x = int(mi.RcMonitor.Left)
			y = int(mi.RcMonitor.Top)
			w = int(mi.RcMonitor.Right - mi.RcMonitor.Left)
			h = int(mi.RcMonitor.Bottom - mi.RcMonitor.Top)
		}
	}
	if w <= 0 || h <= 0 {
		vx, _, _ := capProcGetSystemMetrics.Call(capSmXVirtualScreen)
		vy, _, _ := capProcGetSystemMetrics.Call(capSmYVirtualScreen)
		vw, _, _ := capProcGetSystemMetrics.Call(capSmCxVirtualScreen)
		vh, _, _ := capProcGetSystemMetrics.Call(capSmCyVirtualScreen)
		x, y, w, h = int(int32(vx)), int(int32(vy)), int(vw), int(vh)
	}

	var bgra []byte
	var capErr error
	withIslandHiddenForCapture(a, func() {
		bgra, capErr = captureScreenRectToBGRA(x, y, w, h)
	})
	if capErr != nil {
		return nil, capErr
	}

	dataURL, err := bgraToPNGDataURL(bgra, w, h)
	if err != nil {
		return nil, err
	}

	now := time.Now().UnixMilli()
	return &CaptureResult{
		ID:         fmt.Sprintf("cap-%d", now),
		DataURL:    dataURL,
		Width:      w,
		Height:     h,
		CapturedAt: now,
	}, nil
}

type regionSnipSession struct {
	vx, vy, vw, vh int
	bgra           []byte
	dragging       bool
	startX, startY int32
	curX, curY     int32
	accepted       bool
	cancelled      bool
	hwnd           uintptr
}

var (
	activeSnipMu      sync.Mutex
	activeSnipSession *regionSnipSession
)

func regionSnipWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	activeSnipMu.Lock()
	sess := activeSnipSession
	activeSnipMu.Unlock()
	if sess == nil {
		ret, _, _ := procDefWindowProc.Call(hwnd, msg, wParam, lParam)
		return ret
	}

	switch msg {
	case capWmLButtonDown:
		x := int32(int16(lParam & 0xFFFF))
		y := int32(int16((lParam >> 16) & 0xFFFF))
		sess.dragging = true
		sess.startX, sess.startY = x, y
		sess.curX, sess.curY = x, y
		_, _, _ = capProcSetCapture.Call(hwnd)
		_, _, _ = capProcInvalidateRect.Call(hwnd, 0, 0)
		return 0
	case capWmMouseMove:
		if sess.dragging {
			sess.curX = int32(int16(lParam & 0xFFFF))
			sess.curY = int32(int16((lParam >> 16) & 0xFFFF))
			_, _, _ = capProcInvalidateRect.Call(hwnd, 0, 0)
		}
		return 0
	case capWmLButtonUp:
		if sess.dragging {
			sess.dragging = false
			sess.curX = int32(int16(lParam & 0xFFFF))
			sess.curY = int32(int16((lParam >> 16) & 0xFFFF))
			_, _, _ = capProcReleaseCapture.Call()
			sess.accepted = true
			_, _, _ = procPostQuitMessage.Call(0)
		}
		return 0
	case capWmRButtonUp:
		sess.cancelled = true
		_, _, _ = capProcReleaseCapture.Call()
		_, _, _ = procPostQuitMessage.Call(0)
		return 0
	case capWmKeyDown:
		if wParam == capVkEscape {
			sess.cancelled = true
			_, _, _ = capProcReleaseCapture.Call()
			_, _, _ = procPostQuitMessage.Call(0)
		}
		return 0
	case capWmPaint:
		var ps capPaintStruct
		hdc, _, _ := capProcBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		if hdc != 0 && len(sess.bgra) > 0 {
			var bmi capBitmapInfo
			bmi.BmiHeader.BiSize = uint32(unsafe.Sizeof(capBitmapInfoHeader{}))
			bmi.BmiHeader.BiWidth = int32(sess.vw)
			bmi.BmiHeader.BiHeight = -int32(sess.vh)
			bmi.BmiHeader.BiPlanes = 1
			bmi.BmiHeader.BiBitCount = 32
			_, _, _ = capProcStretchDIBits.Call(
				hdc,
				0, 0, uintptr(sess.vw), uintptr(sess.vh),
				0, 0, uintptr(sess.vw), uintptr(sess.vh),
				uintptr(unsafe.Pointer(&sess.bgra[0])),
				uintptr(unsafe.Pointer(&bmi)),
				capDibRGBColors,
				capSrcCopy,
			)
			if sess.dragging {
				left := min(sess.startX, sess.curX)
				top := min(sess.startY, sess.curY)
				right := max(sess.startX, sess.curX)
				bottom := max(sess.startY, sess.curY)
				if right > left && bottom > top {
					outer := capRect{Left: left, Top: top, Right: right, Bottom: bottom}
					inner := capRect{Left: left + 1, Top: top + 1, Right: right - 1, Bottom: bottom - 1}
					darkBrush, _, _ := capProcCreateSolidBrush.Call(0x00101010)
					if darkBrush != 0 {
						_, _, _ = capProcFrameRect.Call(hdc, uintptr(unsafe.Pointer(&outer)), darkBrush)
						_, _, _ = procDeleteObject.Call(darkBrush)
					}
					whiteBrush, _, _ := capProcCreateSolidBrush.Call(0x00FFFFFF)
					if whiteBrush != 0 {
						_, _, _ = capProcFrameRect.Call(hdc, uintptr(unsafe.Pointer(&inner)), whiteBrush)
						_, _, _ = procDeleteObject.Call(whiteBrush)
					}
				}
			}
		}
		_, _, _ = capProcEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	}
	ret, _, _ := procDefWindowProc.Call(hwnd, msg, wParam, lParam)
	return ret
}

// CaptureRegionScreenshot opens a freeze-frame region selector and returns the cropped PNG preview.
func (a *App) CaptureRegionScreenshot() (*CaptureResult, error) {
	vxRaw, _, _ := capProcGetSystemMetrics.Call(capSmXVirtualScreen)
	vyRaw, _, _ := capProcGetSystemMetrics.Call(capSmYVirtualScreen)
	vwRaw, _, _ := capProcGetSystemMetrics.Call(capSmCxVirtualScreen)
	vhRaw, _, _ := capProcGetSystemMetrics.Call(capSmCyVirtualScreen)
	vx, vy, vw, vh := int(int32(vxRaw)), int(int32(vyRaw)), int(vwRaw), int(vhRaw)
	if vw <= 0 || vh <= 0 {
		return nil, fmt.Errorf("invalid virtual screen size")
	}

	var bgra []byte
	var capErr error
	wasVisible := false
	if a.window != nil && a.window.IsVisible() {
		wasVisible = true
		a.window.Hide()
		time.Sleep(140 * time.Millisecond)
		_, _, _ = capProcDwmFlush.Call()
	}
	bgra, capErr = captureScreenRectToBGRA(vx, vy, vw, vh)
	if capErr != nil {
		if wasVisible && a.window != nil {
			a.window.Show()
		}
		return nil, capErr
	}
	defer func() {
		if wasVisible && a.window != nil {
			a.window.Show()
		}
	}()

	sess := &regionSnipSession{
		vx:   vx,
		vy:   vy,
		vw:   vw,
		vh:   vh,
		bgra: bgra,
	}

	doneCh := make(chan struct{})
	go func() {
		defer close(doneCh)
		goruntime.LockOSThread()
		defer goruntime.UnlockOSThread()

		activeSnipMu.Lock()
		activeSnipSession = sess
		activeSnipMu.Unlock()
		defer func() {
			activeSnipMu.Lock()
			activeSnipSession = nil
			activeSnipMu.Unlock()
		}()

		hInst, _, _ := procGetModuleHandleW.Call(0)
		hCross, _, _ := procLoadCursorW.Call(0, capIdcCross)
		regionClassOnce.Do(func() {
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
				lpfnWndProc:   syscall.NewCallback(regionSnipWndProc),
				hInstance:     hInst,
				hCursor:       hCross,
				lpszClassName: regionClassName,
			}
			_, _, _ = procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
		})

		hwnd, _, _ := procCreateWindowEx.Call(
			capWsExTopmost|capWsExToolWindow,
			uintptr(unsafe.Pointer(regionClassName)),
			0,
			capWsPopup|capWsVisible,
			uintptr(vx), uintptr(vy), uintptr(vw), uintptr(vh),
			0, 0, hInst, 0,
		)
		if hwnd == 0 {
			sess.cancelled = true
			return
		}
		sess.hwnd = hwnd
		_, _, _ = procSetForegroundWindow.Call(hwnd)
		_, _, _ = capProcSetFocus.Call(hwnd)
		defer func() {
			_, _, _ = procDestroyWindow.Call(hwnd)
		}()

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

	<-doneCh

	if sess.cancelled || !sess.accepted {
		return nil, nil
	}

	left := max(0, int(min(sess.startX, sess.curX)))
	top := max(0, int(min(sess.startY, sess.curY)))
	right := min(vw, int(max(sess.startX, sess.curX)))
	bottom := min(vh, int(max(sess.startY, sess.curY)))
	cw := right - left
	ch := bottom - top
	if cw < 8 || ch < 8 {
		return nil, nil
	}

	cropped := make([]byte, cw*ch*4)
	srcStride := vw * 4
	dstStride := cw * 4
	for row := 0; row < ch; row++ {
		srcOff := (top+row)*srcStride + left*4
		dstOff := row * dstStride
		copy(cropped[dstOff:dstOff+dstStride], bgra[srcOff:srcOff+dstStride])
	}

	dataURL, err := bgraToPNGDataURL(cropped, cw, ch)
	if err != nil {
		return nil, err
	}

	now := time.Now().UnixMilli()
	return &CaptureResult{
		ID:         fmt.Sprintf("cap-%d", now),
		DataURL:    dataURL,
		Width:      cw,
		Height:     ch,
		CapturedAt: now,
	}, nil
}

// CopyCapturedScreenshot writes the captured PNG preview to the system clipboard.
func (a *App) CopyCapturedScreenshot(dataURL string) error {
	return a.CopyClipboardImage(dataURL)
}

func resolveCaptureSaveDir(customDir string) (string, error) {
	trimmed := strings.TrimSpace(customDir)
	if trimmed != "" {
		return filepath.Clean(trimmed), nil
	}
	homeDir, err := os.UserHomeDir()
	if err != nil || homeDir == "" {
		return "", fmt.Errorf("cannot locate user home directory")
	}
	return filepath.Join(homeDir, "Pictures", "Screenshots"), nil
}

// SaveCapturedScreenshot saves the PNG preview to customDir or %USERPROFILE%\Pictures\Screenshots.
func (a *App) SaveCapturedScreenshot(dataURL, customDir string) (string, error) {
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(dataURL, prefix) {
		return "", fmt.Errorf("unsupported screenshot format")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(dataURL, prefix))
	if err != nil {
		return "", err
	}
	dir, err := resolveCaptureSaveDir(customDir)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	filename := fmt.Sprintf("Vinta_%s.png", time.Now().Format("20060102_150405"))
	outPath := filepath.Join(dir, filename)
	if err := os.WriteFile(outPath, raw, 0o600); err != nil {
		return "", err
	}
	return outPath, nil
}

// OpenCapturedScreenshot saves (if needed) and opens the screenshot in the default Windows image viewer/editor.
func (a *App) OpenCapturedScreenshot(dataURL, existingPath, customDir string) error {
	targetPath := strings.TrimSpace(existingPath)
	if targetPath == "" {
		saved, err := a.SaveCapturedScreenshot(dataURL, customDir)
		if err != nil {
			return err
		}
		targetPath = saved
	}
	return exec.Command("cmd", "/c", "start", "", targetPath).Start()
}

// OpenScreenshotsFolder ensures the save folder exists and opens it in Explorer.
func (a *App) OpenScreenshotsFolder(customDir string) error {
	dir, err := resolveCaptureSaveDir(customDir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return exec.Command("explorer.exe", dir).Start()
}

// ChooseCaptureSaveFolder opens a folder picker for the screenshot save location.
func (a *App) ChooseCaptureSaveFolder() (string, error) {
	app := application.Get()
	if app == nil || app.Dialog == nil {
		return "", fmt.Errorf("dialog service unavailable")
	}
	paths, err := app.Dialog.OpenFile().
		SetTitle("Choose Screenshots Folder").
		CanChooseDirectories(true).
		CanChooseFiles(false).
		PromptForMultipleSelection()
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return filepath.Clean(paths[0]), nil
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

func emitRecordingState(state RecordingState) {
	if app := application.Get(); app != nil && app.Event != nil {
		app.Event.Emit("capture:recording-state", state)
	}
}

// StartScreenRecording starts the island screen recording timer/indicator.
func (a *App) StartScreenRecording() RecordingState {
	recMu.Lock()
	if recState.Active {
		s := recState
		recMu.Unlock()
		return s
	}
	stopCh := make(chan struct{})
	recStopCh = stopCh
	recState = RecordingState{
		Active:         true,
		Paused:         false,
		Muted:          false,
		ElapsedSeconds: 0,
		Source:         "vinta",
	}
	s := recState
	recMu.Unlock()

	emitRecordingState(s)

	go func(ch chan struct{}) {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ch:
				return
			case <-ticker.C:
				recMu.Lock()
				if !recState.Active {
					recMu.Unlock()
					return
				}
				if !recState.Paused {
					recState.ElapsedSeconds++
				}
				next := recState
				recMu.Unlock()
				emitRecordingState(next)
			}
		}
	}(stopCh)

	return s
}

// ToggleRecordingPause pauses or resumes the active recording indicator timer.
func (a *App) ToggleRecordingPause() RecordingState {
	recMu.Lock()
	if recState.Active {
		recState.Paused = !recState.Paused
	}
	s := recState
	recMu.Unlock()
	emitRecordingState(s)
	return s
}

// ToggleRecordingMicMute toggles the recording indicator mic mute state.
func (a *App) ToggleRecordingMicMute() RecordingState {
	recMu.Lock()
	if recState.Active {
		recState.Muted = !recState.Muted
	}
	s := recState
	recMu.Unlock()
	emitRecordingState(s)
	return s
}

// StopScreenRecording stops the active recording indicator and releases its timer.
func (a *App) StopScreenRecording() RecordingState {
	a.stopScreenRecordingInternal()
	recMu.Lock()
	s := recState
	recMu.Unlock()
	return s
}

func (a *App) stopScreenRecordingInternal() {
	recMu.Lock()
	stopCh := recStopCh
	recStopCh = nil
	wasActive := recState.Active
	recState = RecordingState{}
	recMu.Unlock()

	if stopCh != nil {
		close(stopCh)
	}
	if wasActive {
		emitRecordingState(RecordingState{})
	}
}

func (a *App) cleanupCaptureResources() {
	a.stopScreenRecordingInternal()
	pinWinMu.Lock()
	hwnds := make([]uintptr, 0, len(pinWindows))
	for h := range pinWindows {
		hwnds = append(hwnds, h)
	}
	pinWinMu.Unlock()
	for _, h := range hwnds {
		_, _, _ = procPostMessageW.Call(h, wmCloseMsg, 0, 0)
	}
}
