// Package backend provides core application services and state management for Vinta.
package backend

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// WindowsAppItem describes a discovered Start Menu shortcut or UWP application.
type WindowsAppItem struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Target    string `json:"target"`
	AppID     string `json:"appId"`
	SourceApp string `json:"sourceApp"`
	Kind      string `json:"kind"`
}

var (
	launcherCacheMu sync.Mutex
	launcherFetchMu sync.Mutex
	launcherCache   []WindowsAppItem
)

func shouldSkipShortcutName(lowerName string) bool {
	skipTerms := []string{
		"uninstall", "uninst", "readme", "release notes", "documentation",
		"help", "manual", "license", "changelog", "diagnostic", "troubleshoot",
		"website", "visit ", "donate", "bug report", "developer command prompt",
		"developer powershell", "native tools", "redistributable", "(x86)",
		"recovery drive",
	}
	for _, term := range skipTerms {
		if strings.Contains(lowerName, term) {
			return true
		}
	}
	return false
}

func shouldSkipUWPApp(name, appID string) bool {
	lowerID := strings.ToLower(strings.TrimSpace(appID))
	if lowerID == "" || strings.HasPrefix(lowerID, "http://") || strings.HasPrefix(lowerID, "https://") {
		return true
	}
	allowedWinPrefixes := []string{
		"microsoft.windowsterminal",
		"microsoft.windowscalculator",
		"microsoft.windowsnotepad",
		"microsoft.windowscamera",
		"microsoft.windowsalarms",
		"microsoft.windowssoundrecorder",
		"microsoft.windows.photos",
		"microsoft.windowsstore",
		"microsoft.windowsfeedbackhub",
	}
	if strings.HasPrefix(lowerID, "microsoft.windows.") {
		for _, allowed := range allowedWinPrefixes {
			if strings.HasPrefix(lowerID, allowed) {
				return false
			}
		}
		return true
	}
	blockedPrefixes := []string{
		"microsoft.aad.",
		"microsoft.accountscontrol",
		"microsoft.asynctextservice",
		"microsoft.bioenrollment",
		"microsoft.creddialoghost",
		"microsoft.ecapp",
		"microsoft.lockapp",
		"microsoft.microsoftedgedevtoolsclient",
		"microsoft.ppiprojection",
		"microsoft.win32webviewhost",
		"microsoft.windowsappruntime",
		"microsoft.ui.xaml",
		"microsoft.vclibs",
		"microsoft.net.",
		"ncsiuwpapp",
		"windows.",
		"c5e2524a-ea46-4f67-841f-6a9465d9d515",
		"1527c705-839a-4832-9118-54d4bd6a0c89",
		"e2a4f912-2574-4a75-9bb0-0d023378592b",
		"f46d4000-fd22-4db4-ac8e-4e1ddde828fe",
	}
	for _, prefix := range blockedPrefixes {
		if strings.HasPrefix(lowerID, prefix) {
			return true
		}
	}
	return shouldSkipShortcutName(strings.ToLower(name))
}

