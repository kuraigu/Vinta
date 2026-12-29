// Package backend provides update checking, version comparison, and release discovery.
package backend

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// CheckPostUpdateInstalled reports the newly installed version once after an update completes.
func (a *App) CheckPostUpdateInstalled() string {
	stateDir := filepath.Join(GetAppDataDir(), "cache")
	_ = os.MkdirAll(stateDir, 0755)
	stateFile := filepath.Join(stateDir, "version_state.json")

	current := AppVersion
	if current == "" || current == "dev" {
		current = "0.1.0-dev"
	}

	var state versionStateData
	if data, err := os.ReadFile(stateFile); err == nil {
		_ = json.Unmarshal(data, &state)
	}

	// First run on a fresh install: record current version without sending an upgraded message
	if state.LastVersion == "" {
		state.LastVersion = current
		if stateBytes, err := json.Marshal(state); err == nil {
			_ = os.WriteFile(stateFile, stateBytes, 0600)
		}
		return ""
	}

	// If the version has changed and is not identical to the last recorded version
	if state.LastVersion != current {
		oldVersion := state.LastVersion
		state.LastVersion = current
		if stateBytes, err := json.Marshal(state); err == nil {
			_ = os.WriteFile(stateFile, stateBytes, 0600)
		}

		// Only notify if moving from an older version to a newer version
		if isNewerVersion(oldVersion, current) {
			return current
		}
	}

	return ""
}

// resolveUpdaterToken resolves an authentication token for GitHub API requests.
// Resolution order:
// 1. UpdaterToken injected during compilation via -ldflags (from GitHub Secrets).
// 2. VINTA_UPDATER_TOKEN, UPDATER_TOKEN, VINTA_GITHUB_TOKEN, or GITHUB_TOKEN environment variables.
// 3. User configuration file settings.json.
// resolveUpdaterToken resolves an authentication token for GitHub API requests.
// Resolution order:
// 1. UpdaterToken injected during compilation via -ldflags (from GitHub Secrets).
// 2. VINTA_UPDATER_TOKEN, UPDATER_TOKEN, VINTA_GITHUB_TOKEN, or GITHUB_TOKEN environment variables.
// 3. Local .env file (for local development).
// 4. User configuration file settings.json.
func resolveUpdaterToken() string {
	if t := strings.TrimSpace(UpdaterToken); t != "" {
		return t
	}

	envKeys := []string{"VINTA_UPDATER_TOKEN", "UPDATER_TOKEN", "VINTA_GITHUB_TOKEN", "GITHUB_TOKEN"}
	for _, env := range envKeys {
		if tok := strings.TrimSpace(os.Getenv(env)); tok != "" {
			return tok
		}
	}

	// Check local .env file across common working directory depths (root, build/, build/bin/)
	candidatePaths := []string{".env", "../.env", "../../.env", "../../../.env"}
	if exePath, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exePath)
		candidatePaths = append(candidatePaths,
			filepath.Join(exeDir, ".env"),
			filepath.Join(exeDir, "..", ".env"),
			filepath.Join(exeDir, "..", "..", ".env"),
		)
	}

	for _, envPath := range candidatePaths {
		data, err := os.ReadFile(envPath)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			line = strings.TrimPrefix(line, "export ")
			for _, key := range envKeys {
				prefix := key + "="
				if strings.HasPrefix(line, prefix) {
					val := strings.TrimSpace(strings.TrimPrefix(line, prefix))
					val = strings.Trim(val, `"'`)
					if val != "" {
						return val
					}
				}
			}
		}
	}

	settingsPath := filepath.Join(GetAppDataDir(), "settings.json")
	if data, err := os.ReadFile(settingsPath); err == nil {
		var s struct {
			UpdaterToken string `json:"updaterToken"`
			GitHubToken  string `json:"githubToken"`
		}
		if json.Unmarshal(data, &s) == nil {
			if t := strings.TrimSpace(s.UpdaterToken); t != "" {
				return t
			}
			if t := strings.TrimSpace(s.GitHubToken); t != "" {
				return t
			}
		}
	}
	return ""
}

var ghReleaseDownloadRegex = regexp.MustCompile(`^https?://github\.com/([^/]+)/([^/]+)/releases/download/([^/]+)/([^/?#]+)`)

