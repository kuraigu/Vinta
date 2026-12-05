package backend

import (
	"embed"
	"encoding/json"
	"strings"
	"sync"
)

//go:embed data/lists/*.json
var embeddedListsFS embed.FS

type unsupportedOverlayList struct {
	Executables []string `json:"executables"`
	JavaTitles  []string `json:"javaTitles"`
}

var (
	unsupportedOverlayOnce sync.Once
	unsupportedExes        map[string]struct{}
	unsupportedJavaTitles  []string
)

func loadUnsupportedOverlayList() (map[string]struct{}, []string) {
	unsupportedOverlayOnce.Do(func() {
		unsupportedExes = make(map[string]struct{})
		raw, err := embeddedListsFS.ReadFile("data/lists/unsupported_overlay_apps.json")
		if err != nil {
			return
		}
		var list unsupportedOverlayList
		if err := json.Unmarshal(raw, &list); err != nil {
			return
		}
		for _, exe := range list.Executables {
			clean := strings.ToLower(strings.TrimSpace(exe))
			if clean != "" {
				unsupportedExes[clean] = struct{}{}
			}
		}
		for _, t := range list.JavaTitles {
			clean := strings.ToLower(strings.TrimSpace(t))
			if clean != "" {
				unsupportedJavaTitles = append(unsupportedJavaTitles, clean)
			}
		}
	})
	return unsupportedExes, unsupportedJavaTitles
}

func isUnsupportedOverlayApp(hwnd uintptr, appName string) bool {
	if hwnd == 0 {
		return false
	}
	exes, javaTitles := loadUnsupportedOverlayList()
	lowerExe := strings.ToLower(getProcessExe(winPID(hwnd)))
	if lowerExe == "" {
		return false
	}
	if _, ok := exes[lowerExe]; ok {
		return true
	}
	if lowerExe == "javaw.exe" || lowerExe == "java.exe" {
		lowerName := strings.ToLower(appName)
		for _, t := range javaTitles {
			if strings.Contains(lowerName, t) {
				return true
			}
		}
	}
	return false
}

type ignoredShellList struct {
	Classes              []string `json:"classes"`
	Titles               []string `json:"titles"`
	Processes            []string `json:"processes"`
	ExplorerPopupClasses []string `json:"explorerPopupClasses"`
}

var (
	ignoredShellOnce      sync.Once
	ignoredShellClasses   map[string]struct{}
	ignoredShellTitles    map[string]struct{}
	ignoredShellProcesses map[string]struct{}
	ignoredExplorerPopups map[string]struct{}
)

func loadIgnoredShellList() {
	ignoredShellOnce.Do(func() {
		ignoredShellClasses = make(map[string]struct{})
		ignoredShellTitles = make(map[string]struct{})
		ignoredShellProcesses = make(map[string]struct{})
		ignoredExplorerPopups = make(map[string]struct{})

		raw, err := embeddedListsFS.ReadFile("data/lists/ignored_shell_windows.json")
		if err != nil {
			return
		}
		var list ignoredShellList
		if err := json.Unmarshal(raw, &list); err != nil {
			return
		}
		for _, cls := range list.Classes {
			if clean := strings.TrimSpace(cls); clean != "" {
				ignoredShellClasses[clean] = struct{}{}
			}
		}
		for _, t := range list.Titles {
			if clean := strings.ToLower(strings.TrimSpace(t)); clean != "" {
				ignoredShellTitles[clean] = struct{}{}
			}
		}
		for _, exe := range list.Processes {
			if clean := strings.ToLower(strings.TrimSpace(exe)); clean != "" {
				ignoredShellProcesses[clean] = struct{}{}
			}
		}
		for _, cls := range list.ExplorerPopupClasses {
			if clean := strings.TrimSpace(cls); clean != "" {
				ignoredExplorerPopups[clean] = struct{}{}
			}
		}
	})
}

func isIgnoredShellWindow(hwnd uintptr) bool {
	if hwnd == 0 {
		return false
	}
	loadIgnoredShellList()

	cls := winClass(hwnd)
	if _, ok := ignoredShellClasses[cls]; ok {
		return true
	}

	if title := strings.ToLower(strings.TrimSpace(winTitle(hwnd))); title != "" {
		if _, ok := ignoredShellTitles[title]; ok {
			return true
		}
	}

	exe := strings.ToLower(getProcessExe(winPID(hwnd)))
	if _, ok := ignoredShellProcesses[exe]; ok {
		return true
	}
	if exe == "explorer.exe" {
		if _, ok := ignoredExplorerPopups[cls]; ok {
			return true
		}
	}
	return false
}
