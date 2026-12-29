// Package backend provides core application services and state management for Vinta.
package backend

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// GoogleCalendarStatus describes the current Google Calendar OAuth connection state.
type GoogleCalendarStatus struct {
	Connected      bool   `json:"connected"`
	Email          string `json:"email"`
	HasClientID    bool   `json:"hasClientId"`
	LastSyncedAt   int64  `json:"lastSyncedAt"`
	HasWriteAccess bool   `json:"hasWriteAccess"`
	Scopes         string `json:"scopes"`
}

// GoogleCalendarInfo describes a single calendar from Google Calendar API v3 calendarList.
type GoogleCalendarInfo struct {
	ID              string `json:"id"`
	Summary         string `json:"summary"`
	Primary         bool   `json:"primary"`
	Selected        bool   `json:"selected"`
	BackgroundColor string `json:"backgroundColor"`
	AccessRole      string `json:"accessRole"`
	IsHoliday       bool   `json:"isHoliday"`
	CanEdit         bool   `json:"canEdit"`
}

// GoogleCalendarEventDTO represents a normalized event fetched from Google Calendar API v3.
type GoogleCalendarEventDTO struct {
	ID               string `json:"id"`
	Title            string `json:"title"`
	Description      string `json:"description"`
	Date             string `json:"date"`
	EndDate          string `json:"endDate"`
	StartTime        string `json:"startTime"`
	EndTime          string `json:"endTime"`
	IsAllDay         bool   `json:"isAllDay"`
	Location         string `json:"location"`
	HangoutLink      string `json:"hangoutLink"`
	IsHoliday        bool   `json:"isHoliday"`
	CalendarID       string `json:"calendarId"`
	CalendarSummary  string `json:"calendarSummary"`
	CalendarColor    string `json:"calendarColor"`
	RecurringEventID string `json:"recurringEventId"`
	CanEdit          bool   `json:"canEdit"`
	HTMLLink         string `json:"htmlLink"`
}

// GoogleEventInput carries fields for creating or updating a Google Calendar event.
type GoogleEventInput struct {
	Title           string `json:"title"`
	Description     string `json:"description"`
	Date            string `json:"date"`
	EndDate         string `json:"endDate"`
	StartTime       string `json:"startTime"`
	EndTime         string `json:"endTime"`
	IsAllDay        bool   `json:"isAllDay"`
	Location        string `json:"location"`
	RecurrenceRule  string `json:"recurrenceRule"`
	ReminderMinutes *int   `json:"reminderMinutes"`
}

type googleTokenVault struct {
	ClientID     string `json:"clientId"`
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	ExpiresAt    int64  `json:"expiresAt"`
	Email        string `json:"email"`
	LastSyncedAt int64  `json:"lastSyncedAt"`
	Scopes       string `json:"scopes"`
}

const googleCalendarScopes = "https://www.googleapis.com/auth/calendar.events https://www.googleapis.com/auth/calendar.readonly email"

func hasGoogleWriteScope(scopes string) bool {
	return strings.Contains(scopes, "auth/calendar.events") ||
		strings.Contains(scopes, "auth/calendar ") ||
		strings.HasSuffix(strings.TrimSpace(scopes), "auth/calendar")
}

func isGoogleCalendarEditable(accessRole string, isHoliday bool) bool {
	if isHoliday {
		return false
	}
	return accessRole == "owner" || accessRole == "writer"
}

var (
	dpapiGCalHeader    = []byte("VNGC")
	googleTokenVaultMu sync.Mutex
)

func getGoogleTokenPath() string {
	return filepath.Join(GetAppDataDir(), "gcal_tokens.bin")
}

func loadGoogleTokenVault() (*googleTokenVault, error) {
	raw, err := os.ReadFile(getGoogleTokenPath())
	if err != nil || len(raw) == 0 {
		return &googleTokenVault{}, nil
	}
	if len(raw) >= len(dpapiGCalHeader) && string(raw[:len(dpapiGCalHeader)]) == string(dpapiGCalHeader) {
		decrypted, decErr := decryptDPAPI(raw[len(dpapiGCalHeader):])
		if decErr != nil {
			return &googleTokenVault{}, decErr
		}
		raw = decrypted
	}
	var vault googleTokenVault
	if err := json.Unmarshal(raw, &vault); err != nil {
		return &googleTokenVault{}, err
	}
	return &vault, nil
}

