// Package backend provides core application services and state management for Vinta.
package backend

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// GoogleAccountStatus reports the active Google Sign-In and Firebase Cloud Sync state.
type GoogleAccountStatus struct {
	Connected         bool   `json:"connected"`
	Email             string `json:"email"`
	Name              string `json:"name"`
	Picture           string `json:"picture"`
	HasGoogleClientID bool   `json:"hasGoogleClientId"`
	FirebaseEnabled   bool   `json:"firebaseEnabled"`
	CloudSyncReady    bool   `json:"cloudSyncReady"`
	LastCloudSyncAt   int64  `json:"lastCloudSyncAt"`
	FirebaseUID       string `json:"firebaseUid"`
}

// CloudSyncResult reports the outcome of a Firestore push or pull operation.
type CloudSyncResult struct {
	SyncedAt int64    `json:"syncedAt"`
	Files    []string `json:"files"`
	Message  string   `json:"message"`
}

var cloudSyncFileNames = []string{
	"settings.json",
	"calendar.json",
	"flashcards.json",
	"habits.json",
	"timer.json",
}

func resolveCloudSyncFiles(selectedKeys []string) []string {
	if len(selectedKeys) == 0 {
		return nil
	}
	allowed := make(map[string]string, len(cloudSyncFileNames))
	for _, name := range cloudSyncFileNames {
		allowed[strings.TrimSuffix(name, ".json")] = name
	}
	seen := make(map[string]bool, len(selectedKeys))
	files := make([]string, 0, len(selectedKeys))
	for _, rawKey := range selectedKeys {
		key := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(rawKey)), ".json")
		name, ok := allowed[key]
		if ok && !seen[name] {
			seen[name] = true
			files = append(files, name)
		}
	}
	return files
}

// GetGoogleAccountStatus returns the current Google account and Firebase Cloud Sync readiness.
func (a *App) GetGoogleAccountStatus() GoogleAccountStatus {
	vault, _ := readCredentialVault()
	hasGoogle := GetEnvConfig("VINTA_GOOGLE_CLIENT_ID") != ""
	hasFirebase := GetEnvConfig("VINTA_FIREBASE_API_KEY") != "" && GetEnvConfig("VINTA_FIREBASE_PROJECT_ID") != ""
	connected := strings.TrimSpace(vault.Google.AccessToken) != "" || strings.TrimSpace(vault.Google.RefreshToken) != ""
	cloudReady := connected && hasFirebase && strings.TrimSpace(vault.Google.FirebaseUID) != "" &&
		(strings.TrimSpace(vault.Google.FirebaseIDToken) != "" || strings.TrimSpace(vault.Google.FirebaseRefreshToken) != "")

	return GoogleAccountStatus{
		Connected:         connected,
		Email:             vault.Google.Email,
		Name:              vault.Google.Name,
		Picture:           vault.Google.Picture,
		HasGoogleClientID: hasGoogle,
		FirebaseEnabled:   hasFirebase,
		CloudSyncReady:    cloudReady,
		LastCloudSyncAt:   vault.Google.LastCloudSyncAt,
		FirebaseUID:       vault.Google.FirebaseUID,
	}
}

