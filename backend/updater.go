// Package backend provides in-app update checking, resumable downloading, release notes handling, and post-update notifications.
package backend

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/pkg/browser"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// ReleaseAsset represents a downloadable release file asset.
type ReleaseAsset struct {
	Name        string `json:"name"`
	DownloadURL string `json:"downloadUrl"`
	Size        int64  `json:"size"`
}

// ReleaseInfo represents structured release details from GitHub Releases.
type ReleaseInfo struct {
	Version      string `json:"version"`
	TagName      string `json:"tagName"`
	Name         string `json:"name"`
	Body         string `json:"body"`
	PublishedAt  string `json:"publishedAt"`
	HTMLURL      string `json:"htmlUrl"`
	InstallerURL string `json:"installerUrl"`
	PortableURL  string `json:"portableUrl"`
	ChecksumsURL string `json:"checksumsUrl"`
	IsPrerelease bool   `json:"isPrerelease"`
	IsPortable   bool   `json:"isPortable"`
}

// UpdateCheckResult represents the outcome of an update verification query.
type UpdateCheckResult struct {
	Status          string      `json:"status"` // "up-to-date", "update-available", "dev-mode", "error"
	UpdateAvailable bool        `json:"updateAvailable"`
	CurrentVersion  string      `json:"currentVersion"`
	LatestVersion   string      `json:"latestVersion"`
	Release         ReleaseInfo `json:"release"`
	CheckedAt       string      `json:"checkedAt"`
	Message         string      `json:"message"`
	IsPortable      bool        `json:"isPortable"`
	IsCustomRepo    bool        `json:"isCustomRepo"`
}

// DownloadProgress represents the real-time progress of an in-flight update download.
type DownloadProgress struct {
	Status           string  `json:"status"` // "downloading", "paused", "verifying", "ready", "error", "idle"
	DownloadedBytes  int64   `json:"downloadedBytes"`
	TotalBytes       int64   `json:"totalBytes"`
	Percentage       float64 `json:"percentage"`
	SpeedBytesPerSec int64   `json:"speedBytesPerSec"`
	Error            string  `json:"error,omitempty"`
}

// StagedUpdateInfo records a verified update package staged to apply on exit or restart.
type StagedUpdateInfo struct {
	Version    string `json:"version"`
	AssetPath  string `json:"assetPath"`
	IsPortable bool   `json:"isPortable"`
	SHA256     string `json:"sha256"`
	StagedAt   string `json:"stagedAt"`
}

func getStagedUpdatesDir() string {
	return filepath.Join(GetAppDataDir(), "updates")
}

func getStagedUpdateMetaPath() string {
	return filepath.Join(getStagedUpdatesDir(), "staged_update.json")
}

var allowedUpdaterHosts = map[string]bool{
	"github.com":                           true,
	"api.github.com":                       true,
	"objects.githubusercontent.com":        true,
	"release-assets.githubusercontent.com": true,
	"raw.githubusercontent.com":            true,
}

func validateUpdaterURL(rawURL string) (*url.URL, error) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return nil, fmt.Errorf("invalid update URL")
	}
	if !strings.EqualFold(parsed.Scheme, "https") {
		return nil, fmt.Errorf("update URL must use https")
	}
	host := strings.ToLower(strings.TrimSpace(parsed.Hostname()))
	if host == "" {
		return nil, fmt.Errorf("update URL is missing host")
	}
	if allowedUpdaterHosts[host] {
		return parsed, nil
	}
	if BuildType != "Official" && BuildType != "Release" {
		if custom := strings.TrimSpace(os.Getenv("VINTA_UPDATE_URL")); custom != "" {
			if cu, cErr := url.Parse(custom); cErr == nil && strings.EqualFold(cu.Hostname(), host) {
				return parsed, nil
			}
		}
	}
	return nil, fmt.Errorf("untrusted update host: %s", host)
}

func isInsideStagedUpdatesDir(targetPath string) bool {
	base := filepath.Clean(getStagedUpdatesDir()) + string(filepath.Separator)
	clean := filepath.Clean(strings.TrimSpace(targetPath))
	return strings.HasPrefix(strings.ToLower(clean), strings.ToLower(base))
}

