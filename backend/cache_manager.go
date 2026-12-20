package backend

import (
	"Vinta/backend/services"
	"os"
	"path/filepath"
	"strings"
)

// CacheBreakdown reports disk usage across Vinta's cache subdirectories.
type CacheBreakdown struct {
	IconsBytes     int64 `json:"iconsBytes"`
	LyricsBytes    int64 `json:"lyricsBytes"`
	ClipboardBytes int64 `json:"clipboardBytes"`
	WidgetsBytes   int64 `json:"widgetsBytes"`
	WebAppsBytes   int64 `json:"webAppsBytes"`
	TempBytes      int64 `json:"tempBytes"`
	TotalBytes     int64 `json:"totalBytes"`
}

func walkDirSize(dir string) int64 {
	var total int64
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return 0
	}
	_ = filepath.Walk(dir, func(_ string, fi os.FileInfo, walkErr error) error {
		if walkErr == nil && !fi.IsDir() {
			total += fi.Size()
		}
		return nil
	})
	return total
}

func clearDirContents(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		_ = os.RemoveAll(filepath.Join(dir, entry.Name()))
	}
}

// GetCacheBreakdown calculates current byte sizes for icons, lyrics, clipboard, widgets, WebApps, and temp sync files.
func (a *App) GetCacheBreakdown() CacheBreakdown {
	appData := GetAppDataDir()
	cacheDir := filepath.Join(appData, "cache")
	iconsDir := filepath.Join(cacheDir, "icons")
	lyricsDir := filepath.Join(appData, "lyrics")
	clipboardDir := getClipboardCacheDir()

	iconsBytes := walkDirSize(iconsDir)
	lyricsBytes := walkDirSize(lyricsDir)
	clipboardBytes := walkDirSize(clipboardDir)
	allCacheBytes := walkDirSize(cacheDir)
	widgetsBytes := allCacheBytes - iconsBytes
	if widgetsBytes < 0 {
		widgetsBytes = 0
	}

	webAppsBytes, _ := a.GetWebAppDataSize()

	var tempBytes int64
	matches, _ := filepath.Glob(filepath.Join(os.TempDir(), "wpn_vinta_sync.db*"))
	for _, match := range matches {
		if info, err := os.Stat(match); err == nil && !info.IsDir() {
			tempBytes += info.Size()
		}
	}

	totalBytes := iconsBytes + lyricsBytes + clipboardBytes + widgetsBytes + webAppsBytes + tempBytes

	return CacheBreakdown{
		IconsBytes:     iconsBytes,
		LyricsBytes:    lyricsBytes,
		ClipboardBytes: clipboardBytes,
		WidgetsBytes:   widgetsBytes,
		WebAppsBytes:   webAppsBytes,
		TempBytes:      tempBytes,
		TotalBytes:     totalBytes,
	}
}

// ClearCacheCategory safely clears a specific cache category ("icons", "lyrics", "clipboard", "widgets", "webapps", or "all").
func (a *App) ClearCacheCategory(category string) error {
	appData := GetAppDataDir()
	cacheDir := filepath.Join(appData, "cache")
	iconsDir := filepath.Join(cacheDir, "icons")
	lyricsDir := filepath.Join(appData, "lyrics")
	widgetsDir := filepath.Join(cacheDir, "widgets")

	switch strings.ToLower(strings.TrimSpace(category)) {
	case "icons":
		clearDirContents(iconsDir)
		_ = os.MkdirAll(iconsDir, 0755)
		FlushIconMemoryCache()
		services.ClearNativeMediaArtCache()
		return nil
	case "lyrics":
		clearDirContents(lyricsDir)
		return nil
	case "clipboard":
		return a.ClearClipboardImagesDir()
	case "widgets":
		clearDirContents(widgetsDir)
		if entries, err := os.ReadDir(cacheDir); err == nil {
			for _, entry := range entries {
				name := entry.Name()
				if name == "icons" || name == "widgets" {
					continue
				}
				_ = os.RemoveAll(filepath.Join(cacheDir, name))
			}
		}
		return nil
	case "webapps":
		return a.ClearWebAppData()
	case "all":
		_ = a.ClearCache()
		clearDirContents(lyricsDir)
		_ = a.ClearClipboardImagesDir()
		_ = a.ClearWebAppData()
		return nil
	default:
		return nil
	}
}
