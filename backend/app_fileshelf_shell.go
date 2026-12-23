// Package backend provides Windows Explorer context menu registration and launch argument queueing for the File Shelf.
package backend

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/sys/windows/registry"
)

const (
	explorerShelfFileKeyPath = `Software\Classes\*\shell\VintaFileShelf`
	explorerShelfDirKeyPath  = `Software\Classes\Directory\shell\VintaFileShelf`
	explorerShelfMenuLabel   = "Add to Vinta File Shelf"
)

var (
	pendingShelfMu    sync.Mutex
	pendingShelfPaths []string
)

// GetFileShelfExplorerMenuEnabled reports whether the per-user "Add to Vinta File Shelf"
// Explorer context menu entry is registered for files and directories.
func (a *App) GetFileShelfExplorerMenuEnabled() bool {
	return isExplorerShelfMenuKeyPresent(explorerShelfFileKeyPath) &&
		isExplorerShelfMenuKeyPresent(explorerShelfDirKeyPath)
}

func isExplorerShelfMenuKeyPresent(keyPath string) bool {
	key, err := registry.OpenKey(
		registry.CURRENT_USER,
		keyPath+`\command`,
		registry.QUERY_VALUE,
	)
	if err != nil {
		return false
	}
	defer func() { _ = key.Close() }()

	val, _, err := key.GetStringValue("")
	return err == nil && strings.TrimSpace(val) != ""
}

// SetFileShelfExplorerMenuEnabled registers or removes the per-user "Add to Vinta File Shelf"
// Explorer context menu entry under HKCU\Software\Classes (no administrator privileges required).
func (a *App) SetFileShelfExplorerMenuEnabled(enabled bool) error {
	if isTestModeSync() {
		return nil
	}

	if !enabled {
		var firstErr error
		for _, keyPath := range []string{explorerShelfFileKeyPath, explorerShelfDirKeyPath} {
			if err := deleteExplorerShelfMenuKey(keyPath); err != nil && firstErr == nil {
				firstErr = err
			}
		}
		return firstErr
	}

	exePath, err := resolveExecutablePath()
	if err != nil {
		return err
	}
	iconVal := fmt.Sprintf(`"%s",0`, exePath)
	cmdVal := fmt.Sprintf(`"%s" --add-to-shelf "%%1"`, exePath)

	for _, keyPath := range []string{explorerShelfFileKeyPath, explorerShelfDirKeyPath} {
		if err := writeExplorerShelfMenuKey(keyPath, explorerShelfMenuLabel, iconVal, cmdVal); err != nil {
			return err
		}
	}
	return nil
}

func writeExplorerShelfMenuKey(keyPath, label, iconVal, cmdVal string) error {
	key, _, err := registry.CreateKey(
		registry.CURRENT_USER,
		keyPath,
		registry.SET_VALUE,
	)
	if err != nil {
		return err
	}
	if err := key.SetStringValue("", label); err != nil {
		_ = key.Close()
		return err
	}
	if err := key.SetStringValue("Icon", iconVal); err != nil {
		_ = key.Close()
		return err
	}
	if err := key.Close(); err != nil {
		return err
	}

	cmdKey, _, err := registry.CreateKey(
		registry.CURRENT_USER,
		keyPath+`\command`,
		registry.SET_VALUE,
	)
	if err != nil {
		return err
	}
	err = cmdKey.SetStringValue("", cmdVal)
	_ = cmdKey.Close()
	return err
}

func deleteExplorerShelfMenuKey(keyPath string) error {
	if err := registry.DeleteKey(registry.CURRENT_USER, keyPath+`\command`); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	if err := registry.DeleteKey(registry.CURRENT_USER, keyPath); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	return nil
}

// ParseAddToShelfArgs extracts existing, deduplicated file and directory paths passed via --add-to-shelf.
func ParseAddToShelfArgs(args []string) []string {
	if len(args) == 0 {
		return nil
	}

	seen := make(map[string]struct{})
	var paths []string
	addIfValid := func(raw string) {
		trimmed := strings.TrimSpace(strings.Trim(raw, `"`))
		if trimmed == "" {
			return
		}
		clean := filepath.Clean(trimmed)
		key := strings.ToLower(clean)
		if _, dup := seen[key]; dup {
			return
		}
		if _, err := os.Stat(clean); err != nil {
			return
		}
		seen[key] = struct{}{}
		paths = append(paths, clean)
	}

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--add-to-shelf" && i+1 < len(args) {
			addIfValid(args[i+1])
			i++
			continue
		}
		if strings.HasPrefix(arg, "--add-to-shelf=") {
			addIfValid(strings.TrimPrefix(arg, "--add-to-shelf="))
		}
	}
	return paths
}

// QueuePendingShelfPaths buffers --add-to-shelf paths received before the frontend finishes initializing.
func (a *App) QueuePendingShelfPaths(paths []string) {
	if len(paths) == 0 {
		return
	}
	pendingShelfMu.Lock()
	defer pendingShelfMu.Unlock()

	seen := make(map[string]struct{}, len(pendingShelfPaths))
	for _, existing := range pendingShelfPaths {
		seen[strings.ToLower(existing)] = struct{}{}
	}
	for _, p := range paths {
		clean := filepath.Clean(strings.TrimSpace(p))
		if clean == "" {
			continue
		}
		key := strings.ToLower(clean)
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		pendingShelfPaths = append(pendingShelfPaths, clean)
	}
}

// ConsumePendingShelfPaths drains and returns any queued --add-to-shelf paths from startup.
func (a *App) ConsumePendingShelfPaths() []string {
	pendingShelfMu.Lock()
	defer pendingShelfMu.Unlock()

	if len(pendingShelfPaths) == 0 {
		return nil
	}
	out := make([]string, len(pendingShelfPaths))
	copy(out, pendingShelfPaths)
	pendingShelfPaths = nil
	return out
}
