package backend

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestZip(t *testing.T, zipPath string, files map[string][]byte) {
	t.Helper()
	f, err := os.Create(zipPath)
	if err != nil {
		t.Fatalf("create zip: %v", err)
	}
	zw := zip.NewWriter(f)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			_ = zw.Close()
			_ = f.Close()
			t.Fatalf("zip create entry %q: %v", name, err)
		}
		if _, err := w.Write(content); err != nil {
			_ = zw.Close()
			_ = f.Close()
			t.Fatalf("zip write entry %q: %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		_ = f.Close()
		t.Fatalf("close zip writer: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close zip file: %v", err)
	}
}

func TestTranslateMechvibesKeycode(t *testing.T) {
	cases := []struct {
		in   int
		want int
		ok   bool
	}{
		{57, 0x39, true},    // Space
		{28, 0x1C, true},    // Enter
		{14, 0x0E, true},    // Backspace
		{1, 0x01, true},     // Esc
		{30, 0x1E, true},    // A
		{88, 0x58, true},    // F12
		{3612, 0x1C, true},  // Numpad Enter
		{57416, 0x48, true}, // Up Arrow
		{0, 0, false},
		{-5, 0, false},
		{99999, 0, false},
	}

	for _, tc := range cases {
		got, ok := translateMechvibesKeycode(tc.in)
		if ok != tc.ok || got != tc.want {
			t.Errorf("translateMechvibesKeycode(%d) = (%#x, %v), want (%#x, %v)", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

func TestParseMechvibesSingleAndMulti(t *testing.T) {
	t.Run("single-sprite", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "sound.wav"), []byte("RIFF"), 0644); err != nil {
			t.Fatal(err)
		}
		cfgJSON := `{
			"id": "nk-cream",
			"name": "NK Cream",
			"key_define_type": "single",
			"sound": "sound.wav",
			"defines": {
				"57": [100, 220],
				"28": [400, 180],
				"14": [700, 150],
				"30": [900, 120],
				"9999": [0, 100],
				"15": null
			}
		}`
		if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(cfgJSON), 0644); err != nil {
			t.Fatal(err)
		}

		pack, err := loadSoundpackFromDir(dir)
		if err != nil {
			t.Fatalf("loadSoundpackFromDir failed: %v", err)
		}
		if pack.Info.Format != "mechvibes" || pack.Info.Name != "NK Cream" {
			t.Fatalf("unexpected info: %+v", pack.Info)
		}

		foundSpace := false
		foundEnter := false
		foundBackspace := false
		foundDefault := false
		for _, c := range pack.Clips {
			if c.MakeCode == 0x39 && c.OffsetMs == 100 && c.DurationMs == 220 {
				foundSpace = true
			}
			if c.MakeCode == 0x1C && c.OffsetMs == 400 && c.DurationMs == 180 {
				foundEnter = true
			}
			if c.MakeCode == 0x0E && c.OffsetMs == 700 && c.DurationMs == 150 {
				foundBackspace = true
			}
			if c.MakeCode == -1 {
				foundDefault = true
			}
		}
		if !foundSpace || !foundEnter || !foundBackspace || !foundDefault {
			t.Fatalf("missing expected clips: space=%v enter=%v bs=%v default=%v (clips=%+v)",
				foundSpace, foundEnter, foundBackspace, foundDefault, pack.Clips)
		}
	})

	t.Run("multi-file", func(t *testing.T) {
		dir := t.TempDir()
		for _, name := range []string{"space.wav", "alpha.wav"} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte("RIFF"), 0644); err != nil {
				t.Fatal(err)
			}
		}
		cfgJSON := `{
			"id": "holy-panda",
			"name": "Holy Panda",
			"key_define_type": "multi",
			"defines": {
				"57": "space.wav",
				"30": "alpha.wav",
				"31": "../escape.wav"
			}
		}`
		if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte(cfgJSON), 0644); err != nil {
			t.Fatal(err)
		}

		pack, err := loadSoundpackFromDir(dir)
		if err != nil {
			t.Fatalf("loadSoundpackFromDir failed: %v", err)
		}
		if pack.Info.Format != "mechvibes" {
			t.Fatalf("expected mechvibes format, got %q", pack.Info.Format)
		}
		foundSpace := false
		for _, c := range pack.Clips {
			if c.MakeCode == 0x39 && strings.HasSuffix(c.WavPath, "space.wav") && c.DurationMs == 0 {
				foundSpace = true
			}
			if strings.Contains(c.WavPath, "escape.wav") {
				t.Fatalf("traversal path should have been rejected: %q", c.WavPath)
			}
		}
		if !foundSpace {
			t.Fatalf("expected space.wav clip, got %+v", pack.Clips)
		}
	})
}

