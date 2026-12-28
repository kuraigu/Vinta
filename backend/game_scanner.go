package backend

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// InstalledGame describes a game discovered by the launcher scanner or added manually.
type InstalledGame struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	ExeName string `json:"exeName"`
	ExePath string `json:"exePath"`
	Source  string `json:"source"`
	AppID   string `json:"appId,omitempty"`
}

var (
	gameModeCfgMu              sync.RWMutex
	gameModeEnabledExes        = make(map[string]struct{})
	gameModeFullscreenFallback = true
	gameModeConfigVersion      atomic.Uint64

	steamQuotedPairRe = regexp.MustCompile(`"([^"]+)"\s+"([^"]+)"`)
	launcherSuffixRe  = regexp.MustCompile(`(?i)\s*[-|]\s*(steam|epic games|gog galaxy|xbox)$`)
)

func cleanScannedGameName(name string) string {
	cleaned := strings.TrimSpace(name)
	cleaned = strings.ReplaceAll(cleaned, "™", "")
	cleaned = strings.ReplaceAll(cleaned, "®", "")
	cleaned = launcherSuffixRe.ReplaceAllString(cleaned, "")
	return strings.TrimSpace(cleaned)
}

// SetGameModeConfig updates the enabled game executable whitelist and fullscreen fallback flag.
func (a *App) SetGameModeConfig(enabledExes []string, fullscreenFallback bool) {
	next := make(map[string]struct{}, len(enabledExes))
	for _, exe := range enabledExes {
		norm := strings.ToLower(strings.TrimSpace(exe))
		if norm != "" {
			next[norm] = struct{}{}
		}
	}
	gameModeCfgMu.Lock()
	gameModeEnabledExes = next
	gameModeFullscreenFallback = fullscreenFallback
	gameModeConfigVersion.Add(1)
	gameModeCfgMu.Unlock()
}

func getGameModeConfig() (map[string]struct{}, bool) {
	gameModeCfgMu.RLock()
	defer gameModeCfgMu.RUnlock()
	return gameModeEnabledExes, gameModeFullscreenFallback
}

func isListedGameExe(exeName string) bool {
	norm := strings.ToLower(strings.TrimSpace(exeName))
	if norm == "" {
		return false
	}
	exes, _ := getGameModeConfig()
	_, ok := exes[norm]
	return ok
}

// ScanInstalledGames scans Steam, Epic Games, GOG, and Start Menu shortcuts for installed games.
func (a *App) ScanInstalledGames() []InstalledGame {
	seen := make(map[string]struct{})
	results := make([]InstalledGame, 0, 32)

	addGame := func(g InstalledGame) {
		g.Name = cleanScannedGameName(g.Name)
		g.ExePath = filepath.Clean(strings.TrimSpace(g.ExePath))
		if g.ExeName == "" && g.ExePath != "" {
			g.ExeName = filepath.Base(g.ExePath)
		}
		g.ExeName = strings.TrimSpace(g.ExeName)
		if g.Name == "" || (g.ExeName == "" && g.ExePath == "") {
			return
		}
		key := strings.ToLower(g.ExePath)
		if key == "." || key == "" {
			key = strings.ToLower(g.ExeName)
		}
		if _, exists := seen[key]; exists {
			return
		}
		seen[key] = struct{}{}
		if g.ID == "" {
			g.ID = strings.ToLower(g.Source) + ":" + strings.ToLower(g.ExeName)
		}
		results = append(results, g)
	}

	for _, g := range scanSteamGames() {
		addGame(g)
	}
	for _, g := range scanEpicGames() {
		addGame(g)
	}
	for _, g := range scanGOGGames() {
		addGame(g)
	}
	for _, g := range scanStartMenuGameShortcuts() {
		addGame(g)
	}

	sort.Slice(results, func(i, j int) bool {
		return strings.ToLower(results[i].Name) < strings.ToLower(results[j].Name)
	})
	return results
}

