// Package backend provides core application services and state management for Vinta.
package backend

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"Vinta/backend/services"
	"Vinta/pkg/winmem"
)

// screenWidth and screenHeight cache the display dimensions for window bounds centering.
var screenWidth, screenHeight int

// App represents the primary application orchestrator and Wails v3 service bridge.
type App struct {
	ctx                      context.Context
	stopCtx                  context.Context
	stopCancel               context.CancelFunc
	wailsApp                 *application.App
	window                   *application.WebviewWindow
	devWindow                *application.WebviewWindow
	webAppMu                 sync.Mutex
	webAppWindows            map[string]*webAppHost
	activeWebAppID           string
	keepWebAppsAwake         bool
	aiHooks                  *aiHooksManager
	winDndMu                 sync.Mutex
	winDndWatching           bool
	winDndStopCh             chan struct{}
	winDndSubHandle          uintptr
	icon                     []byte
	pillW                    int
	pillH                    int
	pillR                    int
	restingW                 int
	restingH                 int
	restingR                 int
	offsetX                  int
	devW                     int
	devH                     int
	devExtra                 int
	satellitesMu             sync.RWMutex
	satellites               map[string]SatelliteBounds
	tooltipsMu               sync.RWMutex
	tooltips                 map[string]TooltipBounds
	scale                    float64
	isHidden                 bool
	autoHideBorderless       bool
	relocateOnFullscreen     bool
	returnOnFullscreenExit   bool
	autoHideMu               sync.RWMutex
	updaterMu                sync.Mutex
	downloadCancel           context.CancelFunc
	downloadPaused           bool
	activeDownloadURL        string
	activeChecksumURL        string
	pendingInstallPath       string
	stagedUpdateApplied      bool
	customUpdateRepo         string
	fullscreenRelocatedMu    sync.Mutex
	hasSyncedBounds          bool
	isFullscreenRelocated    bool
	originalFullscreenOffset int
	isDisconnectedRelocated  bool
	savedDisconnectOffset    int
	fullscreenTriggerHwnd    uintptr
	fullscreenTriggerMonID   int
	pillHitMu                sync.RWMutex
	pillHitRects             []pillHitBounds
	hitRectsVersion          uint64
	rawInputRegistered       bool
	hitTestSignal            chan struct{}
	hitTestEvalMu            sync.Mutex
	hitTestMissStart         time.Time
	hitTestForceOutStart     time.Time
	hitTestWasButtonDown     bool
	hitTestLastRectsVer      uint64
	hitTestRectsScratch      []pillHitBounds
	uiScale                  float64
	overlayHeight            int
	undockedMode             bool
	isForceInteractive       bool
	// Tracks whether WS_EX_TRANSPARENT is currently cleared on the overlay HWND so mouse
	// events go to WebView2 instead of clicking through to desktop windows behind Vinta.
	// Protected by pillHitMu.
	isCurrentlyInteractive bool
	isOutboundDragging     bool
	initialShowOnce        sync.Once
	themeService           *ThemeService
	displayListenerHwnd    atomic.Uintptr
	gamingActive           atomic.Bool
	kbdSoundLoadMu         sync.Mutex
	kbdSoundMu             sync.Mutex
	kbdSoundInitialized    bool
	kbdSoundConfig         KeyboardSoundConfig
	kbdSoundLoadedPack     string
	kbdSoundFilter         kbdRepeatFilter
	kbdPreviewSeq          atomic.Uint64
}

// NewApp initializes and returns a new App instance.
func NewApp(icon []byte) *App {
	smwVal, _, _ := user32.NewProc("GetSystemMetrics").Call(0)
	smhVal, _, _ := user32.NewProc("GetSystemMetrics").Call(1)
	sw := int(smwVal)
	sh := int(smhVal)
	if sw <= 0 {
		sw = 1920
	}
	if sh <= 0 {
		sh = 1080
	}
	screenWidth = sw
	screenHeight = sh

	stopCtx, stopCancel := context.WithCancel(context.Background())

	return &App{
		stopCtx:                stopCtx,
		stopCancel:             stopCancel,
		icon:                   icon,
		pillW:                  340,
		pillH:                  34,
		pillR:                  24,
		scale:                  1.0,
		uiScale:                1.0,
		autoHideBorderless:     false,
		relocateOnFullscreen:   true,
		returnOnFullscreenExit: false,
		tooltips:               make(map[string]TooltipBounds),
		hitTestSignal:          make(chan struct{}, 1),
		themeService:           NewThemeService(),
	}
}

