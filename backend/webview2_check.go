package backend

import (
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

const (
	webView2ClientGUID  = `{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`
	webView2DownloadURL = `https://developer.microsoft.com/en-us/microsoft-edge/webview2/#download-section`
)

const (
	mbYesNo       = 0x00000004
	mbIconWarning = 0x00000030
	mbTopMost     = 0x00040000
	idYes         = 6
)

var (
	wvCheckUser32      = syscall.NewLazyDLL("user32.dll")
	wvCheckShell32     = syscall.NewLazyDLL("shell32.dll")
	wvCheckMessageBoxW = wvCheckUser32.NewProc("MessageBoxW")
	wvCheckShellExecW  = wvCheckShell32.NewProc("ShellExecuteW")
)

// IsWebView2RuntimeInstalled reports whether the Evergreen Microsoft Edge WebView2
// Runtime is registered under HKLM (WOW6432Node or native) or HKCU.
func IsWebView2RuntimeInstalled() bool {
	checks := []struct {
		root   registry.Key
		path   string
		access uint32
	}{
		{
			root:   registry.LOCAL_MACHINE,
			path:   `SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\` + webView2ClientGUID,
			access: registry.QUERY_VALUE,
		},
		{
			root:   registry.LOCAL_MACHINE,
			path:   `SOFTWARE\Microsoft\EdgeUpdate\Clients\` + webView2ClientGUID,
			access: registry.QUERY_VALUE | registry.WOW64_64KEY,
		},
		{
			root:   registry.CURRENT_USER,
			path:   `Software\Microsoft\EdgeUpdate\Clients\` + webView2ClientGUID,
			access: registry.QUERY_VALUE,
		},
	}

	for _, c := range checks {
		k, err := registry.OpenKey(c.root, c.path, c.access)
		if err != nil {
			continue
		}
		pv, _, valErr := k.GetStringValue("pv")
		_ = k.Close()
		if valErr == nil {
			trimmed := strings.TrimSpace(pv)
			if trimmed != "" && trimmed != "0.0.0.0" {
				return true
			}
		}
	}
	return false
}

// EnsureWebView2Runtime checks for the Evergreen WebView2 Runtime before Wails
// initializes its window. If missing, it shows a native dialog offering to open
// Microsoft's download page and returns false.
func EnsureWebView2Runtime() bool {
	if IsWebView2RuntimeInstalled() {
		return true
	}

	title, _ := syscall.UTF16PtrFromString("Vinta - WebView2 Runtime Missing")
	message, _ := syscall.UTF16PtrFromString(
		"Vinta requires Microsoft Edge WebView2 Runtime to run.\n\n" +
			"Open the official Microsoft download page now?",
	)
	ret, _, _ := wvCheckMessageBoxW.Call(0, uintptr(unsafe.Pointer(message)), uintptr(unsafe.Pointer(title)), mbYesNo|mbIconWarning|mbTopMost)
	if ret == idYes {
		verb, _ := syscall.UTF16PtrFromString("open")
		url, _ := syscall.UTF16PtrFromString(webView2DownloadURL)
		_, _, _ = wvCheckShellExecW.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(url)), 0, 0, 1)
	}
	return false
}
