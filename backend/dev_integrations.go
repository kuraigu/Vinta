// Package backend provides core application services and state management for Vinta.
package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

var (
	githubAPIBaseURL     = "https://api.github.com"
	githubGraphQLURL     = "https://api.github.com/graphql"
	anthropicAPIBaseURL  = "https://api.anthropic.com"
	openaiAPIBaseURL     = "https://api.openai.com"
	githubDeviceCancelMu sync.Mutex
	githubDeviceCancel   context.CancelFunc
)

var errGitHubRateLimited = errors.New("github rate limit exceeded")
var errGitHubScopeMissing = errors.New("github scope missing")

var nextLinkPattern = regexp.MustCompile(`<([^>]+)>;\s*rel="next"`)

// GitHubStatus reports the current GitHub authentication state.
type GitHubStatus struct {
	Connected        bool   `json:"connected"`
	Username         string `json:"username"`
	AvatarURL        string `json:"avatarUrl"`
	HasOAuthClientID bool   `json:"hasOAuthClientId"`
}

// GitHubDeviceCodeInfo contains the user code and verification URL for GitHub OAuth Device Flow.
type GitHubDeviceCodeInfo struct {
	DeviceCode      string `json:"deviceCode"`
	UserCode        string `json:"userCode"`
	VerificationURI string `json:"verificationUri"`
	ExpiresIn       int    `json:"expiresIn"`
	Interval        int    `json:"interval"`
}

// GitHubContributionDay represents a single day cell in the contribution heatmap.
type GitHubContributionDay struct {
	Date  string `json:"date"`
	Count int    `json:"count"`
	Level int    `json:"level"`
}

// GitHubItem represents a GitHub PR, issue, or notification item.
type GitHubItem struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Repo      string `json:"repo"`
	URL       string `json:"url"`
	Kind      string `json:"kind"`
	UpdatedAt string `json:"updatedAt"`
	State     string `json:"state"`
}

// GitHubDashboard aggregates developer activity for the Developer Hub page and minimal pill.
type GitHubDashboard struct {
	Username              string                  `json:"username"`
	AvatarURL             string                  `json:"avatarUrl"`
	CurrentStreak         int                     `json:"currentStreak"`
	TodayCount            int                     `json:"todayCount"`
	TotalRecent           int                     `json:"totalRecent"`
	UnreadCount           int                     `json:"unreadCount"`
	OpenPRCount           int                     `json:"openPRCount"`
	AssignedIssueCount    int                     `json:"assignedIssueCount"`
	Contributions         []GitHubContributionDay `json:"contributions"`
	Notifications         []GitHubItem            `json:"notifications"`
	PullRequests          []GitHubItem            `json:"pullRequests"`
	AssignedIssues        []GitHubItem            `json:"assignedIssues"`
	FetchedAt             int64                   `json:"fetchedAt"`
	IsStale               bool                    `json:"isStale"`
	StaleReason           string                  `json:"staleReason"`
	HasNotificationsScope bool                    `json:"hasNotificationsScope"`
	HasRepoScope          bool                    `json:"hasRepoScope"`
}

// AIProviderUsage reports configuration and health status for an AI coding/model provider.
type AIProviderUsage struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Configured   bool   `json:"configured"`
	Status       string `json:"status"`
	Detail       string `json:"detail"`
	DashboardURL string `json:"dashboardUrl"`
}

// GetGitHubStatus returns whether GitHub is connected in the DPAPI vault.
func (a *App) GetGitHubStatus() GitHubStatus {
	vault, _ := readCredentialVault()
	return GitHubStatus{
		Connected:        strings.TrimSpace(vault.GitHub.AccessToken) != "",
		Username:         vault.GitHub.Username,
		AvatarURL:        vault.GitHub.AvatarURL,
		HasOAuthClientID: GetEnvConfig("VINTA_GITHUB_CLIENT_ID") != "",
	}
}