// resolveAssetURL converts a GitHub browser download URL into an authenticated API asset URL when an updater token is present.
func resolveAssetURL(rawURL string) string {
	if rawURL == "" || strings.Contains(rawURL, "api.github.com") {
		return rawURL
	}
	token := resolveUpdaterToken()
	if token == "" {
		return rawURL
	}
	matches := ghReleaseDownloadRegex.FindStringSubmatch(rawURL)
	if len(matches) < 5 {
		return rawURL
	}
	owner, repo, tag, filename := matches[1], matches[2], matches[3], matches[4]
	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/%s/releases/tags/%s", owner, repo, tag)

	req, err := http.NewRequest("GET", apiURL, nil)
	if err != nil {
		return rawURL
	}
	req.Header.Set("User-Agent", "Vinta-Updater/1.0")
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return rawURL
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return rawURL
	}

	var rel ghReleaseResponse
	if err := json.NewDecoder(resp.Body).Decode(&rel); err != nil {
		return rawURL
	}

	for _, asset := range rel.Assets {
		if strings.EqualFold(asset.Name, filename) && asset.URL != "" {
			return asset.URL
		}
	}
	return rawURL
}

// IsPortableMode returns false as standalone portable packaging has been deprecated in favor of the NSIS installer.
func (a *App) IsPortableMode() bool {
	return false
}

// GetUpdateRepo returns the repository owner/name used for update queries.
func (a *App) GetUpdateRepo() string {
	a.updaterMu.Lock()
	defer a.updaterMu.Unlock()
	if a.customUpdateRepo != "" {
		return a.customUpdateRepo
	}
	if envRepo := strings.TrimSpace(os.Getenv("VINTA_UPDATE_REPO")); envRepo != "" {
		return envRepo
	}
	return "kuraigu/Vinta"
}

// SetCustomUpdateRepo overrides the repository used for update queries.
func (a *App) SetCustomUpdateRepo(repo string) error {
	a.updaterMu.Lock()
	defer a.updaterMu.Unlock()
	a.customUpdateRepo = strings.TrimSpace(repo)
	return nil
}

// hasPrereleaseKeyword reports whether a tag or release title contains alpha, beta, or rc markers.
func hasPrereleaseKeyword(s string) bool {
	lower := strings.ToLower(s)
	return strings.Contains(lower, "alpha") ||
		strings.Contains(lower, "beta") ||
		strings.Contains(lower, "-rc") ||
		strings.Contains(lower, ".rc")
}