// Setup initializes the Wails v3 application instance, window hooks, and native system tray.
func (a *App) Setup(wailsApp *application.App, win *application.WebviewWindow) {
	defer SetupPanicRecovery()
	a.wailsApp = wailsApp
	a.window = win
	if wailsApp != nil {
		a.ctx = wailsApp.Context()
		wailsApp.Event.On("cancel-fullscreen-relocate", func(_ *application.CustomEvent) {
			a.CancelFullscreenRelocate()
		})
		wailsApp.Event.On("set-autohide-borderless", func(e *application.CustomEvent) {
			if enabled, ok := e.Data.(bool); ok {
				a.SetAutoHideBorderless(enabled)
			}
		})
		wailsApp.Event.On("send-native-notification", func(e *application.CustomEvent) {
			if data, ok := e.Data.(map[string]interface{}); ok {
				title, _ := data["title"].(string)
				msg, _ := data["message"].(string)
				if title != "" || msg != "" {
					a.SendNativeNotification(title, msg)
				}
			}
		})
		wailsApp.Event.On("devtest:open-devtools", func(_ *application.CustomEvent) {
			if a.IsTestMode() && a.window != nil {
				a.window.OpenDevTools()
			}
		})
		wailsApp.Event.On("audio-mixer-watch", func(e *application.CustomEvent) {
			if active, ok := e.Data.(bool); ok {
				services.SetAudioMixerWatch(active)
			}
		})
	}

	disableProcessPowerThrottling()
	a.initAIHooks()

	smwVal, _, _ := user32.NewProc("GetSystemMetrics").Call(0)
	smhVal, _, _ := user32.NewProc("GetSystemMetrics").Call(1)
	if smwVal > 0 {
		screenWidth = int(smwVal)
	} else if screenWidth <= 0 {
		screenWidth = 1920
	}
	if smhVal > 0 {
		screenHeight = int(smhVal)
	} else if screenHeight <= 0 {
		screenHeight = 1080
	}

	var initOnce sync.Once
	applyInit := func(hwnd uintptr) {
		if hwnd == 0 {
			return
		}
		initOnce.Do(func() {
			cachedHwndMu.Lock()
			cachedWindowHwnd = hwnd
			cachedHwndMu.Unlock()

			gwlStyle := int32(GWL_STYLE)
			baseStyle, _, _ := procGetWindowLong.Call(hwnd, uintptr(gwlStyle))
			baseStyle = (baseStyle | WS_POPUP) &^ (WS_CAPTION | WS_THICKFRAME | WS_SYSMENU)
			_, _, _ = procSetWindowLong.Call(hwnd, uintptr(gwlStyle), baseStyle)

			gwl := int32(GWL_EXSTYLE)
			style, _, _ := procGetWindowLong.Call(hwnd, uintptr(gwl))
			style = (style | WS_EX_TOOLWINDOW | WS_EX_TOPMOST | WS_EX_NOACTIVATE | WS_EX_LAYERED | WS_EX_TRANSPARENT) &^ WS_EX_APPWINDOW
			_, _, _ = procSetWindowLong.Call(hwnd, uintptr(gwl), style)

			if procDwmSetWindowAttribute.Find() == nil {
				ncPolicy := uint32(DWMNCRP_DISABLED)
				transitionsDisabled := uint32(1)
				_, _, _ = procDwmSetWindowAttribute.Call(hwnd, DWMWA_NCRENDERING_POLICY, uintptr(unsafe.Pointer(&ncPolicy)), 4)
				_, _, _ = procDwmSetWindowAttribute.Call(hwnd, DWMWA_TRANSITIONS_FORCEDISABLED, uintptr(unsafe.Pointer(&transitionsDisabled)), 4)
			}

			initAlpha := uintptr(0)
			if a.IsTestMode() {
				initAlpha = 255
			}
			_, _, _ = procSetLayeredWindowAttrs.Call(hwnd, 0, initAlpha, 2)

			_, _, _ = procSetWindowRgn.Call(hwnd, 0, 0)

			a.setupForegroundEventHook(hwnd)

			vLeft, vTop, vWidth, vHeight, _, monitors := GetDisplayMetrics()
			a.pillHitMu.RLock()
			uiScale := a.uiScale
			a.pillHitMu.RUnlock()
			overlayHeight := ComputeOverlayHeightForScale(vTop, vHeight, monitors, uiScale, a.effectiveScale())
			a.pillHitMu.Lock()
			a.overlayHeight = overlayHeight
			a.pillHitMu.Unlock()
			if vWidth > 0 {
				_, _, _ = procSetWindowPos.Call(
					hwnd,
					uintptr(^uintptr(0)),
					uintptr(int32(vLeft)), uintptr(int32(vTop)),
					uintptr(vWidth), uintptr(overlayHeight),
					SWP_NOACTIVATE|SWP_NOOWNERZORDER|SWP_FRAMECHANGED,
				)
			}

			primaryCenter := (vWidth / 2)
			for _, mon := range monitors {
				if mon.IsPrimary {
					primaryCenter = (mon.Left - vLeft) + (mon.Width / 2)
					break
				}
			}
			initW := int32(360)
			initH := int32(50)
			initLeft := int32(primaryCenter) - (initW / 2)
			initTop := int32(0)
			a.pillHitMu.Lock()
			if len(a.pillHitRects) == 0 {
				a.pillHitRects = []pillHitBounds{{
					left:   initLeft,
					top:    initTop,
					right:  initLeft + initW,
					bottom: initTop + initH,
				}}
			}
			a.pillHitMu.Unlock()

			go services.StartServicesListener()

			a.startHitTestingLoop(hwnd)
		})
	}

	if win != nil {
		win.OnWindowEvent(events.Common.WindowShow, func(_ *application.WindowEvent) {
			if h := uintptr(win.NativeWindow()); h != 0 {
				applyInit(h)
			}
		})
		win.OnWindowEvent(events.Windows.WindowShow, func(_ *application.WindowEvent) {
			if h := uintptr(win.NativeWindow()); h != 0 {
				applyInit(h)
			}
		})
		win.OnWindowEvent(events.Common.WindowRuntimeReady, func(_ *application.WindowEvent) {
			if h := uintptr(win.NativeWindow()); h != 0 {
				applyInit(h)
				if a.IsTestMode() {
					_, _, _ = procSetLayeredWindowAttrs.Call(h, 0, 255, 2)
					_, _, _ = procShowWindow.Call(h, 4) // SW_SHOWNOACTIVATE
				}
			}
			services.SetFrontendReady(true)
			if a.IsTestMode() && a.window != nil {
				a.window.Show()
			}
		})
		win.OnWindowEvent(events.Common.WindowClosing, func(_ *application.WindowEvent) {
			a.shutdownKeyboardSound()
			a.stopWindowsDND()
			services.SetFrontendReady(false)
			services.StopServicesListener()
		})
		win.OnWindowEvent(events.Common.WindowFilesDropped, func(event *application.WindowEvent) {
			if event == nil || event.Context() == nil || a.IsOutboundDragging() {
				return
			}
			dropped := event.Context().DroppedFiles()
			if len(dropped) > 0 && wailsApp != nil {
				wailsApp.Event.Emit("vinta-files-dropped", dropped)
			}
		})

		go func() {
			if a.IsTestMode() {
				time.Sleep(300 * time.Millisecond)
			} else {
				time.Sleep(3000 * time.Millisecond)
			}
			a.initialShowOnce.Do(func() {
				if h := a.getHwnd(); h != 0 {
					_, _, _ = procSetLayeredWindowAttrs.Call(h, 0, 255, 2)
					_, _, _ = procShowWindow.Call(h, 4) // SW_SHOWNOACTIVATE
				}
				if a.window != nil {
					a.window.Show()
				}
			})
		}()
	}

	go func() {
		for i := 0; i < 400; i++ {
			if win != nil {
				if h := uintptr(win.NativeWindow()); h != 0 {
					applyInit(h)
					return
				}
			}
			if h := getMyWindowHwnd(); h != 0 {
				applyInit(h)
				return
			}
			time.Sleep(50 * time.Millisecond)
		}
	}()

	a.StartBackgroundUpdateChecker()
	a.StartBackgroundUsagePing()
	go a.SyncAutostartOnBoot()

	go func() {
		time.Sleep(600 * time.Millisecond)
		toggleHk := "Alt+Shift+V"
		quickNotesHk := "Alt+Shift+N"
		modeSwitchHk := "Alt+Shift+D"
		desktopAppsHk := "Alt+Shift+A"
		appsLauncherHk := "Alt+Shift+K"
		omniSearchHk := "Alt+Shift+P"
		captureFullHk := "Alt+Shift+S"
		captureRegionHk := "Alt+Shift+X"
		captureRecordHk := "Alt+Shift+R"

		if settingsJSON, err := a.GetSettings(); err == nil && settingsJSON != "" && settingsJSON != "{}" {
			var m map[string]any
			if json.Unmarshal([]byte(settingsJSON), &m) == nil {
				if hk, ok := m["vinta_global_hotkey"].(string); ok && strings.TrimSpace(hk) != "" {
					toggleHk = strings.TrimSpace(hk)
				}
				if hk, ok := m["vinta_hotkey_quick_notes"].(string); ok && strings.TrimSpace(hk) != "" {
					quickNotesHk = strings.TrimSpace(hk)
				}
				if hk, ok := m["vinta_hotkey_mode_switch"].(string); ok && strings.TrimSpace(hk) != "" {
					modeSwitchHk = strings.TrimSpace(hk)
				}
				if hk, ok := m["vinta_hotkey_desktop_apps"].(string); ok && strings.TrimSpace(hk) != "" {
					desktopAppsHk = strings.TrimSpace(hk)
				}
				if hk, ok := m["vinta_hotkey_apps_launcher"].(string); ok && strings.TrimSpace(hk) != "" {
					appsLauncherHk = strings.TrimSpace(hk)
				}
				if hk, ok := m["vinta_hotkey_omni_search"].(string); ok && strings.TrimSpace(hk) != "" {
					omniSearchHk = strings.TrimSpace(hk)
				}
				if hk, ok := m["vinta_hotkey_capture_full"].(string); ok && strings.TrimSpace(hk) != "" {
					captureFullHk = strings.TrimSpace(hk)
				}
				if hk, ok := m["vinta_hotkey_capture_region"].(string); ok && strings.TrimSpace(hk) != "" {
					captureRegionHk = strings.TrimSpace(hk)
				}
				if hk, ok := m["vinta_hotkey_capture_record"].(string); ok && strings.TrimSpace(hk) != "" {
					captureRecordHk = strings.TrimSpace(hk)
				}
			}
		}
		_, _ = a.RegisterNamedGlobalShortcut("toggle", toggleHk)
		_, _ = a.RegisterNamedGlobalShortcut("quick_notes", quickNotesHk)
		_, _ = a.RegisterNamedGlobalShortcut("mode_switch", modeSwitchHk)
		_, _ = a.RegisterNamedGlobalShortcut("desktop_apps", desktopAppsHk)
		_, _ = a.RegisterNamedGlobalShortcut("apps_launcher", appsLauncherHk)
		_, _ = a.RegisterNamedGlobalShortcut("omni_search", omniSearchHk)
		_, _ = a.RegisterNamedGlobalShortcut("capture_full", captureFullHk)
		_, _ = a.RegisterNamedGlobalShortcut("capture_region", captureRegionHk)
		_, _ = a.RegisterNamedGlobalShortcut("capture_record", captureRecordHk)
	}()

	if wailsApp != nil {
		systray := wailsApp.SystemTray.New()
		systray.SetIcon(a.icon)
		systray.SetDarkModeIcon(a.icon)
		systray.SetTooltip("Vinta Adaptive Island")
		systray.OnClick(func() {
			a.ShowFromTray()
		})

		menu := wailsApp.NewMenu()
		menu.Add("Show Vinta").OnClick(func(_ *application.Context) {
			a.ShowFromTray()
		})
		menu.Add("Settings").OnClick(func(_ *application.Context) {
			if app := application.Get(); app != nil {
				app.Event.Emit("open-settings")
			}
		})
		menu.Add("Reset Island Position").OnClick(func(_ *application.Context) {
			if app := application.Get(); app != nil {
				app.Event.Emit("reset-position")
			}
		})
		menu.Add("Clean Memory").OnClick(func(_ *application.Context) {
			go func() {
				res, _ := a.CleanGameModeMemory(winmem.Options{
					WorkingSets:        true,
					LowPriorityStandby: true,
					ModifiedPageList:   true,
				})
				if app := application.Get(); app != nil {
					app.Event.Emit("vinta:memory-cleaned", res)
				}
			}()
		})
		menu.AddSeparator()
		menu.Add("Toggle Theme").OnClick(func(_ *application.Context) {
			if app := application.Get(); app != nil {
				app.Event.Emit("toggle-theme")
			}
		})
		menu.Add("Show Tutorial").OnClick(func(_ *application.Context) {
			if app := application.Get(); app != nil {
				app.Event.Emit("open-onboarding")
			}
		})
		menu.AddSeparator()
		menu.Add("Quit Vinta").OnClick(func(_ *application.Context) {
			a.Quit()
		})

		systray.SetMenu(menu)

		wailsApp.OnShutdown(func() {
			a.shutdownKeyboardSound()
			a.CloseWebAppViewport()
			services.SetFrontendReady(false)
			services.StopServicesListener()
		})
	}

	restoreMouseSettingsIfOrphaned()
	a.PrewarmDesktopAppsCache()

	// Trim WebView2 and Go working-set pages once cold-start rendering has settled.
	time.AfterFunc(12*time.Second, func() {
		if a.stopCtx != nil && a.stopCtx.Err() != nil {
			return
		}
		a.TrimMemory()
	})
	a.startDiskCacheSweeper()
}

