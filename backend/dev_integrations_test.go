package backend

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestComputeStreakAndToday(t *testing.T) {
	days := []GitHubContributionDay{
		{Date: "2026-11-28", Count: 0},
		{Date: "2026-11-29", Count: 3},
		{Date: "2026-11-30", Count: 2},
		{Date: "2026-12-01", Count: 0},
		{Date: "2026-12-02", Count: 5},
	}

	streak, todayCount := computeStreakAndToday(days, "2026-12-01")
	if streak != 2 {
		t.Fatalf("expected streak 2 when today has 0 and trailing UTC day is ignored, got %d", streak)
	}
	if todayCount != 0 {
		t.Fatalf("expected todayCount 0, got %d", todayCount)
	}

	days[3].Count = 4
	streak, todayCount = computeStreakAndToday(days, "2026-12-01")
	if streak != 3 || todayCount != 4 {
		t.Fatalf("expected streak 3 and todayCount 4, got streak=%d today=%d", streak, todayCount)
	}
}

func TestFetchGitHubDashboardPaginationAndStaleFallback(t *testing.T) {
	tempDir := t.TempDir()
	origAppData := os.Getenv("APPDATA")
	_ = os.Setenv("APPDATA", tempDir)
	defer func() { _ = os.Setenv("APPDATA", origAppData) }()

	failMode := false
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if failMode {
			w.Header().Set("X-RateLimit-Remaining", "0")
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/graphql":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": map[string]any{
					"viewer": map[string]any{
						"contributionsCollection": map[string]any{
							"contributionCalendar": map[string]any{
								"totalContributions": 12,
								"weeks": []any{
									map[string]any{
										"contributionDays": []any{
											map[string]any{"date": "2026-11-30", "contributionCount": 2},
											map[string]any{"date": "2026-12-01", "contributionCount": 5},
										},
									},
								},
							},
						},
					},
				},
			})
		case "/notifications":
			w.Header().Set("X-OAuth-Scopes", "read:user, notifications, repo")
			if r.URL.Query().Get("page") == "2" {
				_ = json.NewEncoder(w).Encode([]any{
					map[string]any{
						"id":         "n2",
						"updated_at": "2026-12-01T00:00:00Z",
						"repository": map[string]any{"full_name": "kuraigu/Vinta", "html_url": "https://github.com/kuraigu/Vinta"},
						"subject":    map[string]any{"title": "Notif 2", "type": "Issue"},
					},
				})
				return
			}
			w.Header().Set("Link", `<`+srv.URL+`/notifications?per_page=50&page=2>; rel="next"`)
			_ = json.NewEncoder(w).Encode([]any{
				map[string]any{
					"id":         "n1",
					"updated_at": "2026-12-01T00:00:00Z",
					"repository": map[string]any{"full_name": "kuraigu/Vinta", "html_url": "https://github.com/kuraigu/Vinta"},
					"subject":    map[string]any{"title": "Notif 1", "type": "PullRequest"},
				},
			})
		case "/search/issues":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"total_count": 42,
				"items": []any{
					map[string]any{
						"id":             101,
						"title":          "Test PR",
						"html_url":       "https://github.com/kuraigu/Vinta/pull/101",
						"repository_url": "https://api.github.com/repos/kuraigu/Vinta",
						"updated_at":     "2026-12-01T00:00:00Z",
						"state":          "open",
					},
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	origGH := githubAPIBaseURL
	origGQL := githubGraphQLURL
	githubAPIBaseURL = srv.URL
	githubGraphQLURL = srv.URL + "/graphql"
	defer func() {
		githubAPIBaseURL = origGH
		githubGraphQLURL = origGQL
	}()

	app := &App{}
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.Local)
	dash, err := app.fetchGitHubDashboardForUser(context.Background(), "tok", "tester", "", true, now)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dash.CurrentStreak != 2 || dash.TodayCount != 5 {
		t.Fatalf("unexpected streak/today: %+v", dash)
	}
	if dash.UnreadCount != 2 {
		t.Fatalf("expected 2 paginated notifications, got %d", dash.UnreadCount)
	}
	if dash.OpenPRCount != 42 {
		t.Fatalf("expected OpenPRCount 42, got %d", dash.OpenPRCount)
	}
	if dash.IsStale {
		t.Fatalf("expected fresh dashboard, got stale")
	}

	// Simulate rate limit / offline and verify snapshot fallback preserves streak & counts.
	failMode = true
	staleDash, err := app.fetchGitHubDashboardForUser(context.Background(), "tok", "tester", "", true, now)
	if err != nil {
		t.Fatalf("unexpected error on stale fallback: %v", err)
	}
	if !staleDash.IsStale || staleDash.StaleReason != "rate_limited" {
		t.Fatalf("expected stale rate_limited dashboard, got isStale=%v reason=%q", staleDash.IsStale, staleDash.StaleReason)
	}
	if staleDash.CurrentStreak != 2 || staleDash.UnreadCount != 2 || staleDash.OpenPRCount != 42 {
		t.Fatalf("stale fallback lost metrics: %+v", staleDash)
	}
}

func TestGetAIUsageOverviewWithoutSubscription(t *testing.T) {
	tempDir := t.TempDir()
	origAppData := os.Getenv("APPDATA")
	_ = os.Setenv("APPDATA", tempDir)
	defer func() { _ = os.Setenv("APPDATA", origAppData) }()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/organizations/cost_report":
			if r.Header.Get("x-api-key") == "admin-key" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"data": []any{
						map[string]any{
							"results": []any{
								map[string]any{"amount": "1250"},
							},
						},
					},
				})
				return
			}
			w.WriteHeader(http.StatusForbidden)
		case "/v1/models":
			if r.Header.Get("x-api-key") == "std-key" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"data": []any{
						map[string]any{"id": "claude-sonnet-4-5"},
						map[string]any{"id": "claude-haiku-4-5"},
					},
				})
				return
			}
			w.WriteHeader(http.StatusUnauthorized)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	origAnthropic := anthropicAPIBaseURL
	origOpenAI := openaiAPIBaseURL
	anthropicAPIBaseURL = srv.URL
	openaiAPIBaseURL = srv.URL
	defer func() {
		anthropicAPIBaseURL = origAnthropic
		openaiAPIBaseURL = origOpenAI
	}()

	// Standard API key path (no Admin key / no Claude subscription)
	resStd := fetchAIUsageWithKeys("std-key", "", true)
	if resStd[0].Status != "Connected (2 models)" {
		t.Fatalf("expected 'Connected (2 models)', got %q", resStd[0].Status)
	}

	// Admin API key cost report path
	resAdmin := fetchAIUsageWithKeys("admin-key", "", true)
	if resAdmin[0].Status != "$12.50 this mo" {
		t.Fatalf("expected '$12.50 this mo', got %q", resAdmin[0].Status)
	}
}
