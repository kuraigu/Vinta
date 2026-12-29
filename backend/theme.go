// Package backend provides core application services and state management for Vinta.
package backend

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var themeIDRegex = regexp.MustCompile(`^[a-z0-9-_]+$`)

const (
	maxThemeFontBytes     = 5 * 1024 * 1024
	maxThemeArchiveFiles  = 64
	maxThemeArchiveBytes  = 25 * 1024 * 1024
	maxThemeManifestBytes = 2 * 1024 * 1024
)

var allowedThemeAssetExts = map[string]bool{
	".json":  true,
	".css":   true,
	".woff2": true,
	".ttf":   true,
	".otf":   true,
	".png":   true,
	".jpg":   true,
	".jpeg":  true,
	".webp":  true,
	".svg":   true,
}

var allowedThemeFontExts = map[string]bool{
	".woff2": true,
	".ttf":   true,
	".otf":   true,
}

// ThemeFontFace describes an optional font file bundled with a theme package.
type ThemeFontFace struct {
	Family string `json:"family"`
	File   string `json:"file"`
	Weight string `json:"weight,omitempty"`
	Style  string `json:"style,omitempty"`
}

// VintaThemeManifest represents the schema definition of a .vintatheme manifest.json.
type VintaThemeManifest struct {
	SchemaVersion int                    `json:"schemaVersion"`
	ID            string                 `json:"id"`
	Name          string                 `json:"name"`
	Author        string                 `json:"author"`
	Version       string                 `json:"version"`
	Description   string                 `json:"description,omitempty"`
	Entry         string                 `json:"entry"`
	ExtraStyles   []string               `json:"extraStyles,omitempty"`
	Fonts         []ThemeFontFace        `json:"fonts,omitempty"`
	Preview       string                 `json:"preview,omitempty"`
	AccentColor   string                 `json:"accentColor,omitempty"`
	Mode          string                 `json:"mode,omitempty"`
	Meta          map[string]interface{} `json:"meta,omitempty"`
}

// ThemeInfo encapsulates manifest data and filesystem origin for frontend consumers.
type ThemeInfo struct {
	Manifest  VintaThemeManifest `json:"manifest"`
	IsBuiltIn bool               `json:"isBuiltIn"`
	Path      string             `json:"path"`
}

// ThemeService manages user-installed theme packages in %APPDATA%/FreeMatrix Studios/Vinta/themes.
type ThemeService struct {
	themesDir string
}

// NewThemeService initializes the theme directory under %APPDATA%/FreeMatrix Studios/Vinta/themes.
func NewThemeService() *ThemeService {
	themesDir := filepath.Join(GetAppDataDir(), "themes")
	_ = os.MkdirAll(themesDir, 0755)
	return &ThemeService{
		themesDir: themesDir,
	}
}

// ListThemes scans the local user themes directory for installed custom themes.
func (s *ThemeService) ListThemes() ([]ThemeInfo, error) {
	var themes []ThemeInfo

	_ = os.MkdirAll(s.themesDir, 0755)
	userEntries, err := os.ReadDir(s.themesDir)
	if err == nil {
		for _, entry := range userEntries {
			fullPath := filepath.Join(s.themesDir, entry.Name())
			if entry.IsDir() {
				manifestPath := filepath.Join(fullPath, "manifest.json")
				data, readErr := os.ReadFile(manifestPath)
				if readErr != nil {
					continue
				}
				var manifest VintaThemeManifest
				if jsonErr := json.Unmarshal(data, &manifest); jsonErr != nil {
					continue
				}
				themes = append(themes, ThemeInfo{
					Manifest:  manifest,
					IsBuiltIn: false,
					Path:      fullPath,
				})
			} else if strings.HasSuffix(strings.ToLower(entry.Name()), ".vintatheme") || strings.HasSuffix(strings.ToLower(entry.Name()), ".zip") {
				manifest, parseErr := readZipManifest(fullPath)
				if parseErr != nil {
					continue
				}
				themes = append(themes, ThemeInfo{
					Manifest:  manifest,
					IsBuiltIn: false,
					Path:      fullPath,
				})
			}
		}
	}

	return themes, nil
}

