// Package backend provides WebView2 COM callback helpers and environment initialization.
package backend

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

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