// CheckForUpdates queries GitHub Releases API to check for newer versions.
func (a *App) CheckForUpdates(force bool) (*UpdateCheckResult, error) {
	currentVersion := AppVersion
	if currentVersion == "" || currentVersion == "dev" {
		currentVersion = "0.1.0-dev"
	}

	now := time.Now().Format("2006-01-02 15:04:05")
	isPortable := a.IsPortableMode()
	repo := a.GetUpdateRepo()
	isCustom := (repo != "kuraigu/Vinta")

	// Block update checking on non-official builds unless explicitly configured for a custom repository
	isOfficial := BuildType == "Official" || BuildType == "Release"
	if !isOfficial {
		if fake := strings.ToLower(strings.TrimSpace(GetEnvConfig("VINTA_DEV_FAKE_UPDATE"))); fake == "available" || fake == "ready" {
			return &UpdateCheckResult{
				Status:          fake,
				UpdateAvailable: true,
				CurrentVersion:  EffectiveAppVersion(),
				LatestVersion:   "9.9.9-dev",
				CheckedAt:       now,
				Message:         "Simulated update state for local development.",
				IsPortable:      isPortable,
			}, nil
		}
	}
	if !isOfficial && !isCustom {
		return &UpdateCheckResult{
			Status:          "dev-mode",
			UpdateAvailable: false,
			CurrentVersion:  currentVersion,
			LatestVersion:   currentVersion,
			CheckedAt:       now,
			Message:         "Update checking is disabled for non-official releases.",
			IsCustomRepo:    isCustom,
		}, nil
	}

	channel := "stable"
	settingsPath := filepath.Join(GetAppDataDir(), "settings.json")
	if data, err := os.ReadFile(settingsPath); err == nil {
		var settings map[string]interface{}
		if err := json.Unmarshal(data, &settings); err == nil {
			if ch, ok := settings["vinta_update_channel"].(string); ok {
				switch strings.ToLower(strings.TrimSpace(ch)) {
				case "stable", "prerelease", "testing":
					channel = strings.ToLower(strings.TrimSpace(ch))
				}
			}
		}
	}

	cacheFile := filepath.Join(GetAppDataDir(), "cache", fmt.Sprintf("update_check_%s.json", channel))

	// Check local 1-hour cache unless forced
	if !force && !isCustom {
		if data, err := os.ReadFile(cacheFile); err == nil {
			var cached cachedUpdateData
			if err := json.Unmarshal(data, &cached); err == nil {
				if time.Now().Unix()-cached.Timestamp < 3600 {
					cleanCur := cleanVersion(currentVersion)
					cleanCachedCur := cleanVersion(cached.Result.CurrentVersion)
					cleanCachedLatest := cleanVersion(cached.Result.LatestVersion)

					// Only return cached result if it was checked for the current running version,
					// and it does not falsely claim the current version is an update.
					if cleanCur == cleanCachedCur && (!cached.Result.UpdateAvailable || (cleanCur != cleanCachedLatest && isNewerVersion(cleanCur, cleanCachedLatest))) {
						return &cached.Result, nil
					}
				}
			}
		}
	}

	githubAPIURL := fmt.Sprintf("https://api.github.com/repos/%s/releases?per_page=30", repo)
	apiURL := githubAPIURL
	var fallbackURL string
	if customURL := strings.TrimSpace(os.Getenv("VINTA_UPDATE_URL")); customURL != "" {
		apiURL = customURL
	} else if !isCustom {
		if relayURL := strings.TrimRight(GetEnvConfig("VINTA_STATS_URL"), "/"); relayURL != "" {
			apiURL = relayURL + "/v1/releases"
			fallbackURL = githubAPIURL
		}
	}

	client := &http.Client{Timeout: 15 * time.Second}
	doReleaseReq := func(targetURL string) (*http.Response, error) {
		req, reqErr := http.NewRequest("GET", targetURL, nil)
		if reqErr != nil {
			return nil, reqErr
		}
		req.Header.Set("User-Agent", "Vinta-Update-Checker/1.0")
		req.Header.Set("Accept", "application/vnd.github.v3+json")
		if strings.Contains(targetURL, "api.github.com") {
			if token := resolveUpdaterToken(); token != "" {
				req.Header.Set("Authorization", "Bearer "+token)
			}
		}
		return client.Do(req)
	}

	resp, err := doReleaseReq(apiURL)
	if (err != nil || resp.StatusCode != http.StatusOK) && fallbackURL != "" {
		if resp != nil {
			_ = resp.Body.Close()
		}
		resp, err = doReleaseReq(fallbackURL)
	}
	if err != nil {
		return &UpdateCheckResult{
			Status:          "error",
			UpdateAvailable: false,
			CurrentVersion:  currentVersion,
			CheckedAt:       now,
			Message:         "Network error while checking for updates. Please check your internet connection.",
			IsPortable:      isPortable,
			IsCustomRepo:    isCustom,
		}, nil
	}
	defer func() { _ = resp.Body.Close() }()

	switch resp.StatusCode {
	case http.StatusOK:
		// Successful response, proceed to decode release payload below
	case http.StatusNotFound:
		result := &UpdateCheckResult{
			Status:          "up-to-date",
			UpdateAvailable: false,
			CurrentVersion:  currentVersion,
			LatestVersion:   currentVersion,
			CheckedAt:       now,
			Message:         "Vinta is currently up to date.",
			IsPortable:      isPortable,
			IsCustomRepo:    isCustom,
		}
		a.saveUpdateCache(cacheFile, result)
		return result, nil
	case http.StatusForbidden:
		return &UpdateCheckResult{
			Status:          "error",
			UpdateAvailable: false,
			CurrentVersion:  currentVersion,
			CheckedAt:       now,
			Message:         "GitHub API rate limit reached. Please try again later or supply a GitHub token.",
			IsPortable:      isPortable,
			IsCustomRepo:    isCustom,
		}, nil
	default:
		return &UpdateCheckResult{
			Status:          "error",
			UpdateAvailable: false,
			CurrentVersion:  currentVersion,
			CheckedAt:       now,
			Message:         fmt.Sprintf("GitHub API returned status code %d", resp.StatusCode),
			IsPortable:      isPortable,
			IsCustomRepo:    isCustom,
		}, nil
	}

	var releases []ghReleaseResponse
	if err := json.NewDecoder(resp.Body).Decode(&releases); err != nil {
		return &UpdateCheckResult{
			Status:          "error",
			UpdateAvailable: false,
			CurrentVersion:  currentVersion,
			CheckedAt:       now,
			Message:         "Failed to parse release information.",
			IsPortable:      isPortable,
			IsCustomRepo:    isCustom,
		}, nil
	}

	var ghRelease *ghReleaseResponse
	for i := range releases {
		rel := &releases[i]
		if channel == "stable" && !isCustom {
			if rel.Draft || rel.Prerelease || hasPrereleaseKeyword(rel.TagName) || hasPrereleaseKeyword(rel.Name) {
				continue
			}
		} else if channel == "prerelease" && !isCustom {
			if rel.Draft {
				continue
			}
		}
		// For testing builds or custom repos, include drafts and prereleases
		ghRelease = rel
		break
	}

	if ghRelease == nil {
		result := &UpdateCheckResult{
			Status:          "up-to-date",
			UpdateAvailable: false,
			CurrentVersion:  currentVersion,
			LatestVersion:   currentVersion,
			CheckedAt:       now,
			Message:         "Vinta is currently up to date.",
			IsPortable:      isPortable,
			IsCustomRepo:    isCustom,
		}
		a.saveUpdateCache(cacheFile, result)
		return result, nil
	}

	var installerURL, checksumsURL string
	token := resolveUpdaterToken()
	for _, asset := range ghRelease.Assets {
		lowerName := strings.ToLower(asset.Name)
		assetURL := asset.BrowserDownloadURL
		if token != "" && asset.URL != "" {
			assetURL = asset.URL
		}
		if strings.HasSuffix(lowerName, ".exe") && (strings.Contains(lowerName, "setup") || strings.Contains(lowerName, "installer")) {
			installerURL = assetURL
		} else if lowerName == "sha256sums.txt" || strings.HasSuffix(lowerName, ".sha256") {
			checksumsURL = assetURL
		}
	}

	cleanCurrent := cleanVersion(currentVersion)
	cleanLatest := cleanVersion(ghRelease.TagName)
	hasUpdate := cleanCurrent != cleanLatest && isNewerVersion(cleanCurrent, cleanLatest)

	status := "up-to-date"
	msg := "Vinta is currently up to date."
	if hasUpdate {
		status = "update-available"
		msg = fmt.Sprintf("A new version (%s) of Vinta is available!", ghRelease.TagName)
	}

	result := &UpdateCheckResult{
		Status:          status,
		UpdateAvailable: hasUpdate,
		CurrentVersion:  currentVersion,
		LatestVersion:   ghRelease.TagName,
		Release: ReleaseInfo{
			Version:      ghRelease.TagName,
			TagName:      ghRelease.TagName,
			Name:         ghRelease.Name,
			Body:         ghRelease.Body,
			PublishedAt:  ghRelease.PublishedAt,
			HTMLURL:      ghRelease.HTMLURL,
			InstallerURL: installerURL,
			PortableURL:  "",
			ChecksumsURL: checksumsURL,
			IsPrerelease: ghRelease.Prerelease,
			IsPortable:   isPortable,
		},
		CheckedAt:    now,
		Message:      msg,
		IsPortable:   isPortable,
		IsCustomRepo: isCustom,
	}

	a.saveUpdateCache(cacheFile, result)
	return result, nil
}