func readLatestCachedUpdateVersion() string {
	cacheDir := filepath.Join(GetAppDataDir(), "cache")
	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		return ""
	}
	var bestVer string
	var bestTs int64
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasPrefix(entry.Name(), "update_check_") || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		data, readErr := os.ReadFile(filepath.Join(cacheDir, entry.Name()))
		if readErr != nil {
			continue
		}
		var c cachedUpdateData
		if json.Unmarshal(data, &c) == nil && c.Result.LatestVersion != "" && c.Timestamp >= bestTs {
			bestTs = c.Timestamp
			bestVer = c.Result.LatestVersion
		}
	}
	return bestVer
}

func clearStagedUpdateFiles() {
	metaPath := getStagedUpdateMetaPath()
	if data, err := os.ReadFile(metaPath); err == nil {
		var info StagedUpdateInfo
		if json.Unmarshal(data, &info) == nil && info.AssetPath != "" && isInsideStagedUpdatesDir(info.AssetPath) {
			_ = os.Remove(info.AssetPath)
		}
	}
	_ = os.Remove(metaPath)
}

func saveStagedUpdateMeta(info *StagedUpdateInfo) error {
	dir := getStagedUpdatesDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(getStagedUpdateMetaPath(), data, 0600)
}

func isDevUpdateMode() bool {
	return BuildType == "Development" ||
		strings.Contains(strings.ToLower(AppVersion), "dev") ||
		isTestModeSync()
}

// GetStagedUpdate returns the currently staged, SHA-256 verified update if present and newer than AppVersion.
func (a *App) GetStagedUpdate() *StagedUpdateInfo {
	if isDevUpdateMode() {
		return nil
	}
	data, err := os.ReadFile(getStagedUpdateMetaPath())
	if err != nil {
		return nil
	}
	var info StagedUpdateInfo
	if err := json.Unmarshal(data, &info); err != nil || info.AssetPath == "" || info.SHA256 == "" || !isInsideStagedUpdatesDir(info.AssetPath) {
		clearStagedUpdateFiles()
		return nil
	}
	if info.Version != "" && !isNewerVersion(AppVersion, info.Version) {
		clearStagedUpdateFiles()
		return nil
	}
	stat, err := os.Stat(info.AssetPath)
	if err != nil || stat.Size() == 0 {
		clearStagedUpdateFiles()
		return nil
	}
	a.updaterMu.Lock()
	a.pendingInstallPath = info.AssetPath
	a.updaterMu.Unlock()
	return &info
}

type cachedUpdateData struct {
	Timestamp int64             `json:"timestamp"`
	Result    UpdateCheckResult `json:"result"`
}

type versionStateData struct {
	LastVersion string `json:"lastVersion"`
}