func TestParseVintaManifest(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.wav", "space.wav", "up.wav"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("RIFF"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	manifestJSON := `{
		"schemaVersion": 1,
		"id": "custom-gateron",
		"name": "Gateron Oil King",
		"author": "Tester",
		"version": "1.2.0",
		"mode": "multi",
		"defines": {
			"space": "space.wav",
			"0x1E": "a.wav"
		},
		"keyUp": {
			"default": "up.wav"
		},
		"defaultPool": ["a.wav"]
	}`
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(manifestJSON), 0644); err != nil {
		t.Fatal(err)
	}

	pack, err := loadSoundpackFromDir(dir)
	if err != nil {
		t.Fatalf("loadSoundpackFromDir failed: %v", err)
	}
	if pack.Info.Format != "vinta" || pack.Info.Name != "Gateron Oil King" || pack.Info.Author != "Tester" {
		t.Fatalf("unexpected manifest info: %+v", pack.Info)
	}
	var hasSpace, hasKeyUp, hasDefault bool
	for _, c := range pack.Clips {
		if c.MakeCode == 0x39 && !c.IsKeyUp {
			hasSpace = true
		}
		if c.MakeCode == -1 && c.IsKeyUp && strings.HasSuffix(c.WavPath, "up.wav") {
			hasKeyUp = true
		}
		if c.MakeCode == -1 && !c.IsKeyUp && strings.HasSuffix(c.WavPath, "a.wav") {
			hasDefault = true
		}
	}
	if !hasSpace || !hasKeyUp || !hasDefault {
		t.Fatalf("missing clips: space=%v keyUp=%v default=%v (clips=%+v)", hasSpace, hasKeyUp, hasDefault, pack.Clips)
	}
}

func TestExtractSoundpackZipSecurity(t *testing.T) {
	t.Run("rejects zip-slip traversal", func(t *testing.T) {
		tmp := t.TempDir()
		zipPath := filepath.Join(tmp, "evil.vintasound")
		writeTestZip(t, zipPath, map[string][]byte{
			"../evil.wav":   []byte("RIFF"),
			"manifest.json": []byte(`{"id":"evil","name":"Evil","mode":"multi","defines":{}}`),
		})
		_, err := extractSoundpackZip(zipPath, filepath.Join(tmp, "soundpacks"))
		if err == nil || !strings.Contains(strings.ToLower(err.Error()), "traversal") {
			t.Fatalf("expected zip-slip traversal error, got: %v", err)
		}
	})

	t.Run("rejects disallowed extension", func(t *testing.T) {
		tmp := t.TempDir()
		zipPath := filepath.Join(tmp, "badext.zip")
		writeTestZip(t, zipPath, map[string][]byte{
			"manifest.json": []byte(`{"id":"bad","name":"Bad","mode":"multi","defines":{}}`),
			"payload.exe":   []byte("MZ"),
		})
		_, err := extractSoundpackZip(zipPath, filepath.Join(tmp, "soundpacks"))
		if err == nil || !strings.Contains(strings.ToLower(err.Error()), "disallowed") {
			t.Fatalf("expected disallowed extension error, got: %v", err)
		}
	})

	t.Run("extracts valid nested Mechvibes zip", func(t *testing.T) {
		tmp := t.TempDir()
		zipPath := filepath.Join(tmp, "cream.zip")
		writeTestZip(t, zipPath, map[string][]byte{
			"nk-cream/config.json": []byte(`{"id":"nk-cream","name":"NK Cream","key_define_type":"single","sound":"sound.wav","defines":{"57":[0,100]}}`),
			"nk-cream/sound.wav":   []byte("RIFF"),
		})
		root := filepath.Join(tmp, "soundpacks")
		packID, err := extractSoundpackZip(zipPath, root)
		if err != nil {
			t.Fatalf("unexpected extract error: %v", err)
		}
		if packID != "nk-cream" {
			t.Fatalf("expected packID nk-cream, got %q", packID)
		}
		if _, err := os.Stat(filepath.Join(root, "nk-cream", "config.json")); err != nil {
			t.Fatalf("expected extracted config.json: %v", err)
		}
		if _, err := os.Stat(filepath.Join(root, "nk-cream", "sound.wav")); err != nil {
			t.Fatalf("expected extracted sound.wav: %v", err)
		}
	})
}

func TestKbdRepeatFilter(t *testing.T) {
	var f kbdRepeatFilter

	// Initial keydown triggers.
	if !f.Process(0x1E, false, true) {
		t.Fatal("expected first keydown to trigger")
	}
	// Held keydown repeats must be suppressed.
	if f.Process(0x1E, false, true) {
		t.Fatal("expected repeated keydown to be suppressed")
	}
	if f.Process(0x1E, false, true) {
		t.Fatal("expected second repeated keydown to be suppressed")
	}
	// Different key triggers independently.
	if !f.Process(0x39, false, true) {
		t.Fatal("expected different keydown to trigger")
	}
	// Keyup triggers when keyUpEnabled is true.
	if !f.Process(0x1E, true, true) {
		t.Fatal("expected keyup to trigger when keyUpEnabled=true")
	}
	// Duplicate keyup does not re-trigger.
	if f.Process(0x1E, true, true) {
		t.Fatal("expected duplicate keyup to be ignored")
	}
	// Keydown triggers again after release.
	if !f.Process(0x1E, false, false) {
		t.Fatal("expected keydown after release to trigger")
	}
	// Keyup does not trigger when keyUpEnabled is false, but still clears held state.
	if f.Process(0x1E, true, false) {
		t.Fatal("expected keyup to be silent when keyUpEnabled=false")
	}
	if !f.Process(0x1E, false, false) {
		t.Fatal("expected keydown to trigger after silent keyup cleared held state")
	}
	// Reset clears held state.
	f.Reset()
	if !f.Process(0x1E, false, true) {
		t.Fatal("expected keydown to trigger after Reset")
	}
}