func writeGoogleTokenVaultLocked(vault *googleTokenVault) error {
	dir := GetAppDataDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	plain, err := json.Marshal(vault)
	if err != nil {
		return err
	}
	encrypted, err := encryptDPAPI(plain)
	if err != nil {
		return err
	}
	out := append(append([]byte{}, dpapiGCalHeader...), encrypted...)
	target := getGoogleTokenPath()
	tmp := target + ".tmp"
	if err := os.WriteFile(tmp, out, 0600); err != nil {
		return err
	}
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func saveGoogleTokenVault(vault *googleTokenVault) error {
	googleTokenVaultMu.Lock()
	defer googleTokenVaultMu.Unlock()
	return writeGoogleTokenVaultLocked(vault)
}

func resolveGoogleClientID(override string) string {
	if trimmed := strings.TrimSpace(override); trimmed != "" {
		return trimmed
	}
	if env := GetEnvConfig("VINTA_GOOGLE_CLIENT_ID"); env != "" {
		return env
	}
	if vault, err := loadGoogleTokenVault(); err == nil && strings.TrimSpace(vault.ClientID) != "" {
		return strings.TrimSpace(vault.ClientID)
	}
	return ""
}

// GetGoogleCalendarStatus returns whether Google Calendar is connected via DPAPI tokens.
func (a *App) GetGoogleCalendarStatus() GoogleCalendarStatus {
	vault, _ := loadGoogleTokenVault()
	clientID := resolveGoogleClientID("")
	return GoogleCalendarStatus{
		Connected:      strings.TrimSpace(vault.RefreshToken) != "" || strings.TrimSpace(vault.AccessToken) != "",
		Email:          vault.Email,
		HasClientID:    clientID != "",
		LastSyncedAt:   vault.LastSyncedAt,
		HasWriteAccess: hasGoogleWriteScope(vault.Scopes),
		Scopes:         vault.Scopes,
	}
}

// DisconnectGoogleCalendar removes the DPAPI-encrypted Google Calendar token vault.
func (a *App) DisconnectGoogleCalendar() error {
	err := os.Remove(getGoogleTokenPath())
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

func generatePKCEPair() (verifier string, challenge string, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", "", err
	}
	verifier = base64.RawURLEncoding.EncodeToString(buf)
	sum := sha256.Sum256([]byte(verifier))
	challenge = base64.RawURLEncoding.EncodeToString(sum[:])
	return verifier, challenge, nil
}

// ConnectGoogleCalendar initiates an RFC 8252 loopback OAuth 2.0 PKCE flow in the system browser.
func (a *App) ConnectGoogleCalendar(clientID string) (GoogleCalendarStatus, error) {
	resolvedID := resolveGoogleClientID(clientID)
	if resolvedID == "" {
		return a.GetGoogleCalendarStatus(), fmt.Errorf("missing Google OAuth Client ID (set VINTA_GOOGLE_CLIENT_ID or enter a Desktop OAuth Client ID)")
	}

	verifier, challenge, err := generatePKCEPair()
	if err != nil {
		return a.GetGoogleCalendarStatus(), err
	}

	stateBuf := make([]byte, 16)
	if _, err := rand.Read(stateBuf); err != nil {
		return a.GetGoogleCalendarStatus(), err
	}
	oauthState := base64.RawURLEncoding.EncodeToString(stateBuf)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return a.GetGoogleCalendarStatus(), fmt.Errorf("failed to start loopback listener: %w", err)
	}
	redirectURI := fmt.Sprintf("http://%s/callback", ln.Addr().String())

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("state") != oauthState {
			http.Error(w, "Invalid OAuth state", http.StatusBadRequest)
			select {
			case errCh <- fmt.Errorf("oauth state mismatch"):
			default:
			}
			return
		}
		if oauthErr := q.Get("error"); oauthErr != "" {
			http.Error(w, "Authorization cancelled: "+oauthErr, http.StatusBadRequest)
			select {
			case errCh <- fmt.Errorf("oauth error: %s", oauthErr):
			default:
			}
			return
		}
		code := q.Get("code")
		if code == "" {
			http.Error(w, "Missing authorization code", http.StatusBadRequest)
			select {
			case errCh <- fmt.Errorf("missing authorization code"):
			default:
			}
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte("<html><body style='font-family:sans-serif;text-align:center;padding:40px'><h2>Google Calendar connected to Vinta</h2><p>You can close this tab and return to Vinta.</p></body></html>"))
		select {
		case codeCh <- code:
		default:
		}
	})

	srv := &http.Server{Handler: mux}
	go func() {
		_ = srv.Serve(ln)
	}()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()

	authURL := "https://accounts.google.com/o/oauth2/v2/auth?" + url.Values{
		"client_id":             {resolvedID},
		"redirect_uri":          {redirectURI},
		"response_type":         {"code"},
		"scope":                 {googleCalendarScopes},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
		"access_type":           {"offline"},
		"prompt":                {"consent"},
		"state":                 {oauthState},
	}.Encode()

	if openErr := a.OpenURL(authURL); openErr != nil {
		return a.GetGoogleCalendarStatus(), openErr
	}

	var authCode string
	select {
	case authCode = <-codeCh:
	case oauthErr := <-errCh:
		return a.GetGoogleCalendarStatus(), oauthErr
	case <-time.After(3 * time.Minute):
		return a.GetGoogleCalendarStatus(), fmt.Errorf("google authorization timed out")
	}

	tokenForm := url.Values{
		"client_id":     {resolvedID},
		"code":          {authCode},
		"code_verifier": {verifier},
		"grant_type":    {"authorization_code"},
		"redirect_uri":  {redirectURI},
	}
	if clientSecret := GetEnvConfig("VINTA_GOOGLE_CLIENT_SECRET"); clientSecret != "" {
		tokenForm.Set("client_secret", clientSecret)
	}

	httpClient := sharedAPIClient
	resp, err := httpClient.PostForm("https://oauth2.googleapis.com/token", tokenForm)
	if err != nil {
		return a.GetGoogleCalendarStatus(), fmt.Errorf("token exchange failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if resp.StatusCode != http.StatusOK {
		return a.GetGoogleCalendarStatus(), formatGoogleTokenError(resp.StatusCode, body)
	}

	var tokenResp struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int64  `json:"expires_in"`
		Scope        string `json:"scope"`
	}
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return a.GetGoogleCalendarStatus(), err
	}

	grantedScopes := strings.TrimSpace(tokenResp.Scope)
	if grantedScopes == "" {
		grantedScopes = googleCalendarScopes
	}
	email := fetchGoogleUserEmail(httpClient, tokenResp.AccessToken)
	vault := &googleTokenVault{
		ClientID:     resolvedID,
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
		ExpiresAt:    time.Now().Unix() + tokenResp.ExpiresIn - 60,
		Email:        email,
		LastSyncedAt: time.Now().UnixMilli(),
		Scopes:       grantedScopes,
	}
	if err := saveGoogleTokenVault(vault); err != nil {
		return a.GetGoogleCalendarStatus(), err
	}

	return a.GetGoogleCalendarStatus(), nil
}