// SignInWithGoogle runs one RFC 8252 loopback PKCE flow that powers both Firebase Cloud Sync and Google Calendar.
func (a *App) SignInWithGoogle() (GoogleAccountStatus, error) {
	clientID := GetEnvConfig("VINTA_GOOGLE_CLIENT_ID")
	if clientID == "" {
		return a.GetGoogleAccountStatus(), fmt.Errorf("google sign-in is not configured in this build")
	}

	verifier, challenge, err := generatePKCEPair()
	if err != nil {
		return a.GetGoogleAccountStatus(), err
	}

	stateBuf := make([]byte, 16)
	if _, err := rand.Read(stateBuf); err != nil {
		return a.GetGoogleAccountStatus(), err
	}
	oauthState := base64.RawURLEncoding.EncodeToString(stateBuf)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return a.GetGoogleAccountStatus(), fmt.Errorf("failed to start OAuth callback listener: %w", err)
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
			http.Error(w, "Sign-in cancelled", http.StatusBadRequest)
			select {
			case errCh <- fmt.Errorf("google sign-in cancelled: %s", oauthErr):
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
		_, _ = w.Write([]byte(`<!doctype html><html><body style="font-family:system-ui;background:#0f172a;color:#f8fafc;display:flex;align-items:center;justify-content:center;height:100vh;margin:0"><div style="text-align:center"><h2>Signed in to Vinta</h2><p>You can close this browser tab and return to Vinta.</p></div></body></html>`))
		select {
		case codeCh <- code:
		default:
		}
	})

	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		_ = srv.Serve(ln)
	}()
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()

	authParams := url.Values{}
	authParams.Set("client_id", clientID)
	authParams.Set("redirect_uri", redirectURI)
	authParams.Set("response_type", "code")
	authParams.Set("scope", "openid email profile")
	authParams.Set("access_type", "offline")
	authParams.Set("prompt", "consent")
	authParams.Set("state", oauthState)
	authParams.Set("code_challenge", challenge)
	authParams.Set("code_challenge_method", "S256")

	if err := a.OpenURL("https://accounts.google.com/o/oauth2/v2/auth?" + authParams.Encode()); err != nil {
		return a.GetGoogleAccountStatus(), fmt.Errorf("failed to open browser: %w", err)
	}

	var authCode string
	select {
	case authCode = <-codeCh:
	case cbErr := <-errCh:
		return a.GetGoogleAccountStatus(), cbErr
	case <-time.After(3 * time.Minute):
		return a.GetGoogleAccountStatus(), fmt.Errorf("google sign-in timed out")
	}

	form := url.Values{}
	form.Set("client_id", clientID)
	if clientSecret := GetEnvConfig("VINTA_GOOGLE_CLIENT_SECRET"); clientSecret != "" {
		form.Set("client_secret", clientSecret)
	}
	form.Set("code", authCode)
	form.Set("code_verifier", verifier)
	form.Set("grant_type", "authorization_code")
	form.Set("redirect_uri", redirectURI)

	tokenResp, err := sharedAPIClient.PostForm("https://oauth2.googleapis.com/token", form)
	if err != nil {
		return a.GetGoogleAccountStatus(), fmt.Errorf("google token exchange failed: %w", err)
	}
	defer func() { _ = tokenResp.Body.Close() }()

	tokenBody, _ := io.ReadAll(io.LimitReader(tokenResp.Body, 1024*1024))
	if tokenResp.StatusCode != http.StatusOK {
		return a.GetGoogleAccountStatus(), formatGoogleTokenError(tokenResp.StatusCode, tokenBody)
	}

	var tok struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		IDToken      string `json:"id_token"`
		ExpiresIn    int64  `json:"expires_in"`
	}
	if err := json.Unmarshal(tokenBody, &tok); err != nil {
		return a.GetGoogleAccountStatus(), err
	}

	profileEmail, profileName, profilePicture := fetchGoogleUserProfile(tok.AccessToken)
	expiresAt := time.Now().Unix() + tok.ExpiresIn - 60

	var fbIDToken, fbRefreshToken, fbUID string
	var fbExpiresAt int64
	var fbErr error
	if tok.IDToken != "" && GetEnvConfig("VINTA_FIREBASE_API_KEY") != "" {
		fbIDToken, fbRefreshToken, fbUID, fbExpiresAt, fbErr = exchangeGoogleForFirebase(tok.IDToken)
		if fbErr != nil {
			fmt.Printf("[CloudSync] Firebase token exchange failed: %v\n", fbErr)
		}
	}

	if err := updateCredentialVault(func(v *credentialVault) {
		v.Google.Email = profileEmail
		v.Google.Name = profileName
		v.Google.Picture = profilePicture
		v.Google.IDToken = tok.IDToken
		v.Google.AccessToken = tok.AccessToken
		if tok.RefreshToken != "" {
			v.Google.RefreshToken = tok.RefreshToken
		}
		v.Google.ExpiresAt = expiresAt
		if fbUID != "" {
			v.Google.FirebaseIDToken = fbIDToken
			v.Google.FirebaseRefreshToken = fbRefreshToken
			v.Google.FirebaseUID = fbUID
			v.Google.FirebaseExpiresAt = fbExpiresAt
		}
	}); err != nil {
		return a.GetGoogleAccountStatus(), err
	}

	if fbErr != nil {
		return a.GetGoogleAccountStatus(), fmt.Errorf("firebase sign-in failed: %w", fbErr)
	}

	return a.GetGoogleAccountStatus(), nil
}