// PickCustomGameExecutable opens a native Windows file picker for adding a custom game executable.
func (a *App) PickCustomGameExecutable() (*InstalledGame, error) {
	app := application.Get()
	if app == nil {
		return nil, nil
	}
	dialog := app.Dialog.OpenFile().
		SetTitle("Select Game Executable").
		AddFilter("Executables (*.exe)", "*.exe")
	if lastDir := getLastDialogFolder(); lastDir != "" {
		dialog.SetDirectory(lastDir)
	}
	selected, err := dialog.PromptForSingleSelection()
	if err != nil || strings.TrimSpace(selected) == "" {
		return nil, err
	}
	cleanPath := filepath.Clean(selected)
	setLastDialogFolder(cleanPath)
	base := filepath.Base(cleanPath)
	name := strings.TrimSuffix(base, filepath.Ext(base))
	return &InstalledGame{
		ID:      "custom:" + strings.ToLower(base),
		Name:    name,
		ExeName: base,
		ExePath: cleanPath,
		Source:  "custom",
	}, nil
}

var (
	runningAppsMu   sync.Mutex
	runningAppsList []InstalledGame
	runningAppsSeen map[string]struct{}
	runningSelfPID  uint32
	enumRunningOnce sync.Once
	enumRunningCB   uintptr
)

func getEnumRunningCallback() uintptr {
	enumRunningOnce.Do(func() {
		enumRunningCB = syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
			vis, _, _ := procIsWindowVisible.Call(hwnd)
			if vis == 0 {
				return 1
			}
			var buf [256]uint16
			n, _, _ := procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
			if n == 0 {
				return 1
			}
			title := cleanScannedGameName(windows.UTF16ToString(buf[:n]))
			if title == "" {
				return 1
			}
			pid := winPID(hwnd)
			if pid == 0 || pid == runningSelfPID {
				return 1
			}
			exe := strings.TrimSpace(getProcessExe(pid))
			if exe == "" {
				return 1
			}
			exePath := getProcessFullPath(pid)
			lowerExe := strings.ToLower(exe)
			if lowerExe == "explorer.exe" || lowerExe == "applicationframehost.exe" || lowerExe == "textinputhost.exe" {
				return 1
			}
			if _, exists := runningAppsSeen[lowerExe]; exists {
				return 1
			}
			runningAppsSeen[lowerExe] = struct{}{}
			runningAppsList = append(runningAppsList, InstalledGame{
				ID:      "custom:" + lowerExe,
				Name:    title,
				ExeName: exe,
				ExePath: exePath,
				Source:  "custom",
			})
			return 1
		})
	})
	return enumRunningCB
}

// ListRunningWindowApps returns visible top-level desktop windows that can be added to the Game Library.
func (a *App) ListRunningWindowApps() []InstalledGame {
	runningAppsMu.Lock()
	defer runningAppsMu.Unlock()

	runningAppsList = make([]InstalledGame, 0, 16)
	runningAppsSeen = make(map[string]struct{})
	runningSelfPID = uint32(os.Getpid())

	_, _, _ = procEnumWindows.Call(getEnumRunningCallback(), 0)

	out := make([]InstalledGame, len(runningAppsList))
	copy(out, runningAppsList)
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out
}

// findRunningListedGames returns any enabled Game Library executables currently running,
// even when they are not in the foreground (e.g., when alt-tabbed to Vinta).
func findRunningListedGames() []InstalledGame {
	exes, _ := getGameModeConfig()
	if len(exes) == 0 {
		return nil
	}

	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer func() { _ = windows.CloseHandle(snap) }()

	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	if err := windows.Process32First(snap, &entry); err != nil {
		return nil
	}

	seen := make(map[string]struct{})
	var found []InstalledGame
	for {
		rawExe := strings.TrimSpace(windows.UTF16ToString(entry.ExeFile[:]))
		lowerExe := strings.ToLower(rawExe)
		if _, isListed := exes[lowerExe]; isListed {
			if _, dup := seen[lowerExe]; !dup {
				seen[lowerExe] = struct{}{}
				found = append(found, InstalledGame{
					ID:      "running:" + lowerExe,
					Name:    strings.TrimSuffix(rawExe, filepath.Ext(rawExe)),
					ExeName: rawExe,
					Source:  "listed",
				})
			}
		}
		if err := windows.Process32Next(snap, &entry); err != nil {
			break
		}
	}
	return found
}