// GetThemeCSS returns the CSS content for the specified custom theme ID from disk.
func (s *ThemeService) GetThemeCSS(id string) (string, error) {
	if id == "" {
		return "", fmt.Errorf("theme id cannot be empty")
	}
	if !themeIDRegex.MatchString(id) {
		return "", fmt.Errorf("invalid theme id")
	}

	themeDir := filepath.Join(s.themesDir, id)
	if dirInfo, statErr := os.Stat(themeDir); statErr == nil && dirInfo.IsDir() {
		manifestPath := filepath.Join(themeDir, "manifest.json")
		data, readErr := os.ReadFile(manifestPath)
		if readErr == nil {
			var manifest VintaThemeManifest
			if jsonErr := json.Unmarshal(data, &manifest); jsonErr == nil {
				entry := manifest.Entry
				if entry == "" {
					entry = "style.css"
				}
				cleanedEntry := filepath.Clean(entry)
				if !strings.HasPrefix(cleanedEntry, "..") && !filepath.IsAbs(cleanedEntry) {
					targetCSS := filepath.Join(themeDir, cleanedEntry)
					if strings.HasPrefix(targetCSS, filepath.Clean(themeDir)+string(filepath.Separator)) {
						cssBytes, cssErr := os.ReadFile(targetCSS)
						if cssErr == nil {
							var b strings.Builder
							b.Write(cssBytes)
							for _, extra := range manifest.ExtraStyles {
								cleanedExtra := filepath.Clean(extra)
								if strings.HasPrefix(cleanedExtra, "..") || filepath.IsAbs(cleanedExtra) {
									continue
								}
								extraPath := filepath.Join(themeDir, cleanedExtra)
								if strings.HasPrefix(extraPath, filepath.Clean(themeDir)+string(filepath.Separator)) {
									if extraBytes, extraErr := os.ReadFile(extraPath); extraErr == nil {
										b.WriteString("\n\n")
										b.Write(extraBytes)
									}
								}
							}
							return b.String(), nil
						}
					}
				}
			}
		}
	}

	userEntries, readErr := os.ReadDir(s.themesDir)
	if readErr == nil {
		for _, entry := range userEntries {
			if entry.IsDir() {
				continue
			}
			lowerName := strings.ToLower(entry.Name())
			if strings.HasSuffix(lowerName, ".vintatheme") || strings.HasSuffix(lowerName, ".zip") {
				fullZipPath := filepath.Join(s.themesDir, entry.Name())
				manifest, parseErr := readZipManifest(fullZipPath)
				if parseErr == nil && manifest.ID == id {
					entryName := manifest.Entry
					if entryName == "" {
						entryName = "style.css"
					}
					cssStr, zipCSSErr := readZipFileContent(fullZipPath, entryName)
					if zipCSSErr == nil {
						var b strings.Builder
						b.WriteString(cssStr)
						for _, extra := range manifest.ExtraStyles {
							cleanedExtra := filepath.ToSlash(filepath.Clean(extra))
							if strings.HasPrefix(cleanedExtra, "..") || filepath.IsAbs(extra) {
								continue
							}
							if extraStr, extraErr := readZipFileContent(fullZipPath, cleanedExtra); extraErr == nil {
								b.WriteString("\n\n")
								b.WriteString(extraStr)
							}
						}
						return b.String(), nil
					}
				}
			}
		}
	}

	return "", fmt.Errorf("theme with id %q not found in %s", id, s.themesDir)
}

