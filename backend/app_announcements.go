// Package backend provides core application services and offline caching for Vinta.
package backend

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// AnnouncementItem represents a developer announcement or major release highlight.
type AnnouncementItem struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Body         string `json:"body"`
	URL          string `json:"url"`
	PublishedAt  string `json:"publishedAt"`
	AuthorName   string `json:"authorName"`
	AuthorAvatar string `json:"authorAvatar"`
	IsUnread     bool   `json:"isUnread"`
}

// AnnouncementsPayload encapsulates fetched announcements and unread state.
type AnnouncementsPayload struct {
	Items     []AnnouncementItem `json:"items"`
	HasUnread bool               `json:"hasUnread"`
}

// resolveCacheDir returns and creates %APPDATA%/FreeMatrix Studios/Vinta/cache.
func resolveCacheDir() (string, error) {
	cacheDir := filepath.Join(GetAppDataDir(), "cache")
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create cache directory: %w", err)
	}
	return cacheDir, nil
}

const (
	releaseNotesCacheTTL  = 6 * time.Hour
	recentReleasesTTL     = 1 * time.Hour
	defaultRecentReleases = 6
	maxRecentReleases     = 12
)

// ReleaseNoteEntry represents a single published GitHub release changelog.
type ReleaseNoteEntry struct {
	Version     string `json:"version"`
	Body        string `json:"body"`
	PublishedAt string `json:"publishedAt,omitempty"`
	URL         string `json:"url,omitempty"`
}

var releaseVersionRegex = regexp.MustCompile(`^[0-9A-Za-z._+-]{1,64}$`)

// GetReleaseNotes retrieves release changelog markdown, prioritizing fresh local disk cache
// and falling back to stale cache when offline.
func (a *App) GetReleaseNotes(version string) (string, error) {
	cleanVersion := strings.TrimSpace(version)
	if cleanVersion == "" {
		cleanVersion = EffectiveAppVersion()
	}
	cleanVersion = strings.TrimLeft(cleanVersion, "vV")
	if cleanVersion == "" || !releaseVersionRegex.MatchString(cleanVersion) {
		return "", fmt.Errorf("invalid release version")
	}

	var staleBody string
	var cacheFile string
	cacheDir, err := resolveCacheDir()
	if err == nil {
		cacheFile = filepath.Join(cacheDir, fmt.Sprintf("release_%s.json", cleanVersion))
		if data, readErr := os.ReadFile(cacheFile); readErr == nil && len(data) > 0 {
			var cached struct {
				Body      string `json:"body"`
				FetchedAt int64  `json:"fetchedAt"`
			}
			if unmarshalErr := json.Unmarshal(data, &cached); unmarshalErr == nil && cached.Body != "" {
				staleBody = cached.Body
				if cached.FetchedAt > 0 && time.Since(time.Unix(cached.FetchedAt, 0)) < releaseNotesCacheTTL {
					return cached.Body, nil
				}
			}
		}
	}

	tag := cleanVersion
	if !strings.HasPrefix(tag, "v") {
		tag = "v" + tag
	}

	var apiURLs []string
	escapedTag := url.PathEscape(tag)
	if relayURL := strings.TrimRight(GetEnvConfig("VINTA_STATS_URL"), "/"); relayURL != "" {
		apiURLs = append(apiURLs, fmt.Sprintf("%s/v1/releases/%s", relayURL, escapedTag))
	}
	apiURLs = append(apiURLs, fmt.Sprintf("https://api.github.com/repos/kuraigu/Vinta/releases/tags/%s", escapedTag))

	var bodyBytes []byte
	for _, apiURL := range apiURLs {
		req, reqErr := http.NewRequest("GET", apiURL, nil)
		if reqErr != nil {
			continue
		}
		req.Header.Set("User-Agent", "Vinta-App")
		req.Header.Set("Accept", "application/vnd.github+json")
		if strings.Contains(apiURL, "api.github.com") {
			if token := resolveUpdaterToken(); token != "" {
				req.Header.Set("Authorization", "Bearer "+token)
			}
		}

		resp, doErr := sharedAPIClient.Do(req)
		if doErr != nil {
			continue
		}
		if resp.StatusCode != http.StatusOK {
			_ = resp.Body.Close()
			continue
		}
		data, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if readErr == nil && len(data) > 0 {
			bodyBytes = data
			break
		}
	}
	if len(bodyBytes) == 0 {
		if staleBody != "" {
			return staleBody, nil
		}
		return a.bundledReleaseNotes(cleanVersion), nil
	}

	var ghRelease struct {
		Body string `json:"body"`
	}
	if err := json.Unmarshal(bodyBytes, &ghRelease); err != nil || strings.TrimSpace(ghRelease.Body) == "" {
		if staleBody != "" {
			return staleBody, nil
		}
		return a.bundledReleaseNotes(cleanVersion), nil
	}

	if cacheFile != "" && ghRelease.Body != "" {
		payload, _ := json.Marshal(struct {
			Body      string `json:"body"`
			FetchedAt int64  `json:"fetchedAt"`
		}{
			Body:      ghRelease.Body,
			FetchedAt: time.Now().Unix(),
		})
		_ = os.WriteFile(cacheFile, payload, 0600)
	}

	return ghRelease.Body, nil
}

