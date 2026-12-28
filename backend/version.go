// Package backend provides versioning, application runtime metadata, and contributor parsing for Vinta.
package backend

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Build metadata variables injected during release compilation via -ldflags.
var (
	// AppVersion defines the runtime version string, dynamically injected during release.
	AppVersion = "0.1.0-dev"
	// GitCommit is injected at compile-time via -ldflags
	GitCommit = "dev"
	// BuildType indicates the release channel: "Official", "Preview", or "Development"
	BuildType = "Development"
	// BuildTime is injected at compile-time via -ldflags (format: "YY.MMDD" e.g., "26.0315")
	BuildTime = "Unknown"
	// UpdaterToken is injected at compile-time via -ldflags during release builds.
	UpdaterToken = ""
)

// AppInfo represents structured application build, authenticity, and runtime metadata.
type AppInfo struct {
	Name            string `json:"name"`
	Version         string `json:"version"`
	GitCommit       string `json:"gitCommit"`
	BuildType       string `json:"buildType"`
	BuildTime       string `json:"buildTime"`
	IsOfficialBuild bool   `json:"isOfficialBuild"`
	GoVersion       string `json:"goVersion"`
	Arch            string `json:"arch"`
	OS              string `json:"os"`
	WailsVersion    string `json:"wailsVersion"`
	RepoURL         string `json:"repoUrl"`
}

// Contributor represents a project contributor parsed dynamically from docs/CONTRIBUTORS.md.
type Contributor struct {
	Name   string `json:"name"`
	Handle string `json:"handle"`
	Role   string `json:"role"`
	Avatar string `json:"avatar"`
	URL    string `json:"url"`
}

// LegalDocs bundles the embedded privacy policy, terms of service, and license markdown.
type LegalDocs struct {
	Privacy string `json:"privacy"`
	Terms   string `json:"terms"`
	License string `json:"license"`
	RepoURL string `json:"repoUrl"`
}

var (
	cachedBuildTime        string
	embeddedContributorsMD string
	embeddedPrivacyMD      string
	embeddedTermsMD        string
	embeddedLicenseText    string
)

// SetEmbeddedContributors sets the fallback embedded contributors markdown data.
func SetEmbeddedContributors(data string) {
	embeddedContributorsMD = data
}

// SetEmbeddedLegalDocs sets the embedded privacy policy, terms of service, and license content.
func SetEmbeddedLegalDocs(privacy, terms, license string) {
	embeddedPrivacyMD = privacy
	embeddedTermsMD = terms
	embeddedLicenseText = license
}

const defaultRepoURL = "https://github.com/kuraigu/Vinta"

func readLegalDoc(embedded string, relativePath string) string {
	content := strings.TrimSpace(embedded)
	if content == "" {
		if data, err := os.ReadFile(relativePath); err == nil {
			content = strings.TrimSpace(string(data))
		}
	}
	return content
}

func resolveLegalMarkdownLinks(raw string) string {
	if raw == "" {
		return ""
	}
	replacements := []string{
		"](SECURITY.md)", "](" + defaultRepoURL + "/blob/main/SECURITY.md)",
		"](LICENSE)", "](" + defaultRepoURL + "/blob/main/LICENSE)",
		"](PRIVACY.md)", "](" + defaultRepoURL + "/blob/main/PRIVACY.md)",
		"](TERMS.md)", "](" + defaultRepoURL + "/blob/main/TERMS.md)",
	}
	return strings.NewReplacer(replacements...).Replace(raw)
}

// GetLegalDocs returns the embedded PRIVACY.md, TERMS.md, and LICENSE documents for display in Settings.
func (a *App) GetLegalDocs() LegalDocs {
	return LegalDocs{
		Privacy: resolveLegalMarkdownLinks(readLegalDoc(embeddedPrivacyMD, "PRIVACY.md")),
		Terms:   resolveLegalMarkdownLinks(readLegalDoc(embeddedTermsMD, "TERMS.md")),
		License: readLegalDoc(embeddedLicenseText, "LICENSE"),
		RepoURL: defaultRepoURL,
	}
}

func initBuildMetadata() {
	if BuildTime != "" && BuildTime != "Unknown" {
		cachedBuildTime = BuildTime
		return
	}
	appData := os.Getenv("APPDATA")
	if appData != "" {
		seqFile := filepath.Join(appData, "FreeMatrix Studios", "Vinta", "build_seq")
		count := 1
		if data, err := os.ReadFile(seqFile); err == nil {
			trimmed := strings.TrimSpace(string(data))
			if num, err := strconv.Atoi(trimmed); err == nil && num > 0 {
				count = num
			}
		}
		year2 := time.Now().Format("06")
		cachedBuildTime = fmt.Sprintf("%s.%d", year2, count)
		return
	}
	cachedBuildTime = fmt.Sprintf("%s.1", time.Now().Format("06"))
}

func getBuildTime() string {
	if cachedBuildTime == "" {
		initBuildMetadata()
	}
	return cachedBuildTime
}