// ImportThemeDialog opens a native file dialog to import a .vintatheme or .zip package.
func (s *ThemeService) ImportThemeDialog() (*ThemeInfo, error) {
	wailsApp := application.Get()
	if wailsApp == nil {
		return nil, fmt.Errorf("application instance not available")
	}

	dialog := wailsApp.Dialog.OpenFile()
	dialog.SetTitle("Import Vinta Theme")
	dialog.AddFilter("Vinta Theme Packages (*.vintatheme;*.zip)", "*.vintatheme;*.zip")
	if lastDir := getLastDialogFolder(); lastDir != "" {
		dialog.SetDirectory(lastDir)
	}

	selectedPath, err := dialog.PromptForSingleSelection()
	if err != nil {
		return nil, err
	}
	if selectedPath == "" {
		return nil, nil
	}
	setLastDialogFolder(selectedPath)

	manifest, err := readZipManifest(selectedPath)
	if err != nil {
		return nil, fmt.Errorf("invalid theme package: %w", err)
	}

	if !themeIDRegex.MatchString(manifest.ID) {
		return nil, fmt.Errorf("invalid theme ID %q in manifest: must be lowercase alphanumeric with hyphens or underscores", manifest.ID)
	}

	entryName := manifest.Entry
	if entryName == "" {
		entryName = "style.css"
	}
	if _, err := readZipFileContent(selectedPath, entryName); err != nil {
		return nil, fmt.Errorf("theme entry stylesheet %q not found in archive", entryName)
	}

	if err := validateThemeFontsInZip(selectedPath, manifest.Fonts); err != nil {
		return nil, fmt.Errorf("invalid theme font manifest: %w", err)
	}

	if err := os.MkdirAll(s.themesDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create themes directory: %w", err)
	}
	tmpDir, err := os.MkdirTemp(s.themesDir, ".tmp-theme-*")
	if err != nil {
		return nil, fmt.Errorf("failed to stage theme extraction: %w", err)
	}
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.RemoveAll(tmpDir)
		}
	}()

	if err := extractZipArchive(selectedPath, tmpDir); err != nil {
		return nil, fmt.Errorf("failed to unpack theme archive: %w", err)
	}

	destDir := filepath.Join(s.themesDir, manifest.ID)
	backupDir := destDir + ".bak"
	_ = os.RemoveAll(backupDir)
	hadExisting := false
	if _, statErr := os.Stat(destDir); statErr == nil {
		if rErr := os.Rename(destDir, backupDir); rErr != nil {
			return nil, fmt.Errorf("failed to back up existing theme: %w", rErr)
		}
		hadExisting = true
	}
	if err := os.Rename(tmpDir, destDir); err != nil {
		if hadExisting {
			_ = os.Rename(backupDir, destDir)
		}
		return nil, fmt.Errorf("failed to activate theme: %w", err)
	}
	cleanupTmp = false
	if hadExisting {
		_ = os.RemoveAll(backupDir)
	}

	return &ThemeInfo{
		Manifest:  manifest,
		IsBuiltIn: false,
		Path:      destDir,
	}, nil
}

// OpenThemesFolder launches Windows Explorer targeting %APPDATA%/FreeMatrix Studios/Vinta/themes.
func (s *ThemeService) OpenThemesFolder() error {
	_ = os.MkdirAll(s.themesDir, 0755)
	return exec.Command("explorer.exe", s.themesDir).Start()
}

func readZipManifest(archivePath string) (VintaThemeManifest, error) {
	var manifest VintaThemeManifest
	content, err := readZipFileContent(archivePath, "manifest.json")
	if err != nil {
		return manifest, err
	}
	if err := json.Unmarshal([]byte(content), &manifest); err != nil {
		return manifest, err
	}
	if manifest.ID == "" || manifest.Name == "" {
		return manifest, fmt.Errorf("manifest must contain non-empty id and name")
	}
	return manifest, nil
}

func readZipFileContent(archivePath, relativePath string) (string, error) {
	r, err := zip.OpenReader(archivePath)
	if err != nil {
		return "", err
	}
	defer func() { _ = r.Close() }()

	targetClean := filepath.Clean(relativePath)
	for _, f := range r.File {
		cleanName := filepath.Clean(f.Name)
		if strings.Contains(f.Name, "..") || strings.HasPrefix(cleanName, "..") || filepath.IsAbs(cleanName) {
			continue
		}
		if cleanName == targetClean || cleanName == strings.ReplaceAll(targetClean, "\\", "/") {
			rc, openErr := f.Open()
			if openErr != nil {
				return "", openErr
			}
			bytes, readErr := io.ReadAll(io.LimitReader(rc, maxThemeManifestBytes+1))
			_ = rc.Close()
			if readErr != nil {
				return "", readErr
			}
			if len(bytes) > maxThemeManifestBytes {
				return "", fmt.Errorf("archive entry %q exceeds size limit", relativePath)
			}
			return string(bytes), nil
		}
	}
	return "", fmt.Errorf("file %q not found in archive", relativePath)
}

