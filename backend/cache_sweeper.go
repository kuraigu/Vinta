// Package backend provides periodic disk cache pruning for long-running sessions.
package backend

import (
	"os"
	"path/filepath"
	"sort"
	"time"
)

type cacheDirPolicy struct {
	relPath  string
	maxAge   time.Duration
	maxBytes int64
}

var diskCachePolicies = []cacheDirPolicy{
	{relPath: filepath.Join("cache", "icons"), maxAge: 30 * 24 * time.Hour, maxBytes: 25 * 1024 * 1024},
	{relPath: filepath.Join("cache", "api"), maxAge: 7 * 24 * time.Hour, maxBytes: 10 * 1024 * 1024},
	{relPath: "lyrics", maxAge: 90 * 24 * time.Hour, maxBytes: 20 * 1024 * 1024},
	{relPath: filepath.Join("cache", "widgets"), maxAge: 30 * 24 * time.Hour, maxBytes: 15 * 1024 * 1024},
	{relPath: "clipboard", maxAge: 60 * 24 * time.Hour, maxBytes: 150 * 1024 * 1024},
}

type cachedFileInfo struct {
	path    string
	size    int64
	modTime time.Time
}

func sweepCacheDir(dir string, maxAge time.Duration, maxBytes int64, now time.Time) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}

	cutoff := now.Add(-maxAge)
	kept := make([]cachedFileInfo, 0, len(entries))
	var totalBytes int64

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		fullPath := filepath.Join(dir, entry.Name())
		if info.ModTime().Before(cutoff) {
			_ = os.Remove(fullPath)
			continue
		}
		size := info.Size()
		totalBytes += size
		kept = append(kept, cachedFileInfo{
			path:    fullPath,
			size:    size,
			modTime: info.ModTime(),
		})
	}

	if totalBytes <= maxBytes {
		return
	}

	sort.Slice(kept, func(i, j int) bool {
		return kept[i].modTime.Before(kept[j].modTime)
	})
	for _, f := range kept {
		if totalBytes <= maxBytes {
			break
		}
		if err := os.Remove(f.path); err == nil {
			totalBytes -= f.size
		}
	}
}

func sweepDiskCaches() {
	root := GetAppDataDir()
	now := time.Now()
	for _, policy := range diskCachePolicies {
		sweepCacheDir(filepath.Join(root, policy.relPath), policy.maxAge, policy.maxBytes, now)
	}
}

func (a *App) startDiskCacheSweeper() {
	time.AfterFunc(60*time.Second, func() {
		ctx := a.lifecycleContext()
		if ctx.Err() != nil {
			return
		}
		sweepDiskCaches()
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				sweepDiskCaches()
			}
		}
	})
}