// GetRecentReleases fetches the latest published non-draft releases in a single request,
// caching them on disk with a TTL and falling back to stale cache when offline.
func (a *App) GetRecentReleases(limit int) ([]ReleaseNoteEntry, error) {
	if limit <= 0 {
		limit = defaultRecentReleases
	}
	if limit > maxRecentReleases {
		limit = maxRecentReleases
	}

	var staleItems []ReleaseNoteEntry
	var cacheFile string
	cacheDir, err := resolveCacheDir()
	if err == nil {
		cacheFile = filepath.Join(cacheDir, "recent_releases.json")
		if data, readErr := os.ReadFile(cacheFile); readErr == nil && len(data) > 0 {
			var cached struct {
				Items     []ReleaseNoteEntry `json:"items"`
				FetchedAt int64              `json:"fetchedAt"`
			}
			if unmarshalErr := json.Unmarshal(data, &cached); unmarshalErr == nil && len(cached.Items) > 0 {
				staleItems = cached.Items
				if cached.FetchedAt > 0 && time.Since(time.Unix(cached.FetchedAt, 0)) < recentReleasesTTL {
					if len(cached.Items) > limit {
						return cached.Items[:limit], nil
					}
					return cached.Items, nil
				}
			}
		}
	}

	var apiURLs []string
	if relayURL := strings.TrimRight(GetEnvConfig("VINTA_STATS_URL"), "/"); relayURL != "" {
		apiURLs = append(apiURLs, relayURL+"/v1/releases")
	}
	apiURLs = append(apiURLs, fmt.Sprintf("https://api.github.com/repos/kuraigu/Vinta/releases?per_page=%d", maxRecentReleases))

	var bodyBytes []byte
	for _, apiURL := range apiURLs {
		req, reqErr := http.NewRequest("GET", apiURL, nil)
		if reqErr != nil {
			continue
		}
		req.Header.Set("User-Agent", "Vinta-App")
		req.Header.Set("Accept", "application/vnd.github+json")
		if strings.Contains(apiURL, "api.github.com") {
			if token := resolveUpdaterToken(); token != "" {
				req.Header.Set("Authorization", "Bearer "+token)
			}
		}

		resp, doErr := sharedAPIClient.Do(req)
		if doErr != nil {
			continue
		}
		if resp.StatusCode != http.StatusOK {
			_ = resp.Body.Close()
			continue
		}
		data, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if readErr == nil && len(data) > 0 {
			bodyBytes = data
			break
		}
	}

	if len(bodyBytes) > 0 {
		var rawReleases []struct {
			TagName     string `json:"tag_name"`
			Body        string `json:"body"`
			PublishedAt string `json:"published_at"`
			HTMLURL     string `json:"html_url"`
			Draft       bool   `json:"draft"`
		}
		if err := json.Unmarshal(bodyBytes, &rawReleases); err == nil {
			items := make([]ReleaseNoteEntry, 0, len(rawReleases))
			for _, r := range rawReleases {
				if r.Draft {
					continue
				}
				body := strings.TrimSpace(r.Body)
				if body == "" {
					continue
				}
				ver := strings.TrimLeft(strings.TrimSpace(r.TagName), "vV")
				if ver == "" {
					continue
				}
				items = append(items, ReleaseNoteEntry{
					Version:     ver,
					Body:        body,
					PublishedAt: formatPublishedDate(r.PublishedAt),
					URL:         strings.TrimSpace(r.HTMLURL),
				})
				if len(items) >= maxRecentReleases {
					break
				}
			}

			if len(items) > 0 {
				if cacheFile != "" {
					payload, _ := json.Marshal(struct {
						Items     []ReleaseNoteEntry `json:"items"`
						FetchedAt int64              `json:"fetchedAt"`
					}{
						Items:     items,
						FetchedAt: time.Now().Unix(),
					})
					_ = os.WriteFile(cacheFile, payload, 0600)
				}
				if len(items) > limit {
					return items[:limit], nil
				}
				return items, nil
			}
		}
	}

	if len(staleItems) > 0 {
		if len(staleItems) > limit {
			return staleItems[:limit], nil
		}
		return staleItems, nil
	}

	fallbackVer := strings.TrimLeft(strings.TrimSpace(EffectiveAppVersion()), "vV")
	if fallbackVer == "" {
		fallbackVer = "0.1.0"
	}
	return []ReleaseNoteEntry{
		{
			Version: fallbackVer,
			Body:    a.bundledReleaseNotes(fallbackVer),
		},
	}, nil
}

