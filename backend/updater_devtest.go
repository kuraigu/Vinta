//go:build devtest

package backend

import (
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// SimulateUpdateAvailable emits a simulated update payload for UI and lifecycle testing.
func (a *App) SimulateUpdateAvailable(version, notes string) error {
	if version == "" {
		version = "v0.4.0-alpha"
	}
	if notes == "" {
		notes = "## What's Changed\n* Added real-time download progress and pause/resume support ([#127](https://github.com/kuraigu/Vinta/pull/127))\n* Added in-app release notes viewer with categorized PR links\n* Enhanced installer with automatic installation path detection"
	}
	res := &UpdateCheckResult{
		Status:          "update-available",
		UpdateAvailable: true,
		CurrentVersion:  AppVersion,
		LatestVersion:   version,
		Release: ReleaseInfo{
			Version:      version,
			TagName:      version,
			Name:         "Release " + version,
			Body:         notes,
			PublishedAt:  time.Now().Format(time.RFC3339),
			HTMLURL:      "https://github.com/kuraigu/Vinta/releases/tag/" + version,
			InstallerURL: "https://mock.vinta.app/installer.exe",
			PortableURL:  "",
			ChecksumsURL: "https://mock.vinta.app/sha256sums.txt",
			IsPrerelease: true,
			IsPortable:   a.IsPortableMode(),
		},
		CheckedAt:    time.Now().Format("2006-01-02 15:04:05"),
		Message:      "Simulated update available for testing.",
		IsPortable:   a.IsPortableMode(),
		IsCustomRepo: true,
	}
	if app := application.Get(); app != nil {
		app.Event.Emit("update:available", res)
	}
	return nil
}

// SimulateDownloadCycle runs a simulated download progress ticker for offline test validation.
func (a *App) SimulateDownloadCycle(failChecksum bool) error {
	go func() {
		total := int64(62914560)
		step := int64(6291456)
		current := int64(0)

		for current < total {
			time.Sleep(250 * time.Millisecond)
			current += step
			if current > total {
				current = total
			}
			a.emitDownloadProgress("downloading", current, total, calcPercent(current, total), 2500000, "")
		}

		a.emitDownloadProgress("verifying", total, total, 100, 0, "")
		time.Sleep(500 * time.Millisecond)

		if failChecksum {
			a.emitDownloadProgress("error", total, total, 0, 0, "Simulated checksum mismatch.")
		} else {
			a.emitDownloadProgress("ready", total, total, 100, 0, "")
		}
	}()
	return nil
}