func (a *App) saveUpdateCache(cacheFile string, result *UpdateCheckResult) {
	_ = os.MkdirAll(filepath.Dir(cacheFile), 0755)
	cached := cachedUpdateData{
		Timestamp: time.Now().Unix(),
		Result:    *result,
	}
	if data, err := json.Marshal(cached); err == nil {
		_ = os.WriteFile(cacheFile, data, 0600)
	}
}

// StartBackgroundUpdateChecker launches a background ticker that checks for updates periodically.
func (a *App) StartBackgroundUpdateChecker() {
	isOfficial := BuildType == "Official" || BuildType == "Release"
	if !isOfficial && os.Getenv("VINTA_UPDATE_URL") == "" && os.Getenv("VINTA_UPDATE_REPO") == "" {
		return
	}

	go func() {
		stopCtx := a.lifecycleContext()
		// Wait briefly after app startup before first check
		startupTimer := time.NewTimer(3 * time.Second)
		select {
		case <-stopCtx.Done():
			startupTimer.Stop()
			return
		case <-startupTimer.C:
		}

		shouldCheck := func() bool {
			settingsPath := filepath.Join(GetAppDataDir(), "settings.json")
			if data, err := os.ReadFile(settingsPath); err == nil {
				var settings map[string]interface{}
				if err := json.Unmarshal(data, &settings); err == nil {
					if val, ok := settings["autoCheckUpdates"].(bool); ok && !val {
						return false
					}
				}
			}
			return true
		}

		if shouldCheck() {
			if res, err := a.CheckForUpdates(false); err == nil && res.UpdateAvailable {
				if app := application.Get(); app != nil {
					app.Event.Emit("update:available", res)
				}
			}
		}

		// Check every 3 hours
		ticker := time.NewTicker(3 * time.Hour)
		defer ticker.Stop()

		for {
			select {
			case <-stopCtx.Done():
				return
			case <-ticker.C:
				if shouldCheck() {
					if res, err := a.CheckForUpdates(false); err == nil && res.UpdateAvailable {
						if app := application.Get(); app != nil {
							app.Event.Emit("update:available", res)
						}
					}
				}
			}
		}
	}()
}

