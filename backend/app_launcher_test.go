package backend

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func resetLauncherCacheForTest() {
	launcherFetchMu.Lock()
	defer launcherFetchMu.Unlock()
	launcherCacheMu.Lock()
	launcherCache = nil
	launcherLastScanTime = time.Time{}
	launcherRefreshInFly = false
	launcherCacheMu.Unlock()
}

func waitForLauncherRefreshIdle(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		launcherCacheMu.Lock()
		inFly := launcherRefreshInFly
		launcherCacheMu.Unlock()
		if !inFly {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("timed out waiting for background desktop apps refresh to finish")
}

func TestDesktopAppsCacheRoundTrip(t *testing.T) {
	cachePath := filepath.Join(t.TempDir(), desktopAppsCacheFile)
	want := []WindowsAppItem{
		{
			ID:        "lnk:code",
			Name:      "Visual Studio Code",
			Target:    `C:\Users\Public\Code.lnk`,
			AppID:     "",
			SourceApp: "Visual Studio Code",
			Kind:      "shortcut",
		},
		{
			ID:        "uwp:Microsoft.WindowsTerminal_8wekyb3d8bbwe!App",
			Name:      "Windows Terminal",
			Target:    `shell:AppsFolder\Microsoft.WindowsTerminal_8wekyb3d8bbwe!App`,
			AppID:     "Microsoft.WindowsTerminal_8wekyb3d8bbwe!App",
			SourceApp: "Windows Terminal",
			Kind:      "uwp",
		},
	}

	if err := saveDesktopAppsCache(cachePath, want); err != nil {
		t.Fatalf("saveDesktopAppsCache failed: %v", err)
	}

	got, err := loadDesktopAppsCache(cachePath)
	if err != nil {
		t.Fatalf("loadDesktopAppsCache failed: %v", err)
	}
	if !windowsAppCatalogEqual(got, want) {
		t.Fatalf("round-trip mismatch:\ngot:  %+v\nwant: %+v", got, want)
	}
}

func TestDesktopAppsCacheRejectsInvalidData(t *testing.T) {
	dir := t.TempDir()

	corruptPath := filepath.Join(dir, "corrupt.json")
	if err := os.WriteFile(corruptPath, []byte("{not-json"), 0644); err != nil {
		t.Fatalf("write corrupt file: %v", err)
	}
	if _, err := loadDesktopAppsCache(corruptPath); err == nil {
		t.Fatal("expected error for corrupt JSON cache")
	}

	wrongVersionPath := filepath.Join(dir, "wrong_version.json")
	if err := os.WriteFile(wrongVersionPath, []byte(`{"version":999,"items":[{"id":"lnk:a","name":"A"}]}`), 0644); err != nil {
		t.Fatalf("write wrong version file: %v", err)
	}
	if _, err := loadDesktopAppsCache(wrongVersionPath); err == nil {
		t.Fatal("expected error for mismatched cache version")
	}

	emptyPath := filepath.Join(dir, "empty.json")
	if err := os.WriteFile(emptyPath, []byte(`{"version":1,"items":[]}`), 0644); err != nil {
		t.Fatalf("write empty file: %v", err)
	}
	if _, err := loadDesktopAppsCache(emptyPath); err == nil {
		t.Fatal("expected error for empty cache")
	}
}

func TestWindowsAppCatalogEqual(t *testing.T) {
	base := []WindowsAppItem{
		{ID: "lnk:alpha", Name: "Alpha", Target: "a.lnk", SourceApp: "Alpha", Kind: "shortcut"},
		{ID: "uwp:beta!App", Name: "Beta", Target: `shell:AppsFolder\beta!App`, AppID: "beta!App", SourceApp: "Beta", Kind: "uwp"},
	}
	same := cloneWindowsAppItems(base)
	if !windowsAppCatalogEqual(base, same) {
		t.Fatal("expected identical catalogs to be equal")
	}

	added := append(cloneWindowsAppItems(base), WindowsAppItem{ID: "lnk:gamma", Name: "Gamma"})
	if windowsAppCatalogEqual(base, added) {
		t.Fatal("expected catalogs with different lengths to differ")
	}

	changedField := cloneWindowsAppItems(base)
	changedField[1].Target = `shell:AppsFolder\beta-v2!App`
	if windowsAppCatalogEqual(base, changedField) {
		t.Fatal("expected catalogs with modified field to differ")
	}

	reordered := []WindowsAppItem{base[1], base[0]}
	if windowsAppCatalogEqual(base, reordered) {
		t.Fatal("expected reordered catalogs to differ")
	}
}

func TestGetInstalledWindowsAppsColdCacheAndSingleflightRefresh(t *testing.T) {
	resetLauncherCacheForTest()
	defer resetLauncherCacheForTest()

	cachePath := filepath.Join(t.TempDir(), desktopAppsCacheFile)
	cachedApps := []WindowsAppItem{
		{ID: "lnk:notepad", Name: "Notepad", Target: "notepad.lnk", SourceApp: "Notepad", Kind: "shortcut"},
	}
	freshApps := []WindowsAppItem{
		{ID: "lnk:notepad", Name: "Notepad", Target: "notepad.lnk", SourceApp: "Notepad", Kind: "shortcut"},
		{ID: "uwp:calc!App", Name: "Calculator", Target: `shell:AppsFolder\calc!App`, AppID: "calc!App", SourceApp: "Calculator", Kind: "uwp"},
	}
	if err := saveDesktopAppsCache(cachePath, cachedApps); err != nil {
		t.Fatalf("seed disk cache: %v", err)
	}

	app := &App{}
	scanStarted := make(chan struct{})
	releaseScan := make(chan struct{})
	var scanCalls atomic.Int32
	emittedCh := make(chan []WindowsAppItem, 2)

	scanFn := func(_ context.Context) []WindowsAppItem {
		if scanCalls.Add(1) == 1 {
			close(scanStarted)
		}
		<-releaseScan
		return cloneWindowsAppItems(freshApps)
	}
	emitFn := func(items []WindowsAppItem) {
		emittedCh <- items
	}

	start := time.Now()
	got, err := app.getInstalledWindowsAppsWith(false, cachePath, scanFn, emitFn)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("getInstalledWindowsAppsWith failed: %v", err)
	}
	if !windowsAppCatalogEqual(got, cachedApps) {
		t.Fatalf("expected immediate cached apps, got %+v", got)
	}
	if elapsed > 200*time.Millisecond {
		t.Fatalf("cold cache read took too long: %v", elapsed)
	}

	select {
	case <-scanStarted:
	case <-time.After(time.Second):
		t.Fatal("expected background refresh scan to start")
	}

	// Concurrent calls while background refresh is in flight must be singleflighted.
	var wg sync.WaitGroup
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			items, callErr := app.getInstalledWindowsAppsWith(false, cachePath, scanFn, emitFn)
			if callErr != nil || !windowsAppCatalogEqual(items, cachedApps) {
				t.Errorf("concurrent cold call returned unexpected result: %v, %+v", callErr, items)
			}
		}()
	}
	wg.Wait()

	close(releaseScan)

	select {
	case emitted := <-emittedCh:
		if !windowsAppCatalogEqual(emitted, freshApps) {
			t.Fatalf("emitted payload mismatch: %+v", emitted)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("expected desktop-apps-updated emission after catalog diff")
	}
	waitForLauncherRefreshIdle(t)

	if gotCalls := scanCalls.Load(); gotCalls != 1 {
		t.Fatalf("expected singleflight scan count 1, got %d", gotCalls)
	}

	persisted, err := loadDesktopAppsCache(cachePath)
	if err != nil {
		t.Fatalf("reload persisted cache: %v", err)
	}
	if !windowsAppCatalogEqual(persisted, freshApps) {
		t.Fatalf("expected disk cache updated to fresh apps, got %+v", persisted)
	}
}

