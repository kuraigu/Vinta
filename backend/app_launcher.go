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
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf16"

	"golang.org/x/sys/windows"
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

const (
	desktopAppsCacheFile    = "desktop_apps_cache.json"
	desktopAppsCacheVersion = 1
	desktopAppsUpdatedEvent = "desktop-apps-updated"
	launcherRefreshCooldown = 5 * time.Minute
)

type desktopAppsDiskCache struct {
	Version   int              `json:"version"`
	UpdatedAt int64            `json:"updatedAt"`
	Items     []WindowsAppItem `json:"items"`
}

var (
	launcherCacheMu      sync.Mutex
	launcherFetchMu      sync.Mutex
	launcherCache        []WindowsAppItem
	launcherLastScanTime time.Time
	launcherRefreshInFly bool
)

func shouldSkipShortcutName(lowerName string) bool {
	skipTerms := []string{
		"uninstall", "uninst", "readme", "release notes", "documentation",
		"help", "manual", "license", "changelog", "diagnostic", "troubleshoot",
		"website", "visit ", "donate", "bug report", "developer command prompt",
		"developer powershell", "native tools", "redistributable", "(x86)",
		"recovery drive", "about ", "administrative tools", "windows tools",
		"configure ", "component services", "computer management", "defragment",
		"disk cleanup", "event viewer", "iscsi initiator", "odbc data sources",
		"performance monitor", "print management", "registry editor",
		"resource monitor", "steps recorder", "system configuration",
		"system information", "task scheduler", "windows fax and scan",
		"windows memory diagnostic", "character map", "narrator", "magnifier",
		"on-screen keyboard", "live captions", "voice access", "quick assist",
		"get started", "get help", "feedback hub", "mixed reality",
		"windows backup", "tips", "cortana",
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
	if strings.HasPrefix(lowerID, "microsoft.windows.") || strings.HasPrefix(lowerID, "microsoftwindows.") {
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
		"microsoft.bing",
		"microsoft.bioenrollment",
		"microsoft.copilot",
		"microsoft.creddialoghost",
		"microsoft.desktopappinstaller",
		"microsoft.ecapp",
		"microsoft.gethelp",
		"microsoft.getstarted",
		"microsoft.heifimageextension",
		"microsoft.languageexperiencepack",
		"microsoft.lockapp",
		"microsoft.messaging",
		"microsoft.microsoft3dviewer",
		"microsoft.microsoftedgedevtoolsclient",
		"microsoft.microsoftsolitairecollection",
		"microsoft.mixedreality",
		"microsoft.oneconnect",
		"microsoft.people",
		"microsoft.ppiprojection",
		"microsoft.print3d",
		"microsoft.rawimageextension",
		"microsoft.screensketch",
		"microsoft.storepurchaseapp",
		"microsoft.vp9videoextensions",
		"microsoft.wallet",
		"microsoft.webpimageextension",
		"microsoft.widgetsplatformruntime",
		"microsoft.win32webviewhost",
		"microsoft.windowsappruntime",
		"microsoft.windowsfeedbackhub",
		"microsoft.windowsmaps",
		"microsoft.xbox",
		"microsoft.yourphone",
		"microsoft.zunemusic",
		"microsoft.zunevideo",
		"microsoft.549981c3f5f10",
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

func desktopAppsCachePath() string {
	return filepath.Join(GetAppDataDir(), desktopAppsCacheFile)
}

func cloneWindowsAppItems(items []WindowsAppItem) []WindowsAppItem {
	if len(items) == 0 {
		return []WindowsAppItem{}
	}
	out := make([]WindowsAppItem, len(items))
	copy(out, items)
	return out
}

func windowsAppCatalogEqual(a, b []WindowsAppItem) bool {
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

func loadDesktopAppsCacheWithMeta(path string) ([]WindowsAppItem, int64, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, 0, err
	}
	var payload desktopAppsDiskCache
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, 0, err
	}
	if payload.Version != desktopAppsCacheVersion || len(payload.Items) == 0 {
		return nil, 0, fmt.Errorf("invalid or empty desktop apps cache")
	}
	return payload.Items, payload.UpdatedAt, nil
}

func loadDesktopAppsCache(path string) ([]WindowsAppItem, error) {
	items, _, err := loadDesktopAppsCacheWithMeta(path)
	return items, err
}

func saveDesktopAppsCache(path string, items []WindowsAppItem) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	payload := desktopAppsDiskCache{
		Version:   desktopAppsCacheVersion,
		UpdatedAt: time.Now().Unix(),
		Items:     items,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "desktop_apps_cache_*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

func scanInstalledWindowsApps(parentCtx context.Context) []WindowsAppItem {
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

	if parentCtx == nil {
		parentCtx = context.Background()
	}
	ctx, cancel := context.WithTimeout(parentCtx, 10*time.Second)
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
		ni := strings.ToLower(items[i].Name)
		nj := strings.ToLower(items[j].Name)
		if ni != nj {
			return ni < nj
		}
		return items[i].ID < items[j].ID
	})

	return items
}

func (a *App) emitDesktopAppsUpdated(items []WindowsAppItem) {
	if a == nil || a.wailsApp == nil {
		return
	}
	a.wailsApp.Event.Emit(desktopAppsUpdatedEvent, items)
}

func (a *App) triggerBackgroundAppsRefresh(
	cachePath string,
	scanFn func(context.Context) []WindowsAppItem,
	emitFn func([]WindowsAppItem),
) {
	launcherCacheMu.Lock()
	if launcherRefreshInFly {
		launcherCacheMu.Unlock()
		return
	}
	launcherRefreshInFly = true
	launcherCacheMu.Unlock()

	go func() {
		defer func() {
			launcherCacheMu.Lock()
			launcherRefreshInFly = false
			launcherCacheMu.Unlock()
		}()

		ctx := context.Background()
		if a != nil {
			ctx = a.lifecycleContext()
		}
		if ctx.Err() != nil {
			return
		}

		launcherFetchMu.Lock()
		fresh := scanFn(ctx)
		if ctx.Err() != nil {
			launcherFetchMu.Unlock()
			return
		}

		launcherCacheMu.Lock()
		changed := !windowsAppCatalogEqual(launcherCache, fresh)
		launcherCache = cloneWindowsAppItems(fresh)
		launcherLastScanTime = time.Now()
		launcherCacheMu.Unlock()
		launcherFetchMu.Unlock()

		if changed {
			_ = saveDesktopAppsCache(cachePath, fresh)
			if emitFn != nil {
				emitFn(cloneWindowsAppItems(fresh))
			}
		}
		debug.FreeOSMemory()
	}()
}

func (a *App) getInstalledWindowsAppsWith(
	forceRefresh bool,
	cachePath string,
	scanFn func(context.Context) []WindowsAppItem,
	emitFn func([]WindowsAppItem),
) ([]WindowsAppItem, error) {
	if !forceRefresh {
		launcherCacheMu.Lock()
		if len(launcherCache) > 0 {
			cached := cloneWindowsAppItems(launcherCache)
			needsRefresh := launcherLastScanTime.IsZero() || time.Since(launcherLastScanTime) >= launcherRefreshCooldown
			launcherCacheMu.Unlock()
			if needsRefresh {
				a.triggerBackgroundAppsRefresh(cachePath, scanFn, emitFn)
			}
			return cached, nil
		}
		launcherCacheMu.Unlock()

		if diskItems, err := loadDesktopAppsCache(cachePath); err == nil && len(diskItems) > 0 {
			launcherCacheMu.Lock()
			if len(launcherCache) == 0 {
				launcherCache = cloneWindowsAppItems(diskItems)
			}
			cached := cloneWindowsAppItems(launcherCache)
			needsRefresh := launcherLastScanTime.IsZero() || time.Since(launcherLastScanTime) >= launcherRefreshCooldown
			launcherCacheMu.Unlock()
			if needsRefresh {
				a.triggerBackgroundAppsRefresh(cachePath, scanFn, emitFn)
			}
			return cached, nil
		}
	}

	launcherFetchMu.Lock()
	defer launcherFetchMu.Unlock()

	if !forceRefresh {
		launcherCacheMu.Lock()
		if len(launcherCache) > 0 {
			cached := cloneWindowsAppItems(launcherCache)
			launcherCacheMu.Unlock()
			return cached, nil
		}
		launcherCacheMu.Unlock()
	}

	ctx := context.Background()
	if a != nil {
		ctx = a.lifecycleContext()
	}
	items := scanFn(ctx)

	launcherCacheMu.Lock()
	launcherCache = cloneWindowsAppItems(items)
	launcherLastScanTime = time.Now()
	launcherCacheMu.Unlock()

	_ = saveDesktopAppsCache(cachePath, items)
	return cloneWindowsAppItems(items), nil
}

// PrewarmDesktopAppsCache asynchronously hydrates the in-memory desktop apps catalog
// from desktop_apps_cache.json on startup and starts a singleflight background refresh.
func (a *App) PrewarmDesktopAppsCache() {
	a.prewarmDesktopAppsCacheWith(
		desktopAppsCachePath(),
		scanInstalledWindowsApps,
		a.emitDesktopAppsUpdated,
	)
}

func (a *App) prewarmDesktopAppsCacheWith(
	cachePath string,
	scanFn func(context.Context) []WindowsAppItem,
	emitFn func([]WindowsAppItem),
) {
	go func() {
		const freshCacheTTL = 30 * time.Minute
		var updatedAt int64
		if diskItems, ts, err := loadDesktopAppsCacheWithMeta(cachePath); err == nil && len(diskItems) > 0 {
			updatedAt = ts
			launcherCacheMu.Lock()
			if len(launcherCache) == 0 {
				launcherCache = cloneWindowsAppItems(diskItems)
			}
			launcherCacheMu.Unlock()
		}
		if updatedAt > 0 && time.Since(time.Unix(updatedAt, 0)) < freshCacheTTL {
			return
		}
		// Defer stale/missing PowerShell app scanning so it does not compete with cold-start rendering.
		time.AfterFunc(15*time.Second, func() {
			if a.stopCtx != nil && a.stopCtx.Err() != nil {
				return
			}
			a.triggerBackgroundAppsRefresh(cachePath, scanFn, emitFn)
		})
	}()
}

// GetInstalledWindowsApps discovers Start Menu .lnk shortcuts and UWP apps.
// On cold start it returns the persistent disk cache immediately when available and
// triggers a singleflight non-blocking background refresh that emits "desktop-apps-updated"
// only when the catalog changes.
func (a *App) GetInstalledWindowsApps(forceRefresh bool) ([]WindowsAppItem, error) {
	return a.getInstalledWindowsAppsWith(
		forceRefresh,
		desktopAppsCachePath(),
		scanInstalledWindowsApps,
		a.emitDesktopAppsUpdated,
	)
}

func shellExecuteOpen(target string) error {
	verb, err := windows.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	targetPtr, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, verb, targetPtr, nil, nil, windows.SW_SHOWNORMAL)
}