// Startup satisfies legacy startup calls if invoked.
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	go func() {
		time.Sleep(2 * time.Second)
		_, _ = a.GetInstalledWindowsApps(false)
	}()
}

// Shutdown stops native background listeners.
func (a *App) lifecycleContext() context.Context {
	if a.stopCtx != nil {
		return a.stopCtx
	}
	return context.Background()
}

// Shutdown cancels background goroutines and stops native service listeners on exit.
func (a *App) Shutdown(_ context.Context) {
	a.ApplyStagedUpdateOnExit()
	if a.stopCancel != nil {
		a.stopCancel()
	}
	a.stopClipboardMonitor()
	a.stopGameModeFpsMonitor()
	a.shutdownKeyboardSound()
	restoreGameModeStabilizer()
	restoreMouseSettingsIfOrphaned()
	a.cleanupCaptureResources()
	a.CloseWebAppViewport()
	services.StopServicesListener()
}

// SetDevWindow registers the developer tools window for lifecycle management.
func (a *App) SetDevWindow(win *application.WebviewWindow) {
	a.devWindow = win
}

// Quit terminates the application and all child windows.
func (a *App) Quit() {
	a.ApplyStagedUpdateOnExit()
	if a.stopCancel != nil {
		a.stopCancel()
	}
	a.stopClipboardMonitor()
	a.stopGameModeFpsMonitor()
	a.shutdownKeyboardSound()
	restoreGameModeStabilizer()
	restoreMouseSettingsIfOrphaned()
	a.cleanupCaptureResources()
	a.CloseWebAppViewport()
	services.StopServicesListener()

	go func() {
		time.Sleep(50 * time.Millisecond)

		if a.devWindow != nil {
			a.devWindow.Close()
		}

		if a.wailsApp != nil {
			a.wailsApp.Quit()
		} else if app := application.Get(); app != nil {
			app.Quit()
		}

		if a.window != nil {
			a.window.Close()
		}

		time.Sleep(100 * time.Millisecond)
		os.Exit(0)
	}()
}