func TestGetInstalledWindowsAppsSkipsEmitWhenUnchangedAndSupportsForceRefresh(t *testing.T) {
	resetLauncherCacheForTest()
	defer resetLauncherCacheForTest()

	cachePath := filepath.Join(t.TempDir(), desktopAppsCacheFile)
	initial := []WindowsAppItem{
		{ID: "lnk:terminal", Name: "Terminal", Target: "terminal.lnk", SourceApp: "Terminal", Kind: "shortcut"},
	}
	if err := saveDesktopAppsCache(cachePath, initial); err != nil {
		t.Fatalf("seed disk cache: %v", err)
	}

	app := &App{}
	var emitCount atomic.Int32
	emitFn := func(_ []WindowsAppItem) {
		emitCount.Add(1)
	}

	got, err := app.getInstalledWindowsAppsWith(false, cachePath, func(_ context.Context) []WindowsAppItem {
		return cloneWindowsAppItems(initial)
	}, emitFn)
	if err != nil {
		t.Fatalf("getInstalledWindowsAppsWith failed: %v", err)
	}
	if !windowsAppCatalogEqual(got, initial) {
		t.Fatalf("unexpected initial result: %+v", got)
	}

	waitForLauncherRefreshIdle(t)
	if emitCount.Load() != 0 {
		t.Fatalf("expected 0 emissions when catalog is unchanged, got %d", emitCount.Load())
	}

	forced := []WindowsAppItem{
		{ID: "lnk:terminal", Name: "Terminal", Target: "terminal.lnk", SourceApp: "Terminal", Kind: "shortcut"},
		{ID: "lnk:zed", Name: "Zed", Target: "zed.lnk", SourceApp: "Zed", Kind: "shortcut"},
	}
	gotForced, err := app.getInstalledWindowsAppsWith(true, cachePath, func(_ context.Context) []WindowsAppItem {
		return cloneWindowsAppItems(forced)
	}, emitFn)
	if err != nil {
		t.Fatalf("force refresh failed: %v", err)
	}
	if !windowsAppCatalogEqual(gotForced, forced) {
		t.Fatalf("force refresh did not return fresh scan: %+v", gotForced)
	}

	persisted, err := loadDesktopAppsCache(cachePath)
	if err != nil {
		t.Fatalf("load cache after force refresh: %v", err)
	}
	if !windowsAppCatalogEqual(persisted, forced) {
		t.Fatalf("disk cache not updated by force refresh: %+v", persisted)
	}
}

