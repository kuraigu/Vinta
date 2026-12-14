// Package backend provides anonymous daily active-user and version ping reporting.
package backend

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	usagePingStateFile = "stats_state.json"
	usagePingDelay     = 10 * time.Second
	usagePingInterval  = 6 * time.Hour
	usagePingTimeout   = 10 * time.Second
)

type usagePingState struct {
	InstallID    string `json:"installId"`
	LastPingDate string `json:"lastPingDate"`
	LastVersion  string `json:"lastVersion"`
}

type usagePingPayload struct {
	InstallID    string `json:"installId"`
	AppVersion   string `json:"appVersion"`
	OSArch       string `json:"osArch"`
	Channel      string `json:"channel"`
	WindowsBuild string `json:"windowsBuild"`
}

func generateUUIDv4() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

func getUpdateChannelForPing() string {
	settingsMap, _ := readSettingsMap(GetAppDataDir())
	if ch, ok := settingsMap["vinta_update_channel"].(string); ok {
		ch = strings.ToLower(strings.TrimSpace(ch))
		if ch == "stable" || ch == "prerelease" || ch == "testing" {
			return ch
		}
	}
	return "stable"
}

func isUsagePingEnabled() bool {
	settingsMap, _ := readSettingsMap(GetAppDataDir())
	if rawVal, ok := settingsMap["vinta_anonymous_stats"]; ok {
		if b, isBool := rawVal.(bool); isBool {
			return b
		}
	}
	return true
}

func loadUsagePingState(path string) usagePingState {
	var state usagePingState
	data, err := os.ReadFile(path)
	if err != nil {
		return state
	}
	_ = json.Unmarshal(data, &state)
	return state
}

func saveUsagePingState(path string, state usagePingState) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func sendUsagePing(ctx context.Context, baseURL string, payload usagePingPayload) bool {
	endpoint := strings.TrimRight(baseURL, "/") + "/v1/ping"
	body, err := json.Marshal(payload)
	if err != nil {
		return false
	}

	reqCtx, cancel := context.WithTimeout(ctx, usagePingTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return false
	}
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: usagePingTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	_ = resp.Body.Close()

	return resp.StatusCode == http.StatusNoContent || resp.StatusCode == http.StatusOK
}

func (a *App) tryUsagePing(ctx context.Context, statsURL string) {
	if !isUsagePingEnabled() {
		return
	}

	statsURL = strings.TrimSpace(statsURL)
	if statsURL == "" {
		return
	}

	version := strings.TrimSpace(AppVersion)
	if version == "" || version == "dev" {
		version = "0.1.0-dev"
	}

	today := time.Now().UTC().Format("2006-01-02")
	statePath := filepath.Join(GetAppDataDir(), usagePingStateFile)
	state := loadUsagePingState(statePath)

	if state.InstallID == "" {
		id, err := generateUUIDv4()
		if err != nil {
			return
		}
		state.InstallID = id
		_ = saveUsagePingState(statePath, state)
	}

	if state.LastPingDate == today && state.LastVersion == version {
		return
	}

	diag := a.GetSystemDiagnostics()
	payload := usagePingPayload{
		InstallID:    state.InstallID,
		AppVersion:   version,
		OSArch:       runtime.GOARCH,
		Channel:      getUpdateChannelForPing(),
		WindowsBuild: strings.TrimSpace(diag.WindowsBuild),
	}

	if sendUsagePing(ctx, statsURL, payload) {
		state.LastPingDate = today
		state.LastVersion = version
		_ = saveUsagePingState(statePath, state)
	}
}

// StartBackgroundUsagePing launches a low-overhead background loop that sends at most
// one anonymous ping per UTC day (plus once immediately after an app upgrade).
func (a *App) StartBackgroundUsagePing() {
	statsURL := GetEnvConfig("VINTA_STATS_URL")
	isOfficial := BuildType == "Official" || BuildType == "Release"
	if !isOfficial && statsURL == "" {
		return
	}
	if statsURL == "" {
		return
	}

	go func() {
		stopCtx := a.lifecycleContext()
		startupTimer := time.NewTimer(usagePingDelay)
		select {
		case <-stopCtx.Done():
			startupTimer.Stop()
			return
		case <-startupTimer.C:
		}

		a.tryUsagePing(stopCtx, statsURL)

		ticker := time.NewTicker(usagePingInterval)
		defer ticker.Stop()

		for {
			select {
			case <-stopCtx.Done():
				return
			case <-ticker.C:
				a.tryUsagePing(stopCtx, statsURL)
			}
		}
	}()
}