// GetAppInfo returns application versioning, build verification, and system details.
func (a *App) GetAppInfo() AppInfo {
	isOfficial := BuildType == "Official" || BuildType == "Release"
	return AppInfo{
		Name:            "Vinta",
		Version:         EffectiveAppVersion(),
		GitCommit:       GitCommit,
		BuildType:       BuildType,
		BuildTime:       getBuildTime(),
		IsOfficialBuild: isOfficial,
		GoVersion:       runtime.Version(),
		Arch:            runtime.GOARCH,
		OS:              runtime.GOOS,
		WailsVersion:    "v2.13.0",
		RepoURL:         defaultRepoURL,
	}
}

// GetContributors dynamically parses the baked-in CONTRIBUTORS.md to render the contributor list.
func (a *App) GetContributors() []Contributor {
	var contributors []Contributor
	seenMap := make(map[string]bool)

	// 1. Primary: Use baked-in embedded CONTRIBUTORS.md as the tamper-proof source of truth
	content := embeddedContributorsMD

	// 2. Dev Fallback: If running in raw unit test environments without main.go embedding
	if content == "" {
		possiblePaths := []string{
			filepath.Join(".", "docs", "CONTRIBUTORS.md"),
			filepath.Join("..", "docs", "CONTRIBUTORS.md"),
		}
		for _, p := range possiblePaths {
			if b, err := os.ReadFile(p); err == nil && len(b) > 0 {
				content = string(b)
				break
			}
		}
	}

	if content != "" {
		// Parse All-Contributors HTML table cells, supporting both linked GitHub profiles and plain entries.
		tdRegex := regexp.MustCompile(`(?s)<td[^>]*>(.*?)</td>`)
		hrefRegex := regexp.MustCompile(`<a[ \t]+href="([^"]+)"`)
		imgRegex := regexp.MustCompile(`<img[ \t]+src="([^"]+)"`)
		nameRegex := regexp.MustCompile(`<sub><b>([^<]+)</b></sub>`)
		roleRegex := regexp.MustCompile(`(?s)(?:</a>|</sub>)\s*(?:<br\s*/?>)?\s*(.*?)\s*$`)

		for _, tdMatch := range tdRegex.FindAllStringSubmatch(content, -1) {
			if len(tdMatch) < 2 {
				continue
			}
			cell := tdMatch[1]
			nameMatch := nameRegex.FindStringSubmatch(cell)
			if len(nameMatch) < 2 {
				continue
			}
			name := strings.TrimSpace(nameMatch[1])

			url := ""
			handle := ""
			if hrefMatch := hrefRegex.FindStringSubmatch(cell); len(hrefMatch) >= 2 {
				url = strings.TrimSpace(hrefMatch[1])
				handle = strings.TrimPrefix(filepath.Base(url), "@")
			}

			avatar := ""
			if imgMatch := imgRegex.FindStringSubmatch(cell); len(imgMatch) >= 2 {
				avatar = strings.TrimSpace(imgMatch[1])
			}

			rawRole := ""
			if roleMatch := roleRegex.FindStringSubmatch(cell); len(roleMatch) >= 2 {
				rawRole = strings.TrimSpace(roleMatch[1])
			}
			cleanRole := getHighestRole(rawRole)

			if len(name) > 60 {
				name = name[:57] + "..."
			}
			if len(handle) > 30 {
				handle = handle[:27] + "..."
			}
			if len(cleanRole) > 40 {
				cleanRole = cleanRole[:37] + "..."
			}

			dedupeKey := strings.ToLower(name + "|" + handle)
			if !seenMap[dedupeKey] {
				seenMap[dedupeKey] = true
				contributors = append(contributors, Contributor{
					Name:   name,
					Handle: handle,
					Role:   cleanRole,
					Avatar: avatar,
					URL:    url,
				})
			}
		}
	}

	return contributors
}

// getHighestRole selects the highest priority single role according to the hierarchy:
// Founder > Maintainer > Contributor > Tester
func getHighestRole(rawRole string) string {
	stripHTML := regexp.MustCompile(`<[^>]*>`)
	cleaned := stripHTML.ReplaceAllString(rawRole, "")
	cleaned = strings.TrimSpace(cleaned)
	if cleaned == "" {
		return "Contributor"
	}

	roleRank := map[string]int{
		"founder":     100,
		"maintainer":  80,
		"contributor": 50,
		"code":        50,
		"doc":         50,
		"design":      50,
		"review":      50,
		"tester":      20,
	}

	displayNames := map[string]string{
		"founder":     "Founder",
		"maintainer":  "Maintainer",
		"contributor": "Contributor",
		"code":        "Contributor",
		"doc":         "Contributor",
		"design":      "Contributor",
		"review":      "Contributor",
		"tester":      "Tester",
	}

	roles := strings.Split(cleaned, ",")
	highestRank := -1
	highestRole := ""

	for _, r := range roles {
		r = strings.TrimSpace(strings.ToLower(r))
		if r == "" {
			continue
		}
		rank, exists := roleRank[r]
		if !exists {
			rank = 30 // fallback rank for unknown custom roles
		}
		if rank > highestRank {
			highestRank = rank
			if disp, ok := displayNames[r]; ok {
				highestRole = disp
			} else {
				highestRole = strings.ToUpper(r[:1]) + r[1:]
			}
		}
	}

	if highestRole == "" {
		return "Contributor"
	}
	return highestRole
}
