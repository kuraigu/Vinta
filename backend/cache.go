// Package backend provides caching utilities for remote images and application icons.
package backend

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const maxCachedIconBytes = 2 * 1024 * 1024

// Cache provides a local file caching mechanism for remote resources.
type Cache struct {
	cacheDir string
}

// NewCache initializes a new Cache instance and ensures the cache directory exists.
func NewCache() *Cache {
	cacheDir := filepath.Join(GetAppDataDir(), "cache")
	_ = os.MkdirAll(cacheDir, 0755)

	return &Cache{
		cacheDir: cacheDir,
	}
}

func downloadFile(url, targetPath string) error {
	if err := os.MkdirAll(filepath.Dir(targetPath), 0755); err != nil {
		return err
	}
	resp, err := sharedAPIClient.Get(url)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %d downloading %s", resp.StatusCode, url)
	}

	tmpPath := targetPath + ".tmp"
	out, err := os.Create(tmpPath)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, io.LimitReader(resp.Body, maxCachedIconBytes))
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(tmpPath)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmpPath)
		return closeErr
	}
	if err := os.Rename(tmpPath, targetPath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

// CacheIcons takes a list of URLs, downloads missing ones, and returns a map of URL to a local custom URI.
func (c *Cache) CacheIcons(urls []string) map[string]string {
	_ = os.MkdirAll(c.cacheDir, 0755)
	results := make(map[string]string)

	for _, u := range urls {
		u = strings.TrimSpace(u)
		if u == "" || !strings.HasPrefix(u, "http") {
			continue
		}

		// Generate a safe unique filename based on the URL hash
		hash := sha256.Sum256([]byte(u))
		hashStr := hex.EncodeToString(hash[:])

		ext := filepath.Ext(u)
		if ext == "" {
			ext = ".svg"
		} else {
			if idx := strings.Index(ext, "?"); idx != -1 {
				ext = ext[:idx]
			}
		}

		filename := hashStr + ext
		localPath := filepath.Join(c.cacheDir, filename)

		// Check if file exists, download if it doesn't
		if _, err := os.Stat(localPath); os.IsNotExist(err) {
			if err := downloadFile(u, localPath); err != nil {
				continue
			}
		}

		// Return a custom URL path for the Wails AssetsHandler to intercept
		results[u] = "/icon-cache/" + filename
	}

	return results
}

// ServeHTTP implements the http.Handler interface to serve cached files directly to the frontend.
func (c *Cache) ServeHTTP(res http.ResponseWriter, req *http.Request) {
	if strings.HasPrefix(req.URL.Path, "/icon-cache/") {
		_ = os.MkdirAll(c.cacheDir, 0755)
		// Strip the prefix to get the actual filename
		filename := strings.TrimPrefix(req.URL.Path, "/icon-cache/")
		fullPath := filepath.Join(c.cacheDir, filename)

		// http.ServeFile automatically handles reading, MIME types, and 404s if the file is missing
		http.ServeFile(res, req, fullPath)
		return
	}

	// If it is not an icon request, return 404 so Wails knows to handle it normally
	res.WriteHeader(http.StatusNotFound)
}
