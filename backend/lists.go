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