type ghReleaseAsset struct {
	ID                 int64  `json:"id"`
	URL                string `json:"url"`
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

type ghReleaseResponse struct {
	TagName     string           `json:"tag_name"`
	Name        string           `json:"name"`
	Body        string           `json:"body"`
	HTMLURL     string           `json:"html_url"`
	Prerelease  bool             `json:"prerelease"`
	Draft       bool             `json:"draft"`
	PublishedAt string           `json:"published_at"`
	Assets      []ghReleaseAsset `json:"assets"`
}

// CheckPostUpdateInstalled checks if the app was recently upgraded to a new version and updates state.

// DownloadUpdate downloads the release asset at downloadURL and verifies it against checksumsURL.
func (a *App) DownloadUpdate(downloadURL, checksumsURL string) error {
	if downloadURL == "" {
		return fmt.Errorf("no download URL provided")
	}

	downloadURL = resolveAssetURL(downloadURL)
	parsedDownloadURL, err := validateUpdaterURL(downloadURL)
	if err != nil {
		a.emitDownloadProgress("error", 0, 0, 0, 0, err.Error())
		return err
	}
	if strings.TrimSpace(checksumsURL) == "" {
		err := fmt.Errorf("missing release checksums URL")
		a.emitDownloadProgress("error", 0, 0, 0, 0, err.Error())
		return err
	}
	checksumsURL = resolveAssetURL(checksumsURL)
	if _, err := validateUpdaterURL(checksumsURL); err != nil {
		a.emitDownloadProgress("error", 0, 0, 0, 0, err.Error())
		return err
	}

	a.updaterMu.Lock()
	if a.downloadCancel != nil {
		a.downloadCancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.downloadCancel = cancel
	a.downloadPaused = false
	a.activeDownloadURL = downloadURL
	a.activeChecksumURL = checksumsURL
	a.updaterMu.Unlock()

	updatesDir := getStagedUpdatesDir()
	_ = os.MkdirAll(updatesDir, 0755)

	isPortableAsset := a.IsPortableMode() || strings.HasSuffix(strings.ToLower(downloadURL), ".zip")
	assetName := "Vinta-Setup-Update.exe"
	if isPortableAsset {
		assetName = "Vinta-Portable-Update.zip"
	}
	partPath := filepath.Join(updatesDir, assetName+".part")
	partURLPath := partPath + ".url"
	finalPath := filepath.Join(updatesDir, assetName)

	var existingBytes int64
	if prevURLBytes, uErr := os.ReadFile(partURLPath); uErr == nil && strings.TrimSpace(string(prevURLBytes)) == downloadURL {
		if stat, err := os.Stat(partPath); err == nil {
			existingBytes = stat.Size()
		}
	} else {
		_ = os.Remove(partPath)
		_ = os.WriteFile(partURLPath, []byte(downloadURL), 0600)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", downloadURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create download request: %w", err)
	}
	req.Header.Set("User-Agent", "Vinta-Updater/1.0")
	if strings.EqualFold(parsedDownloadURL.Hostname(), "api.github.com") {
		req.Header.Set("Accept", "application/octet-stream")
		if token := resolveUpdaterToken(); token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
	}
	if existingBytes > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", existingBytes))
	}

	client := &http.Client{Timeout: 30 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			a.updaterMu.Lock()
			paused := a.downloadPaused
			a.updaterMu.Unlock()
			if paused {
				a.emitDownloadProgress("paused", existingBytes, 0, 0, 0, "")
			}
			return nil
		}
		a.emitDownloadProgress("error", existingBytes, 0, 0, 0, fmt.Sprintf("Download failed: %v", err))
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	var outFile *os.File
	var totalBytes int64

	switch resp.StatusCode {
	case http.StatusPartialContent:
		// Server supports range requests. Append to the existing partial file
		outFile, err = os.OpenFile(partPath, os.O_APPEND|os.O_WRONLY, 0755)
		if err != nil {
			return err
		}
		totalBytes = existingBytes + resp.ContentLength
	case http.StatusOK:
		// Fresh download or server does not support range headers
		outFile, err = os.OpenFile(partPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
		if err != nil {
			return err
		}
		existingBytes = 0
		totalBytes = resp.ContentLength
	default:
		err := fmt.Errorf("server returned status: %d", resp.StatusCode)
		a.emitDownloadProgress("error", existingBytes, 0, 0, 0, err.Error())
		return err
	}
	defer func() { _ = outFile.Close() }()

	buffer := make([]byte, 32*1024)
	downloaded := existingBytes
	lastEmit := time.Now()
	bytesSinceLastEmit := int64(0)

	for {
		select {
		case <-ctx.Done():
			a.updaterMu.Lock()
			paused := a.downloadPaused
			a.updaterMu.Unlock()
			if paused {
				a.emitDownloadProgress("paused", downloaded, totalBytes, calcPercent(downloaded, totalBytes), 0, "")
			}
			return nil
		default:
		}

		n, rErr := resp.Body.Read(buffer)
		if n > 0 {
			if _, wErr := outFile.Write(buffer[:n]); wErr != nil {
				a.emitDownloadProgress("error", downloaded, totalBytes, calcPercent(downloaded, totalBytes), 0, wErr.Error())
				return wErr
			}
			downloaded += int64(n)
			bytesSinceLastEmit += int64(n)

			if time.Since(lastEmit) >= 120*time.Millisecond {
				elapsed := time.Since(lastEmit).Seconds()
				var speed int64
				if elapsed > 0 {
					speed = int64(float64(bytesSinceLastEmit) / elapsed)
				}
				a.emitDownloadProgress("downloading", downloaded, totalBytes, calcPercent(downloaded, totalBytes), speed, "")
				lastEmit = time.Now()
				bytesSinceLastEmit = 0
			}
		}

		if rErr != nil {
			if rErr == io.EOF {
				break
			}
			if ctx.Err() != nil {
				a.updaterMu.Lock()
				paused := a.downloadPaused
				a.updaterMu.Unlock()
				if paused {
					a.emitDownloadProgress("paused", downloaded, totalBytes, calcPercent(downloaded, totalBytes), 0, "")
				}
				return nil
			}
			a.emitDownloadProgress("error", downloaded, totalBytes, calcPercent(downloaded, totalBytes), 0, rErr.Error())
			return rErr
		}
	}

	_ = outFile.Close()

	// Download is complete, verify checksum
	a.emitDownloadProgress("verifying", downloaded, totalBytes, 100, 0, "")

	computedHash, err := computeFileSHA256(partPath)
	if err != nil {
		_ = os.Remove(partPath)
		a.emitDownloadProgress("error", downloaded, totalBytes, 0, 0, "Failed to compute checksum: "+err.Error())
		return err
	}

	expectedHash, err := a.fetchExpectedChecksum(checksumsURL, filepath.Base(parsedDownloadURL.Path))
	if err != nil || expectedHash == "" {
		_ = os.Remove(partPath)
		_ = os.Remove(partURLPath)
		a.emitDownloadProgress("error", downloaded, totalBytes, 0, 0, "Failed to retrieve release checksum manifest.")
		return fmt.Errorf("failed to retrieve checksum manifest: %w", err)
	}
	if !strings.EqualFold(computedHash, expectedHash) {
		_ = os.Remove(partPath)
		_ = os.Remove(partURLPath)
		a.emitDownloadProgress("error", downloaded, totalBytes, 0, 0, "Checksum verification failed: download corrupted.")
		return fmt.Errorf("checksum mismatch: expected %s, got %s", expectedHash, computedHash)
	}

	// Rename .part file to final staged package
	_ = os.Remove(finalPath)
	if err := os.Rename(partPath, finalPath); err != nil {
		a.emitDownloadProgress("error", downloaded, totalBytes, 0, 0, "Failed to finalize download: "+err.Error())
		return err
	}
	_ = os.Remove(partURLPath)

	stagedVersion := readLatestCachedUpdateVersion()

	stagedMeta := &StagedUpdateInfo{
		Version:    stagedVersion,
		AssetPath:  finalPath,
		IsPortable: isPortableAsset,
		SHA256:     computedHash,
		StagedAt:   time.Now().Format(time.RFC3339),
	}
	_ = saveStagedUpdateMeta(stagedMeta)

	a.updaterMu.Lock()
	a.pendingInstallPath = finalPath
	a.stagedUpdateApplied = false
	a.updaterMu.Unlock()

	if app := application.Get(); app != nil {
		app.Event.Emit("update:staged", stagedMeta)
	}
	a.emitDownloadProgress("ready", downloaded, totalBytes, 100, 0, "")
	return nil
}

// PauseUpdateDownload pauses the active download stream while preserving written bytes.
func (a *App) PauseUpdateDownload() error {
	a.updaterMu.Lock()
	a.downloadPaused = true
	if a.downloadCancel != nil {
		a.downloadCancel()
	}
	a.updaterMu.Unlock()
	return nil
}

// ResumeUpdateDownload resumes a paused download.
func (a *App) ResumeUpdateDownload() error {
	a.updaterMu.Lock()
	url := a.activeDownloadURL
	checksumURL := a.activeChecksumURL
	a.updaterMu.Unlock()

	if url == "" {
		return fmt.Errorf("no active download to resume")
	}

	go func() {
		_ = a.DownloadUpdate(url, checksumURL)
	}()
	return nil
}

// CancelUpdateDownload cancels an update download and removes partial files.
func (a *App) CancelUpdateDownload() error {
	a.updaterMu.Lock()
	a.downloadPaused = false
	if a.downloadCancel != nil {
		a.downloadCancel()
	}
	a.pendingInstallPath = ""
	a.updaterMu.Unlock()

	updatesDir := getStagedUpdatesDir()
	_ = os.Remove(filepath.Join(updatesDir, "Vinta-Setup-Update.exe.part"))
	_ = os.Remove(filepath.Join(updatesDir, "Vinta-Setup-Update.exe.part.url"))
	_ = os.Remove(filepath.Join(updatesDir, "Vinta-Portable-Update.zip.part"))
	_ = os.Remove(filepath.Join(updatesDir, "Vinta-Portable-Update.zip.part.url"))
	clearStagedUpdateFiles()

	a.emitDownloadProgress("idle", 0, 0, 0, 0, "")
	return nil
}

func (a *App) launchUpdatePackage(assetPath string, isPortable bool, expectedSHA256 string) error {
	if !isInsideStagedUpdatesDir(assetPath) {
		return fmt.Errorf("refusing to launch update outside staged updates directory")
	}
	if strings.TrimSpace(expectedSHA256) == "" {
		return fmt.Errorf("missing expected checksum for staged update")
	}
	stat, err := os.Stat(assetPath)
	if err != nil {
		return fmt.Errorf("update package not found: %w", err)
	}
	if stat.Size() == 0 {
		return fmt.Errorf("update package is empty")
	}
	actualHash, err := computeFileSHA256(assetPath)
	if err != nil || !strings.EqualFold(actualHash, expectedSHA256) {
		clearStagedUpdateFiles()
		return fmt.Errorf("staged update failed integrity verification")
	}

	_, _ = a.CreateSettingsBackup()

	exePath, err := os.Executable()
	if err != nil {
		exePath = "C:\\"
	}
	exeDir := filepath.Dir(exePath)

	if isPortable || strings.HasSuffix(strings.ToLower(assetPath), ".zip") {
		updatesDir := getStagedUpdatesDir()
		_ = os.MkdirAll(updatesDir, 0755)
		stageDir := filepath.Join(updatesDir, "portable-stage")
		scriptFile, sErr := os.CreateTemp(updatesDir, "vinta-portable-update-*.ps1")
		if sErr != nil {
			return fmt.Errorf("failed to stage portable updater script: %w", sErr)
		}
		scriptPath := scriptFile.Name()
		script := fmt.Sprintf(
			"$ErrorActionPreference = 'Stop'\n"+
				"$pidToWait = %d\n"+
				"while (Get-Process -Id $pidToWait -ErrorAction SilentlyContinue) { Start-Sleep -Milliseconds 250 }\n"+
				"if (Test-Path -LiteralPath '%s') { Remove-Item -LiteralPath '%s' -Recurse -Force }\n"+
				"Expand-Archive -LiteralPath '%s' -DestinationPath '%s' -Force\n"+
				"Copy-Item -Path (Join-Path '%s' '*') -Destination '%s' -Recurse -Force\n"+
				"Remove-Item -LiteralPath '%s' -Recurse -Force -ErrorAction SilentlyContinue\n"+
				"Remove-Item -LiteralPath '%s' -Force -ErrorAction SilentlyContinue\n"+
				"Remove-Item -LiteralPath '%s' -Force -ErrorAction SilentlyContinue\n"+
				"Remove-Item -LiteralPath $MyInvocation.MyCommand.Path -Force -ErrorAction SilentlyContinue\n",
			os.Getpid(),
			strings.ReplaceAll(stageDir, "'", "''"),
			strings.ReplaceAll(stageDir, "'", "''"),
			strings.ReplaceAll(assetPath, "'", "''"),
			strings.ReplaceAll(stageDir, "'", "''"),
			strings.ReplaceAll(stageDir, "'", "''"),
			strings.ReplaceAll(exeDir, "'", "''"),
			strings.ReplaceAll(stageDir, "'", "''"),
			strings.ReplaceAll(assetPath, "'", "''"),
			strings.ReplaceAll(getStagedUpdateMetaPath(), "'", "''"),
		)
		if _, writeErr := scriptFile.WriteString(script); writeErr != nil {
			_ = scriptFile.Close()
			_ = os.Remove(scriptPath)
			return fmt.Errorf("failed to write portable updater script: %w", writeErr)
		}
		_ = scriptFile.Close()
		cmd := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-WindowStyle", "Hidden", "-File", scriptPath)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if startErr := cmd.Start(); startErr != nil {
			_ = os.Remove(scriptPath)
			return fmt.Errorf("failed to launch portable updater: %w", startErr)
		}
		return nil
	}

	// Launch installer silently passing current destination directory (/D= must be last, unquoted)
	cmd := exec.Command(assetPath)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CmdLine: fmt.Sprintf(`"%s" /S /D=%s`, assetPath, exeDir),
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to launch installer: %w", err)
	}
	return nil
}

