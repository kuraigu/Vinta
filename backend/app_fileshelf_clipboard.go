// Package backend provides Windows clipboard capture and monitoring for the Vinta File Shelf.
package backend

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"image/png"
	goruntime "runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows"
)

const (
	maxClipboardSnippetBytes = 16 * 1024
	maxClipboardImageBytes   = 1536 * 1024
	wmClipboardUpdate        = 0x031D
	wmCloseMsg               = 0x0010
	wmDestroyMsg             = 0x0002
	hwndMessageParent        = ^uintptr(2) // HWND_MESSAGE (-3)
)

// ClipboardCapturePayload represents a captured text or image clipboard entry.
type ClipboardCapturePayload struct {
	Kind      string `json:"kind"`
	Text      string `json:"text,omitempty"`
	ImageData string `json:"imageData,omitempty"`
	Width     int    `json:"width,omitempty"`
	Height    int    `json:"height,omitempty"`
}

var (
	clipMonitorMu      sync.Mutex
	clipMonitorHwnd    uintptr
	clipMonitorRunning bool
	clipLastCaptured   string

	clipFormatOnce       sync.Once
	clipExcludeFormatID  uintptr
	clipHistoryFormatID  uintptr
	clipPngFormatID      uintptr
	clipMonitorClassOnce sync.Once
	clipMonitorClassName = windows.StringToUTF16Ptr("VintaClipboardMonitorClass")
)

func initClipboardSecurityFormats() {
	clipFormatOnce.Do(func() {
		excludeName := windows.StringToUTF16Ptr("ExcludeClipboardContentFromMonitorProcessing")
		historyName := windows.StringToUTF16Ptr("CanIncludeInClipboardHistory")
		pngName := windows.StringToUTF16Ptr("PNG")
		clipExcludeFormatID, _, _ = procRegisterClipboardFormatW.Call(uintptr(unsafe.Pointer(excludeName)))
		clipHistoryFormatID, _, _ = procRegisterClipboardFormatW.Call(uintptr(unsafe.Pointer(historyName)))
		clipPngFormatID, _, _ = procRegisterClipboardFormatW.Call(uintptr(unsafe.Pointer(pngName)))
	})
}

func isClipboardSensitive() bool {
	initClipboardSecurityFormats()
	if clipExcludeFormatID != 0 {
		avail, _, _ := procIsClipboardFormatAvail.Call(clipExcludeFormatID)
		if avail != 0 {
			return true
		}
	}
	if clipHistoryFormatID != 0 {
		avail, _, _ := procIsClipboardFormatAvail.Call(clipHistoryFormatID)
		if avail != 0 {
			hData, _, _ := procGetClipboardData.Call(clipHistoryFormatID)
			if hData != 0 {
				ptr, _, _ := procGlobalLock.Call(hData)
				if ptr != 0 {
					//nolint:govet // Win32 HGLOBAL memory layout
					allow := *(*uint32)(unsafe.Pointer(ptr))
					_, _, _ = procGlobalUnlock.Call(hData)
					if allow == 0 {
						return true
					}
				}
			}
		}
	}
	return false
}