// Greet returns a greeting string for the provided name.
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

// IsTestMode returns true if the application was compiled with the devtest tag.
func (a *App) IsTestMode() bool {
	return isTestModeSync()
}

// SetClipboardMonitoring satisfies existing frontend bindings as clipboard monitoring is retired.
func (a *App) SetClipboardMonitoring(copyEnabled bool, pasteEnabled bool) {
	_, _ = copyEnabled, pasteEnabled
}

// SendNativeNotification dispatches an OS toast notification via native Windows WinRT services.
func (a *App) SendNativeNotification(title string, message string) {
	services.SendNativeToast(title, message)
}

// updateWindowRegion is a no-op under the unclipped transparent canvas hit-testing architecture.
func (a *App) updateWindowRegion() {
}

// ListThemes returns all available built-in and user-installed themes.
func (a *App) ListThemes() ([]ThemeInfo, error) {
	if a.themeService == nil {
		a.themeService = NewThemeService()
	}
	return a.themeService.ListThemes()
}

// GetThemeCSS returns the CSS content for the specified theme ID.
func (a *App) GetThemeCSS(id string) (string, error) {
	if a.themeService == nil {
		a.themeService = NewThemeService()
	}
	return a.themeService.GetThemeCSS(id)
}

// ImportThemeDialog opens a native file dialog to import a .vintatheme package.
func (a *App) ImportThemeDialog() (*ThemeInfo, error) {
	if a.themeService == nil {
		a.themeService = NewThemeService()
	}
	return a.themeService.ImportThemeDialog()
}

// OpenThemesFolder launches Windows Explorer targeting %APPDATA%/FreeMatrix Studios/Vinta/themes.
func (a *App) OpenThemesFolder() error {
	if a.themeService == nil {
		a.themeService = NewThemeService()
	}
	return a.themeService.OpenThemesFolder()
}