// ApplyStagedUpdateOnExit launches any verified staged update once when Vinta exits.
func (a *App) ApplyStagedUpdateOnExit() {
	if isDevUpdateMode() {
		return
	}
	a.updaterMu.Lock()
	if a.stagedUpdateApplied {
		a.updaterMu.Unlock()
		return
	}
	staged := a.getStagedUpdateLocked()
	if staged == nil {
		a.updaterMu.Unlock()
		return
	}
	a.stagedUpdateApplied = true
	a.pendingInstallPath = ""
	a.updaterMu.Unlock()

	if err := a.launchUpdatePackage(staged.AssetPath, staged.IsPortable, staged.SHA256); err != nil {
		return
	}
	if !staged.IsPortable {
		_ = os.Remove(getStagedUpdateMetaPath())
	}
}

func (a *App) getStagedUpdateLocked() *StagedUpdateInfo {
	data, err := os.ReadFile(getStagedUpdateMetaPath())
	if err != nil {
		return nil
	}
	var info StagedUpdateInfo
	if err := json.Unmarshal(data, &info); err != nil || info.AssetPath == "" || info.SHA256 == "" || !isInsideStagedUpdatesDir(info.AssetPath) {
		return nil
	}
	if info.Version != "" && !isNewerVersion(AppVersion, info.Version) {
		return nil
	}
	stat, err := os.Stat(info.AssetPath)
	if err != nil || stat.Size() == 0 {
		return nil
	}
	return &info
}