func extractZipArchive(archivePath, destDir string) error {
	r, err := zip.OpenReader(archivePath)
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()

	cleanDest := filepath.Clean(destDir)
	if len(r.File) > maxThemeArchiveFiles {
		return fmt.Errorf("theme archive exceeds maximum file count (%d)", maxThemeArchiveFiles)
	}
	var totalBytes int64

	for _, f := range r.File {
		cleanName := filepath.Clean(f.Name)
		if strings.HasPrefix(cleanName, "..") || filepath.IsAbs(cleanName) {
			return fmt.Errorf("illegal file path in archive: %s", f.Name)
		}

		targetPath := filepath.Join(cleanDest, cleanName)
		if !strings.HasPrefix(targetPath, cleanDest+string(filepath.Separator)) && targetPath != cleanDest {
			return fmt.Errorf("archive entry escapes destination: %s", f.Name)
		}

		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(targetPath, 0755); err != nil {
				return err
			}
			continue
		}

		ext := strings.ToLower(filepath.Ext(cleanName))
		if !allowedThemeAssetExts[ext] {
			return fmt.Errorf("disallowed file type in theme archive: %s", ext)
		}
		remaining := maxThemeArchiveBytes - totalBytes
		if remaining <= 0 {
			return fmt.Errorf("theme archive exceeds maximum unpacked size")
		}

		if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
			return err
		}

		outFile, err := os.OpenFile(targetPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
		if err != nil {
			return err
		}

		rc, err := f.Open()
		if err != nil {
			_ = outFile.Close()
			return err
		}

		written, copyErr := io.Copy(outFile, io.LimitReader(rc, remaining+1))
		_ = rc.Close()
		_ = outFile.Close()
		if copyErr != nil {
			return copyErr
		}
		totalBytes += written
		if totalBytes > maxThemeArchiveBytes {
			return fmt.Errorf("theme archive exceeds maximum unpacked size")
		}
	}

	return nil
}

func validateThemeFontPath(relativePath string) error {
	cleaned := filepath.Clean(relativePath)
	if cleaned == "" || cleaned == "." || strings.HasPrefix(cleaned, "..") || filepath.IsAbs(cleaned) {
		return fmt.Errorf("font path %q must be relative to the theme root", relativePath)
	}
	ext := strings.ToLower(filepath.Ext(cleaned))
	if !allowedThemeFontExts[ext] {
		return fmt.Errorf("font file %q has unsupported extension %q (allowed: .woff2, .ttf, .otf)", relativePath, ext)
	}
	return nil
}

func validateThemeFontsInZip(archivePath string, fonts []ThemeFontFace) error {
	if len(fonts) == 0 {
		return nil
	}

	r, err := zip.OpenReader(archivePath)
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()

	files := make(map[string]*zip.File, len(r.File))
	for _, f := range r.File {
		files[filepath.ToSlash(filepath.Clean(f.Name))] = f
	}

	for _, font := range fonts {
		if strings.TrimSpace(font.Family) == "" {
			return fmt.Errorf("font entry requires a non-empty family name")
		}
		if err := validateThemeFontPath(font.File); err != nil {
			return err
		}
		target := filepath.ToSlash(filepath.Clean(font.File))
		zf, ok := files[target]
		if !ok {
			return fmt.Errorf("font file %q not found in theme archive", font.File)
		}
		if zf.UncompressedSize64 > maxThemeFontBytes {
			return fmt.Errorf("font file %q exceeds %d byte limit", font.File, maxThemeFontBytes)
		}
	}

	return nil
}