// LaunchWindowsApp starts a discovered Start Menu shortcut or shell:AppsFolder target.
func (a *App) LaunchWindowsApp(target string) error {
	trimmed := strings.TrimSpace(target)
	if trimmed == "" {
		return fmt.Errorf("empty launch target")
	}
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, `shell:appsfolder\`) {
		return shellExecuteOpen(trimmed)
	}
	clean := filepath.Clean(trimmed)
	if !strings.EqualFold(filepath.Ext(clean), ".lnk") {
		return fmt.Errorf("unsupported application target")
	}
	info, err := os.Stat(clean)
	if err != nil || info.IsDir() {
		return fmt.Errorf("application shortcut not found")
	}
	return shellExecuteOpen(clean)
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

// OpenWebAppViewport opens or switches to a user-added website inside an isolated,
// Vinta-owned WebView2 host positioned flush inside WebAppPage's viewport bounds.
func (a *App) OpenWebAppViewport(id, _, rawURL string, x, y, w, h int, zoom float64) error {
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

	a.webAppMu.Lock()
	if a.webAppWindows == nil {
		a.webAppWindows = make(map[string]*webAppHost)
	}
	allowSuspend := !a.keepWebAppsAwake
	for k, existing := range a.webAppWindows {
		if k != appID && existing != nil {
			existing.setVisible(false, allowSuspend)
		}
	}
	existing := a.webAppWindows[appID]
	a.activeWebAppID = appID
	a.webAppMu.Unlock()

	if existing != nil {
		existing.setBounds(x, y, w, h)
		existing.setZoom(zoom)
		existing.setVisible(true, allowSuspend)
		return nil
	}

	host, err := newWebAppHost(a.getHwnd(), sanitizeWebAppProfileName(appID), parsed.String(), x, y, w, h, zoom)
	if err != nil {
		return err
	}
	host.onSuspended = func() {
		go a.TrimMemory()
	}

	a.webAppMu.Lock()
	a.webAppWindows[appID] = host
	a.webAppMu.Unlock()

	return nil
}

func (a *App) getActiveWebAppHost() (*webAppHost, bool) {
	a.webAppMu.Lock()
	defer a.webAppMu.Unlock()
	allowSuspend := !a.keepWebAppsAwake
	if a.activeWebAppID == "" || a.webAppWindows == nil {
		return nil, allowSuspend
	}
	return a.webAppWindows[a.activeWebAppID], allowSuspend
}

// SetKeepBackgroundWebAppsAwake controls whether hidden Web Apps are suspended via TrySuspend.
func (a *App) SetKeepBackgroundWebAppsAwake(awake bool) {
	a.webAppMu.Lock()
	a.keepWebAppsAwake = awake
	a.webAppMu.Unlock()
}

// SyncWebAppViewportBounds repositions and resizes the active embedded Web App window.
func (a *App) SyncWebAppViewportBounds(x, y, w, h int) {
	host, _ := a.getActiveWebAppHost()
	if host == nil || w < 50 || h < 50 {
		return
	}
	host.setBounds(x, y, w, h)
}

// SetWebAppViewportVisible hides or shows the active embedded Web App window without stealing focus,
// suspending inactive renderers via WebView2 TrySuspend when background keep-awake is disabled.
func (a *App) SetWebAppViewportVisible(visible bool) {
	host, allowSuspend := a.getActiveWebAppHost()
	if host == nil {
		return
	}
	host.setVisible(visible, allowSuspend)
}

// SetWebAppViewportTransientVisible hides or shows the active embedded Web App window
// for brief UI overlays (such as context menus or drags) without suspending the renderer.
func (a *App) SetWebAppViewportTransientVisible(visible bool) {
	host, _ := a.getActiveWebAppHost()
	if host == nil {
		return
	}
	host.setVisible(visible, false)
}

// SetWebAppViewportZoom updates the zoom magnification of the active embedded Web App window.
func (a *App) SetWebAppViewportZoom(zoom float64) {
	host, _ := a.getActiveWebAppHost()
	if host == nil {
		return
	}
	if zoom < 0.5 {
		zoom = 0.5
	} else if zoom > 1.5 {
		zoom = 1.5
	}
	host.setZoom(zoom)
}

// ReloadWebAppViewport reloads the active embedded Web App window.
func (a *App) ReloadWebAppViewport() {
	if host, _ := a.getActiveWebAppHost(); host != nil {
		host.reload()
	}
}

// SetWebAppCutoutRects applies rounded-corner clipping and subtracts viewport-local
// cutout rectangles from the active embedded Web App HWND so floating UI renders above it.
func (a *App) SetWebAppCutoutRects(rects []WebAppCutoutRect, cornerRadius int) {
	if host, _ := a.getActiveWebAppHost(); host != nil {
		host.setCutouts(rects, cornerRadius)
	}
}

// WebAppGoBack navigates backward in the active embedded Web App history.
func (a *App) WebAppGoBack() {
	if host, _ := a.getActiveWebAppHost(); host != nil {
		host.goBack()
	}
}

// WebAppGoForward navigates forward in the active embedded Web App history.
func (a *App) WebAppGoForward() {
	if host, _ := a.getActiveWebAppHost(); host != nil {
		host.goForward()
	}
}

// SetWebAppMuted mutes or unmutes a specific embedded Web App renderer.
func (a *App) SetWebAppMuted(appID string, muted bool) {
	a.webAppMu.Lock()
	host := a.webAppWindows[appID]
	a.webAppMu.Unlock()
	if host != nil {
		host.setUserMuted(muted)
	}
}

// GetWebAppCurrentURL returns the current navigated URL of the active embedded Web App.
func (a *App) GetWebAppCurrentURL() string {
	if host, _ := a.getActiveWebAppHost(); host != nil {
		return host.getCurrentURL()
	}
	return ""
}

// CloseWebAppByID closes a specific open Web App window and trims memory.
func (a *App) CloseWebAppByID(id string) {
	a.webAppMu.Lock()
	host := a.webAppWindows[id]
	delete(a.webAppWindows, id)
	if a.activeWebAppID == id {
		a.activeWebAppID = ""
	}
	a.webAppMu.Unlock()
	if host != nil {
		host.close()
		go a.TrimMemory()
	}
}

// CloseWebAppViewport closes all open embedded Web App windows and trims memory.
func (a *App) CloseWebAppViewport() {
	a.webAppMu.Lock()
	hostsToClose := make([]*webAppHost, 0, len(a.webAppWindows))
	for _, h := range a.webAppWindows {
		if h != nil {
			hostsToClose = append(hostsToClose, h)
		}
	}
	a.webAppWindows = make(map[string]*webAppHost)
	a.activeWebAppID = ""
	a.webAppMu.Unlock()
	for _, h := range hostsToClose {
		h.close()
	}
	if len(hostsToClose) > 0 {
		go a.TrimMemory()
	}
}

// GetWebAppDataSize calculates the disk usage of the isolated Web Apps WebView2 profile.
func (a *App) GetWebAppDataSize() (int64, error) {
	profileDir := getWebAppsProfileDir()
	var totalSize int64
	if _, err := os.Stat(profileDir); os.IsNotExist(err) {
		return 0, nil
	}
	_ = filepath.WalkDir(profileDir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d == nil || d.IsDir() {
			return nil
		}
		if info, infoErr := d.Info(); infoErr == nil {
			totalSize += info.Size()
		}
		return nil
	})
	return totalSize, nil
}

// ClearWebAppData wipes cookies, sign-ins, and site storage for embedded Web Apps
// without affecting Vinta's own WebView2 profile or localStorage settings.
func (a *App) ClearWebAppData() error {
	a.webAppMu.Lock()
	var anyHost *webAppHost
	openHosts := make([]*webAppHost, 0, len(a.webAppWindows))
	for _, h := range a.webAppWindows {
		if h != nil {
			openHosts = append(openHosts, h)
			if anyHost == nil {
				anyHost = h
			}
		}
	}
	a.webAppMu.Unlock()

	if len(openHosts) > 0 {
		for _, h := range openHosts {
			done := make(chan struct{})
			h.clearBrowsingData(done)
			select {
			case <-done:
			case <-time.After(5 * time.Second):
			}
			h.reload()
		}
		return nil
	}

	webAppEnvMu.Lock()
	hasEnv := webAppEnvPtr != 0
	webAppEnvMu.Unlock()

	if hasEnv {
		tempHost, hostErr := newWebAppHost(a.getHwnd(), "", "about:blank", -32000, -32000, 100, 100, 1.0)
		if hostErr == nil {
			tempHost.setVisible(false, false)
			defer tempHost.close()
			deadline := time.Now().Add(4 * time.Second)
			for time.Now().Before(deadline) {
				tempHost.mu.Lock()
				wv := tempHost.webview
				tempHost.mu.Unlock()
				if wv != 0 {
					done := make(chan struct{})
					tempHost.clearBrowsingData(done)
					select {
					case <-done:
					case <-time.After(5 * time.Second):
					}
					return nil
				}
				time.Sleep(50 * time.Millisecond)
			}
		}
	}

	profileDir := getWebAppsProfileDir()
	if entries, err := os.ReadDir(profileDir); err == nil {
		for _, entry := range entries {
			_ = os.RemoveAll(filepath.Join(profileDir, entry.Name()))
		}
	}
	return os.MkdirAll(profileDir, 0755)
}

// ClearWebAppSiteData clears cookies, sign-ins, and site storage for a single saved Web App's isolated profile.
func (a *App) ClearWebAppSiteData(id, rawURL string) error {
	appID := strings.TrimSpace(id)
	if appID == "" {
		appID = strings.TrimSpace(rawURL)
	}
	profileName := sanitizeWebAppProfileName(appID)

	a.webAppMu.Lock()
	targetHost := a.webAppWindows[appID]
	a.webAppMu.Unlock()

	if targetHost != nil {
		done := make(chan struct{})
		targetHost.clearBrowsingData(done)
		select {
		case <-done:
		case <-time.After(5 * time.Second):
		}
		targetHost.reload()
		return nil
	}

	tempHost, hostErr := newWebAppHost(a.getHwnd(), profileName, "about:blank", -32000, -32000, 100, 100, 1.0)
	if hostErr != nil {
		return hostErr
	}
	tempHost.setVisible(false, false)
	defer tempHost.close()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		tempHost.mu.Lock()
		wv := tempHost.webview
		tempHost.mu.Unlock()
		if wv != 0 {
			done := make(chan struct{})
			tempHost.clearBrowsingData(done)
			select {
			case <-done:
			case <-time.After(5 * time.Second):
			}
			return nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	return nil
}

// OpenWebAppInExternalBrowser opens a validated Web App URL in the user's default browser.
func (a *App) OpenWebAppInExternalBrowser(rawURL string) error {
	parsed, err := normalizeWebAppURL(rawURL)
	if err != nil {
		return err
	}
	return shellExecuteOpen(parsed.String())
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
	resp, err := sharedAPIClient.Do(req)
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