// ApplyUpdate launches the downloaded installer or portable updater and gracefully exits Vinta.
func (a *App) ApplyUpdate() error {
	a.updaterMu.Lock()
	staged := a.getStagedUpdateLocked()
	if staged == nil {
		a.updaterMu.Unlock()
		return fmt.Errorf("no verified update package is ready to install")
	}
	installerPath := staged.AssetPath
	isPortable := a.IsPortableMode() || staged.IsPortable
	expectedSHA := staged.SHA256
	a.stagedUpdateApplied = true
	a.pendingInstallPath = ""
	a.updaterMu.Unlock()

	if err := a.launchUpdatePackage(installerPath, isPortable, expectedSHA); err != nil {
		a.updaterMu.Lock()
		a.stagedUpdateApplied = false
		a.pendingInstallPath = installerPath
		a.updaterMu.Unlock()
		return err
	}
	if !isPortable {
		_ = os.Remove(getStagedUpdateMetaPath())
	}

	// Terminate Vinta gracefully so the installer can overwrite binaries without locks
	go func() {
		time.Sleep(500 * time.Millisecond)
		a.Quit()
	}()

	return nil
}

// DownloadAndInstallUpdate downloads the installer executable for the update and executes it.
func (a *App) DownloadAndInstallUpdate(downloadURL string) error {
	a.updaterMu.Lock()
	checksumURL := a.activeChecksumURL
	a.updaterMu.Unlock()
	if err := a.DownloadUpdate(downloadURL, checksumURL); err != nil {
		return err
	}
	return a.ApplyUpdate()
}