// SignOutGoogle clears Google and Firebase Cloud Sync credentials from DPAPI storage.
func (a *App) SignOutGoogle() error {
	return updateCredentialVault(func(v *credentialVault) {
		v.Google = googleCredentialRecord{}
	})
}

func formatGoogleTokenError(statusCode int, body []byte) error {
	var oauthErr struct {
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
	}
	if err := json.Unmarshal(body, &oauthErr); err == nil {
		code := strings.TrimSpace(oauthErr.Error)
		desc := strings.TrimSpace(oauthErr.ErrorDescription)
		switch {
		case code != "" && desc != "":
			return fmt.Errorf("google token error %d (%s: %s)", statusCode, code, desc)
		case code != "":
			return fmt.Errorf("google token error %d (%s)", statusCode, code)
		case desc != "":
			return fmt.Errorf("google token error %d (%s)", statusCode, desc)
		}
	}
	return fmt.Errorf("google token error %d", statusCode)
}

func fetchGoogleUserProfile(accessToken string) (email, name, picture string) {
	req, err := http.NewRequest(http.MethodGet, "https://www.googleapis.com/oauth2/v2/userinfo", nil)
	if err != nil {
		return "", "", ""
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err := sharedAPIClient.Do(req)
	if err != nil {
		return "", "", ""
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", "", ""
	}
	var info struct {
		Email   string `json:"email"`
		Name    string `json:"name"`
		Picture string `json:"picture"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&info); err == nil {
		return info.Email, info.Name, info.Picture
	}
	return "", "", ""
}

func exchangeGoogleForFirebase(googleIDToken string) (idToken, refreshToken, uid string, expiresAt int64, err error) {
	apiKey := GetEnvConfig("VINTA_FIREBASE_API_KEY")
	if apiKey == "" {
		return "", "", "", 0, fmt.Errorf("firebase api key not set")
	}
	payload, _ := json.Marshal(map[string]any{
		"postBody":            "id_token=" + url.QueryEscape(googleIDToken) + "&providerId=google.com",
		"requestUri":          "http://127.0.0.1",
		"returnIdpCredential": true,
		"returnSecureToken":   true,
	})
	endpoint := "https://identitytoolkit.googleapis.com/v1/accounts:signInWithIdp?key=" + url.QueryEscape(apiKey)
	resp, err := sharedAPIClient.Post(endpoint, "application/json", bytes.NewReader(payload))
	if err != nil {
		return "", "", "", 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	if resp.StatusCode != http.StatusOK {
		return "", "", "", 0, fmt.Errorf("firebase signInWithIdp status %d", resp.StatusCode)
	}
	var res struct {
		IDToken      string `json:"idToken"`
		RefreshToken string `json:"refreshToken"`
		LocalID      string `json:"localId"`
		ExpiresIn    string `json:"expiresIn"`
	}
	if err := json.Unmarshal(body, &res); err != nil {
		return "", "", "", 0, err
	}
	return res.IDToken, res.RefreshToken, res.LocalID, time.Now().Unix() + 3500, nil
}

func ensureFreshFirebaseToken() (idToken string, uid string, err error) {
	vault, err := readCredentialVault()
	if err != nil {
		return "", "", err
	}
	if strings.TrimSpace(vault.Google.FirebaseUID) == "" {
		return "", "", fmt.Errorf("not signed in to Firebase")
	}
	if strings.TrimSpace(vault.Google.FirebaseIDToken) != "" && time.Now().Unix() < vault.Google.FirebaseExpiresAt {
		return vault.Google.FirebaseIDToken, vault.Google.FirebaseUID, nil
	}
	if strings.TrimSpace(vault.Google.FirebaseRefreshToken) == "" {
		return "", "", fmt.Errorf("missing firebase refresh token; please sign in again")
	}
	apiKey := GetEnvConfig("VINTA_FIREBASE_API_KEY")
	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", vault.Google.FirebaseRefreshToken)
	resp, err := sharedAPIClient.PostForm("https://securetoken.googleapis.com/v1/token?key="+url.QueryEscape(apiKey), form)
	if err != nil {
		return "", "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("firebase token refresh failed (%d)", resp.StatusCode)
	}
	var refreshed struct {
		IDToken      string `json:"id_token"`
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&refreshed); err != nil {
		return "", "", err
	}
	_ = updateCredentialVault(func(v *credentialVault) {
		v.Google.FirebaseIDToken = refreshed.IDToken
		if refreshed.RefreshToken != "" {
			v.Google.FirebaseRefreshToken = refreshed.RefreshToken
		}
		v.Google.FirebaseExpiresAt = time.Now().Unix() + 3500
	})
	return refreshed.IDToken, vault.Google.FirebaseUID, nil
}

func hasCloudSyncKey(selectedKeys []string, want string) bool {
	for _, rawKey := range selectedKeys {
		key := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(rawKey)), ".json")
		if key == want {
			return true
		}
	}
	return false
}

const maxFirestoreDocBytes = 1000 * 1024

func readNotesBundle() (string, int, error) {
	dir, err := getNotesDir()
	if err != nil {
		return "", 0, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", 0, err
	}
	bundle := make(map[string]string)
	totalBytes := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".vnote") {
			continue
		}
		if info, iErr := entry.Info(); iErr == nil {
			if totalBytes+int(info.Size()) > maxFirestoreDocBytes {
				return "", 0, fmt.Errorf("cloud backup exceeds 1 MB limit (largest: notes); uncheck Notes and try again")
			}
		}
		data, readErr := os.ReadFile(filepath.Join(dir, entry.Name()))
		if readErr != nil || len(data) == 0 {
			continue
		}
		totalBytes += len(data)
		if totalBytes > maxFirestoreDocBytes {
			return "", 0, fmt.Errorf("cloud backup exceeds 1 MB limit (largest: notes); uncheck Notes and try again")
		}
		bundle[entry.Name()] = string(data)
	}
	if len(bundle) == 0 {
		return "", 0, nil
	}
	raw, err := json.Marshal(bundle)
	if err != nil {
		return "", 0, err
	}
	return string(raw), len(bundle), nil
}

func writeNotesBundle(rawJSON string) (int, error) {
	var bundle map[string]string
	if err := json.Unmarshal([]byte(rawJSON), &bundle); err != nil {
		return 0, err
	}
	if len(bundle) == 0 {
		return 0, nil
	}
	dir, err := getNotesDir()
	if err != nil {
		return 0, err
	}
	count := 0
	for name, content := range bundle {
		clean := filepath.Base(name)
		if clean == "." || clean == ".." || !strings.HasSuffix(strings.ToLower(clean), ".vnote") {
			continue
		}
		if writeErr := os.WriteFile(filepath.Join(dir, clean), []byte(content), 0644); writeErr == nil {
			count++
		}
	}
	return count, nil
}

func hashCloudSyncFields(fields map[string]any) string {
	keys := make([]string, 0, len(fields))
	for k := range fields {
		if k == "updatedAt" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	h := sha256.New()
	for _, k := range keys {
		if m, ok := fields[k].(map[string]string); ok {
			_, _ = h.Write([]byte(k))
			_, _ = h.Write([]byte{0})
			_, _ = h.Write([]byte(m["stringValue"]))
			_, _ = h.Write([]byte{0})
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

// PushCloudSync uploads all default local settings and saved data to the user's Firestore backup document.
func (a *App) PushCloudSync() (CloudSyncResult, error) {
	return a.PushCloudSyncSelected([]string{"settings", "calendar", "flashcards", "habits", "timer", "notes"})
}

// PushCloudSyncSelected uploads only the chosen data categories to Firestore using updateMask so unselected fields stay intact.
func (a *App) PushCloudSyncSelected(selectedKeys []string) (CloudSyncResult, error) {
	targetFiles := resolveCloudSyncFiles(selectedKeys)
	includeNotes := hasCloudSyncKey(selectedKeys, "notes")
	if len(targetFiles) == 0 && !includeNotes {
		return CloudSyncResult{}, fmt.Errorf("select at least one category to sync")
	}
	projectID := GetEnvConfig("VINTA_FIREBASE_PROJECT_ID")
	if projectID == "" {
		return CloudSyncResult{}, fmt.Errorf("VINTA_FIREBASE_PROJECT_ID is not configured")
	}
	idToken, uid, err := ensureFreshFirebaseToken()
	if err != nil {
		return CloudSyncResult{}, err
	}

	dir := GetAppDataDir()
	fields := make(map[string]any)
	syncedFiles := make([]string, 0, len(targetFiles)+1)
	maskParams := url.Values{}
	for _, name := range targetFiles {
		data, readErr := os.ReadFile(filepath.Join(dir, name))
		if readErr != nil || len(data) == 0 {
			continue
		}
		key := strings.TrimSuffix(name, ".json")
		fields[key] = map[string]string{"stringValue": string(data)}
		maskParams.Add("updateMask.fieldPaths", key)
		syncedFiles = append(syncedFiles, name)
	}
	if includeNotes {
		rawNotes, noteCount, nErr := readNotesBundle()
		if nErr != nil {
			return CloudSyncResult{}, nErr
		}
		if noteCount > 0 {
			fields["notes"] = map[string]string{"stringValue": rawNotes}
			maskParams.Add("updateMask.fieldPaths", "notes")
			syncedFiles = append(syncedFiles, "notes")
		} else {
			fields["notes"] = map[string]string{"stringValue": ""}
			maskParams.Add("updateMask.fieldPaths", "notes")
		}
	}
	if len(syncedFiles) == 0 && !includeNotes {
		vault, _ := readCredentialVault()
		return CloudSyncResult{
			SyncedAt: vault.Google.LastCloudSyncAt,
			Files:    syncedFiles,
			Message:  "ALREADY_UP_TO_DATE",
		}, nil
	}
	now := time.Now().Unix()
	fields["appVersion"] = map[string]string{"stringValue": AppVersion}
	maskParams.Add("updateMask.fieldPaths", "appVersion")

	payloadHash := hashCloudSyncFields(fields)
	if vault, vErr := readCredentialVault(); vErr == nil && vault.Google.LastCloudSyncHash != "" && vault.Google.LastCloudSyncHash == payloadHash {
		return CloudSyncResult{
			SyncedAt: vault.Google.LastCloudSyncAt,
			Files:    syncedFiles,
			Message:  "ALREADY_UP_TO_DATE",
		}, nil
	}

	fields["updatedAt"] = map[string]string{"integerValue": fmt.Sprintf("%d", now)}
	maskParams.Add("updateMask.fieldPaths", "updatedAt")

	payload, _ := json.Marshal(map[string]any{"fields": fields})
	if len(payload) > maxFirestoreDocBytes {
		largestKey := ""
		largestSize := 0
		for k, v := range fields {
			if m, ok := v.(map[string]string); ok {
				if sv := m["stringValue"]; len(sv) > largestSize {
					largestSize = len(sv)
					largestKey = k
				}
			}
		}
		if largestKey != "" {
			return CloudSyncResult{}, fmt.Errorf("cloud backup exceeds 1 MB limit (largest: %s at %d KB); uncheck it and try again", largestKey, largestSize/1024)
		}
		return CloudSyncResult{}, fmt.Errorf("cloud backup exceeds 1 MB limit; uncheck one or more categories and try again")
	}
	docURL := fmt.Sprintf("https://firestore.googleapis.com/v1/projects/%s/databases/(default)/documents/users/%s/vinta/backup?%s", url.PathEscape(projectID), url.PathEscape(uid), maskParams.Encode())

	req, err := http.NewRequest(http.MethodPatch, docURL, bytes.NewReader(payload))
	if err != nil {
		return CloudSyncResult{}, err
	}
	req.Header.Set("Authorization", "Bearer "+idToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := sharedAPIClient.Do(req)
	if err != nil {
		return CloudSyncResult{}, fmt.Errorf("cloud sync upload failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return CloudSyncResult{}, fmt.Errorf("firestore returned status %d", resp.StatusCode)
	}

	_ = updateCredentialVault(func(v *credentialVault) {
		v.Google.LastCloudSyncAt = now
		v.Google.LastCloudSyncHash = payloadHash
	})
	return CloudSyncResult{
		SyncedAt: now,
		Files:    syncedFiles,
		Message:  "Cloud backup updated",
	}, nil
}

func parseCoreVersion(v string) [3]int {
	clean := strings.TrimPrefix(strings.TrimSpace(v), "v")
	if idx := strings.IndexAny(clean, "-+"); idx != -1 {
		clean = clean[:idx]
	}
	parts := strings.Split(clean, ".")
	var out [3]int
	for i := 0; i < 3 && i < len(parts); i++ {
		if n, err := strconv.Atoi(parts[i]); err == nil {
			out[i] = n
		}
	}
	return out
}

func isCloudBackupNewer(cloudVer, localVer string) bool {
	if strings.TrimSpace(cloudVer) == "" || strings.TrimSpace(localVer) == "" {
		return false
	}
	c := parseCoreVersion(cloudVer)
	l := parseCoreVersion(localVer)
	for i := 0; i < 3; i++ {
		if c[i] != l[i] {
			return c[i] > l[i]
		}
	}
	return false
}

// PullCloudSync restores all default settings and saved data from Firestore after taking a local safety backup.
func (a *App) PullCloudSync() (CloudSyncResult, error) {
	return a.PullCloudSyncSelected([]string{"settings", "calendar", "flashcards", "habits", "timer", "notes"})
}

// PullCloudSyncSelected restores only the chosen data categories from Firestore after taking a local safety backup.
func (a *App) PullCloudSyncSelected(selectedKeys []string) (CloudSyncResult, error) {
	return a.pullCloudSyncWithOptions(selectedKeys, false)
}

// PullCloudSyncSelectedForce restores selected categories even when the cloud backup comes from a newer Vinta version.
func (a *App) PullCloudSyncSelectedForce(selectedKeys []string) (CloudSyncResult, error) {
	return a.pullCloudSyncWithOptions(selectedKeys, true)
}

func (a *App) pullCloudSyncWithOptions(selectedKeys []string, force bool) (CloudSyncResult, error) {
	targetFiles := resolveCloudSyncFiles(selectedKeys)
	includeNotes := hasCloudSyncKey(selectedKeys, "notes")
	if len(targetFiles) == 0 && !includeNotes {
		return CloudSyncResult{}, fmt.Errorf("select at least one category to restore")
	}
	projectID := GetEnvConfig("VINTA_FIREBASE_PROJECT_ID")
	if projectID == "" {
		return CloudSyncResult{}, fmt.Errorf("VINTA_FIREBASE_PROJECT_ID is not configured")
	}
	idToken, uid, err := ensureFreshFirebaseToken()
	if err != nil {
		return CloudSyncResult{}, err
	}

	docURL := fmt.Sprintf("https://firestore.googleapis.com/v1/projects/%s/databases/(default)/documents/users/%s/vinta/backup", url.PathEscape(projectID), url.PathEscape(uid))
	req, err := http.NewRequest(http.MethodGet, docURL, nil)
	if err != nil {
		return CloudSyncResult{}, err
	}
	req.Header.Set("Authorization", "Bearer "+idToken)

	resp, err := sharedAPIClient.Do(req)
	if err != nil {
		return CloudSyncResult{}, fmt.Errorf("cloud sync download failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusNotFound {
		return CloudSyncResult{}, fmt.Errorf("no cloud backup found for this account yet")
	}
	if resp.StatusCode != http.StatusOK {
		return CloudSyncResult{}, fmt.Errorf("firestore returned status %d", resp.StatusCode)
	}

	var doc struct {
		Fields map[string]struct {
			StringValue string `json:"stringValue"`
		} `json:"fields"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return CloudSyncResult{}, err
	}

	if !force {
		if verField, ok := doc.Fields["appVersion"]; ok && isCloudBackupNewer(verField.StringValue, AppVersion) {
			return CloudSyncResult{}, fmt.Errorf("VERSION_MISMATCH:%s:%s", strings.TrimSpace(verField.StringValue), AppVersion)
		}
	}

	// Validate downloaded JSON payloads before touching any local file.
	for _, name := range targetFiles {
		key := strings.TrimSuffix(name, ".json")
		field, ok := doc.Fields[key]
		if !ok || strings.TrimSpace(field.StringValue) == "" {
			continue
		}
		if !json.Valid([]byte(field.StringValue)) {
			return CloudSyncResult{}, fmt.Errorf("cloud backup contains invalid JSON for %s", name)
		}
	}

	// Snapshot local settings and all selected target files before overwriting.
	_, _ = a.CreateSettingsBackup()
	dir := GetAppDataDir()
	_ = os.MkdirAll(dir, 0755)
	prevContents := make(map[string][]byte, len(targetFiles))
	prevExisted := make(map[string]bool, len(targetFiles))
	for _, name := range targetFiles {
		key := strings.TrimSuffix(name, ".json")
		field, ok := doc.Fields[key]
		if !ok || strings.TrimSpace(field.StringValue) == "" {
			continue
		}
		targetPath := filepath.Join(dir, name)
		if existing, rErr := os.ReadFile(targetPath); rErr == nil {
			prevContents[targetPath] = existing
			prevExisted[targetPath] = true
		} else {
			prevExisted[targetPath] = false
		}
	}

	restored := make([]string, 0, len(targetFiles)+1)
	writtenPaths := make([]string, 0, len(targetFiles))
	rollback := func() {
		for _, p := range writtenPaths {
			if prevExisted[p] {
				_ = writeFileAtomic(p, prevContents[p], 0600)
			} else {
				_ = os.Remove(p)
			}
		}
	}

	for _, name := range targetFiles {
		key := strings.TrimSuffix(name, ".json")
		field, ok := doc.Fields[key]
		if !ok || strings.TrimSpace(field.StringValue) == "" {
			continue
		}
		targetPath := filepath.Join(dir, name)
		var writeErr error
		if name == "settings.json" {
			settingsFileMu.Lock()
			writeErr = writeFileAtomic(targetPath, []byte(field.StringValue), 0600)
			settingsFileMu.Unlock()
		} else {
			writeErr = writeFileAtomic(targetPath, []byte(field.StringValue), 0600)
		}
		if writeErr != nil {
			rollback()
			return CloudSyncResult{}, fmt.Errorf("failed to restore %s: %w", name, writeErr)
		}
		writtenPaths = append(writtenPaths, targetPath)
		restored = append(restored, name)
	}
	if includeNotes {
		if field, ok := doc.Fields["notes"]; ok && strings.TrimSpace(field.StringValue) != "" {
			if count, wErr := writeNotesBundle(field.StringValue); wErr == nil && count > 0 {
				restored = append(restored, "notes")
			}
		}
	}

	now := time.Now().Unix()
	_ = updateCredentialVault(func(v *credentialVault) {
		v.Google.LastCloudSyncAt = now
		v.Google.LastCloudSyncHash = ""
	})
	return CloudSyncResult{
		SyncedAt: now,
		Files:    restored,
		Message:  "Cloud backup restored",
	}, nil
}

// DeleteCloudSync deletes the user's Firestore backup document and resets the local last-synced timestamp.
func (a *App) DeleteCloudSync() error {
	projectID := GetEnvConfig("VINTA_FIREBASE_PROJECT_ID")
	if projectID == "" {
		return fmt.Errorf("VINTA_FIREBASE_PROJECT_ID is not configured")
	}
	idToken, uid, err := ensureFreshFirebaseToken()
	if err != nil {
		return err
	}

	docURL := fmt.Sprintf("https://firestore.googleapis.com/v1/projects/%s/databases/(default)/documents/users/%s/vinta/backup", url.PathEscape(projectID), url.PathEscape(uid))
	req, err := http.NewRequest(http.MethodDelete, docURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+idToken)

	resp, err := sharedAPIClient.Do(req)
	if err != nil {
		return fmt.Errorf("cloud backup delete failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusNotFound {
		return fmt.Errorf("firestore returned status %d", resp.StatusCode)
	}

	_ = updateCredentialVault(func(v *credentialVault) {
		v.Google.LastCloudSyncAt = 0
		v.Google.LastCloudSyncHash = ""
	})
	return nil
}