// resolveLnkLocalTarget extracts the local target path from a Windows .lnk file if present.
func resolveLnkLocalTarget(lnkPath string) string {
	data, err := os.ReadFile(lnkPath)
	if err != nil || len(data) < 0x4C {
		return ""
	}
	if binary.LittleEndian.Uint32(data[0:4]) != 0x0000004C {
		return ""
	}
	flags := binary.LittleEndian.Uint32(data[0x14:0x18])
	offset := 0x4C
	if flags&0x01 != 0 { // HasLinkTargetIDList
		if offset+2 > len(data) {
			return ""
		}
		idListSize := int(binary.LittleEndian.Uint16(data[offset : offset+2]))
		offset += 2 + idListSize
	}
	if flags&0x02 == 0 || offset+0x1C > len(data) { // HasLinkInfo
		return ""
	}
	linkInfoStart := offset
	linkInfoSize := int(binary.LittleEndian.Uint32(data[linkInfoStart : linkInfoStart+4]))
	headerSize := int(binary.LittleEndian.Uint32(data[linkInfoStart+4 : linkInfoStart+8]))
	infoFlags := binary.LittleEndian.Uint32(data[linkInfoStart+8 : linkInfoStart+12])
	if linkInfoStart+linkInfoSize > len(data) || infoFlags&0x01 == 0 {
		return ""
	}
	if headerSize >= 0x24 && linkInfoStart+0x20 <= len(data) {
		uniOff := int(binary.LittleEndian.Uint32(data[linkInfoStart+0x1C : linkInfoStart+0x20]))
		if uniOff > 0 && linkInfoStart+uniOff < len(data) {
			raw := data[linkInfoStart+uniOff:]
			var u16 []uint16
			for i := 0; i+1 < len(raw); i += 2 {
				ch := binary.LittleEndian.Uint16(raw[i : i+2])
				if ch == 0 {
					break
				}
				u16 = append(u16, ch)
			}
			if len(u16) > 0 {
				return string(utf16.Decode(u16))
			}
		}
	}
	ansiOff := int(binary.LittleEndian.Uint32(data[linkInfoStart+0x10 : linkInfoStart+0x14]))
	if ansiOff > 0 && linkInfoStart+ansiOff < len(data) {
		raw := data[linkInfoStart+ansiOff:]
		for i, b := range raw {
			if b == 0 {
				return string(raw[:i])
			}
		}
	}
	return ""
}