func (a *App) emitDownloadProgress(status string, downloaded, total int64, percent float64, speed int64, errMsg string) {
	if app := application.Get(); app != nil {
		app.Event.Emit("update:download-progress", DownloadProgress{
			Status:           status,
			DownloadedBytes:  downloaded,
			TotalBytes:       total,
			Percentage:       percent,
			SpeedBytesPerSec: speed,
			Error:            errMsg,
		})
	}
}

func (a *App) fetchExpectedChecksum(checksumsURL, assetFilename string) (string, error) {
	checksumsURL = resolveAssetURL(checksumsURL)
	parsedChecksumsURL, err := validateUpdaterURL(checksumsURL)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequest("GET", checksumsURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Vinta-Updater/1.0")
	if strings.EqualFold(parsedChecksumsURL.Hostname(), "api.github.com") {
		req.Header.Set("Accept", "application/octet-stream")
		if token := resolveUpdaterToken(); token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
	}

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("checksum server returned %d", resp.StatusCode)
	}

	scanner := bufio.NewScanner(resp.Body)
	targetLower := strings.ToLower(assetFilename)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			hash := parts[0]
			filename := parts[1]
			if strings.EqualFold(filepath.Base(filename), targetLower) || strings.EqualFold(filepath.Base(filename), "vinta-setup-x64.exe") {
				return hash, nil
			}
		}
	}
	return "", fmt.Errorf("asset %s not found in checksums manifest", assetFilename)
}

func computeFileSHA256(filePath string) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func calcPercent(downloaded, total int64) float64 {
	if total <= 0 {
		return 0
	}
	p := (float64(downloaded) / float64(total)) * 100
	if p > 100 {
		p = 100
	}
	return p
}

// cleanVersion trims any leading 'v' or 'V' and whitespace.

// OpenURL opens targetURL in the user's default browser if it uses http or https.
func (a *App) OpenURL(targetURL string) error {
	trimmed := strings.TrimSpace(targetURL)
	if trimmed == "" {
		return nil
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return fmt.Errorf("invalid URL")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if (scheme != "http" && scheme != "https") || strings.TrimSpace(parsed.Host) == "" {
		return fmt.Errorf("only http and https URLs are supported")
	}
	return browser.OpenURL(parsed.String())
}