func readWin32ClipboardText(ignoreSensitive bool) (string, error) {
	avail, _, _ := procIsClipboardFormatAvail.Call(cfUnicodeText)
	if avail == 0 {
		return "", nil
	}

	opened := false
	for i := 0; i < 3; i++ {
		ret, _, _ := procOpenClipboard.Call(0)
		if ret != 0 {
			opened = true
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !opened {
		return "", fmt.Errorf("clipboard is busy")
	}
	defer func() {
		_, _, _ = procCloseClipboard.Call()
	}()

	if ignoreSensitive && isClipboardSensitive() {
		return "", nil
	}

	hData, _, _ := procGetClipboardData.Call(cfUnicodeText)
	if hData == 0 {
		return "", nil
	}

	sizeBytes, _, _ := procGlobalSize.Call(hData)
	if sizeBytes == 0 || sizeBytes > (maxClipboardSnippetBytes*4) {
		return "", nil
	}

	ptr, _, _ := procGlobalLock.Call(hData)
	if ptr == 0 {
		return "", nil
	}
	defer func() {
		_, _, _ = procGlobalUnlock.Call(hData)
	}()

	//nolint:govet // Win32 HGLOBAL memory layout
	text := windows.UTF16PtrToString((*uint16)(unsafe.Pointer(ptr)))
	trimmed := strings.TrimSpace(text)
	if trimmed == "" || len(trimmed) > maxClipboardSnippetBytes {
		return "", nil
	}
	return trimmed, nil
}

// ReadClipboardText reads plain Unicode text from the Windows clipboard for manual snippet capture.
func (a *App) ReadClipboardText() (string, error) {
	return readWin32ClipboardText(false)
}

func decodeDIBToPNGDataURL(dib []byte) (string, int, int, bool) {
	if len(dib) < 40 {
		return "", 0, 0, false
	}
	biSize := binary.LittleEndian.Uint32(dib[0:4])
	if biSize < 40 || int(biSize) > len(dib) {
		return "", 0, 0, false
	}
	width := int(int32(binary.LittleEndian.Uint32(dib[4:8])))
	rawHeight := int(int32(binary.LittleEndian.Uint32(dib[8:12])))
	bitCount := binary.LittleEndian.Uint16(dib[14:16])
	compression := binary.LittleEndian.Uint32(dib[16:20])

	if width <= 0 || rawHeight == 0 || width > 8192 {
		return "", 0, 0, false
	}
	topDown := rawHeight < 0
	height := rawHeight
	if height < 0 {
		height = -height
	}
	if height > 8192 || (bitCount != 24 && bitCount != 32) {
		return "", 0, 0, false
	}
	// BI_RGB (0) or BI_BITFIELDS (3 for 32bpp with 12-byte masks)
	pixelOffset := int(biSize)
	if compression == 3 && biSize == 40 {
		pixelOffset += 12
	} else if compression != 0 && compression != 3 {
		return "", 0, 0, false
	}

	bytesPerPixel := int(bitCount / 8)
	stride := ((width*bytesPerPixel + 3) / 4) * 4
	if pixelOffset+stride*height > len(dib) {
		return "", 0, 0, false
	}

	img := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		srcY := y
		if !topDown {
			srcY = height - 1 - y
		}
		rowOff := pixelOffset + srcY*stride
		for x := 0; x < width; x++ {
			pxOff := rowOff + x*bytesPerPixel
			b := dib[pxOff]
			g := dib[pxOff+1]
			r := dib[pxOff+2]
			a := uint8(255)
			if bytesPerPixel == 4 {
				a = dib[pxOff+3]
				if a == 0 {
					a = 255
				}
			}
			img.SetNRGBA(x, y, color.NRGBA{R: r, G: g, B: b, A: a})
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil || buf.Len() > maxClipboardImageBytes {
		return "", 0, 0, false
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), width, height, true
}

func readWin32ClipboardImageLocked() (string, int, int, bool) {
	initClipboardSecurityFormats()
	if clipPngFormatID != 0 {
		avail, _, _ := procIsClipboardFormatAvail.Call(clipPngFormatID)
		if avail != 0 {
			hData, _, _ := procGetClipboardData.Call(clipPngFormatID)
			if hData != 0 {
				sizeBytes, _, _ := procGlobalSize.Call(hData)
				if sizeBytes > 0 && sizeBytes <= maxClipboardImageBytes {
					ptr, _, _ := procGlobalLock.Call(hData)
					if ptr != 0 {
						//nolint:govet // Win32 HGLOBAL memory layout
						raw := unsafe.Slice((*byte)(unsafe.Pointer(ptr)), int(sizeBytes))
						copied := make([]byte, len(raw))
						copy(copied, raw)
						_, _, _ = procGlobalUnlock.Call(hData)
						if cfg, err := png.DecodeConfig(bytes.NewReader(copied)); err == nil && cfg.Width > 0 && cfg.Height > 0 {
							return "data:image/png;base64," + base64.StdEncoding.EncodeToString(copied), cfg.Width, cfg.Height, true
						}
					}
				}
			}
		}
	}

	availDib, _, _ := procIsClipboardFormatAvail.Call(cfDIB)
	if availDib != 0 {
		hData, _, _ := procGetClipboardData.Call(cfDIB)
		if hData != 0 {
			sizeBytes, _, _ := procGlobalSize.Call(hData)
			if sizeBytes >= 40 && sizeBytes <= maxClipboardImageBytes {
				ptr, _, _ := procGlobalLock.Call(hData)
				if ptr != 0 {
					//nolint:govet // Win32 HGLOBAL memory layout
					raw := unsafe.Slice((*byte)(unsafe.Pointer(ptr)), int(sizeBytes))
					copied := make([]byte, len(raw))
					copy(copied, raw)
					_, _, _ = procGlobalUnlock.Call(hData)
					return decodeDIBToPNGDataURL(copied)
				}
			}
		}
	}
	return "", 0, 0, false
}

func readWin32ClipboardEntry(ignoreSensitive bool) (*ClipboardCapturePayload, error) {
	initClipboardSecurityFormats()
	hasText, _, _ := procIsClipboardFormatAvail.Call(cfUnicodeText)
	hasDib, _, _ := procIsClipboardFormatAvail.Call(cfDIB)
	var hasPng uintptr
	if clipPngFormatID != 0 {
		hasPng, _, _ = procIsClipboardFormatAvail.Call(clipPngFormatID)
	}
	if hasText == 0 && hasDib == 0 && hasPng == 0 {
		return nil, nil
	}

	opened := false
	for i := 0; i < 3; i++ {
		ret, _, _ := procOpenClipboard.Call(0)
		if ret != 0 {
			opened = true
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !opened {
		return nil, fmt.Errorf("clipboard is busy")
	}
	defer func() {
		_, _, _ = procCloseClipboard.Call()
	}()

	if ignoreSensitive && isClipboardSensitive() {
		return nil, nil
	}

	if hasText != 0 {
		hData, _, _ := procGetClipboardData.Call(cfUnicodeText)
		if hData != 0 {
			sizeBytes, _, _ := procGlobalSize.Call(hData)
			if sizeBytes > 0 && sizeBytes <= (maxClipboardSnippetBytes*4) {
				ptr, _, _ := procGlobalLock.Call(hData)
				if ptr != 0 {
					//nolint:govet // Win32 HGLOBAL memory layout
					text := windows.UTF16PtrToString((*uint16)(unsafe.Pointer(ptr)))
					_, _, _ = procGlobalUnlock.Call(hData)
					trimmed := strings.TrimSpace(text)
					if trimmed != "" && len(trimmed) <= maxClipboardSnippetBytes {
						return &ClipboardCapturePayload{Kind: "text", Text: trimmed}, nil
					}
				}
			}
		}
	}

	if hasPng != 0 || hasDib != 0 {
		if imgData, w, h, ok := readWin32ClipboardImageLocked(); ok {
			return &ClipboardCapturePayload{
				Kind:      "image",
				ImageData: imgData,
				Width:     w,
				Height:    h,
			}, nil
		}
	}
	return nil, nil
}

// ReadClipboardEntry reads either plain text or an image from the Windows clipboard.
func (a *App) ReadClipboardEntry() (*ClipboardCapturePayload, error) {
	return readWin32ClipboardEntry(false)
}

// CopyClipboardImage copies a base64 PNG data URL back onto the Windows clipboard as CF_DIB.
func (a *App) CopyClipboardImage(dataURL string) error {
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(dataURL, prefix) {
		return fmt.Errorf("unsupported image format")
	}
	rawPng, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(dataURL, prefix))
	if err != nil {
		return err
	}
	return copyPNGBytesToClipboard(rawPng)
}

func copyPNGBytesToClipboard(rawPng []byte) error {
	img, err := png.Decode(bytes.NewReader(rawPng))
	if err != nil {
		return err
	}

	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width <= 0 || height <= 0 {
		return fmt.Errorf("invalid image dimensions")
	}

	stride := width * 4
	dibSize := 40 + stride*height
	hMem, _, _ := procGlobalAlloc.Call(gmemMoveable|gmemZeroInit, uintptr(dibSize))
	if hMem == 0 {
		return fmt.Errorf("GlobalAlloc failed")
	}
	ptr, _, _ := procGlobalLock.Call(hMem)
	if ptr == 0 {
		_, _, _ = procGlobalFree.Call(hMem)
		return fmt.Errorf("GlobalLock failed")
	}

	//nolint:govet // Win32 HGLOBAL memory layout
	dst := unsafe.Slice((*byte)(unsafe.Pointer(ptr)), dibSize)
	binary.LittleEndian.PutUint32(dst[0:4], 40)
	binary.LittleEndian.PutUint32(dst[4:8], uint32(width))
	binary.LittleEndian.PutUint32(dst[8:12], uint32(height))
	binary.LittleEndian.PutUint16(dst[12:14], 1)
	binary.LittleEndian.PutUint16(dst[14:16], 32)
	binary.LittleEndian.PutUint32(dst[16:20], 0)
	binary.LittleEndian.PutUint32(dst[20:24], uint32(stride*height))

	for y := 0; y < height; y++ {
		srcY := bounds.Min.Y + (height - 1 - y)
		rowOff := 40 + y*stride
		for x := 0; x < width; x++ {
			r32, g32, b32, a32 := img.At(bounds.Min.X+x, srcY).RGBA()
			pxOff := rowOff + x*4
			dst[pxOff] = uint8(b32 >> 8)
			dst[pxOff+1] = uint8(g32 >> 8)
			dst[pxOff+2] = uint8(r32 >> 8)
			dst[pxOff+3] = uint8(a32 >> 8)
		}
	}
	_, _, _ = procGlobalUnlock.Call(hMem)

	opened := false
	for i := 0; i < 3; i++ {
		ret, _, _ := procOpenClipboard.Call(0)
		if ret != 0 {
			opened = true
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if !opened {
		_, _, _ = procGlobalFree.Call(hMem)
		return fmt.Errorf("clipboard is busy")
	}
	defer func() {
		_, _, _ = procCloseClipboard.Call()
	}()

	_, _, _ = procEmptyClipboard.Call()
	ret, _, _ := procSetClipboardData.Call(cfDIB, hMem)
	if ret == 0 {
		_, _, _ = procGlobalFree.Call(hMem)
		return fmt.Errorf("SetClipboardData failed")
	}
	return nil
}

func clipMonitorWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch msg {
	case wmClipboardUpdate:
		entry, err := readWin32ClipboardEntry(true)
		if err == nil && entry != nil {
			h := sha256.New()
			h.Write([]byte(entry.Kind))
			h.Write([]byte{0})
			h.Write([]byte(entry.Text))
			h.Write([]byte{0})
			h.Write([]byte(entry.ImageData))
			digest := hex.EncodeToString(h.Sum(nil))
			clipMonitorMu.Lock()
			isDuplicate := digest == clipLastCaptured
			if !isDuplicate {
				clipLastCaptured = digest
			}
			clipMonitorMu.Unlock()
			if !isDuplicate {
				if app := application.Get(); app != nil && app.Event != nil {
					app.Event.Emit("clipboard:entry-captured", entry)
				}
			}
		}
		return 0
	case wmCloseMsg:
		_, _, _ = procRemoveClipboardFormatLst.Call(hwnd)
		_, _, _ = procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroyMsg:
		_, _, _ = procPostQuitMessage.Call(0)
		return 0
	}
	ret, _, _ := procDefWindowProc.Call(hwnd, msg, wParam, lParam)
	return ret
}

// SetClipboardSnippetAutoCapture enables or disables the zero-polling Win32 clipboard listener.
func (a *App) SetClipboardSnippetAutoCapture(enabled bool) {
	if !enabled {
		a.stopClipboardMonitor()
		return
	}

	clipMonitorMu.Lock()
	if clipMonitorRunning {
		clipMonitorMu.Unlock()
		return
	}
	clipMonitorRunning = true
	clipLastCaptured = ""
	clipMonitorMu.Unlock()

	go runClipboardMonitorLoop()
}

func (a *App) stopClipboardMonitor() {
	clipMonitorMu.Lock()
	hwnd := clipMonitorHwnd
	clipMonitorRunning = false
	clipMonitorHwnd = 0
	clipLastCaptured = ""
	clipMonitorMu.Unlock()

	if hwnd != 0 {
		_, _, _ = procPostMessageW.Call(hwnd, wmCloseMsg, 0, 0)
	}
}

func runClipboardMonitorLoop() {
	goruntime.LockOSThread()
	defer goruntime.UnlockOSThread()

	hInstance, _, _ := procGetModuleHandleW.Call(0)
	clipMonitorClassOnce.Do(func() {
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
			lpfnWndProc:   syscall.NewCallback(clipMonitorWndProc),
			hInstance:     hInstance,
			lpszClassName: clipMonitorClassName,
		}
		_, _, _ = procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	})

	hwnd, _, _ := procCreateWindowEx.Call(
		0,
		uintptr(unsafe.Pointer(clipMonitorClassName)),
		0,
		0,
		0, 0, 0, 0,
		hwndMessageParent,
		0,
		hInstance,
		0,
	)
	if hwnd == 0 {
		clipMonitorMu.Lock()
		clipMonitorRunning = false
		clipMonitorMu.Unlock()
		return
	}

	_, _, _ = procAddClipboardFormatList.Call(hwnd)

	clipMonitorMu.Lock()
	stillEnabled := clipMonitorRunning
	if stillEnabled {
		clipMonitorHwnd = hwnd
	}
	clipMonitorMu.Unlock()

	if !stillEnabled {
		_, _, _ = procRemoveClipboardFormatLst.Call(hwnd)
		_, _, _ = procDestroyWindow.Call(hwnd)
		return
	}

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

	clipMonitorMu.Lock()
	clipMonitorHwnd = 0
	clipMonitorRunning = false
	clipMonitorMu.Unlock()
}