func (a *App) bundledReleaseNotes(version string) string {
	return fmt.Sprintf(`## What's New in v%s

Thanks for trying out Vinta! Here are a few things included in this build:

- **Top Island Bar**: Expands on click or hover and tucks away cleanly when finished.
- **Home Dashboard**: Quick glance at current weather, calendar events, and system settings.
- **Media Controls**: Adjust audio volume and control active music or video playback.
- **Notes & Timers**: Lightweight scratchpad, stopwatch, and timers ready from the dock.

*Release notes update automatically whenever a new version is published.*`, version)
}

// GraphQL response structure for GitHub Discussions (official API for private/public discussions).
type graphQLDiscussionsResponse struct {
	Data struct {
		Repository struct {
			Discussions struct {
				Nodes []struct {
					ID        string `json:"id"`
					Number    int    `json:"number"`
					Title     string `json:"title"`
					Body      string `json:"body"`
					URL       string `json:"url"`
					Published string `json:"publishedAt"`
					Category  struct {
						Name string `json:"name"`
						Slug string `json:"slug"`
					} `json:"category"`
					Author struct {
						Login     string `json:"login"`
						AvatarURL string `json:"avatarUrl"`
					} `json:"author"`
				} `json:"nodes"`
			} `json:"discussions"`
		} `json:"repository"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

// Atom XML structures for public GitHub Discussions Announcements feed fallback.
type atomFeed struct {
	XMLName xml.Name    `xml:"feed"`
	Entries []atomEntry `xml:"entry"`
}

type atomEntry struct {
	ID        string     `xml:"id"`
	Title     string     `xml:"title"`
	Published string     `xml:"published"`
	Updated   string     `xml:"updated"`
	Link      atomLink   `xml:"link"`
	Content   string     `xml:"content"`
	Author    atomAuthor `xml:"author"`
}

type atomLink struct {
	Href string `xml:"href,attr"`
}

type atomAuthor struct {
	Name string `xml:"name"`
	URI  string `xml:"uri"`
}

// GetDeveloperAnnouncements fetches official developer announcements with hash-based unread detection.
func (a *App) GetDeveloperAnnouncements() (AnnouncementsPayload, error) {
	cacheDir, _ := resolveCacheDir()
	var hashFile, cacheFile string
	if cacheDir != "" {
		hashFile = filepath.Join(cacheDir, "announcement_hash.txt")
		cacheFile = filepath.Join(cacheDir, "announcements.json")
	}

	client := sharedAPIClient
	token := resolveUpdaterToken()

	if token == "" {
		log.Println("[Announcements] No GitHub token configured; using public Discussions endpoints.")
	} else {
		log.Printf("[Announcements] Token detected (length: %d). Querying GitHub Discussions...", len(token))
	}

	// 1. Primary Source (when token exists): GitHub GraphQL API (official GitHub Discussions API)
	if token != "" {
		if items, err := a.fetchGraphQLDiscussions(client, token); err == nil && len(items) > 0 {
			log.Printf("[Announcements] Loaded %d announcement(s) via GraphQL API.", len(items))
			return a.finalizeAnnouncements(items, cacheFile, hashFile), nil
		} else if err != nil {
			log.Printf("[Announcements] GraphQL fetch failed: %v", err)
		}
	}

	// 2. Relay-cached Atom feed (when configured), then public GitHub Atom feeds
	var atomURLs []string
	if relayURL := strings.TrimRight(GetEnvConfig("VINTA_STATS_URL"), "/"); relayURL != "" {
		atomURLs = append(atomURLs, relayURL+"/v1/announcements")
	}
	atomURLs = append(atomURLs,
		"https://github.com/kuraigu/Vinta/discussions/categories/announcements.atom",
		"https://github.com/kuraigu/Vinta/discussions.atom",
	)
	for _, discussionsURL := range atomURLs {
		reqDisc, err := http.NewRequest("GET", discussionsURL, nil)
		if err != nil {
			log.Printf("[Announcements] Failed to create Atom request for %s: %v", discussionsURL, err)
			continue
		}
		reqDisc.Header.Set("User-Agent", "Vinta-App")
		respDisc, err := client.Do(reqDisc)
		if err != nil {
			log.Printf("[Announcements] Atom fetch failed (%s): %v", discussionsURL, err)
			continue
		}
		feedBytes, readErr := io.ReadAll(respDisc.Body)
		_ = respDisc.Body.Close()
		if readErr != nil {
			log.Printf("[Announcements] Atom read failed (%s): %v", discussionsURL, readErr)
			continue
		}
		if respDisc.StatusCode != http.StatusOK {
			log.Printf("[Announcements] Atom feed (%s) returned HTTP %d", discussionsURL, respDisc.StatusCode)
			continue
		}
		if len(feedBytes) == 0 {
			continue
		}
		var feed atomFeed
		if err := xml.Unmarshal(feedBytes, &feed); err != nil {
			log.Printf("[Announcements] Atom XML parse failed (%s): %v", discussionsURL, err)
			continue
		}
		if len(feed.Entries) > 0 {
			items := a.parseAtomEntries(feed.Entries)
			if len(items) > 0 {
				log.Printf("[Announcements] Loaded %d announcement(s) via Atom feed (%s).", len(items), discussionsURL)
				return a.finalizeAnnouncements(items, cacheFile, hashFile), nil
			}
		}
	}

	// 4. Fallback: Load from offline disk cache or starter welcome announcement
	log.Println("[Announcements] All remote sources failed or returned 0 announcements. Using fallback.")
	return a.loadCachedAnnouncements(cacheFile, hashFile), nil
}

func (a *App) fetchGraphQLDiscussions(client *http.Client, token string) ([]AnnouncementItem, error) {
	query := `query {
		repository(owner: "kuraigu", name: "Vinta") {
			discussions(first: 20, orderBy: {field: CREATED_AT, direction: DESC}) {
				nodes {
					id
					number
					title
					body
					url
					publishedAt
					category {
						name
						slug
					}
					author {
						login
						avatarUrl
					}
				}
			}
		}
	}`

	payloadBytes, err := json.Marshal(map[string]string{"query": query})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", "https://api.github.com/graphql", bytes.NewReader(payloadBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Vinta-App")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var gqlResp graphQLDiscussionsResponse
	if err := json.Unmarshal(bodyBytes, &gqlResp); err != nil {
		return nil, err
	}
	if len(gqlResp.Errors) > 0 {
		return nil, fmt.Errorf("GraphQL error: %s", gqlResp.Errors[0].Message)
	}

	nodes := gqlResp.Data.Repository.Discussions.Nodes
	var allItems []AnnouncementItem
	var announcementItems []AnnouncementItem

	for _, n := range nodes {
		title := strings.TrimSpace(n.Title)
		if title == "" {
			continue
		}
		author := strings.TrimSpace(n.Author.Login)
		if author == "" {
			author = "kuraigu"
		}
		avatar := strings.TrimSpace(n.Author.AvatarURL)
		if avatar == "" {
			avatar = fmt.Sprintf("https://github.com/%s.png?size=64", author)
		}

		item := AnnouncementItem{
			ID:           n.ID,
			Title:        title,
			Body:         strings.TrimSpace(n.Body),
			URL:          n.URL,
			PublishedAt:  formatPublishedDate(n.Published),
			AuthorName:   author,
			AuthorAvatar: avatar,
			IsUnread:     false,
		}

		allItems = append(allItems, item)

		slug := strings.ToLower(strings.TrimSpace(n.Category.Slug))
		catName := strings.ToLower(strings.TrimSpace(n.Category.Name))
		if strings.Contains(slug, "announcement") || strings.Contains(catName, "announcement") {
			announcementItems = append(announcementItems, item)
		}
	}

	// Prefer discussions in the Announcements category; if posted in General/another category, still return them
	if len(announcementItems) > 0 {
		return announcementItems, nil
	}
	return allItems, nil
}

func (a *App) parseAtomEntries(entries []atomEntry) []AnnouncementItem {
	var items []AnnouncementItem
	for _, e := range entries {
		title := strings.TrimSpace(e.Title)
		if title == "" {
			continue
		}
		author := strings.TrimSpace(e.Author.Name)
		if author == "" {
			author = "kuraigu"
		}
		avatar := fmt.Sprintf("https://github.com/%s.png?size=64", author)
		cleanBody := cleanDiscussionContent(e.Content)

		published := e.Published
		if strings.TrimSpace(published) == "" {
			published = e.Updated
		}

		items = append(items, AnnouncementItem{
			ID:           e.ID,
			Title:        title,
			Body:         cleanBody,
			URL:          e.Link.Href,
			PublishedAt:  formatPublishedDate(published),
			AuthorName:   author,
			AuthorAvatar: avatar,
			IsUnread:     false,
		})
	}
	return items
}

// cleanDiscussionContent normalizes HTML from the Atom feed into clean Markdown, preserving images and links.
func cleanDiscussionContent(content string) string {
	if content == "" {
		return ""
	}

	// 1. Convert <img> tags to markdown image syntax: ![alt](src)
	imgRegex := regexp.MustCompile(`(?i)<img[^>]*src=["']([^"']+)["'][^>]*alt=["']([^"']*)["'][^>]*>`)
	content = imgRegex.ReplaceAllString(content, "![$2]($1)")

	imgFallbackRegex := regexp.MustCompile(`(?i)<img[^>]*src=["']([^"']+)["'][^>]*>`)
	content = imgFallbackRegex.ReplaceAllString(content, "![]($1)")

	// 2. Convert <a> tags to markdown link syntax: [text](href)
	linkRegex := regexp.MustCompile(`(?i)<a[^>]*href=["']([^"']+)["'][^>]*>(.*?)</a>`)
	content = linkRegex.ReplaceAllString(content, "[$2]($1)")

	// 3. Convert paragraphs & breaks to newlines
	brRegex := regexp.MustCompile(`(?i)<br\s*/?>`)
	content = brRegex.ReplaceAllString(content, "\n")

	pCloseRegex := regexp.MustCompile(`(?i)</p>`)
	content = pCloseRegex.ReplaceAllString(content, "\n\n")

	// 4. Convert basic styling tags
	bRegex := regexp.MustCompile(`(?i)<(?:strong|b)>(.*?)</(?:strong|b)>`)
	content = bRegex.ReplaceAllString(content, "**$1**")

	iRegex := regexp.MustCompile(`(?i)<(?:em|i)>(.*?)</(?:em|i)>`)
	content = iRegex.ReplaceAllString(content, "*$1*")

	liRegex := regexp.MustCompile(`(?i)<li[^>]*>(.*?)</li>`)
	content = liRegex.ReplaceAllString(content, "* $1\n")

	// 5. Strip any remaining unsupported/dangerous HTML tags
	otherTagsRegex := regexp.MustCompile(`</?[a-zA-Z][^>]*>`)
	content = otherTagsRegex.ReplaceAllString(content, "")

	// 6. Decode common HTML entities
	content = strings.ReplaceAll(content, "&amp;", "&")
	content = strings.ReplaceAll(content, "&lt;", "<")
	content = strings.ReplaceAll(content, "&gt;", ">")
	content = strings.ReplaceAll(content, "&quot;", "\"")
	content = strings.ReplaceAll(content, "&#39;", "'")
	content = strings.ReplaceAll(content, "&nbsp;", " ")

	return strings.TrimSpace(content)
}

func (a *App) finalizeAnnouncements(items []AnnouncementItem, cacheFile, hashFile string) AnnouncementsPayload {
	if len(items) == 0 {
		return AnnouncementsPayload{Items: []AnnouncementItem{}, HasUnread: false}
	}

	hasher := sha256.New()
	hasher.Write([]byte(items[0].ID + items[0].PublishedAt))
	currentHash := hex.EncodeToString(hasher.Sum(nil))

	var storedHash string
	if hashFile != "" {
		if data, err := os.ReadFile(hashFile); err == nil {
			storedHash = strings.TrimSpace(string(data))
		}
	}

	hasUnread := storedHash != currentHash
	if hasUnread && len(items) > 0 {
		items[0].IsUnread = true
	}

	if cacheFile != "" {
		if cacheBytes, err := json.Marshal(items); err == nil {
			_ = os.WriteFile(cacheFile, cacheBytes, 0600)
		}
	}

	return AnnouncementsPayload{
		Items:     items,
		HasUnread: hasUnread,
	}
}

// MarkAnnouncementsRead clears the unread announcement state by recording the active hash.
func (a *App) MarkAnnouncementsRead() error {
	cacheDir, err := resolveCacheDir()
	if err != nil {
		return err
	}

	cacheFile := filepath.Join(cacheDir, "announcements.json")
	data, err := os.ReadFile(cacheFile)
	if err != nil {
		return nil
	}

	var items []AnnouncementItem
	if err := json.Unmarshal(data, &items); err != nil || len(items) == 0 {
		return nil
	}

	hasher := sha256.New()
	hasher.Write([]byte(items[0].ID + items[0].PublishedAt))
	currentHash := hex.EncodeToString(hasher.Sum(nil))

	hashFile := filepath.Join(cacheDir, "announcement_hash.txt")
	return os.WriteFile(hashFile, []byte(currentHash), 0600)
}

func (a *App) loadCachedAnnouncements(cacheFile, hashFile string) AnnouncementsPayload {
	if cacheFile != "" {
		data, err := os.ReadFile(cacheFile)
		if err == nil {
			var items []AnnouncementItem
			if err := json.Unmarshal(data, &items); err == nil && len(items) > 0 {
				if strings.Contains(items[0].URL, "/releases/") || strings.HasPrefix(items[0].Title, "Release ") || items[0].ID == "welcome-announcement" {
					_ = os.Remove(cacheFile)
					if hashFile != "" {
						_ = os.Remove(hashFile)
					}
					return a.starterAnnouncement()
				}

				var storedHash string
				if hashFile != "" {
					if d, err := os.ReadFile(hashFile); err == nil {
						storedHash = strings.TrimSpace(string(d))
					}
				}
				hasUnread := false
				hasher := sha256.New()
				hasher.Write([]byte(items[0].ID + items[0].PublishedAt))
				cur := hex.EncodeToString(hasher.Sum(nil))
				hasUnread = storedHash != cur
				if hasUnread {
					items[0].IsUnread = true
				}
				return AnnouncementsPayload{
					Items:     items,
					HasUnread: hasUnread,
				}
			}
		}
	}

	return a.starterAnnouncement()
}

func (a *App) starterAnnouncement() AnnouncementsPayload {
	starterItem := AnnouncementItem{
		ID:           "welcome-announcement",
		Title:        "Welcome to Vinta!",
		Body:         "Thanks for installing Vinta. Official announcements, roadmap milestones, and community news will appear here once published.\n\nCheck out the documentation or join our GitHub Discussions to connect with the team.",
		URL:          "https://github.com/kuraigu/Vinta/discussions",
		PublishedAt:  time.Now().UTC().Format(time.RFC3339),
		AuthorName:   "kuraigu",
		AuthorAvatar: "https://github.com/kuraigu.png?size=64",
		IsUnread:     false,
	}
	return AnnouncementsPayload{
		Items:     []AnnouncementItem{starterItem},
		HasUnread: false,
	}
}

func formatPublishedDate(raw string) string {
	raw = strings.TrimSpace(raw)
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return t.UTC().Format(time.RFC3339)
	}
	return raw
}
