// Package backend provides core application services and state management for Vinta.
package backend

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	webAppHostClassName = "VintaWebAppHost"
	edgeClientStateKey  = `Software\Microsoft\EdgeUpdate\ClientState\`
	win32WSChild        = 0x40000000
	win32WSClipSiblings = 0x04000000
	win32WSClipChildren = 0x02000000
	win32WMMouseAct     = 0x0021
	win32WMParentNotify = 0x0210
	win32WMLButtonDown  = 0x0201
	win32WMRButtonDown  = 0x0204
	win32MAActivate     = 1
	win32HWNDTop        = 0
	win32SWPNoMove      = 0x0002
	win32SWPNoSize      = 0x0001
	win32RgnDiff        = 4
)

// WebAppCutoutRect describes a viewport-local physical pixel rectangle subtracted
// from the embedded WebView2 child HWND region so floating Vinta UI renders above it.
type WebAppCutoutRect struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
	R int `json:"r"`
}

var webAppChannelUUIDs = []string{
	"{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}", // Stable
	"{2CD8A007-E189-409D-A2C8-9AF4EF3C72AA}", // Beta
	"{0D50BFEC-CD6A-4F9A-964C-C7416E3ACB10}", // Dev
	"{65C35B14-6C1D-4122-AC46-7148CC9D6497}", // Canary
}

var (
	iidICoreWebView2Controller2 = windows.GUID{
		Data1: 0xC979903E,
		Data2: 0xD4CA,
		Data3: 0x4228,
		Data4: [8]byte{0x92, 0xEB, 0x47, 0xEE, 0x3F, 0xA9, 0x6E, 0xAB},
	}
	iidICoreWebView2Environment10 = windows.GUID{
		Data1: 0xEE0EB9DF,
		Data2: 0x6F12,
		Data3: 0x46CE,
		Data4: [8]byte{0xB5, 0x3F, 0x3F, 0x47, 0xB9, 0xC9, 0x28, 0xE0},
	}
	iidICoreWebView2_3 = windows.GUID{
		Data1: 0xA0D6DF20,
		Data2: 0x3B92,
		Data3: 0x416D,
		Data4: [8]byte{0xAA, 0x0C, 0x43, 0x7A, 0x9C, 0x72, 0x78, 0x57},
	}
	iidICoreWebView2_8 = windows.GUID{
		Data1: 0xE9632730,
		Data2: 0x6E1E,
		Data3: 0x43AB,
		Data4: [8]byte{0xB7, 0xB8, 0x7B, 0x2C, 0x9E, 0x62, 0xE0, 0x94},
	}
	iidICoreWebView2_13 = windows.GUID{
		Data1: 0xF75F09A8,
		Data2: 0x667E,
		Data3: 0x4983,
		Data4: [8]byte{0x88, 0xD6, 0xC8, 0x77, 0x3F, 0x31, 0x5E, 0x84},
	}
	iidICoreWebView2_19 = windows.GUID{
		Data1: 0x6921F954,
		Data2: 0x79B0,
		Data3: 0x437F,
		Data4: [8]byte{0xA9, 0x97, 0xC8, 0x58, 0x11, 0x89, 0x7C, 0x68},
	}
	iidICoreWebView2Profile2 = windows.GUID{
		Data1: 0xFA740D4B,
		Data2: 0x5EAE,
		Data3: 0x4344,
		Data4: [8]byte{0xA8, 0xAD, 0x74, 0xBE, 0x31, 0x92, 0x53, 0x97},
	}
)

var (
	procRegisterClassExW   = user32.NewProc("RegisterClassExW")
	procCreateWindowExW    = user32.NewProc("CreateWindowExW")
	procDestroyWindow      = user32.NewProc("DestroyWindow")
	procDefWindowProcW     = user32.NewProc("DefWindowProcW")
	procGetModuleHandleW   = kernel32.NewProc("GetModuleHandleW")
	procCreateSolidBrush   = gdi32.NewProc("CreateSolidBrush")
	procCreateRectRgn      = gdi32.NewProc("CreateRectRgn")
	procCreateRoundRectRgn = gdi32.NewProc("CreateRoundRectRgn")
	procCombineRgn         = gdi32.NewProc("CombineRgn")
	webAppHostWndProcPtr   = syscall.NewCallback(webAppHostWndProc)
)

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

func focusRootWindowFromChild(hwnd uintptr) {
	if root, _, _ := procGetAncestor.Call(hwnd, GA_ROOT); root != 0 {
		curFg, _, _ := procGetForegroundWindow.Call()
		if curFg != root {
			_, _, _ = procSetForegroundWindow.Call(root)
		}
	}
}

func webAppHostWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	if msg == win32WMMouseAct {
		focusRootWindowFromChild(hwnd)
		return win32MAActivate
	}
	if msg == win32WMParentNotify {
		low := wParam & 0xFFFF
		if low == win32WMLButtonDown || low == win32WMRButtonDown {
			focusRootWindowFromChild(hwnd)
		}
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
	return ret
}

type win32Rect struct {
	Left   int32
	Top    int32
	Right  int32
	Bottom int32
}

// comObject is a minimal COM IUnknown + 1-method Invoke callback object.
type comVtbl struct {
	QueryInterface uintptr
	AddRef         uintptr
	Release        uintptr
	Invoke         uintptr
}

type comCallback struct {
	vtbl *comVtbl
	fn   func(arg1, arg2 uintptr) uintptr
}

var (
	comCallbackMu   sync.Mutex
	comCallbackSeq  uintptr
	comCallbackMap  = make(map[uintptr]*comCallback)
	comCallbackVtbl = &comVtbl{
		QueryInterface: syscall.NewCallback(comQueryInterface),
		AddRef:         syscall.NewCallback(comAddRef),
		Release:        syscall.NewCallback(comRelease),
		Invoke:         syscall.NewCallback(comInvoke),
	}
)

func newCOMCallback(fn func(arg1, arg2 uintptr) uintptr) (uintptr, func()) {
	cb := &comCallback{
		vtbl: comCallbackVtbl,
		fn:   fn,
	}
	comCallbackMu.Lock()
	comCallbackSeq++
	id := comCallbackSeq
	comCallbackMap[id] = cb
	comCallbackMu.Unlock()
	ptr := uintptr(unsafe.Pointer(cb))
	return ptr, func() {
		comCallbackMu.Lock()
		delete(comCallbackMap, id)
		comCallbackMu.Unlock()
	}
}

func findCOMCallback(this uintptr) *comCallback {
	comCallbackMu.Lock()
	defer comCallbackMu.Unlock()
	for _, cb := range comCallbackMap {
		if uintptr(unsafe.Pointer(cb)) == this {
			return cb
		}
	}
	return nil
}

func ptrFromUintptr(p uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&p))
}

func comQueryInterface(this, _, ppv uintptr) uintptr {
	if ppv != 0 {
		*(*uintptr)(ptrFromUintptr(ppv)) = this
	}
	return 0 // S_OK
}

func comAddRef(_ uintptr) uintptr { return 1 }

func comRelease(_ uintptr) uintptr { return 1 }

func comInvoke(this, arg1, arg2 uintptr) uintptr {
	if cb := findCOMCallback(this); cb != nil && cb.fn != nil {
		return cb.fn(arg1, arg2)
	}
	return 0
}

func comSlot(obj uintptr, index int) uintptr {
	vtbl := *(*uintptr)(ptrFromUintptr(obj))
	return *(*uintptr)(unsafe.Add(ptrFromUintptr(vtbl), uintptr(index)*unsafe.Sizeof(uintptr(0))))
}

func comReleasePtr(obj uintptr) {
	if obj != 0 {
		_, _, _ = syscall.SyscallN(comSlot(obj, 2), obj)
	}
}

func comQueryInterfacePtr(obj uintptr, iid *windows.GUID) uintptr {
	if obj == 0 {
		return 0
	}
	var out uintptr
	hr, _, _ := syscall.SyscallN(comSlot(obj, 0), obj, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out)))
	if hr != 0 {
		return 0
	}
	return out
}

var (
	webAppClassOnce   sync.Once
	webAppEnvMu       sync.Mutex
	webAppEnvPtr      uintptr
	webAppEnvWaiters  []func(uintptr)
	webAppEnvCreating bool
)

func getWebAppsProfileDir() string {
	return filepath.Join(GetAppDataDir(), "webapps-profile")
}

func findEmbeddedWebView2DLL() (string, error) {
	archFolder := "x64"
	switch runtime.GOARCH {
	case "arm64":
		archFolder = "arm64"
	case "386":
		archFolder = "x86"
	}

	for _, uuid := range webAppChannelUUIDs {
		subKey := edgeClientStateKey + uuid
		for _, root := range []registry.Key{registry.LOCAL_MACHINE, registry.CURRENT_USER} {
			k, err := registry.OpenKey(root, subKey, registry.READ|registry.WOW64_32KEY)
			if err != nil {
				continue
			}
			ebWebView, _, valErr := k.GetStringValue("EBWebView")
			_ = k.Close()
			if valErr != nil || ebWebView == "" {
				continue
			}
			dllPath := filepath.Join(ebWebView, "EBWebView", archFolder, "EmbeddedBrowserWebView.dll")
			if _, statErr := os.Stat(dllPath); statErr == nil {
				return dllPath, nil
			}
		}
	}
	return "", fmt.Errorf("WebView2 runtime DLL not found")
}

func ensureWebAppEnvironment(onReady func(env uintptr)) error {
	webAppEnvMu.Lock()
	if webAppEnvPtr != 0 {
		env := webAppEnvPtr
		webAppEnvMu.Unlock()
		onReady(env)
		return nil
	}
	webAppEnvWaiters = append(webAppEnvWaiters, onReady)
	if webAppEnvCreating {
		webAppEnvMu.Unlock()
		return nil
	}
	webAppEnvCreating = true
	webAppEnvMu.Unlock()

	dllPath, err := findEmbeddedWebView2DLL()
	if err != nil {
		webAppEnvMu.Lock()
		webAppEnvCreating = false
		webAppEnvWaiters = nil
		webAppEnvMu.Unlock()
		return err
	}

	dll, err := windows.LoadDLL(dllPath)
	if err != nil {
		webAppEnvMu.Lock()
		webAppEnvCreating = false
		webAppEnvWaiters = nil
		webAppEnvMu.Unlock()
		return err
	}
	createProc, err := dll.FindProc("CreateWebViewEnvironmentWithOptionsInternal")
	if err != nil {
		webAppEnvMu.Lock()
		webAppEnvCreating = false
		webAppEnvWaiters = nil
		webAppEnvMu.Unlock()
		return err
	}

	profileDir := getWebAppsProfileDir()
	_ = os.MkdirAll(profileDir, 0755)
	userDataPtr, err := windows.UTF16PtrFromString(profileDir)
	if err != nil {
		return err
	}

	var releaseCB func()
	var cbPtr uintptr
	cbPtr, releaseCB = newCOMCallback(func(hr uintptr, env uintptr) uintptr {
		if releaseCB != nil {
			releaseCB()
		}
		if hr == 0 && env != 0 {
			_, _, _ = syscall.SyscallN(comSlot(env, 1), env) // AddRef
		}
		webAppEnvMu.Lock()
		webAppEnvCreating = false
		if hr == 0 && env != 0 {
			webAppEnvPtr = env
		}
		waiters := webAppEnvWaiters
		webAppEnvWaiters = nil
		webAppEnvMu.Unlock()

		for _, w := range waiters {
			if w != nil {
				w(env)
			}
		}
		return 0
	})

	hr, _, _ := createProc.Call(
		1, // unknown
		0, // webView2RunTimeTypeInstalled
		uintptr(unsafe.Pointer(userDataPtr)),
		0, // default environment options
		cbPtr,
	)
	if hr != 0 {
		releaseCB()
		webAppEnvMu.Lock()
		webAppEnvCreating = false
		webAppEnvWaiters = nil
		webAppEnvMu.Unlock()
		return syscall.Errno(hr)
	}
	return nil
}

func registerWebAppHostClass() {
	webAppClassOnce.Do(func() {
		hInst, _, _ := procGetModuleHandleW.Call(0)
		classPtr, _ := windows.UTF16PtrFromString(webAppHostClassName)
		bgBrush, _, _ := procCreateSolidBrush.Call(0x001B1818) // #18181B
		wc := wndClassExW{
			cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
			lpfnWndProc:   webAppHostWndProcPtr,
			hInstance:     hInst,
			hbrBackground: bgBrush,
			lpszClassName: classPtr,
		}
		_, _, _ = procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	})
}

// webAppHost manages a WS_CHILD Win32 HWND + WebView2 controller parented directly inside
// Vinta's main island HWND so Windows DWM composites them atomically above the primary WebView2.
type webAppHost struct {
	mu             sync.Mutex
	hwnd           uintptr
	controller     uintptr
	webview        uintptr
	webview3       uintptr
	webview8       uintptr
	webview19      uintptr
	url            string
	zoom           float64
	visible        bool
	ready          bool
	suspended      bool
	userMuted      bool
	closed         bool
	bounds         win32Rect
	lastX          int
	lastY          int
	hasLastPos     bool
	cutouts        []WebAppCutoutRect
	cornerRadius   int
	hasRegion      bool
	onSuspended    func()
	releaseNavCB   func()
	releaseFocusCB func()
}

func sanitizeWebAppProfileName(appID string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(appID)))
	return "app_" + hex.EncodeToString(sum[:8])
}

func newWebAppHost(parentHwnd uintptr, profileName, rawURL string, x, y, w, h int, zoom float64) (*webAppHost, error) {
	if parentHwnd == 0 {
		return nil, fmt.Errorf("main window handle not ready")
	}
	host := &webAppHost{
		url:     rawURL,
		zoom:    zoom,
		visible: true,
		bounds: win32Rect{
			Left:   0,
			Top:    0,
			Right:  int32(w),
			Bottom: int32(h),
		},
		lastX:      x,
		lastY:      y,
		hasLastPos: true,
	}

	var initErr error
	application.InvokeSync(func() {
		registerWebAppHostClass()
		hInst, _, _ := procGetModuleHandleW.Call(0)
		classPtr, _ := windows.UTF16PtrFromString(webAppHostClassName)
		titlePtr, _ := windows.UTF16PtrFromString("Vinta Web App")

		hwnd, _, err := procCreateWindowExW.Call(
			0,
			uintptr(unsafe.Pointer(classPtr)),
			uintptr(unsafe.Pointer(titlePtr)),
			uintptr(win32WSChild|win32WSClipSiblings|win32WSClipChildren),
			uintptr(x),
			uintptr(y),
			uintptr(w),
			uintptr(h),
			parentHwnd,
			0,
			hInst,
			0,
		)
		if hwnd == 0 {
			initErr = fmt.Errorf("failed to create WS_CHILD WebApp host window: %v", err)
			return
		}
		host.hwnd = hwnd
		_, _, _ = procSetWindowPos.Call(
			hwnd,
			win32HWNDTop,
			uintptr(x),
			uintptr(y),
			uintptr(w),
			uintptr(h),
			SWP_NOACTIVATE,
		)

		initErr = ensureWebAppEnvironment(func(env uintptr) {
			if env == 0 {
				return
			}
			host.mu.Lock()
			if host.closed || host.hwnd == 0 {
				host.mu.Unlock()
				return
			}
			targetHwnd := host.hwnd
			host.mu.Unlock()

			var releaseCtrlCB func()
			var ctrlCB uintptr
			ctrlCB, releaseCtrlCB = newCOMCallback(func(hr uintptr, ctrl uintptr) uintptr {
				if releaseCtrlCB != nil {
					releaseCtrlCB()
				}
				if hr != 0 || ctrl == 0 {
					return 0
				}
				_, _, _ = syscall.SyscallN(comSlot(ctrl, 1), ctrl) // AddRef

				var wv uintptr
				_, _, _ = syscall.SyscallN(comSlot(ctrl, 25), ctrl, uintptr(unsafe.Pointer(&wv))) // GetCoreWebView2
				wv3 := comQueryInterfacePtr(wv, &iidICoreWebView2_3)
				wv8 := comQueryInterfacePtr(wv, &iidICoreWebView2_8)
				wv19 := comQueryInterfacePtr(wv, &iidICoreWebView2_19)

				if wv != 0 {
					var settings uintptr
					if hr, _, _ := syscall.SyscallN(comSlot(wv, 3), wv, uintptr(unsafe.Pointer(&settings))); hr == 0 && settings != 0 { // GetSettings
						_, _, _ = syscall.SyscallN(comSlot(settings, 10), settings, 0) // PutIsStatusBarEnabled(false)
						if BuildType == "Official" || BuildType == "Release" {
							_, _, _ = syscall.SyscallN(comSlot(settings, 12), settings, 0) // PutAreDevToolsEnabled(false)
						}
						comReleasePtr(settings)
					}
				}

				host.mu.Lock()
				if host.closed {
					host.mu.Unlock()
					comReleasePtr(wv19)
					comReleasePtr(wv8)
					comReleasePtr(wv3)
					comReleasePtr(wv)
					_, _, _ = syscall.SyscallN(comSlot(ctrl, 24), ctrl) // Close
					comReleasePtr(ctrl)
					return 0
				}
				host.controller = ctrl
				host.webview = wv
				host.webview3 = wv3
				host.webview8 = wv8
				host.webview19 = wv19
				bounds := host.bounds
				z := host.zoom
				vis := host.visible
				navURL := host.url
				host.mu.Unlock()

				if ctrl2 := comQueryInterfacePtr(ctrl, &iidICoreWebView2Controller2); ctrl2 != 0 {
					bg := [4]byte{0xFF, 0x18, 0x18, 0x1B} // opaque #18181B (A, R, G, B)
					col := *(*uint32)(unsafe.Pointer(&bg[0]))
					_, _, _ = syscall.SyscallN(comSlot(ctrl2, 27), ctrl2, uintptr(col)) // PutDefaultBackgroundColor
					comReleasePtr(ctrl2)
				}
				_, _, _ = syscall.SyscallN(comSlot(ctrl, 6), ctrl, uintptr(unsafe.Pointer(&bounds))) // PutBounds
				_, _, _ = syscall.SyscallN(comSlot(ctrl, 8), ctrl, uintptr(math.Float64bits(z)))     // PutZoomFactor

				var focusToken int64
				var releaseFocusCB func()
				var focusCB uintptr
				focusCB, releaseFocusCB = newCOMCallback(func(_, _ uintptr) uintptr {
					focusRootWindowFromChild(targetHwnd)
					return 0
				})
				if fhr, _, _ := syscall.SyscallN(comSlot(ctrl, 15), ctrl, focusCB, uintptr(unsafe.Pointer(&focusToken))); fhr == 0 {
					host.mu.Lock()
					host.releaseFocusCB = releaseFocusCB
					host.mu.Unlock()
				} else {
					releaseFocusCB()
				}
				if wv != 0 && navURL != "" {
					var navToken int64
					var releaseNavCB func()
					var navCB uintptr
					navCB, releaseNavCB = newCOMCallback(func(_, _ uintptr) uintptr {
						host.mu.Lock()
						if host.closed {
							host.mu.Unlock()
							return 0
						}
						host.ready = true
						shouldShow := host.visible
						hwnd := host.hwnd
						c := host.controller
						host.mu.Unlock()
						if shouldShow && hwnd != 0 {
							_, _, _ = procShowWindow.Call(hwnd, 4) // SW_SHOWNOACTIVATE
							_, _, _ = procSetWindowPos.Call(hwnd, win32HWNDTop, 0, 0, 0, 0, win32SWPNoMove|win32SWPNoSize|SWP_NOACTIVATE)
							if c != 0 {
								_, _, _ = syscall.SyscallN(comSlot(c, 4), c, 1) // PutIsVisible(true)
							}
						}
						return 0
					})
					if addHR, _, _ := syscall.SyscallN(comSlot(wv, 15), wv, navCB, uintptr(unsafe.Pointer(&navToken))); addHR == 0 {
						host.mu.Lock()
						host.releaseNavCB = releaseNavCB
						host.mu.Unlock()
					} else {
						releaseNavCB()
						host.mu.Lock()
						host.ready = true
						host.mu.Unlock()
						if vis {
							_, _, _ = procShowWindow.Call(targetHwnd, 4) // SW_SHOWNOACTIVATE
							_, _, _ = procSetWindowPos.Call(targetHwnd, win32HWNDTop, 0, 0, 0, 0, win32SWPNoMove|win32SWPNoSize|SWP_NOACTIVATE)
							_, _, _ = syscall.SyscallN(comSlot(ctrl, 4), ctrl, 1) // PutIsVisible(true)
						}
					}
					if uPtr, uErr := windows.UTF16PtrFromString(navURL); uErr == nil {
						_, _, _ = syscall.SyscallN(comSlot(wv, 5), wv, uintptr(unsafe.Pointer(uPtr))) // Navigate
					}
				} else {
					host.mu.Lock()
					host.ready = true
					host.mu.Unlock()
					if vis {
						_, _, _ = procShowWindow.Call(targetHwnd, 4) // SW_SHOWNOACTIVATE
						_, _, _ = procSetWindowPos.Call(targetHwnd, win32HWNDTop, 0, 0, 0, 0, win32SWPNoMove|win32SWPNoSize|SWP_NOACTIVATE)
						_, _, _ = syscall.SyscallN(comSlot(ctrl, 4), ctrl, 1) // PutIsVisible(true)
					}
				}
				return 0
			})

			// CreateCoreWebView2ControllerWithOptions (with per-app ProfileName) if available
			var hr uintptr
			if profileName != "" {
				env10 := comQueryInterfacePtr(env, &iidICoreWebView2Environment10)
				if env10 != 0 {
					var opts uintptr
					optHR, _, _ := syscall.SyscallN(comSlot(env10, 20), env10, uintptr(unsafe.Pointer(&opts))) // CreateCoreWebView2ControllerOptions
					if optHR == 0 && opts != 0 {
						if pPtr, pErr := windows.UTF16PtrFromString(profileName); pErr == nil {
							_, _, _ = syscall.SyscallN(comSlot(opts, 4), opts, uintptr(unsafe.Pointer(pPtr))) // PutProfileName
						}
						hr, _, _ = syscall.SyscallN(comSlot(env10, 21), env10, targetHwnd, opts, ctrlCB) // CreateCoreWebView2ControllerWithOptions
						comReleasePtr(opts)
					} else {
						hr, _, _ = syscall.SyscallN(comSlot(env, 3), env, targetHwnd, ctrlCB)
					}
					comReleasePtr(env10)
				} else {
					hr, _, _ = syscall.SyscallN(comSlot(env, 3), env, targetHwnd, ctrlCB)
				}
			} else {
				hr, _, _ = syscall.SyscallN(comSlot(env, 3), env, targetHwnd, ctrlCB)
			}
			if hr != 0 {
				releaseCtrlCB()
			}
		})
	})

	if initErr != nil {
		host.close()
		return nil, initErr
	}
	return host, nil
}

func (h *webAppHost) setBounds(x, y, w, hPx int) {
	inner := win32Rect{Left: 0, Top: 0, Right: int32(w), Bottom: int32(hPx)}
	h.mu.Lock()
	if h.closed || h.hwnd == 0 {
		h.mu.Unlock()
		return
	}
	if h.hasLastPos && h.lastX == x && h.lastY == y && h.bounds == inner {
		h.mu.Unlock()
		return
	}
	hwnd := h.hwnd
	ctrl := h.controller
	sizeChanged := h.bounds != inner
	h.lastX = x
	h.lastY = y
	h.hasLastPos = true
	h.bounds = inner
	cutouts := append([]WebAppCutoutRect(nil), h.cutouts...)
	cornerRadius := h.cornerRadius
	needRegion := sizeChanged && (h.hasRegion || cornerRadius > 0 || len(cutouts) > 0)
	h.mu.Unlock()

	_, _, _ = procSetWindowPos.Call(
		hwnd,
		win32HWNDTop,
		uintptr(x),
		uintptr(y),
		uintptr(w),
		uintptr(hPx),
		SWP_NOACTIVATE,
	)
	if needRegion {
		h.applyWindowRegion(hwnd, w, hPx, cornerRadius, cutouts)
	}
	if ctrl != 0 {
		if sizeChanged {
			application.InvokeSync(func() {
				_, _, _ = syscall.SyscallN(comSlot(ctrl, 6), ctrl, uintptr(unsafe.Pointer(&inner)))
			})
		} else {
			application.InvokeAsync(func() {
				_, _, _ = syscall.SyscallN(comSlot(ctrl, 6), ctrl, uintptr(unsafe.Pointer(&inner)))
			})
		}
	}
}

func webAppCutoutsEqual(a, b []WebAppCutoutRect) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (h *webAppHost) setCutouts(rects []WebAppCutoutRect, cornerRadius int) {
	if cornerRadius < 0 {
		cornerRadius = 0
	}
	clean := make([]WebAppCutoutRect, 0, len(rects))
	for _, r := range rects {
		if r.W > 0 && r.H > 0 {
			clean = append(clean, r)
		}
	}

	h.mu.Lock()
	if h.closed || h.hwnd == 0 {
		h.mu.Unlock()
		return
	}
	if h.cornerRadius == cornerRadius && webAppCutoutsEqual(h.cutouts, clean) {
		h.mu.Unlock()
		return
	}
	h.cutouts = clean
	h.cornerRadius = cornerRadius
	hwnd := h.hwnd
	w := int(h.bounds.Right)
	hPx := int(h.bounds.Bottom)
	h.mu.Unlock()

	h.applyWindowRegion(hwnd, w, hPx, cornerRadius, clean)
}

func (h *webAppHost) applyWindowRegion(hwnd uintptr, w, hPx, cornerRadius int, cutouts []WebAppCutoutRect) {
	if hwnd == 0 || w <= 0 || hPx <= 0 {
		return
	}
	if cornerRadius <= 0 && len(cutouts) == 0 {
		h.mu.Lock()
		had := h.hasRegion
		h.hasRegion = false
		h.mu.Unlock()
		if had {
			_, _, _ = procSetWindowRgn.Call(hwnd, 0, 1)
		}
		return
	}

	var baseRgn uintptr
	if cornerRadius > 0 {
		diam := cornerRadius * 2
		baseRgn, _, _ = procCreateRoundRectRgn.Call(
			0,
			0,
			uintptr(w+1),
			uintptr(hPx+1),
			uintptr(diam),
			uintptr(diam),
		)
	} else {
		baseRgn, _, _ = procCreateRectRgn.Call(0, 0, uintptr(w), uintptr(hPx))
	}
	if baseRgn == 0 {
		return
	}

	for _, c := range cutouts {
		x1 := max(0, c.X)
		y1 := max(0, c.Y)
		x2 := min(w, c.X+c.W)
		y2 := min(hPx, c.Y+c.H)
		if x2 <= x1 || y2 <= y1 {
			continue
		}
		var holeRgn uintptr
		if c.R > 0 {
			diam := c.R * 2
			holeRgn, _, _ = procCreateRoundRectRgn.Call(
				uintptr(x1),
				uintptr(y1),
				uintptr(x2+1),
				uintptr(y2+1),
				uintptr(diam),
				uintptr(diam),
			)
		} else {
			holeRgn, _, _ = procCreateRectRgn.Call(uintptr(x1), uintptr(y1), uintptr(x2), uintptr(y2))
		}
		if holeRgn != 0 {
			_, _, _ = procCombineRgn.Call(baseRgn, baseRgn, holeRgn, win32RgnDiff)
			_, _, _ = procDeleteObject.Call(holeRgn)
		}
	}

	res, _, _ := procSetWindowRgn.Call(hwnd, baseRgn, 1)
	if res == 0 {
		_, _, _ = procDeleteObject.Call(baseRgn)
		return
	}
	h.mu.Lock()
	h.hasRegion = true
	h.mu.Unlock()
}

func (h *webAppHost) setVisible(visible, allowSuspend bool) {
	h.mu.Lock()
	if h.closed || h.hwnd == 0 {
		h.mu.Unlock()
		return
	}
	h.visible = visible
	isReady := h.ready
	hwnd := h.hwnd
	ctrl := h.controller
	wv3 := h.webview3
	wv8 := h.webview8
	wv19 := h.webview19
	wasSuspended := h.suspended
	userMuted := h.userMuted
	if !visible && allowSuspend {
		h.suspended = true
	} else if visible {
		h.suspended = false
	}
	h.mu.Unlock()

	if visible && isReady {
		_, _, _ = procShowWindow.Call(hwnd, 4) // SW_SHOWNOACTIVATE
		_, _, _ = procSetWindowPos.Call(hwnd, win32HWNDTop, 0, 0, 0, 0, win32SWPNoMove|win32SWPNoSize|SWP_NOACTIVATE)
	} else if !visible {
		_, _, _ = procShowWindow.Call(hwnd, 0) // SW_HIDE
	}

	if ctrl != 0 || wv3 != 0 || wv8 != 0 || wv19 != 0 {
		application.InvokeAsync(func() {
			if visible {
				if wv19 != 0 {
					_, _, _ = syscall.SyscallN(comSlot(wv19, 120), wv19, 0) // PutMemoryUsageTargetLevel(NORMAL)
				}
				if wv8 != 0 && !userMuted {
					_, _, _ = syscall.SyscallN(comSlot(wv8, 84), wv8, 0) // PutIsMuted(false)
				}
				if wasSuspended && wv3 != 0 {
					_, _, _ = syscall.SyscallN(comSlot(wv3, 69), wv3) // Resume
				}
			}
			if ctrl != 0 {
				visFlag := uintptr(0)
				if visible {
					visFlag = 1
				}
				_, _, _ = syscall.SyscallN(comSlot(ctrl, 4), ctrl, visFlag) // PutIsVisible
			}
			if !visible && allowSuspend {
				if wv8 != 0 {
					_, _, _ = syscall.SyscallN(comSlot(wv8, 84), wv8, 1) // PutIsMuted(true)
				}
				if wv19 != 0 {
					_, _, _ = syscall.SyscallN(comSlot(wv19, 120), wv19, 1) // PutMemoryUsageTargetLevel(LOW)
				}
			}
			if !visible && allowSuspend && wv3 != 0 {
				h.mu.Lock()
				onSuspended := h.onSuspended
				h.mu.Unlock()
				var releaseCB func()
				var cbPtr uintptr
				cbPtr, releaseCB = newCOMCallback(func(_, _ uintptr) uintptr {
					if releaseCB != nil {
						releaseCB()
					}
					if onSuspended != nil {
						onSuspended()
					}
					return 0
				})
				hr, _, _ := syscall.SyscallN(comSlot(wv3, 68), wv3, cbPtr) // TrySuspend
				if hr != 0 {
					releaseCB()
				}
			}
		})
	}
}

func (h *webAppHost) setZoom(zoom float64) {
	h.mu.Lock()
	h.zoom = zoom
	ctrl := h.controller
	h.mu.Unlock()
	if ctrl != 0 {
		application.InvokeAsync(func() {
			_, _, _ = syscall.SyscallN(comSlot(ctrl, 8), ctrl, uintptr(math.Float64bits(zoom)))
		})
	}
}

func (h *webAppHost) reload() {
	h.mu.Lock()
	wv := h.webview
	h.mu.Unlock()
	if wv != 0 {
		application.InvokeAsync(func() {
			_, _, _ = syscall.SyscallN(comSlot(wv, 31), wv) // Reload
		})
	}
}

func (h *webAppHost) goBack() {
	h.mu.Lock()
	wv := h.webview
	h.mu.Unlock()
	if wv != 0 {
		application.InvokeAsync(func() {
			_, _, _ = syscall.SyscallN(comSlot(wv, 40), wv) // GoBack
		})
	}
}

func (h *webAppHost) goForward() {
	h.mu.Lock()
	wv := h.webview
	h.mu.Unlock()
	if wv != 0 {
		application.InvokeAsync(func() {
			_, _, _ = syscall.SyscallN(comSlot(wv, 41), wv) // GoForward
		})
	}
}

func (h *webAppHost) setUserMuted(muted bool) {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return
	}
	h.userMuted = muted
	wv8 := h.webview8
	h.mu.Unlock()
	if wv8 != 0 {
		muteFlag := uintptr(0)
		if muted {
			muteFlag = 1
		}
		application.InvokeAsync(func() {
			_, _, _ = syscall.SyscallN(comSlot(wv8, 84), wv8, muteFlag) // PutIsMuted
		})
	}
}

func (h *webAppHost) getCurrentURL() string {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return ""
	}
	wv := h.webview
	fallback := h.url
	h.mu.Unlock()
	if wv == 0 {
		return fallback
	}
	var current string
	application.InvokeSync(func() {
		var uriPtr *uint16
		hr, _, _ := syscall.SyscallN(comSlot(wv, 4), wv, uintptr(unsafe.Pointer(&uriPtr))) // get_Source
		if hr == 0 && uriPtr != nil {
			current = windows.UTF16PtrToString(uriPtr)
			_, _, _ = procCoTaskMemFree.Call(uintptr(unsafe.Pointer(uriPtr)))
		}
	})
	if strings.TrimSpace(current) == "" {
		return fallback
	}
	return current
}

func (h *webAppHost) clearBrowsingData(done chan struct{}) {
	h.mu.Lock()
	wv := h.webview
	h.mu.Unlock()
	if wv == 0 {
		close(done)
		return
	}
	application.InvokeAsync(func() {
		wv13 := comQueryInterfacePtr(wv, &iidICoreWebView2_13)
		if wv13 == 0 {
			close(done)
			return
		}
		var profile uintptr
		hr, _, _ := syscall.SyscallN(comSlot(wv13, 105), wv13, uintptr(unsafe.Pointer(&profile))) // GetProfile
		comReleasePtr(wv13)
		if hr != 0 || profile == 0 {
			close(done)
			return
		}
		profile2 := comQueryInterfacePtr(profile, &iidICoreWebView2Profile2)
		comReleasePtr(profile)
		if profile2 == 0 {
			close(done)
			return
		}
		var releaseCB func()
		var cbPtr uintptr
		cbPtr, releaseCB = newCOMCallback(func(_, _ uintptr) uintptr {
			if releaseCB != nil {
				releaseCB()
			}
			comReleasePtr(profile2)
			close(done)
			return 0
		})
		clearHR, _, _ := syscall.SyscallN(comSlot(profile2, 12), profile2, cbPtr) // ClearBrowsingDataAll
		if clearHR != 0 {
			releaseCB()
			comReleasePtr(profile2)
			close(done)
		}
	})
}

func (h *webAppHost) close() {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return
	}
	h.closed = true
	hwnd := h.hwnd
	ctrl := h.controller
	wv := h.webview
	wv3 := h.webview3
	wv8 := h.webview8
	wv19 := h.webview19
	releaseNavCB := h.releaseNavCB
	releaseFocusCB := h.releaseFocusCB
	h.hwnd = 0
	h.controller = 0
	h.webview = 0
	h.webview3 = 0
	h.webview8 = 0
	h.webview19 = 0
	h.releaseNavCB = nil
	h.releaseFocusCB = nil
	h.mu.Unlock()

	application.InvokeAsync(func() {
		if releaseNavCB != nil {
			releaseNavCB()
		}
		if releaseFocusCB != nil {
			releaseFocusCB()
		}
		comReleasePtr(wv19)
		comReleasePtr(wv8)
		comReleasePtr(wv3)
		comReleasePtr(wv)
		if ctrl != 0 {
			_, _, _ = syscall.SyscallN(comSlot(ctrl, 24), ctrl) // Close
			comReleasePtr(ctrl)
		}
		if hwnd != 0 {
			_, _, _ = procDestroyWindow.Call(hwnd)
		}
	})
}