// DownloadUpdate initiates or resumes a chunked download with real-time progress and checksum verification.

func cleanVersion(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimLeft(v, "vV")
	return v
}

// isNewerVersion returns true if candidate is newer than current.
func isNewerVersion(current, candidate string) bool {
	c1 := cleanVersion(current)
	c2 := cleanVersion(candidate)
	if c1 == c2 || c2 == "" {
		return false
	}

	currMajor, currMinor, currPatch, currPre := parseSemVer(c1)
	candMajor, candMinor, candPatch, candPre := parseSemVer(c2)

	if candMajor != currMajor {
		return candMajor > currMajor
	}
	if candMinor != currMinor {
		return candMinor > currMinor
	}
	if candPatch != currPatch {
		return candPatch > currPatch
	}

	// Base versions are equal
	// Release version is newer than pre-release version (0.1.0 > 0.1.0-alpha)
	if currPre != "" && candPre == "" {
		return true
	}
	if currPre == "" && candPre != "" {
		return false
	}
	if currPre != "" && candPre != "" {
		return comparePreRelease(currPre, candPre) < 0
	}

	return false
}

// comparePreRelease compares two pre-release strings. Returns negative if a < b, positive if a > b, 0 if equal.
func comparePreRelease(a, b string) int {
	if a == b {
		return 0
	}
	if strings.HasPrefix(a, "dev") && !strings.HasPrefix(b, "dev") {
		return -1
	}
	if !strings.HasPrefix(a, "dev") && strings.HasPrefix(b, "dev") {
		return 1
	}

	partsA := strings.Split(a, ".")
	partsB := strings.Split(b, ".")
	minLen := len(partsA)
	if len(partsB) < minLen {
		minLen = len(partsB)
	}

	for i := 0; i < minLen; i++ {
		numA, errA := strconv.Atoi(partsA[i])
		numB, errB := strconv.Atoi(partsB[i])

		if errA == nil && errB == nil {
			if numA != numB {
				return numA - numB
			}
		} else {
			if partsA[i] != partsB[i] {
				return strings.Compare(partsA[i], partsB[i])
			}
		}
	}

	return len(partsA) - len(partsB)
}

func parseSemVer(v string) (int, int, int, string) {
	v = cleanVersion(v)
	parts := strings.SplitN(v, "-", 2)
	base := parts[0]
	pre := ""
	if len(parts) > 1 {
		pre = parts[1]
	}

	nums := strings.Split(base, ".")
	major, minor, patch := 0, 0, 0
	if len(nums) > 0 {
		major, _ = strconv.Atoi(nums[0])
	}
	if len(nums) > 1 {
		minor, _ = strconv.Atoi(nums[1])
	}
	if len(nums) > 2 {
		patch, _ = strconv.Atoi(nums[2])
	}

	cleanPre := regexp.MustCompile(`[^a-zA-Z0-9.]`).ReplaceAllString(pre, "")
	return major, minor, patch, cleanPre
}

// OpenURL opens the specified URL in the user's default web browser.