// ConnectGitHubWithPAT validates a GitHub Personal Access Token and stores it in DPAPI.
func (a *App) ConnectGitHubWithPAT(token string) (GitHubStatus, error) {
	trimmed := strings.TrimSpace(token)
	if trimmed == "" {
		return a.GetGitHubStatus(), fmt.Errorf("GitHub token cannot be empty")
	}
	username, avatar, err := fetchGitHubViewer(trimmed)
	if err != nil {
		return a.GetGitHubStatus(), err
	}
	if err := updateCredentialVault(func(v *credentialVault) {
		v.GitHub = githubCredentialRecord{
			AccessToken: trimmed,
			Username:    username,
			AvatarURL:   avatar,
			ConnectedAt: time.Now().Unix(),
		}
	}); err != nil {
		return a.GetGitHubStatus(), err
	}
	return a.GetGitHubStatus(), nil
}

// StartGitHubDeviceFlow initiates GitHub OAuth Device Flow and opens the verification page.
// By default it requests only read:user (no repository permissions). Callers can opt into
// notifications and private repository access explicitly.
func (a *App) StartGitHubDeviceFlow(includeNotifications bool, includePrivateRepos bool) (GitHubDeviceCodeInfo, error) {
	clientID := GetEnvConfig("VINTA_GITHUB_CLIENT_ID")
	if clientID == "" {
		return GitHubDeviceCodeInfo{}, fmt.Errorf("github sign-in is not configured in this build")
	}
	form := url.Values{}
	form.Set("client_id", clientID)
	// GitHub Apps (Iv... Client IDs) use fine-grained permissions configured on the app itself.
	// Classic OAuth Apps (Ov...) default to read:user only and add optional scopes on user opt-in.
	if !strings.HasPrefix(clientID, "Iv") {
		scopes := []string{"read:user"}
		if includeNotifications {
			scopes = append(scopes, "notifications")
		}
		if includePrivateRepos {
			scopes = append(scopes, "repo")
		}
		form.Set("scope", strings.Join(scopes, " "))
	}

	req, err := http.NewRequest(http.MethodPost, "https://github.com/login/device/code", strings.NewReader(form.Encode()))
	if err != nil {
		return GitHubDeviceCodeInfo{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := sharedAPIClient.Do(req)
	if err != nil {
		return GitHubDeviceCodeInfo{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return GitHubDeviceCodeInfo{}, fmt.Errorf("github device flow returned status %d", resp.StatusCode)
	}

	var parsed struct {
		DeviceCode      string `json:"device_code"`
		UserCode        string `json:"user_code"`
		VerificationURI string `json:"verification_uri"`
		ExpiresIn       int    `json:"expires_in"`
		Interval        int    `json:"interval"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return GitHubDeviceCodeInfo{}, err
	}
	if parsed.VerificationURI != "" {
		_ = a.OpenURL(parsed.VerificationURI)
	}
	if parsed.Interval < 5 {
		parsed.Interval = 5
	}
	return GitHubDeviceCodeInfo{
		DeviceCode:      parsed.DeviceCode,
		UserCode:        parsed.UserCode,
		VerificationURI: parsed.VerificationURI,
		ExpiresIn:       parsed.ExpiresIn,
		Interval:        parsed.Interval,
	}, nil
}

// CancelGitHubDeviceFlow cancels any active GitHub OAuth Device Flow polling loop.
func (a *App) CancelGitHubDeviceFlow() {
	githubDeviceCancelMu.Lock()
	cancel := githubDeviceCancel
	githubDeviceCancel = nil
	githubDeviceCancelMu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// PollGitHubDeviceFlow polls GitHub until the user completes authorization in the browser.
func (a *App) PollGitHubDeviceFlow(deviceCode string, interval int) (GitHubStatus, error) {
	clientID := GetEnvConfig("VINTA_GITHUB_CLIENT_ID")
	if clientID == "" || strings.TrimSpace(deviceCode) == "" {
		return a.GetGitHubStatus(), fmt.Errorf("invalid GitHub device flow state")
	}
	if interval < 5 {
		interval = 5
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	githubDeviceCancelMu.Lock()
	if githubDeviceCancel != nil {
		githubDeviceCancel()
	}
	githubDeviceCancel = cancel
	githubDeviceCancelMu.Unlock()
	defer func() {
		cancel()
		githubDeviceCancelMu.Lock()
		githubDeviceCancel = nil
		githubDeviceCancelMu.Unlock()
	}()

	pollDelay := time.Duration(interval) * time.Second
	timer := time.NewTimer(pollDelay)
	defer timer.Stop()

	for {
		select {
		case <-ctx.Done():
			if errors.Is(ctx.Err(), context.Canceled) {
				return a.GetGitHubStatus(), fmt.Errorf("github device sign-in cancelled")
			}
			return a.GetGitHubStatus(), fmt.Errorf("github device sign-in timed out")
		case <-timer.C:
		}
		timer.Reset(pollDelay)

		form := url.Values{}
		form.Set("client_id", clientID)
		form.Set("device_code", deviceCode)
		form.Set("grant_type", "urn:ietf:params:oauth:grant-type:device_code")

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://github.com/login/oauth/access_token", strings.NewReader(form.Encode()))
		if err != nil {
			return a.GetGitHubStatus(), err
		}
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Accept", "application/json")

		resp, err := sharedAPIClient.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return a.GetGitHubStatus(), fmt.Errorf("github device sign-in cancelled")
			}
			continue
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
		_ = resp.Body.Close()

		var res struct {
			AccessToken string `json:"access_token"`
			Error       string `json:"error"`
		}
		if err := json.Unmarshal(body, &res); err != nil {
			continue
		}
		if res.AccessToken != "" {
			return a.ConnectGitHubWithPAT(res.AccessToken)
		}
		switch res.Error {
		case "authorization_pending":
			continue
		case "slow_down":
			interval += 5
			continue
		case "expired_token", "access_denied":
			return a.GetGitHubStatus(), fmt.Errorf("github authorization %s", res.Error)
		}
	}
}

// DisconnectGitHub removes the stored GitHub token from the DPAPI vault.
func (a *App) DisconnectGitHub() error {
	return updateCredentialVault(func(v *credentialVault) {
		v.GitHub = githubCredentialRecord{}
	})
}

func fetchGitHubViewer(token string) (username, avatar string, err error) {
	req, err := http.NewRequest(http.MethodGet, githubAPIBaseURL+"/user", nil)
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Vinta-Desktop")
	resp, err := sharedAPIClient.Do(req)
	if err != nil {
		return "", "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("invalid GitHub token (status %d)", resp.StatusCode)
	}
	var user struct {
		Login     string `json:"login"`
		AvatarURL string `json:"avatar_url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return "", "", err
	}
	return user.Login, user.AvatarURL, nil
}

func computeContributionWindow(now time.Time) (fromRFC3339, toRFC3339, todayDate string) {
	localNow := now.In(time.Local)
	todayDate = localNow.Format("2006-01-02")
	startLocal := time.Date(localNow.Year()-1, localNow.Month(), localNow.Day(), 0, 0, 0, 0, localNow.Location())
	endLocal := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 23, 59, 59, 0, localNow.Location())
	return startLocal.Format(time.RFC3339), endLocal.Format(time.RFC3339), todayDate
}

func computeStreakAndToday(allDays []GitHubContributionDay, todayDate string) (streak, todayCount int) {
	if len(allDays) == 0 {
		return 0, 0
	}
	endIdx := -1
	todayIdx := -1
	for i, d := range allDays {
		if d.Date == todayDate {
			todayIdx = i
			endIdx = i
			todayCount = d.Count
			break
		}
		if d.Date < todayDate {
			endIdx = i
		}
	}
	if endIdx < 0 {
		return 0, 0
	}
	for i := endIdx; i >= 0; i-- {
		if allDays[i].Count > 0 {
			streak++
		} else if i == todayIdx {
			// Today hasn't had a contribution yet; yesterday still keeps the active streak alive.
			continue
		} else {
			break
		}
	}
	return streak, todayCount
}

func getDevHubSnapshotPath(username string) string {
	safeUser := strings.NewReplacer("/", "_", "\\", "_", "..", "_").Replace(strings.TrimSpace(username))
	if safeUser == "" {
		safeUser = "default"
	}
	return filepath.Join(GetAppDataDir(), "cache", "devhub_dashboard_"+safeUser+".json")
}

func readDevHubSnapshot(username string) (GitHubDashboard, bool) {
	raw, err := os.ReadFile(getDevHubSnapshotPath(username))
	if err != nil {
		return GitHubDashboard{}, false
	}
	var snap GitHubDashboard
	if err := json.Unmarshal(raw, &snap); err != nil || snap.Username == "" {
		return GitHubDashboard{}, false
	}
	return snap, true
}

func writeDevHubSnapshot(dash GitHubDashboard) {
	if dash.Username == "" || dash.IsStale {
		return
	}
	p := getDevHubSnapshotPath(dash.Username)
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		return
	}
	if encoded, err := json.Marshal(dash); err == nil {
		_ = os.WriteFile(p, encoded, 0600)
	}
}

func githubAPIGet(ctx context.Context, token, endpoint string) (body []byte, nextURL string, scopes string, err error) {
	req, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if reqErr != nil {
		return nil, "", "", reqErr
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Vinta-Desktop")
	resp, doErr := sharedAPIClient.Do(req)
	if doErr != nil {
		return nil, "", "", doErr
	}
	defer func() { _ = resp.Body.Close() }()

	scopes = resp.Header.Get("X-OAuth-Scopes")
	if resp.StatusCode == http.StatusTooManyRequests ||
		(resp.StatusCode == http.StatusForbidden && resp.Header.Get("X-RateLimit-Remaining") == "0") {
		return nil, "", scopes, errGitHubRateLimited
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return nil, "", scopes, errGitHubScopeMissing
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", scopes, fmt.Errorf("github api returned status %d", resp.StatusCode)
	}

	raw, readErr := io.ReadAll(io.LimitReader(resp.Body, 4*1024*1024))
	if readErr != nil {
		return nil, "", scopes, readErr
	}
	if linkHeader := resp.Header.Get("Link"); linkHeader != "" {
		if m := nextLinkPattern.FindStringSubmatch(linkHeader); len(m) == 2 {
			nextURL = m[1]
		}
	}
	return raw, nextURL, scopes, nil
}

func parseOAuthScopes(scopesHeader string) (hasNotifications, hasRepo, known bool) {
	trimmed := strings.TrimSpace(scopesHeader)
	if trimmed == "" {
		return false, false, false
	}
	for _, part := range strings.Split(trimmed, ",") {
		switch strings.TrimSpace(part) {
		case "notifications":
			hasNotifications = true
		case "repo":
			hasRepo = true
		}
	}
	return hasNotifications, hasRepo, true
}

// GetGitHubDashboard fetches cached contributions, notifications, PRs, and assigned issues.
func (a *App) GetGitHubDashboard(forceRefresh bool) (GitHubDashboard, error) {
	vault, err := readCredentialVault()
	if err != nil || strings.TrimSpace(vault.GitHub.AccessToken) == "" {
		return GitHubDashboard{}, fmt.Errorf("GitHub is not connected")
	}
	return a.fetchGitHubDashboardForUser(context.Background(), vault.GitHub.AccessToken, vault.GitHub.Username, vault.GitHub.AvatarURL, forceRefresh, time.Now())
}

func (a *App) fetchGitHubDashboardForUser(ctx context.Context, token, username, avatarURL string, forceRefresh bool, now time.Time) (GitHubDashboard, error) {
	dash := GitHubDashboard{
		Username:       username,
		AvatarURL:      avatarURL,
		Contributions:  []GitHubContributionDay{},
		Notifications:  []GitHubItem{},
		PullRequests:   []GitHubItem{},
		AssignedIssues: []GitHubItem{},
		FetchedAt:      now.Unix(),
	}

	snap, hasSnap := readDevHubSnapshot(username)
	fromRFC, toRFC, todayDate := computeContributionWindow(now)

	// 1. Contributions via GraphQL with local timezone boundaries (cached 10m)
	contribOK := false
	rateLimited := false
	gqlQuery := map[string]any{
		"query": `query($from: DateTime!, $to: DateTime!) { viewer { contributionsCollection(from: $from, to: $to) { contributionCalendar { totalContributions weeks { contributionDays { date contributionCount } } } } } }`,
		"variables": map[string]string{
			"from": fromRFC,
			"to":   toRFC,
		},
	}
	gqlBytes, _ := json.Marshal(gqlQuery)
	gqlCacheKey := fmt.Sprintf("gh_contrib_%s_%s", username, todayDate)
	if body, gqlErr := cachedHTTPDo(ctx, gqlCacheKey, 10*time.Minute, forceRefresh, func(c context.Context) (*http.Request, error) {
		req, reqErr := http.NewRequestWithContext(c, http.MethodPost, githubGraphQLURL, bytes.NewReader(gqlBytes))
		if reqErr != nil {
			return nil, reqErr
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "Vinta-Desktop")
		return req, nil
	}); gqlErr == nil {
		var gqlRes struct {
			Data struct {
				Viewer struct {
					ContributionsCollection struct {
						ContributionCalendar struct {
							TotalContributions int `json:"totalContributions"`
							Weeks              []struct {
								ContributionDays []struct {
									Date              string `json:"date"`
									ContributionCount int    `json:"contributionCount"`
								} `json:"contributionDays"`
							} `json:"weeks"`
						} `json:"contributionCalendar"`
					} `json:"contributionsCollection"`
				} `json:"viewer"`
			} `json:"data"`
			Errors []struct {
				Message string `json:"message"`
			} `json:"errors"`
		}
		if json.Unmarshal(body, &gqlRes) == nil && len(gqlRes.Errors) == 0 {
			cal := gqlRes.Data.Viewer.ContributionsCollection.ContributionCalendar
			dash.TotalRecent = cal.TotalContributions
			allDays := make([]GitHubContributionDay, 0, 370)
			for _, w := range cal.Weeks {
				for _, d := range w.ContributionDays {
					if d.Date > todayDate {
						continue
					}
					lvl := 0
					switch {
					case d.ContributionCount >= 10:
						lvl = 4
					case d.ContributionCount >= 6:
						lvl = 3
					case d.ContributionCount >= 3:
						lvl = 2
					case d.ContributionCount >= 1:
						lvl = 1
					}
					allDays = append(allDays, GitHubContributionDay{
						Date:  d.Date,
						Count: d.ContributionCount,
						Level: lvl,
					})
				}
			}
			dash.CurrentStreak, dash.TodayCount = computeStreakAndToday(allDays, todayDate)
			dash.Contributions = allDays
			contribOK = true
		}
	} else if strings.Contains(gqlErr.Error(), "403") || strings.Contains(gqlErr.Error(), "429") {
		rateLimited = true
	}

	// 2. Paginated unread notifications (up to 3 pages of 50, cached 3m)
	notifs, scopesHeader, notifsErr := fetchGitHubNotifications(ctx, token, username, forceRefresh)
	if hasNotif, hasRepo, known := parseOAuthScopes(scopesHeader); known {
		dash.HasNotificationsScope = hasNotif
		dash.HasRepoScope = hasRepo
	}
	if notifsErr == nil {
		dash.UnreadCount = len(notifs)
		dash.Notifications = notifs
		if !dash.HasNotificationsScope {
			dash.HasNotificationsScope = true
		}
	} else if errors.Is(notifsErr, errGitHubScopeMissing) {
		dash.HasNotificationsScope = false
	} else {
		if errors.Is(notifsErr, errGitHubRateLimited) {
			rateLimited = true
		}
		if hasSnap {
			dash.Notifications = snap.Notifications
			dash.UnreadCount = snap.UnreadCount
			dash.IsStale = true
		}
	}

	// 3. Open PRs involving the user (paginated up to 2 pages of 30, with total_count)
	prs, prTotal, prErr := fetchGitHubSearchItems(ctx, token, "gh_prs_"+username, "is:pr+is:open+involves:"+url.QueryEscape(username), "PR", forceRefresh)
	if prErr == nil {
		dash.PullRequests = prs
		dash.OpenPRCount = prTotal
	} else {
		if errors.Is(prErr, errGitHubRateLimited) {
			rateLimited = true
		}
		if hasSnap {
			dash.PullRequests = snap.PullRequests
			dash.OpenPRCount = snap.OpenPRCount
			dash.IsStale = true
		}
	}

	// 4. Assigned open issues (paginated up to 2 pages of 30, with total_count)
	issues, issueTotal, issueErr := fetchGitHubSearchItems(ctx, token, "gh_issues_"+username, "is:issue+is:open+assignee:"+url.QueryEscape(username), "Issue", forceRefresh)
	if issueErr == nil {
		dash.AssignedIssues = issues
		dash.AssignedIssueCount = issueTotal
	} else {
		if errors.Is(issueErr, errGitHubRateLimited) {
			rateLimited = true
		}
		if hasSnap {
			dash.AssignedIssues = snap.AssignedIssues
			dash.AssignedIssueCount = snap.AssignedIssueCount
			dash.IsStale = true
		}
	}

	if !contribOK {
		if hasSnap {
			snap.IsStale = true
			if rateLimited {
				snap.StaleReason = "rate_limited"
			} else {
				snap.StaleReason = "offline"
			}
			return snap, nil
		}
	} else if dash.IsStale {
		if rateLimited {
			dash.StaleReason = "rate_limited"
		} else {
			dash.StaleReason = "partial"
		}
		return dash, nil
	} else {
		writeDevHubSnapshot(dash)
	}

	return dash, nil
}

func fetchGitHubNotifications(ctx context.Context, token, username string, forceRefresh bool) ([]GitHubItem, string, error) {
	cacheKey := "gh_notifs_v2_" + username
	if !forceRefresh {
		if raw, ok := readAPIDiskCache(cacheKey); ok {
			var cached struct {
				Items  []GitHubItem `json:"items"`
				Scopes string       `json:"scopes"`
			}
			if json.Unmarshal(raw, &cached) == nil {
				return cached.Items, cached.Scopes, nil
			}
		}
	}

	items := make([]GitHubItem, 0, 50)
	nextURL := githubAPIBaseURL + "/notifications?per_page=50"
	var lastScopes string
	for page := 0; page < 3 && nextURL != ""; page++ {
		body, next, scopes, err := githubAPIGet(ctx, token, nextURL)
		if scopes != "" {
			lastScopes = scopes
		}
		if err != nil {
			if page == 0 {
				return nil, lastScopes, err
			}
			break
		}
		var rawNotifs []struct {
			ID         string `json:"id"`
			UpdatedAt  string `json:"updated_at"`
			Repository struct {
				FullName string `json:"full_name"`
				HTMLURL  string `json:"html_url"`
			} `json:"repository"`
			Subject struct {
				Title string `json:"title"`
				Type  string `json:"type"`
			} `json:"subject"`
		}
		if json.Unmarshal(body, &rawNotifs) != nil {
			break
		}
		for _, n := range rawNotifs {
			items = append(items, GitHubItem{
				ID:        n.ID,
				Title:     n.Subject.Title,
				Repo:      n.Repository.FullName,
				URL:       n.Repository.HTMLURL,
				Kind:      n.Subject.Type,
				UpdatedAt: n.UpdatedAt,
			})
		}
		nextURL = next
	}

	if encoded, err := json.Marshal(struct {
		Items  []GitHubItem `json:"items"`
		Scopes string       `json:"scopes"`
	}{Items: items, Scopes: lastScopes}); err == nil {
		writeAPIDiskCache(cacheKey, 3*time.Minute, encoded)
	}
	return items, lastScopes, nil
}

func fetchGitHubSearchItems(ctx context.Context, token, cacheKey, query, kind string, forceRefresh bool) ([]GitHubItem, int, error) {
	v2Key := cacheKey + "_v2"
	if !forceRefresh {
		if raw, ok := readAPIDiskCache(v2Key); ok {
			var cached struct {
				Items      []GitHubItem `json:"items"`
				TotalCount int          `json:"totalCount"`
			}
			if json.Unmarshal(raw, &cached) == nil {
				return cached.Items, cached.TotalCount, nil
			}
		}
	}

	items := make([]GitHubItem, 0, 30)
	totalCount := 0
	nextURL := githubAPIBaseURL + "/search/issues?q=" + query + "&sort=updated&per_page=30"
	for page := 0; page < 2 && nextURL != ""; page++ {
		body, next, _, err := githubAPIGet(ctx, token, nextURL)
		if err != nil {
			if page == 0 {
				return nil, 0, err
			}
			break
		}
		var parsed struct {
			TotalCount int `json:"total_count"`
			Items      []struct {
				ID            int64  `json:"id"`
				Title         string `json:"title"`
				HTMLURL       string `json:"html_url"`
				RepositoryURL string `json:"repository_url"`
				UpdatedAt     string `json:"updated_at"`
				State         string `json:"state"`
			} `json:"items"`
		}
		if json.Unmarshal(body, &parsed) != nil {
			break
		}
		if page == 0 {
			totalCount = parsed.TotalCount
		}
		for _, it := range parsed.Items {
			repo := strings.TrimPrefix(it.RepositoryURL, "https://api.github.com/repos/")
			items = append(items, GitHubItem{
				ID:        fmt.Sprintf("%d", it.ID),
				Title:     it.Title,
				Repo:      repo,
				URL:       it.HTMLURL,
				Kind:      kind,
				UpdatedAt: it.UpdatedAt,
				State:     it.State,
			})
		}
		if len(items) >= totalCount {
			break
		}
		nextURL = next
	}

	if totalCount < len(items) {
		totalCount = len(items)
	}
	if encoded, err := json.Marshal(struct {
		Items      []GitHubItem `json:"items"`
		TotalCount int          `json:"totalCount"`
	}{Items: items, TotalCount: totalCount}); err == nil {
		writeAPIDiskCache(v2Key, 5*time.Minute, encoded)
	}
	return items, totalCount, nil
}

// GetAIUsageOverview returns monthly spend (for Admin keys) or verified model count for Claude and OpenAI.
func (a *App) GetAIUsageOverview(forceRefresh bool) []AIProviderUsage {
	vault, _ := readCredentialVault()
	return fetchAIUsageWithKeys(vault.AIKeys.ClaudeKey, vault.AIKeys.OpenAIKey, forceRefresh)
}

func fetchAIUsageWithKeys(claudeKey, openaiKey string, forceRefresh bool) []AIProviderUsage {
	ctx := context.Background()
	now := time.Now().UTC()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)

	claude := AIProviderUsage{
		ID:           "claude",
		Name:         "Claude",
		Configured:   strings.TrimSpace(claudeKey) != "",
		Status:       "No key",
		Detail:       "console.anthropic.com",
		DashboardURL: "https://console.anthropic.com/settings/usage",
	}
	if claude.Configured {
		costURL := fmt.Sprintf(
			"%s/v1/organizations/cost_report?starting_at=%s&ending_at=%s&bucket_width=1d",
			anthropicAPIBaseURL,
			url.QueryEscape(monthStart.Format(time.RFC3339)),
			url.QueryEscape(now.Format(time.RFC3339)),
		)
		if body, err := cachedHTTPDo(ctx, "ai_cost_claude", 15*time.Minute, forceRefresh, func(c context.Context) (*http.Request, error) {
			req, rErr := http.NewRequestWithContext(c, http.MethodGet, costURL, nil)
			if rErr != nil {
				return nil, rErr
			}
			req.Header.Set("x-api-key", claudeKey)
			req.Header.Set("anthropic-version", "2023-06-01")
			return req, nil
		}); err == nil {
			var report struct {
				Data []struct {
					Results []struct {
						Amount string `json:"amount"`
					} `json:"results"`
				} `json:"data"`
			}
			if json.Unmarshal(body, &report) == nil {
				var totalCents float64
				for _, bucket := range report.Data {
					for _, r := range bucket.Results {
						var val float64
						if _, scanErr := fmt.Sscanf(r.Amount, "%f", &val); scanErr == nil {
							totalCents += val
						}
					}
				}
				claude.Status = fmt.Sprintf("$%.2f this mo", totalCents/100.0)
				claude.Detail = "console.anthropic.com · Admin key"
			}
		} else if body, mErr := cachedHTTPDo(ctx, "ai_models_claude", 15*time.Minute, forceRefresh, func(c context.Context) (*http.Request, error) {
			req, rErr := http.NewRequestWithContext(c, http.MethodGet, anthropicAPIBaseURL+"/v1/models?limit=100", nil)
			if rErr != nil {
				return nil, rErr
			}
			req.Header.Set("x-api-key", claudeKey)
			req.Header.Set("anthropic-version", "2023-06-01")
			return req, nil
		}); mErr == nil {
			var modelsRes struct {
				Data []struct {
					ID string `json:"id"`
				} `json:"data"`
			}
			if json.Unmarshal(body, &modelsRes) == nil && len(modelsRes.Data) > 0 {
				claude.Status = fmt.Sprintf("Connected (%d models)", len(modelsRes.Data))
			} else {
				claude.Status = "Connected"
			}
			claude.Detail = "Standard key · use Admin key for spend"
		} else {
			claude.Status = "Invalid key"
		}
	}

	openai := AIProviderUsage{
		ID:           "openai",
		Name:         "OpenAI",
		Configured:   strings.TrimSpace(openaiKey) != "",
		Status:       "No key",
		Detail:       "platform.openai.com",
		DashboardURL: "https://platform.openai.com/usage",
	}
	if openai.Configured {
		costURL := fmt.Sprintf("%s/v1/organization/costs?start_time=%d&limit=31", openaiAPIBaseURL, monthStart.Unix())
		if body, err := cachedHTTPDo(ctx, "ai_cost_openai", 15*time.Minute, forceRefresh, func(c context.Context) (*http.Request, error) {
			req, rErr := http.NewRequestWithContext(c, http.MethodGet, costURL, nil)
			if rErr != nil {
				return nil, rErr
			}
			req.Header.Set("Authorization", "Bearer "+openaiKey)
			return req, nil
		}); err == nil {
			var report struct {
				Data []struct {
					Results []struct {
						Amount struct {
							Value float64 `json:"value"`
						} `json:"amount"`
					} `json:"results"`
				} `json:"data"`
			}
			if json.Unmarshal(body, &report) == nil {
				var totalUSD float64
				for _, bucket := range report.Data {
					for _, r := range bucket.Results {
						totalUSD += r.Amount.Value
					}
				}
				openai.Status = fmt.Sprintf("$%.2f this mo", totalUSD)
				openai.Detail = "platform.openai.com · Admin key"
			}
		} else if body, mErr := cachedHTTPDo(ctx, "ai_models_openai", 15*time.Minute, forceRefresh, func(c context.Context) (*http.Request, error) {
			req, rErr := http.NewRequestWithContext(c, http.MethodGet, openaiAPIBaseURL+"/v1/models", nil)
			if rErr != nil {
				return nil, rErr
			}
			req.Header.Set("Authorization", "Bearer "+openaiKey)
			return req, nil
		}); mErr == nil {
			var modelsRes struct {
				Data []struct {
					ID string `json:"id"`
				} `json:"data"`
			}
			if json.Unmarshal(body, &modelsRes) == nil && len(modelsRes.Data) > 0 {
				openai.Status = fmt.Sprintf("Connected (%d models)", len(modelsRes.Data))
			} else {
				openai.Status = "Connected"
			}
			openai.Detail = "Standard key · use Admin key for spend"
		} else {
			openai.Status = "Invalid key"
		}
	}

	return []AIProviderUsage{claude, openai}
}