// GetInstalledWindowsApps discovers Start Menu .lnk shortcuts and UWP apps lazily, caching in memory.
func (a *App) GetInstalledWindowsApps(forceRefresh bool) ([]WindowsAppItem, error) {
	launcherCacheMu.Lock()
	if !forceRefresh && len(launcherCache) > 0 {
		cached := make([]WindowsAppItem, len(launcherCache))
		copy(cached, launcherCache)
		launcherCacheMu.Unlock()
		return cached, nil
	}
	launcherCacheMu.Unlock()

	launcherFetchMu.Lock()
	defer launcherFetchMu.Unlock()

	// Double-check cache after acquiring fetch lock in case a concurrent pre-warm just completed.
	launcherCacheMu.Lock()
	if !forceRefresh && len(launcherCache) > 0 {
		cached := make([]WindowsAppItem, len(launcherCache))
		copy(cached, launcherCache)
		launcherCacheMu.Unlock()
		return cached, nil
	}
	launcherCacheMu.Unlock()

	seenNames := make(map[string]bool)
	items := make([]WindowsAppItem, 0, 64)

	var dirs []string
	if programData := strings.TrimSpace(os.Getenv("ProgramData")); programData != "" {
		dirs = append(dirs, filepath.Join(programData, "Microsoft", "Windows", "Start Menu", "Programs"))
	}
	if appData := strings.TrimSpace(os.Getenv("APPDATA")); appData != "" {
		dirs = append(dirs, filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs"))
	}

	for _, root := range dirs {
		if _, err := os.Stat(root); err != nil {
			continue
		}
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d == nil || d.IsDir() {
				return nil
			}
			if !strings.EqualFold(filepath.Ext(d.Name()), ".lnk") {
				return nil
			}
			base := strings.TrimSuffix(d.Name(), filepath.Ext(d.Name()))
			lower := strings.ToLower(strings.TrimSpace(base))
			if lower == "" || shouldSkipShortcutName(lower) || seenNames[lower] {
				return nil
			}
			if localTarget := resolveLnkLocalTarget(path); localTarget != "" {
				if _, statErr := os.Stat(localTarget); os.IsNotExist(statErr) {
					return nil
				}
				exeLower := strings.ToLower(filepath.Base(localTarget))
				if strings.Contains(exeLower, "unins") {
					return nil
				}
			}
			seenNames[lower] = true
			items = append(items, WindowsAppItem{
				ID:        "lnk:" + lower,
				Name:      base,
				Target:    path,
				AppID:     "",
				SourceApp: base,
				Kind:      "shortcut",
			})
			return nil
		})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(
		ctx,
		"powershell",
		"-NoProfile",
		"-NonInteractive",
		"-Command",
		"Get-StartApps | Select-Object Name,AppID | ConvertTo-Json -Compress",
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if out, err := cmd.Output(); err == nil && len(out) > 0 {
		var uwpApps []struct {
			Name  string `json:"Name"`
			AppID string `json:"AppID"`
		}
		if json.Unmarshal(out, &uwpApps) == nil {
			for _, u := range uwpApps {
				name := strings.TrimSpace(u.Name)
				appID := strings.TrimSpace(u.AppID)
				if name == "" || appID == "" {
					continue
				}
				lower := strings.ToLower(name)
				if seenNames[lower] || shouldSkipUWPApp(name, appID) {
					continue
				}
				// Focus on UWP / packaged apps (containing '!') or remaining StartApps entries
				target := appID
				if strings.Contains(appID, "!") || !strings.Contains(appID, "\\") {
					target = `shell:AppsFolder\` + appID
				}
				seenNames[lower] = true
				kind := "shortcut"
				if strings.Contains(appID, "!") {
					kind = "uwp"
				}
				items = append(items, WindowsAppItem{
					ID:        "uwp:" + appID,
					Name:      name,
					Target:    target,
					AppID:     appID,
					SourceApp: name,
					Kind:      kind,
				})
			}
		}
	}

	sort.Slice(items, func(i, j int) bool {
		return strings.ToLower(items[i].Name) < strings.ToLower(items[j].Name)
	})

	launcherCacheMu.Lock()
	launcherCache = make([]WindowsAppItem, len(items))
	copy(launcherCache, items)
	launcherCacheMu.Unlock()

	return items, nil
}

// LaunchWindowsApp starts a discovered Start Menu shortcut or shell:AppsFolder target.
func (a *App) LaunchWindowsApp(target string) error {
	trimmed := strings.TrimSpace(target)
	if trimmed == "" {
		return fmt.Errorf("empty launch target")
	}
	cmd := exec.Command("cmd", "/c", "start", "", trimmed)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Start()
}

func normalizeWebAppURL(raw string) (*url.URL, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, fmt.Errorf("website address is required")
	}
	if !strings.Contains(trimmed, "://") {
		trimmed = "https://" + trimmed
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return nil, fmt.Errorf("invalid website address")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return nil, fmt.Errorf("only http and https addresses are supported")
	}
	if strings.TrimSpace(parsed.Hostname()) == "" || !strings.Contains(parsed.Hostname(), ".") {
		return nil, fmt.Errorf("enter a valid website domain")
	}
	return parsed, nil
}

func setHwndVisible(win *application.WebviewWindow, visible bool) {
	if win == nil {
		return
	}
	if hwnd := uintptr(win.NativeWindow()); hwnd != 0 {
		const (
			swHide           = 0
			swShowNoActivate = 4
		)
		cmd := uintptr(swHide)
		if visible {
			cmd = uintptr(swShowNoActivate)
		}
		_, _, _ = procShowWindow.Call(hwnd, cmd)
		return
	}
	if visible {
		win.Show()
	} else {
		win.Hide()
	}
}

func positionOwnedWebAppHwnd(hwnd, owner uintptr, x, y, w, h int) {
	if hwnd == 0 {
		return
	}
	gwlStyle := int32(GWL_STYLE)
	baseStyle, _, _ := procGetWindowLong.Call(hwnd, uintptr(gwlStyle))
	baseStyle = (baseStyle | WS_POPUP) &^ (WS_CAPTION | WS_THICKFRAME | WS_SYSMENU)
	_, _, _ = procSetWindowLong.Call(hwnd, uintptr(gwlStyle), baseStyle)

	if owner != 0 {
		gwlpHwndParent := -8
		_, _, _ = procSetWindowLongPtr.Call(hwnd, uintptr(gwlpHwndParent), owner)
	}
	const swpFrameChanged = 0x0020
	_, _, _ = procSetWindowPos.Call(
		hwnd,
		^uintptr(0),
		uintptr(x),
		uintptr(y),
		uintptr(w),
		uintptr(h),
		SWP_NOACTIVATE|swpFrameChanged,
	)
}

// OpenWebAppViewport opens or switches to a user-added website inside a frameless,
// Vinta-owned WebviewWindow positioned flush inside WebAppPage's viewport bounds.
func (a *App) OpenWebAppViewport(id, name, rawURL string, x, y, w, h int, zoom float64) error {
	if a.wailsApp == nil {
		return fmt.Errorf("application not ready")
	}
	appID := strings.TrimSpace(id)
	if appID == "" {
		appID = strings.TrimSpace(rawURL)
	}
	parsed, err := normalizeWebAppURL(rawURL)
	if err != nil {
		return err
	}
	if w < 100 {
		w = 560
	}
	if h < 100 {
		h = 460
	}
	if zoom <= 0 {
		zoom = 0.85
	}
	if zoom < 0.5 {
		zoom = 0.5
	} else if zoom > 1.5 {
		zoom = 1.5
	}
	title := strings.TrimSpace(name)
	if title == "" {
		title = parsed.Hostname()
	}

	a.webAppMu.Lock()
	if a.webAppWindows == nil {
		a.webAppWindows = make(map[string]*application.WebviewWindow)
	}
	for k, existing := range a.webAppWindows {
		if k != appID {
			setHwndVisible(existing, false)
		}
	}
	existing := a.webAppWindows[appID]
	a.activeWebAppID = appID
	a.webAppMu.Unlock()

	if existing != nil {
		setHwndVisible(existing, true)
		if hwnd := uintptr(existing.NativeWindow()); hwnd != 0 {
			positionOwnedWebAppHwnd(hwnd, a.getHwnd(), x, y, w, h)
		} else {
			existing.SetPosition(x, y)
			existing.SetSize(w, h)
		}
		existing.SetZoom(zoom)
		return nil
	}

	win := a.wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:              title,
		Width:              w,
		Height:             h,
		InitialPosition:    application.WindowXY,
		X:                  x,
		Y:                  y,
		Frameless:          false,
		AlwaysOnTop:        true,
		DisableResize:      true,
		Hidden:             false,
		Zoom:               zoom,
		ZoomControlEnabled: true,
		URL:                parsed.String(),
		BackgroundType:     application.BackgroundTypeSolid,
		BackgroundColour:   application.NewRGBA(24, 24, 27, 255),
		Windows: application.WindowsWindow{
			HiddenOnTaskbar: true,
			ExStyle:         WS_EX_TOOLWINDOW,
		},
	})

	a.webAppMu.Lock()
	a.webAppWindows[appID] = win
	a.webAppMu.Unlock()

	win.OnWindowEvent(events.Common.WindowClosing, func(_ *application.WindowEvent) {
		a.webAppMu.Lock()
		if a.webAppWindows[appID] == win {
			delete(a.webAppWindows, appID)
		}
		if a.activeWebAppID == appID {
			a.activeWebAppID = ""
		}
		a.webAppMu.Unlock()
		go a.TrimMemory()
	})

	win.Show()
	if hwnd := uintptr(win.NativeWindow()); hwnd != 0 {
		positionOwnedWebAppHwnd(hwnd, a.getHwnd(), x, y, w, h)
	} else {
		win.SetPosition(x, y)
		win.SetSize(w, h)
	}
	win.SetZoom(zoom)

	return nil
}

func (a *App) getActiveWebAppWindow() *application.WebviewWindow {
	a.webAppMu.Lock()
	defer a.webAppMu.Unlock()
	if a.activeWebAppID == "" || a.webAppWindows == nil {
		return nil
	}
	return a.webAppWindows[a.activeWebAppID]
}

// SyncWebAppViewportBounds repositions and resizes the active embedded Web App window.
func (a *App) SyncWebAppViewportBounds(x, y, w, h int) {
	win := a.getActiveWebAppWindow()
	if win == nil || w < 50 || h < 50 {
		return
	}
	if hwnd := uintptr(win.NativeWindow()); hwnd != 0 {
		const swpNoZOrder = 0x0004
		_, _, _ = procSetWindowPos.Call(
			hwnd,
			0,
			uintptr(x),
			uintptr(y),
			uintptr(w),
			uintptr(h),
			swpNoZOrder|SWP_NOACTIVATE,
		)
		return
	}
	win.SetPosition(x, y)
	win.SetSize(w, h)
}

// SetWebAppViewportVisible hides or shows the active embedded Web App window without stealing focus.
func (a *App) SetWebAppViewportVisible(visible bool) {
	setHwndVisible(a.getActiveWebAppWindow(), visible)
}

// SetWebAppViewportZoom updates the zoom magnification of the active embedded Web App window.
func (a *App) SetWebAppViewportZoom(zoom float64) {
	win := a.getActiveWebAppWindow()
	if win == nil {
		return
	}
	if zoom < 0.5 {
		zoom = 0.5
	} else if zoom > 1.5 {
		zoom = 1.5
	}
	win.SetZoom(zoom)
}

// ReloadWebAppViewport reloads the active embedded Web App window.
func (a *App) ReloadWebAppViewport() {
	if win := a.getActiveWebAppWindow(); win != nil {
		win.Reload()
	}
}

// CloseWebAppByID closes a specific open Web App window and trims memory.
func (a *App) CloseWebAppByID(id string) {
	a.webAppMu.Lock()
	win := a.webAppWindows[id]
	delete(a.webAppWindows, id)
	if a.activeWebAppID == id {
		a.activeWebAppID = ""
	}
	a.webAppMu.Unlock()
	if win != nil {
		win.Close()
		go a.TrimMemory()
	}
}

// CloseWebAppViewport closes all open embedded Web App windows and trims memory.
func (a *App) CloseWebAppViewport() {
	a.webAppMu.Lock()
	windowsToClose := make([]*application.WebviewWindow, 0, len(a.webAppWindows))
	for _, w := range a.webAppWindows {
		if w != nil {
			windowsToClose = append(windowsToClose, w)
		}
	}
	a.webAppWindows = make(map[string]*application.WebviewWindow)
	a.activeWebAppID = ""
	a.webAppMu.Unlock()
	for _, w := range windowsToClose {
		w.Close()
	}
	if len(windowsToClose) > 0 {
		go a.TrimMemory()
	}
}

// OpenWebAppInExternalBrowser opens a validated Web App URL in the user's default browser.
func (a *App) OpenWebAppInExternalBrowser(rawURL string) error {
	parsed, err := normalizeWebAppURL(rawURL)
	if err != nil {
		return err
	}
	cmd := exec.Command("cmd", "/c", "start", "", parsed.String())
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Start()
}

// FetchWebAppFavicon retrieves a PNG favicon for a user-added website as a base64 data URI.
func (a *App) FetchWebAppFavicon(rawURL string) string {
	parsed, err := normalizeWebAppURL(rawURL)
	if err != nil {
		return ""
	}
	faviconURL := "https://www.google.com/s2/favicons?domain=" + url.QueryEscape(parsed.Hostname()) + "&sz=64"
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, faviconURL, nil)
	if err != nil {
		return ""
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil || resp == nil {
		return ""
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 128*1024))
	if err != nil || len(data) == 0 {
		return ""
	}
	contentType := strings.ToLower(strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0]))
	switch contentType {
	case "image/png", "image/jpeg", "image/webp", "image/x-icon", "image/vnd.microsoft.icon":
	default:
		contentType = "image/png"
	}
	return "data:" + contentType + ";base64," + base64.StdEncoding.EncodeToString(data)
}