func scanSteamGames() []InstalledGame {
	var steamPath string
	for _, root := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		for _, sub := range []string{`Software\Valve\Steam`, `SOFTWARE\WOW6432Node\Valve\Steam`} {
			k, err := registry.OpenKey(root, sub, registry.QUERY_VALUE)
			if err != nil {
				continue
			}
			for _, valName := range []string{"SteamPath", "InstallPath"} {
				if v, _, valErr := k.GetStringValue(valName); valErr == nil && strings.TrimSpace(v) != "" {
					steamPath = filepath.Clean(v)
					break
				}
			}
			_ = k.Close()
			if steamPath != "" {
				break
			}
		}
		if steamPath != "" {
			break
		}
	}
	if steamPath == "" {
		return nil
	}

	libs := []string{steamPath}
	vdfPath := filepath.Join(steamPath, "steamapps", "libraryfolders.vdf")
	if raw, err := os.ReadFile(vdfPath); err == nil {
		matches := steamQuotedPairRe.FindAllStringSubmatch(string(raw), -1)
		for _, m := range matches {
			if strings.EqualFold(m[1], "path") {
				p := filepath.Clean(strings.ReplaceAll(m[2], `\\`, `\`))
				libs = append(libs, p)
			}
		}
	}

	seenLibs := make(map[string]struct{})
	var games []InstalledGame
	for _, lib := range libs {
		lk := strings.ToLower(lib)
		if _, ok := seenLibs[lk]; ok {
			continue
		}
		seenLibs[lk] = struct{}{}
		steamapps := filepath.Join(lib, "steamapps")
		entries, err := os.ReadDir(steamapps)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !strings.HasPrefix(entry.Name(), "appmanifest_") || !strings.HasSuffix(entry.Name(), ".acf") {
				continue
			}
			raw, readErr := os.ReadFile(filepath.Join(steamapps, entry.Name()))
			if readErr != nil {
				continue
			}
			fields := make(map[string]string)
			for _, m := range steamQuotedPairRe.FindAllStringSubmatch(string(raw), -1) {
				fields[strings.ToLower(m[1])] = m[2]
			}
			appID := fields["appid"]
			name := fields["name"]
			installDir := fields["installdir"]
			if name == "" || installDir == "" || strings.Contains(strings.ToLower(name), "steamworks") || strings.Contains(strings.ToLower(name), "proton") {
				continue
			}
			gameDir := filepath.Join(steamapps, "common", installDir)
			exePath := findPrimaryGameExe(gameDir, name)
			if exePath == "" {
				continue
			}
			games = append(games, InstalledGame{
				ID:      "steam:" + appID,
				Name:    name,
				ExeName: filepath.Base(exePath),
				ExePath: exePath,
				Source:  "steam",
				AppID:   appID,
			})
		}
	}
	return games
}

func scanEpicGames() []InstalledGame {
	programData := os.Getenv("ProgramData")
	if programData == "" {
		return nil
	}
	manifestDir := filepath.Join(programData, "Epic", "EpicGamesLauncher", "Data", "Manifests")
	entries, err := os.ReadDir(manifestDir)
	if err != nil {
		return nil
	}
	var games []InstalledGame
	for _, entry := range entries {
		if !strings.HasSuffix(strings.ToLower(entry.Name()), ".item") {
			continue
		}
		raw, readErr := os.ReadFile(filepath.Join(manifestDir, entry.Name()))
		if readErr != nil {
			continue
		}
		var item struct {
			DisplayName      string `json:"DisplayName"`
			InstallLocation  string `json:"InstallLocation"`
			LaunchExecutable string `json:"LaunchExecutable"`
			AppName          string `json:"AppName"`
		}
		if json.Unmarshal(raw, &item) != nil || item.DisplayName == "" || item.InstallLocation == "" {
			continue
		}
		exePath := ""
		if item.LaunchExecutable != "" {
			candidate := filepath.Join(item.InstallLocation, filepath.FromSlash(item.LaunchExecutable))
			if _, statErr := os.Stat(candidate); statErr == nil {
				exePath = candidate
			}
		}
		if exePath == "" {
			exePath = findPrimaryGameExe(item.InstallLocation, item.DisplayName)
		}
		if exePath == "" {
			continue
		}
		games = append(games, InstalledGame{
			ID:      "epic:" + strings.ToLower(item.AppName),
			Name:    item.DisplayName,
			ExeName: filepath.Base(exePath),
			ExePath: exePath,
			Source:  "epic",
			AppID:   item.AppName,
		})
	}
	return games
}

func scanGOGGames() []InstalledGame {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\GOG.com\Games`, registry.READ)
	if err != nil {
		return nil
	}
	defer func() { _ = k.Close() }()

	subKeys, err := k.ReadSubKeyNames(-1)
	if err != nil {
		return nil
	}
	var games []InstalledGame
	for _, sub := range subKeys {
		gk, gErr := registry.OpenKey(k, sub, registry.QUERY_VALUE)
		if gErr != nil {
			continue
		}
		name, _, _ := gk.GetStringValue("gameName")
		exePath, _, _ := gk.GetStringValue("exe")
		installPath, _, _ := gk.GetStringValue("path")
		_ = gk.Close()
		if exePath == "" && installPath != "" {
			exePath = findPrimaryGameExe(installPath, name)
		}
		if name == "" || exePath == "" {
			continue
		}
		games = append(games, InstalledGame{
			ID:      "gog:" + sub,
			Name:    name,
			ExeName: filepath.Base(exePath),
			ExePath: exePath,
			Source:  "gog",
			AppID:   sub,
		})
	}
	return games
}

func scanStartMenuGameShortcuts() []InstalledGame {
	var roots []string
	if programData := os.Getenv("ProgramData"); programData != "" {
		roots = append(roots, filepath.Join(programData, "Microsoft", "Windows", "Start Menu", "Programs", "Games"))
	}
	if appData := os.Getenv("APPDATA"); appData != "" {
		roots = append(roots, filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs", "Games"))
	}
	var games []InstalledGame
	for _, root := range roots {
		_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(info.Name()))
			if ext != ".lnk" && ext != ".url" {
				return nil
			}
			name := strings.TrimSuffix(info.Name(), filepath.Ext(info.Name()))
			games = append(games, InstalledGame{
				ID:      "startmenu:" + strings.ToLower(name),
				Name:    name,
				ExeName: name + ".exe",
				ExePath: path,
				Source:  "xbox",
			})
			return nil
		})
	}
	return games
}

func findPrimaryGameExe(dir string, gameName string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	skipWords := []string{"unins", "crash", "setup", "redist", "vc_redist", "launcher", "helper", "updater", "report", "dxsetup"}
	lowerGame := strings.ToLower(gameName)

	var bestPath string
	var bestSize int64
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".exe") {
			continue
		}
		lower := strings.ToLower(entry.Name())
		skip := false
		for _, w := range skipWords {
			if strings.Contains(lower, w) {
				skip = true
				break
			}
		}
		if skip {
			continue
		}
		info, infoErr := entry.Info()
		if infoErr != nil {
			continue
		}
		fullPath := filepath.Join(dir, entry.Name())
		score := info.Size()
		if strings.Contains(lowerGame, strings.TrimSuffix(lower, ".exe")) {
			score += 100 * 1024 * 1024
		}
		if score > bestSize {
			bestSize = score
			bestPath = fullPath
		}
	}
	return bestPath
}
