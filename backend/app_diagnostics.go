// Package backend provides diagnostic gathering and issue reporting for Vinta.
package backend

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"golang.org/x/sys/windows/registry"
)

// SystemDiagnostics encapsulates sanitized environment and system metadata.
type SystemDiagnostics struct {
	AppVersion     string  `json:"appVersion"`
	GitCommit      string  `json:"gitCommit"`
	BuildType      string  `json:"buildType"`
	OSName         string  `json:"osName"`
	OSVersion      string  `json:"osVersion"`
	WindowsBuild   string  `json:"windowsBuild"`
	Architecture   string  `json:"architecture"`
	DisplayCount   int     `json:"displayCount"`
	PrimaryScale   float64 `json:"primaryScale"`
	WebViewVersion string  `json:"webViewVersion"`
}

// GetSystemDiagnostics gathers non-sensitive runtime diagnostics.
func (a *App) GetSystemDiagnostics() SystemDiagnostics {
	osName := "Windows"
	osVersion := ""
	winBuild := ""

	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, registry.QUERY_VALUE); err == nil {
		if prod, _, err := k.GetStringValue("ProductName"); err == nil && prod != "" {
			osName = prod
		}
		if disp, _, err := k.GetStringValue("DisplayVersion"); err == nil && disp != "" {
			osVersion = disp
		}
		if bld, _, err := k.GetStringValue("CurrentBuild"); err == nil && bld != "" {
			winBuild = bld
		} else if bldNum, _, err := k.GetStringValue("CurrentBuildNumber"); err == nil && bldNum != "" {
			winBuild = bldNum
		}
		_ = k.Close()
	}

	webViewVer := "Unknown"
	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}`, registry.QUERY_VALUE); err == nil {
		if pv, _, err := k.GetStringValue("pv"); err == nil && pv != "" {
			webViewVer = pv
		}
		_ = k.Close()
	}

	displayCount := 1
	if count, _, _ := user32.NewProc("GetSystemMetrics").Call(80); count > 0 {
		displayCount = int(count)
	}

	primaryScale := a.scale
	if primaryScale <= 0 {
		primaryScale = 1.0
	}

	return SystemDiagnostics{
		AppVersion:     AppVersion,
		GitCommit:      GitCommit,
		BuildType:      BuildType,
		OSName:         osName,
		OSVersion:      osVersion,
		WindowsBuild:   winBuild,
		Architecture:   runtime.GOARCH,
		DisplayCount:   displayCount,
		PrimaryScale:   primaryScale,
		WebViewVersion: webViewVer,
	}
}

// formatDesktopDiagnostics returns a concise markdown list of sanitized runtime diagnostics.
func (a *App) formatDesktopDiagnostics() string {
	diag := a.GetSystemDiagnostics()
	var sb strings.Builder
	fmt.Fprintf(&sb, "- **Vinta Version**: %s (`%s`)\n", diag.AppVersion, diag.GitCommit)
	fmt.Fprintf(&sb, "- **Build Channel**: %s\n", diag.BuildType)
	fmt.Fprintf(&sb, "- **Operating System**: %s (Build %s, Version %s)\n", diag.OSName, diag.WindowsBuild, diag.OSVersion)
	fmt.Fprintf(&sb, "- **Architecture**: %s\n", diag.Architecture)
	fmt.Fprintf(&sb, "- **Displays**: %d screen(s), Primary Scale: %.2fx\n", diag.DisplayCount, diag.PrimaryScale)
	fmt.Fprintf(&sb, "- **WebView2 Runtime**: %s", diag.WebViewVersion)
	return sb.String()
}

func formatIssueTitle(prefix, raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return prefix + " "
	}
	if strings.HasPrefix(strings.ToLower(trimmed), strings.ToLower(prefix)) {
		return trimmed
	}
	return prefix + " " + trimmed
}

// OpenFeedbackIssue launches the default browser with the consolidated bug report pre-filled.
func (a *App) OpenFeedbackIssue(title, describe, reproduce string) error {
	diag := a.formatDesktopDiagnostics()
	desc := strings.TrimSpace(describe)
	repro := strings.TrimSpace(reproduce)

	var body strings.Builder
	body.WriteString("### Describe the bug\n\n")
	if desc != "" {
		body.WriteString(desc)
	}
	body.WriteString("\n\n### To Reproduce\n\n")
	if repro != "" {
		body.WriteString(repro)
	}
	body.WriteString("\n\n### Desktop (optional)\n\n")
	body.WriteString(diag)

	issueURL := fmt.Sprintf(
		"https://github.com/kuraigu/Vinta/issues/new?labels=bug&title=%s&body=%s",
		url.QueryEscape(formatIssueTitle("[Bug]", title)),
		url.QueryEscape(body.String()),
	)
	return a.OpenURL(issueURL)
}

// OpenFeatureRequest launches the default browser with the feature request pre-filled.
func (a *App) OpenFeatureRequest(title, describe, useCase string) error {
	desc := strings.TrimSpace(describe)
	uc := strings.TrimSpace(useCase)

	var body strings.Builder
	body.WriteString("### Describe the feature\n\n")
	if desc != "" {
		body.WriteString(desc)
	}
	body.WriteString("\n\n### Why it would be useful\n\n")
	if uc != "" {
		body.WriteString(uc)
	}

	issueURL := fmt.Sprintf(
		"https://github.com/kuraigu/Vinta/issues/new?labels=enhancement&title=%s&body=%s",
		url.QueryEscape(formatIssueTitle("[Enhancement]", title)),
		url.QueryEscape(body.String()),
	)
	return a.OpenURL(issueURL)
}

// FeedbackSubmitResult contains the response metadata after direct relay submission.
type FeedbackSubmitResult struct {
	OK            bool  `json:"ok"`
	ID            int64 `json:"id"`
	HasScreenshot bool  `json:"hasScreenshot"`
}

// SubmitFeedbackDirect sends a bug report or feature request directly to the configured Cloudflare relay.
func (a *App) SubmitFeedbackDirect(kind, title, describe, extra string) (*FeedbackSubmitResult, error) {
	relayURL := strings.TrimRight(GetEnvConfig("VINTA_STATS_URL"), "/")
	if relayURL == "" {
		return nil, fmt.Errorf("feedback relay is not configured")
	}

	k := strings.ToLower(strings.TrimSpace(kind))
	if k != "bug" && k != "feature" && k != "contact" {
		return nil, fmt.Errorf("invalid feedback kind")
	}
	t := strings.TrimSpace(title)
	d := strings.TrimSpace(describe)
	if len(t) < 3 || len(d) < 3 {
		return nil, fmt.Errorf("title and description must be at least 3 characters")
	}

	state := loadUsagePingState(filepath.Join(GetAppDataDir(), usagePingStateFile))
	payload := map[string]interface{}{
		"kind":       k,
		"category":   "general",
		"title":      t,
		"describe":   d,
		"extra":      strings.TrimSpace(extra),
		"appVersion": AppVersion,
	}
	if state.InstallID != "" {
		payload["installId"] = state.InstallID
	}
	if k == "bug" {
		payload["diagnostics"] = a.GetSystemDiagnostics()
	}

	rawBody, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	client := &http.Client{Timeout: 15 * time.Second}
	req, err := http.NewRequest(http.MethodPost, relayURL+"/v1/feedback", bytes.NewReader(rawBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("network error while sending feedback: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

	switch resp.StatusCode {
	case http.StatusOK, http.StatusCreated:
		var out FeedbackSubmitResult
		if err := json.Unmarshal(respBytes, &out); err != nil {
			return &FeedbackSubmitResult{OK: true}, nil
		}
		return &out, nil
	case http.StatusTooManyRequests:
		return nil, fmt.Errorf("daily feedback limit reached, please try again tomorrow")
	case http.StatusConflict:
		return nil, fmt.Errorf("duplicate feedback was already received recently")
	case http.StatusServiceUnavailable:
		return nil, fmt.Errorf("feedback relay is temporarily unavailable")
	default:
		var errPayload struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(respBytes, &errPayload) == nil && errPayload.Error != "" {
			return nil, fmt.Errorf("%s", errPayload.Error)
		}
		return nil, fmt.Errorf("failed to submit feedback (HTTP %d)", resp.StatusCode)
	}
}