func TestPrewarmDesktopAppsCacheHydratesMemoryImmediately(t *testing.T) {
	resetLauncherCacheForTest()
	defer resetLauncherCacheForTest()

	cachePath := filepath.Join(t.TempDir(), desktopAppsCacheFile)
	cached := []WindowsAppItem{
		{ID: "lnk:code", Name: "VS Code", Target: "code.lnk", SourceApp: "VS Code", Kind: "shortcut"},
	}
	if err := saveDesktopAppsCache(cachePath, cached); err != nil {
		t.Fatalf("seed disk cache: %v", err)
	}

	scanStarted := make(chan struct{})
	releaseScan := make(chan struct{})
	app := &App{}
	app.prewarmDesktopAppsCacheWith(cachePath, func(_ context.Context) []WindowsAppItem {
		close(scanStarted)
		<-releaseScan
		return cloneWindowsAppItems(cached)
	}, nil)

	select {
	case <-scanStarted:
	case <-time.After(time.Second):
		t.Fatal("expected prewarm background refresh to start")
	}

	// Memory cache should already be hydrated from disk while the background scan is still running.
	got, err := app.getInstalledWindowsAppsWith(false, cachePath, func(_ context.Context) []WindowsAppItem {
		t.Fatal("unexpected duplicate scan during prewarm")
		return nil
	}, nil)
	if err != nil {
		t.Fatalf("getInstalledWindowsAppsWith failed: %v", err)
	}
	if !windowsAppCatalogEqual(got, cached) {
		t.Fatalf("expected prewarmed cached apps, got %+v", got)
	}

	close(releaseScan)
	waitForLauncherRefreshIdle(t)
}