func fetchGoogleUserEmail(client *http.Client, accessToken string) string {
	req, err := http.NewRequest(http.MethodGet, "https://www.googleapis.com/oauth2/v2/userinfo", nil)
	if err != nil {
		return ""
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			_ = resp.Body.Close()
		}
		return ""
	}
	defer func() { _ = resp.Body.Close() }()
	var info struct {
		Email string `json:"email"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&info)
	return info.Email
}

func ensureValidGoogleAccessToken(client *http.Client) (*googleTokenVault, error) {
	googleTokenVaultMu.Lock()
	defer googleTokenVaultMu.Unlock()

	vault, err := loadGoogleTokenVault()
	if err != nil {
		return nil, err
	}
	if vault.AccessToken != "" && time.Now().Unix() < vault.ExpiresAt {
		return vault, nil
	}
	if vault.RefreshToken == "" || vault.ClientID == "" {
		return nil, fmt.Errorf("google calendar is not connected")
	}

	refreshForm := url.Values{
		"client_id":     {vault.ClientID},
		"refresh_token": {vault.RefreshToken},
		"grant_type":    {"refresh_token"},
	}
	if clientSecret := GetEnvConfig("VINTA_GOOGLE_CLIENT_SECRET"); clientSecret != "" {
		refreshForm.Set("client_secret", clientSecret)
	}

	resp, err := client.PostForm("https://oauth2.googleapis.com/token", refreshForm)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to refresh google token (%d)", resp.StatusCode)
	}

	var refreshed struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&refreshed); err != nil {
		return nil, err
	}
	vault.AccessToken = refreshed.AccessToken
	vault.ExpiresAt = time.Now().Unix() + refreshed.ExpiresIn - 60
	_ = writeGoogleTokenVaultLocked(vault)
	return vault, nil
}

type googleRawEvent struct {
	ID               string `json:"id"`
	Status           string `json:"status"`
	Summary          string `json:"summary"`
	Description      string `json:"description"`
	Location         string `json:"location"`
	HangoutLink      string `json:"hangoutLink"`
	HTMLLink         string `json:"htmlLink"`
	RecurringEventID string `json:"recurringEventId"`
	ConferenceData   *struct {
		EntryPoints []struct {
			EntryPointType string `json:"entryPointType"`
			URI            string `json:"uri"`
		} `json:"entryPoints"`
	} `json:"conferenceData"`
	Start struct {
		Date     string `json:"date"`
		DateTime string `json:"dateTime"`
	} `json:"start"`
	End struct {
		Date     string `json:"date"`
		DateTime string `json:"dateTime"`
	} `json:"end"`
}

func extractGoogleMeetingLink(item googleRawEvent) string {
	if link := strings.TrimSpace(item.HangoutLink); link != "" {
		return link
	}
	if item.ConferenceData != nil {
		for _, ep := range item.ConferenceData.EntryPoints {
			if strings.EqualFold(ep.EntryPointType, "video") && strings.TrimSpace(ep.URI) != "" {
				return strings.TrimSpace(ep.URI)
			}
		}
	}
	return ""
}

func normalizeGoogleRawEvent(item googleRawEvent, cal GoogleCalendarInfo) (GoogleCalendarEventDTO, bool) {
	if strings.EqualFold(item.Status, "cancelled") {
		return GoogleCalendarEventDTO{}, false
	}

	dateStr := strings.TrimSpace(item.Start.Date)
	endDateStr := ""
	startTime := ""
	endTime := ""
	isAllDay := dateStr != ""

	if isAllDay {
		// Google Calendar uses exclusive end.date for all-day events.
		if item.End.Date != "" && item.End.Date > dateStr {
			if parsedEnd, err := time.Parse("2006-01-02", item.End.Date); err == nil {
				inclusiveEnd := parsedEnd.AddDate(0, 0, -1).Format("2006-01-02")
				if inclusiveEnd > dateStr {
					endDateStr = inclusiveEnd
				}
			}
		}
	} else if item.Start.DateTime != "" {
		if parsedStart, parseErr := time.Parse(time.RFC3339, item.Start.DateTime); parseErr == nil {
			localStart := parsedStart.Local()
			dateStr = localStart.Format("2006-01-02")
			startTime = localStart.Format("15:04")
		}
		if parsedEnd, parseErr := time.Parse(time.RFC3339, item.End.DateTime); parseErr == nil {
			localEnd := parsedEnd.Local()
			endTime = localEnd.Format("15:04")
			candidateEndDate := localEnd.Format("2006-01-02")
			if candidateEndDate > dateStr {
				endDateStr = candidateEndDate
			}
		}
	}
	if dateStr == "" {
		return GoogleCalendarEventDTO{}, false
	}

	return GoogleCalendarEventDTO{
		ID:               item.ID,
		Title:            strings.TrimSpace(item.Summary),
		Description:      strings.TrimSpace(item.Description),
		Date:             dateStr,
		EndDate:          endDateStr,
		StartTime:        startTime,
		EndTime:          endTime,
		IsAllDay:         isAllDay,
		Location:         strings.TrimSpace(item.Location),
		HangoutLink:      extractGoogleMeetingLink(item),
		IsHoliday:        cal.IsHoliday,
		CalendarID:       cal.ID,
		CalendarSummary:  cal.Summary,
		CalendarColor:    cal.BackgroundColor,
		RecurringEventID: strings.TrimSpace(item.RecurringEventID),
		CanEdit:          cal.CanEdit,
		HTMLLink:         strings.TrimSpace(item.HTMLLink),
	}, true
}

func fetchGoogleCalendarList(httpClient *http.Client, accessToken string) ([]GoogleCalendarInfo, error) {
	calListReq, _ := http.NewRequest(http.MethodGet, "https://www.googleapis.com/calendar/v3/users/me/calendarList?minAccessRole=reader", nil)
	calListReq.Header.Set("Authorization", "Bearer "+accessToken)
	calResp, err := httpClient.Do(calListReq)
	if err != nil {
		return nil, err
	}
	defer func() { _ = calResp.Body.Close() }()

	if calResp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("calendarList returned %d", calResp.StatusCode)
	}

	var calList struct {
		Items []struct {
			ID              string `json:"id"`
			Summary         string `json:"summary"`
			Selected        bool   `json:"selected"`
			Primary         bool   `json:"primary"`
			BackgroundColor string `json:"backgroundColor"`
			AccessRole      string `json:"accessRole"`
		} `json:"items"`
	}
	if err := json.NewDecoder(calResp.Body).Decode(&calList); err != nil {
		return nil, err
	}

	out := make([]GoogleCalendarInfo, 0, len(calList.Items))
	for _, cal := range calList.Items {
		isHolidayCal := strings.Contains(strings.ToLower(cal.ID), "#holiday@group.v.calendar.google.com") ||
			strings.Contains(strings.ToLower(cal.Summary), "holiday")
		out = append(out, GoogleCalendarInfo{
			ID:              cal.ID,
			Summary:         strings.TrimSpace(cal.Summary),
			Primary:         cal.Primary,
			Selected:        cal.Selected,
			BackgroundColor: strings.TrimSpace(cal.BackgroundColor),
			AccessRole:      strings.TrimSpace(cal.AccessRole),
			IsHoliday:       isHolidayCal,
			CanEdit:         isGoogleCalendarEditable(cal.AccessRole, isHolidayCal),
		})
	}
	return out, nil
}

// GetGoogleCalendars lists all calendars accessible to the connected Google account.
func (a *App) GetGoogleCalendars() ([]GoogleCalendarInfo, error) {
	httpClient := sharedAPIClient
	vault, err := ensureValidGoogleAccessToken(httpClient)
	if err != nil {
		return nil, err
	}
	return fetchGoogleCalendarList(httpClient, vault.AccessToken)
}

// FetchGoogleCalendarEvents retrieves upcoming events from the user's Google Calendar list.
func (a *App) FetchGoogleCalendarEvents(daysAhead int) ([]GoogleCalendarEventDTO, error) {
	if daysAhead <= 0 || daysAhead > 365 {
		daysAhead = 60
	}
	now := time.Now()
	timeMin := now.AddDate(0, 0, -14).UTC().Format(time.RFC3339)
	timeMax := now.AddDate(0, 0, daysAhead).UTC().Format(time.RFC3339)
	return a.FetchGoogleCalendarEventsRange(timeMin, timeMax)
}

// FetchGoogleCalendarEventsRange retrieves Google Calendar events within an explicit RFC3339 window.
func (a *App) FetchGoogleCalendarEventsRange(timeMinISO, timeMaxISO string) ([]GoogleCalendarEventDTO, error) {
	httpClient := sharedAPIClient
	vault, err := ensureValidGoogleAccessToken(httpClient)
	if err != nil {
		return nil, err
	}

	calendars, err := fetchGoogleCalendarList(httpClient, vault.AccessToken)
	if err != nil {
		return nil, err
	}

	var results []GoogleCalendarEventDTO
	for _, cal := range calendars {
		if !cal.Selected && !cal.Primary {
			continue
		}

		pageToken := ""
		for page := 0; page < 5; page++ {
			evURL := fmt.Sprintf(
				"https://www.googleapis.com/calendar/v3/calendars/%s/events?singleEvents=true&orderBy=startTime&maxResults=250&timeMin=%s&timeMax=%s",
				url.PathEscape(cal.ID),
				url.QueryEscape(timeMinISO),
				url.QueryEscape(timeMaxISO),
			)
			if pageToken != "" {
				evURL += "&pageToken=" + url.QueryEscape(pageToken)
			}
			evReq, _ := http.NewRequest(http.MethodGet, evURL, nil)
			evReq.Header.Set("Authorization", "Bearer "+vault.AccessToken)
			evResp, evErr := httpClient.Do(evReq)
			if evErr != nil {
				break
			}

			var evData struct {
				NextPageToken string           `json:"nextPageToken"`
				Items         []googleRawEvent `json:"items"`
			}
			if evResp.StatusCode == http.StatusOK {
				_ = json.NewDecoder(evResp.Body).Decode(&evData)
			}
			_ = evResp.Body.Close()

			for _, item := range evData.Items {
				if dto, ok := normalizeGoogleRawEvent(item, cal); ok {
					results = append(results, dto)
				}
			}
			if evData.NextPageToken == "" {
				break
			}
			pageToken = evData.NextPageToken
		}
	}

	vault.LastSyncedAt = time.Now().UnixMilli()
	_ = saveGoogleTokenVault(vault)
	return results, nil
}

func buildGoogleEventPayload(input GoogleEventInput) (map[string]any, error) {
	dateStr := strings.TrimSpace(input.Date)
	if dateStr == "" {
		return nil, fmt.Errorf("missing event date")
	}
	payload := map[string]any{
		"summary":     strings.TrimSpace(input.Title),
		"description": strings.TrimSpace(input.Description),
		"location":    strings.TrimSpace(input.Location),
	}

	if input.IsAllDay {
		endDate := strings.TrimSpace(input.EndDate)
		if endDate == "" || endDate < dateStr {
			endDate = dateStr
		}
		parsedEnd, err := time.Parse("2006-01-02", endDate)
		if err != nil {
			return nil, fmt.Errorf("invalid end date: %w", err)
		}
		// Google Calendar expects exclusive end.date for all-day events.
		payload["start"] = map[string]string{"date": dateStr}
		payload["end"] = map[string]string{"date": parsedEnd.AddDate(0, 0, 1).Format("2006-01-02")}
	} else {
		startTimeStr := strings.TrimSpace(input.StartTime)
		if startTimeStr == "" {
			startTimeStr = "09:00"
		}
		endTimeStr := strings.TrimSpace(input.EndTime)
		if endTimeStr == "" {
			endTimeStr = "10:00"
		}
		endDate := strings.TrimSpace(input.EndDate)
		if endDate == "" || endDate < dateStr {
			endDate = dateStr
		}
		loc := time.Local
		startParsed, err := time.ParseInLocation("2006-01-02 15:04", dateStr+" "+startTimeStr, loc)
		if err != nil {
			return nil, fmt.Errorf("invalid start date/time: %w", err)
		}
		endParsed, err := time.ParseInLocation("2006-01-02 15:04", endDate+" "+endTimeStr, loc)
		if err != nil {
			return nil, fmt.Errorf("invalid end date/time: %w", err)
		}
		if !endParsed.After(startParsed) {
			endParsed = startParsed.Add(time.Hour)
		}
		payload["start"] = map[string]string{"dateTime": startParsed.Format(time.RFC3339)}
		payload["end"] = map[string]string{"dateTime": endParsed.Format(time.RFC3339)}
	}

	if rrule := strings.TrimSpace(input.RecurrenceRule); rrule != "" {
		if !strings.HasPrefix(strings.ToUpper(rrule), "RRULE:") {
			rrule = "RRULE:" + rrule
		}
		payload["recurrence"] = []string{rrule}
	}

	if input.ReminderMinutes != nil {
		if *input.ReminderMinutes >= 0 {
			payload["reminders"] = map[string]any{
				"useDefault": false,
				"overrides": []map[string]any{
					{"method": "popup", "minutes": *input.ReminderMinutes},
				},
			}
		} else {
			payload["reminders"] = map[string]any{"useDefault": false, "overrides": []any{}}
		}
	}

	return payload, nil
}

// CreateGoogleCalendarEvent creates a new event inside the specified writable Google calendar.
func (a *App) CreateGoogleCalendarEvent(calendarID string, input GoogleEventInput) (GoogleCalendarEventDTO, error) {
	httpClient := sharedAPIClient
	vault, err := ensureValidGoogleAccessToken(httpClient)
	if err != nil {
		return GoogleCalendarEventDTO{}, err
	}
	if !hasGoogleWriteScope(vault.Scopes) {
		return GoogleCalendarEventDTO{}, fmt.Errorf("reconnect Google Calendar to grant write access")
	}
	if strings.TrimSpace(calendarID) == "" {
		calendarID = "primary"
	}

	payload, err := buildGoogleEventPayload(input)
	if err != nil {
		return GoogleCalendarEventDTO{}, err
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return GoogleCalendarEventDTO{}, err
	}

	apiURL := fmt.Sprintf("https://www.googleapis.com/calendar/v3/calendars/%s/events", url.PathEscape(calendarID))
	req, err := http.NewRequest(http.MethodPost, apiURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return GoogleCalendarEventDTO{}, err
	}
	req.Header.Set("Authorization", "Bearer "+vault.AccessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return GoogleCalendarEventDTO{}, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusForbidden {
		return GoogleCalendarEventDTO{}, fmt.Errorf("reconnect Google Calendar to grant write access")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return GoogleCalendarEventDTO{}, fmt.Errorf("google create event returned %d", resp.StatusCode)
	}

	var raw googleRawEvent
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return GoogleCalendarEventDTO{}, err
	}
	cal := GoogleCalendarInfo{ID: calendarID, CanEdit: true}
	dto, _ := normalizeGoogleRawEvent(raw, cal)
	return dto, nil
}

// UpdateGoogleCalendarEvent updates an existing event (or series) in Google Calendar.
func (a *App) UpdateGoogleCalendarEvent(calendarID, eventID string, input GoogleEventInput) (GoogleCalendarEventDTO, error) {
	httpClient := sharedAPIClient
	vault, err := ensureValidGoogleAccessToken(httpClient)
	if err != nil {
		return GoogleCalendarEventDTO{}, err
	}
	if !hasGoogleWriteScope(vault.Scopes) {
		return GoogleCalendarEventDTO{}, fmt.Errorf("reconnect Google Calendar to grant write access")
	}
	if strings.TrimSpace(calendarID) == "" {
		calendarID = "primary"
	}
	if strings.TrimSpace(eventID) == "" {
		return GoogleCalendarEventDTO{}, fmt.Errorf("missing event ID")
	}

	payload, err := buildGoogleEventPayload(input)
	if err != nil {
		return GoogleCalendarEventDTO{}, err
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return GoogleCalendarEventDTO{}, err
	}

	apiURL := fmt.Sprintf(
		"https://www.googleapis.com/calendar/v3/calendars/%s/events/%s",
		url.PathEscape(calendarID),
		url.PathEscape(eventID),
	)
	req, err := http.NewRequest(http.MethodPatch, apiURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return GoogleCalendarEventDTO{}, err
	}
	req.Header.Set("Authorization", "Bearer "+vault.AccessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return GoogleCalendarEventDTO{}, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusForbidden {
		return GoogleCalendarEventDTO{}, fmt.Errorf("reconnect Google Calendar to grant write access")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return GoogleCalendarEventDTO{}, fmt.Errorf("google update event returned %d", resp.StatusCode)
	}

	var raw googleRawEvent
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return GoogleCalendarEventDTO{}, err
	}
	cal := GoogleCalendarInfo{ID: calendarID, CanEdit: true}
	dto, _ := normalizeGoogleRawEvent(raw, cal)
	return dto, nil
}

// DeleteGoogleCalendarEvent permanently deletes an event (or series) from Google Calendar.
func (a *App) DeleteGoogleCalendarEvent(calendarID, eventID string) error {
	httpClient := sharedAPIClient
	vault, err := ensureValidGoogleAccessToken(httpClient)
	if err != nil {
		return err
	}
	if !hasGoogleWriteScope(vault.Scopes) {
		return fmt.Errorf("reconnect Google Calendar to grant write access")
	}
	if strings.TrimSpace(calendarID) == "" {
		calendarID = "primary"
	}
	if strings.TrimSpace(eventID) == "" {
		return fmt.Errorf("missing event ID")
	}

	apiURL := fmt.Sprintf(
		"https://www.googleapis.com/calendar/v3/calendars/%s/events/%s",
		url.PathEscape(calendarID),
		url.PathEscape(eventID),
	)
	req, err := http.NewRequest(http.MethodDelete, apiURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+vault.AccessToken)

	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode == http.StatusForbidden {
		return fmt.Errorf("reconnect Google Calendar to grant write access")
	}
	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusGone {
		return fmt.Errorf("google delete event returned %d", resp.StatusCode)
	}
	return nil
}
