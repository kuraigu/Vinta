// Package backend provides mechanical keyboard soundpack management, import, and Wails RPCs.
package backend

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"Vinta/backend/services"
)

const (
	defaultKeyboardSoundpackID = "builtin-thock"
	maxSoundpackUnpackedBytes  = 20 * 1024 * 1024
)

var soundpackIDSanitizer = regexp.MustCompile(`[^a-z0-9-_]+`)

var allowedSoundpackExts = map[string]bool{
	".json": true,
	".wav":  true,
}

// KeyboardSoundConfig holds user settings for mechanical keyboard sounds.
type KeyboardSoundConfig struct {
	Enabled         bool   `json:"enabled"`
	PackID          string `json:"packId"`
	Volume          int    `json:"volume"`
	PitchVariance   int    `json:"pitchVariance"`
	KeyUpEnabled    bool   `json:"keyUpEnabled"`
	PauseInGameMode bool   `json:"pauseInGameMode"`
}

// KeyboardSoundpackInfo describes a built-in or custom soundpack available to the frontend.
type KeyboardSoundpackInfo struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Author    string `json:"author"`
	Version   string `json:"version"`
	IsBuiltIn bool   `json:"isBuiltIn"`
	Format    string `json:"format"`
}

type builtInSoundpackDef struct {
	info      KeyboardSoundpackInfo
	profileID int
}

var builtInSoundpacks = []builtInSoundpackDef{
	{
		info: KeyboardSoundpackInfo{
			ID:        "builtin-thock",
			Name:      "Deep Thock",
			Author:    "Vinta",
			Version:   "1.0",
			IsBuiltIn: true,
			Format:    "builtin",
		},
		profileID: 0,
	},
	{
		info: KeyboardSoundpackInfo{
			ID:        "builtin-tactile",
			Name:      "Crisp Tactile",
			Author:    "Vinta",
			Version:   "1.0",
			IsBuiltIn: true,
			Format:    "builtin",
		},
		profileID: 1,
	},
	{
		info: KeyboardSoundpackInfo{
			ID:        "builtin-clicky",
			Name:      "Clicky Switch",
			Author:    "Vinta",
			Version:   "1.0",
			IsBuiltIn: true,
			Format:    "builtin",
		},
		profileID: 2,
	},
	{
		info: KeyboardSoundpackInfo{
			ID:        "builtin-typewriter",
			Name:      "Vintage Typewriter",
			Author:    "Vinta",
			Version:   "1.0",
			IsBuiltIn: true,
			Format:    "builtin",
		},
		profileID: 3,
	},
}

// kbdRepeatFilter tracks held scancodes to suppress OS key-repeat events.
type kbdRepeatFilter struct {
	held [256]bool
}

// Process evaluates a raw key transition and returns true if a sound should play.
func (f *kbdRepeatFilter) Process(makeCode int, isKeyUp bool, keyUpEnabled bool) bool {
	if makeCode < 0 || makeCode >= len(f.held) {
		return false
	}
	if !isKeyUp {
		if f.held[makeCode] {
			return false
		}
		f.held[makeCode] = true
		return true
	}
	wasHeld := f.held[makeCode]
	f.held[makeCode] = false
	return keyUpEnabled && wasHeld
}

// Reset clears all held scancode state.
func (f *kbdRepeatFilter) Reset() {
	f.held = [256]bool{}
}

type vintaSoundpackManifest struct {
	SchemaVersion int                        `json:"schemaVersion"`
	ID            string                     `json:"id"`
	Name          string                     `json:"name"`
	Author        string                     `json:"author"`
	Version       string                     `json:"version"`
	Mode          string                     `json:"mode"`
	Sound         string                     `json:"sound"`
	Defines       map[string]json.RawMessage `json:"defines"`
	KeyUp         map[string]json.RawMessage `json:"keyUp,omitempty"`
	DefaultPool   []json.RawMessage          `json:"defaultPool,omitempty"`
}

type mechvibesConfig struct {
	ID            string                     `json:"id"`
	Name          string                     `json:"name"`
	Author        string                     `json:"author,omitempty"`
	Version       string                     `json:"version,omitempty"`
	KeyDefineType string                     `json:"key_define_type"`
	Sound         string                     `json:"sound"`
	Defines       map[string]json.RawMessage `json:"defines"`
}

type parsedSoundClip struct {
	MakeCode   int
	IsKeyUp    bool
	WavPath    string
	OffsetMs   int
	DurationMs int
}

type parsedSoundpack struct {
	Info  KeyboardSoundpackInfo
	Clips []parsedSoundClip
}

func soundpacksDir() string {
	return filepath.Join(GetAppDataDir(), "soundpacks")
}

func findBuiltInProfile(packID string) (int, bool) {
	for _, b := range builtInSoundpacks {
		if b.info.ID == packID {
			return b.profileID, true
		}
	}
	return 0, false
}

func isBuiltInSoundpackID(packID string) bool {
	_, ok := findBuiltInProfile(packID)
	return ok
}

func sanitizeSoundpackID(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.ReplaceAll(s, " ", "-")
	s = soundpackIDSanitizer.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-_")
	if s == "" {
		s = "custom-pack"
	}
	if strings.HasPrefix(s, "builtin-") || isBuiltInSoundpackID(s) {
		s = "custom-" + s
	}
	if len(s) > 64 {
		s = strings.TrimRight(s[:64], "-_")
	}
	if s == "" {
		return "custom-pack"
	}
	return s
}

func resolveSafePackFile(packDir, relPath string) (string, error) {
	relPath = strings.TrimSpace(relPath)
	if relPath == "" {
		return "", fmt.Errorf("empty sound path")
	}
	cleaned := filepath.Clean(filepath.FromSlash(relPath))
	if filepath.IsAbs(cleaned) || cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("invalid relative path %q", relPath)
	}
	root := filepath.Clean(packDir)
	full := filepath.Join(root, cleaned)
	if !strings.HasPrefix(strings.ToLower(full), strings.ToLower(root+string(filepath.Separator))) {
		return "", fmt.Errorf("path escapes pack directory: %q", relPath)
	}
	if strings.ToLower(filepath.Ext(full)) != ".wav" {
		return "", fmt.Errorf("unsupported audio file extension: %q", relPath)
	}
	return full, nil
}

// translateMechvibesKeycode converts a Mechvibes/evdev/uiohook keycode to a Win32 Set 1 MakeCode.
func translateMechvibesKeycode(code int) (int, bool) {
	if code >= 1 && code <= 88 {
		return code, true
	}
	switch code {
	case 3612: // Numpad Enter
		return 0x1C, true
	case 3613: // Right Ctrl
		return 0x1D, true
	case 3637: // Numpad Slash
		return 0x35, true
	case 3639: // PrintScreen
		return 0x37, true
	case 3640: // Right Alt
		return 0x38, true
	case 3655, 57415: // Home
		return 0x47, true
	case 3657, 57417: // PageUp
		return 0x49, true
	case 3663, 57423: // End
		return 0x4F, true
	case 3665, 57425: // PageDown
		return 0x51, true
	case 3666, 57426: // Insert
		return 0x52, true
	case 3667, 57427: // Delete
		return 0x53, true
	case 57416: // Up
		return 0x48, true
	case 57419: // Left
		return 0x4B, true
	case 57421: // Right
		return 0x4D, true
	case 57424: // Down
		return 0x50, true
	case 3675, 57435: // Left Win
		return 0x5B, true
	case 3676, 57436: // Right Win
		return 0x5C, true
	case 3677, 57437: // Menu/App
		return 0x5D, true
	}
	if (code >= 0xE001 && code <= 0xE07F) || (code >= 0x0E01 && code <= 0x0E7F) {
		low := code & 0xFF
		if low >= 1 && low <= 0x7F {
			return low, true
		}
	}
	return 0, false
}

func parseVintaKeySpec(key string) (int, bool) {
	k := strings.ToLower(strings.TrimSpace(key))
	switch k {
	case "default", "*":
		return -1, true
	case "esc", "escape":
		return 0x01, true
	case "backspace":
		return 0x0E, true
	case "tab":
		return 0x0F, true
	case "enter", "return":
		return 0x1C, true
	case "ctrl", "lctrl", "control":
		return 0x1D, true
	case "shift", "lshift":
		return 0x2A, true
	case "rshift":
		return 0x36, true
	case "alt", "lalt":
		return 0x38, true
	case "space", "spacebar":
		return 0x39, true
	case "capslock", "caps":
		return 0x3A, true
	}
	if strings.HasPrefix(k, "0x") {
		if v, err := strconv.ParseInt(k[2:], 16, 32); err == nil && v >= 1 && v < 256 {
			return int(v), true
		}
		return 0, false
	}
	if v, err := strconv.Atoi(k); err == nil {
		return translateMechvibesKeycode(v)
	}
	return 0, false
}

func parseClipValue(raw json.RawMessage, packDir, spriteSound string, isSprite bool) (string, int, int, bool) {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return "", 0, 0, false
	}

	var sliceVals []float64
	if err := json.Unmarshal(raw, &sliceVals); err == nil && len(sliceVals) >= 2 {
		if spriteSound == "" {
			return "", 0, 0, false
		}
		wavPath, err := resolveSafePackFile(packDir, spriteSound)
		if err != nil {
			return "", 0, 0, false
		}
		offsetMs := int(math.Round(sliceVals[0]))
		durationMs := int(math.Round(sliceVals[1]))
		if offsetMs < 0 {
			offsetMs = 0
		}
		if durationMs <= 0 {
			return "", 0, 0, false
		}
		return wavPath, offsetMs, durationMs, true
	}

	var fileName string
	if err := json.Unmarshal(raw, &fileName); err == nil && strings.TrimSpace(fileName) != "" {
		if isSprite && spriteSound != "" && strings.EqualFold(strings.TrimSpace(fileName), spriteSound) {
			wavPath, err := resolveSafePackFile(packDir, spriteSound)
			if err != nil {
				return "", 0, 0, false
			}
			return wavPath, 0, 0, true
		}
		wavPath, err := resolveSafePackFile(packDir, fileName)
		if err != nil {
			return "", 0, 0, false
		}
		return wavPath, 0, 0, true
	}

	return "", 0, 0, false
}

func loadSoundpackFromDir(packDir string) (parsedSoundpack, error) {
	dirID := filepath.Base(packDir)

	manifestPath := filepath.Join(packDir, "manifest.json")
	if data, err := os.ReadFile(manifestPath); err == nil {
		return parseVintaManifest(packDir, dirID, data)
	}

	configPath := filepath.Join(packDir, "config.json")
	if data, err := os.ReadFile(configPath); err == nil {
		return parseMechvibesConfig(packDir, dirID, data)
	}

	return parsedSoundpack{}, fmt.Errorf("no manifest.json or config.json found in %s", packDir)
}

func parseVintaManifest(packDir, fallbackID string, data []byte) (parsedSoundpack, error) {
	var m vintaSoundpackManifest
	if err := json.Unmarshal(data, &m); err != nil {
		return parsedSoundpack{}, fmt.Errorf("invalid manifest.json: %w", err)
	}
	id := strings.TrimSpace(fallbackID)
	if id == "" {
		id = sanitizeSoundpackID(m.ID)
	}
	name := strings.TrimSpace(m.Name)
	if name == "" {
		name = id
	}
	author := strings.TrimSpace(m.Author)
	if author == "" {
		author = "Community"
	}
	version := strings.TrimSpace(m.Version)
	if version == "" {
		version = "1.0"
	}
	mode := strings.ToLower(strings.TrimSpace(m.Mode))
	isSprite := mode == "sprite" || mode == "single"

	var clips []parsedSoundClip
	defineKeys := make([]string, 0, len(m.Defines))
	for k := range m.Defines {
		defineKeys = append(defineKeys, k)
	}
	sort.Strings(defineKeys)
	for _, key := range defineKeys {
		mc, ok := parseVintaKeySpec(key)
		if !ok {
			continue
		}
		wavPath, off, dur, ok := parseClipValue(m.Defines[key], packDir, m.Sound, isSprite)
		if !ok {
			continue
		}
		clips = append(clips, parsedSoundClip{
			MakeCode:   mc,
			IsKeyUp:    false,
			WavPath:    wavPath,
			OffsetMs:   off,
			DurationMs: dur,
		})
	}

	keyUpKeys := make([]string, 0, len(m.KeyUp))
	for k := range m.KeyUp {
		keyUpKeys = append(keyUpKeys, k)
	}
	sort.Strings(keyUpKeys)
	for _, key := range keyUpKeys {
		mc, ok := parseVintaKeySpec(key)
		if !ok {
			continue
		}
		wavPath, off, dur, ok := parseClipValue(m.KeyUp[key], packDir, m.Sound, isSprite)
		if !ok {
			continue
		}
		clips = append(clips, parsedSoundClip{
			MakeCode:   mc,
			IsKeyUp:    true,
			WavPath:    wavPath,
			OffsetMs:   off,
			DurationMs: dur,
		})
	}

	hasDefault := false
	for _, raw := range m.DefaultPool {
		wavPath, off, dur, ok := parseClipValue(raw, packDir, m.Sound, isSprite)
		if !ok {
			continue
		}
		hasDefault = true
		clips = append(clips, parsedSoundClip{
			MakeCode:   -1,
			IsKeyUp:    false,
			WavPath:    wavPath,
			OffsetMs:   off,
			DurationMs: dur,
		})
	}

	if !hasDefault {
		clips = appendDefaultFallbackClips(clips)
	}

	return parsedSoundpack{
		Info: KeyboardSoundpackInfo{
			ID:        id,
			Name:      name,
			Author:    author,
			Version:   version,
			IsBuiltIn: false,
			Format:    "vinta",
		},
		Clips: clips,
	}, nil
}

func parseMechvibesConfig(packDir, fallbackID string, data []byte) (parsedSoundpack, error) {
	var cfg mechvibesConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return parsedSoundpack{}, fmt.Errorf("invalid Mechvibes config.json: %w", err)
	}
	keyDefType := strings.ToLower(strings.TrimSpace(cfg.KeyDefineType))
	if keyDefType != "single" && keyDefType != "multi" {
		return parsedSoundpack{}, fmt.Errorf("unsupported Mechvibes key_define_type %q", cfg.KeyDefineType)
	}

	id := strings.TrimSpace(fallbackID)
	if id == "" {
		if strings.TrimSpace(cfg.ID) != "" {
			id = sanitizeSoundpackID(cfg.ID)
		} else {
			id = sanitizeSoundpackID(cfg.Name)
		}
	}
	name := strings.TrimSpace(cfg.Name)
	if name == "" {
		name = id
	}
	author := strings.TrimSpace(cfg.Author)
	if author == "" {
		author = "Mechvibes"
	}
	version := strings.TrimSpace(cfg.Version)
	if version == "" {
		version = "1.0"
	}

	isSprite := keyDefType == "single"
	keys := make([]string, 0, len(cfg.Defines))
	for k := range cfg.Defines {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var clips []parsedSoundClip
	for _, key := range keys {
		code, err := strconv.Atoi(strings.TrimSpace(key))
		if err != nil {
			continue
		}
		mc, ok := translateMechvibesKeycode(code)
		if !ok {
			continue
		}
		wavPath, off, dur, ok := parseClipValue(cfg.Defines[key], packDir, cfg.Sound, isSprite)
		if !ok {
			continue
		}
		clips = append(clips, parsedSoundClip{
			MakeCode:   mc,
			IsKeyUp:    false,
			WavPath:    wavPath,
			OffsetMs:   off,
			DurationMs: dur,
		})
	}

	clips = appendDefaultFallbackClips(clips)

	return parsedSoundpack{
		Info: KeyboardSoundpackInfo{
			ID:        id,
			Name:      name,
			Author:    author,
			Version:   version,
			IsBuiltIn: false,
			Format:    "mechvibes",
		},
		Clips: clips,
	}, nil
}

// appendDefaultFallbackClips seeds the default pool (MakeCode -1) from up to 8 keydown clips
// when a pack does not declare an explicit default pool.
func appendDefaultFallbackClips(clips []parsedSoundClip) []parsedSoundClip {
	for _, c := range clips {
		if c.MakeCode == -1 && !c.IsKeyUp {
			return clips
		}
	}
	added := 0
	for _, c := range clips {
		if c.IsKeyUp {
			continue
		}
		// Prefer standard alphanumeric row scancodes for fallback pool.
		if (c.MakeCode >= 0x10 && c.MakeCode <= 0x19) ||
			(c.MakeCode >= 0x1E && c.MakeCode <= 0x26) ||
			(c.MakeCode >= 0x2C && c.MakeCode <= 0x32) {
			clips = append(clips, parsedSoundClip{
				MakeCode:   -1,
				IsKeyUp:    false,
				WavPath:    c.WavPath,
				OffsetMs:   c.OffsetMs,
				DurationMs: c.DurationMs,
			})
			added++
			if added >= 8 {
				return clips
			}
		}
	}
	if added == 0 {
		for _, c := range clips {
			if c.IsKeyUp {
				continue
			}
			clips = append(clips, parsedSoundClip{
				MakeCode:   -1,
				IsKeyUp:    false,
				WavPath:    c.WavPath,
				OffsetMs:   c.OffsetMs,
				DurationMs: c.DurationMs,
			})
			added++
			if added >= 4 {
				break
			}
		}
	}
	return clips
}

func (a *App) isKeyboardSoundEnabled() bool {
	a.kbdSoundMu.Lock()
	enabled := a.kbdSoundConfig.Enabled
	a.kbdSoundMu.Unlock()
	return enabled
}

func (a *App) handleRawKeyboardSound(makeCode int, isKeyUp bool) {
	if makeCode < 0 || makeCode >= 256 {
		return
	}
	a.kbdSoundMu.Lock()
	cfg := a.kbdSoundConfig
	if !cfg.Enabled {
		a.kbdSoundMu.Unlock()
		return
	}
	shouldPlay := a.kbdSoundFilter.Process(makeCode, isKeyUp, false)
	pauseInGameMode := cfg.PauseInGameMode
	a.kbdSoundMu.Unlock()

	if !shouldPlay {
		return
	}
	if pauseInGameMode && a.gamingActive.Load() {
		return
	}
	services.KbdSoundTrigger(makeCode, isKeyUp)
}

func (a *App) shutdownKeyboardSound() {
	a.kbdPreviewSeq.Add(1)
	a.kbdSoundMu.Lock()
	a.kbdSoundConfig.Enabled = false
	a.kbdSoundFilter.Reset()
	a.kbdSoundMu.Unlock()

	a.setKeyboardRawInputEnabled(false)

	a.kbdSoundLoadMu.Lock()
	if a.kbdSoundInitialized {
		services.KbdSoundSetConfig(false, 0, 0)
		services.KbdSoundShutdown()
		a.kbdSoundInitialized = false
		a.kbdSoundLoadedPack = ""
	}
	a.kbdSoundLoadMu.Unlock()
}

func (a *App) ensureKeyboardSoundPackLoadedLocked(packID string) error {
	if packID == "" {
		packID = defaultKeyboardSoundpackID
	}
	if !a.kbdSoundInitialized {
		if !services.KbdSoundInit() {
			return fmt.Errorf("keyboard sound mixer unavailable")
		}
		a.kbdSoundInitialized = true
	}
	if a.kbdSoundLoadedPack == packID {
		return nil
	}

	if profileID, ok := findBuiltInProfile(packID); ok {
		services.KbdSoundClearCustomClips()
		if !services.KbdSoundLoadBuiltInProfile(profileID) {
			return fmt.Errorf("failed to load built-in profile %q", packID)
		}
		a.kbdSoundLoadedPack = packID
		return nil
	}

	packDir, err := resolveSoundpackDir(soundpacksDir(), packID)
	if err != nil {
		return err
	}
	parsed, err := loadSoundpackFromDir(packDir)
	if err != nil {
		return err
	}
	if len(parsed.Clips) == 0 {
		return fmt.Errorf("soundpack %q contains no playable WAV clips", packID)
	}

	services.KbdSoundClearCustomClips()
	loadedCount := 0
	for _, clip := range parsed.Clips {
		if _, statErr := os.Stat(clip.WavPath); statErr != nil {
			continue
		}
		if services.KbdSoundLoadWavClip(clip.MakeCode, clip.IsKeyUp, clip.WavPath, clip.OffsetMs, clip.DurationMs) {
			loadedCount++
		}
	}
	if loadedCount == 0 {
		return fmt.Errorf("no valid WAV clips could be loaded from %q", packID)
	}
	a.kbdSoundLoadedPack = packID
	return nil
}

func resolveSoundpackDir(root, packID string) (string, error) {
	if packID == "" || strings.ContainsAny(packID, `/\`) || strings.Contains(packID, "..") {
		return "", fmt.Errorf("invalid soundpack id %q", packID)
	}
	cleanRoot := filepath.Clean(root)
	target := filepath.Join(cleanRoot, packID)
	if !strings.HasPrefix(strings.ToLower(target), strings.ToLower(cleanRoot+string(filepath.Separator))) {
		return "", fmt.Errorf("invalid soundpack id %q", packID)
	}
	return target, nil
}

// ListKeyboardSoundpacks returns all built-in and user-installed keyboard soundpacks.
func (a *App) ListKeyboardSoundpacks() ([]KeyboardSoundpackInfo, error) {
	return listKeyboardSoundpacksInDir(soundpacksDir())
}

func listKeyboardSoundpacksInDir(dir string) ([]KeyboardSoundpackInfo, error) {
	result := make([]KeyboardSoundpackInfo, 0, len(builtInSoundpacks)+4)
	for _, b := range builtInSoundpacks {
		result = append(result, b.info)
	}

	_ = os.MkdirAll(dir, 0755)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return result, nil
	}

	var custom []KeyboardSoundpackInfo
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		packDir := filepath.Join(dir, entry.Name())
		parsed, parseErr := loadSoundpackFromDir(packDir)
		if parseErr != nil {
			continue
		}
		custom = append(custom, parsed.Info)
	}

	sort.Slice(custom, func(i, j int) bool {
		if strings.EqualFold(custom[i].Name, custom[j].Name) {
			return custom[i].ID < custom[j].ID
		}
		return strings.ToLower(custom[i].Name) < strings.ToLower(custom[j].Name)
	})
	return append(result, custom...), nil
}

// ApplyKeyboardSoundConfig applies keyboard sound settings and toggles Raw Input registration.
func (a *App) ApplyKeyboardSoundConfig(cfg KeyboardSoundConfig) error {
	if cfg.Volume < 0 {
		cfg.Volume = 0
	} else if cfg.Volume > 100 {
		cfg.Volume = 100
	}
	if cfg.PitchVariance < 0 {
		cfg.PitchVariance = 0
	} else if cfg.PitchVariance > 15 {
		cfg.PitchVariance = 15
	}
	if strings.TrimSpace(cfg.PackID) == "" {
		cfg.PackID = defaultKeyboardSoundpackID
	}

	a.kbdSoundMu.Lock()
	a.kbdSoundConfig = cfg
	if !cfg.Enabled {
		a.kbdSoundFilter.Reset()
	}
	a.kbdSoundMu.Unlock()

	vol := float32(cfg.Volume) / 100.0
	pitch := float32(cfg.PitchVariance) / 100.0

	if !cfg.Enabled {
		a.setKeyboardRawInputEnabled(false)
		a.kbdSoundLoadMu.Lock()
		if a.kbdSoundInitialized {
			services.KbdSoundSetConfig(false, vol, pitch)
		}
		a.kbdSoundLoadMu.Unlock()
		return nil
	}

	a.kbdSoundLoadMu.Lock()
	err := a.ensureKeyboardSoundPackLoadedLocked(cfg.PackID)
	if err == nil {
		services.KbdSoundSetConfig(true, vol, pitch)
	}
	a.kbdSoundLoadMu.Unlock()
	if err != nil {
		a.setKeyboardRawInputEnabled(false)
		return err
	}

	a.setKeyboardRawInputEnabled(true)
	return nil
}

// PreviewKeyboardSound plays a short 4-key cadence for the specified soundpack.
func (a *App) PreviewKeyboardSound(packID string) error {
	if strings.TrimSpace(packID) == "" {
		packID = defaultKeyboardSoundpackID
	}

	a.kbdSoundMu.Lock()
	cfg := a.kbdSoundConfig
	a.kbdSoundMu.Unlock()

	volPct := cfg.Volume
	if volPct <= 0 {
		volPct = 60
	}
	vol := float32(volPct) / 100.0
	pitch := float32(cfg.PitchVariance) / 100.0

	a.kbdSoundLoadMu.Lock()
	err := a.ensureKeyboardSoundPackLoadedLocked(packID)
	if err == nil {
		services.KbdSoundSetConfig(true, vol, pitch)
	}
	a.kbdSoundLoadMu.Unlock()
	if err != nil {
		return err
	}

	seq := a.kbdPreviewSeq.Add(1)
	go func() {
		cadence := []struct {
			makeCode int
			delay    time.Duration
		}{
			{0x1E, 95 * time.Millisecond},  // A
			{0x1F, 85 * time.Millisecond},  // S
			{0x20, 105 * time.Millisecond}, // D
			{0x39, 0},                      // Space
		}

		for _, step := range cadence {
			if a.kbdPreviewSeq.Load() != seq {
				return
			}
			services.KbdSoundTrigger(step.makeCode, false)
			if step.delay > 0 {
				time.Sleep(step.delay)
			}
		}

		time.Sleep(450 * time.Millisecond)
		if a.kbdPreviewSeq.Load() != seq {
			return
		}
		a.kbdSoundMu.Lock()
		stillEnabled := a.kbdSoundConfig.Enabled
		activePack := a.kbdSoundConfig.PackID
		curVol := float32(a.kbdSoundConfig.Volume) / 100.0
		curPitch := float32(a.kbdSoundConfig.PitchVariance) / 100.0
		a.kbdSoundMu.Unlock()

		a.kbdSoundLoadMu.Lock()
		if !stillEnabled {
			services.KbdSoundSetConfig(false, curVol, curPitch)
		} else if activePack != "" && activePack != packID {
			_ = a.ensureKeyboardSoundPackLoadedLocked(activePack)
			services.KbdSoundSetConfig(true, curVol, curPitch)
		}
		a.kbdSoundLoadMu.Unlock()
	}()

	return nil
}

// TriggerKeyboardTestKey plays a single keydown sound for the given scancode
// so interactive test keycaps play exactly one sound per press instead of a multi-key cadence.
func (a *App) TriggerKeyboardTestKey(packID string, makeCode int, isKeyUp bool) error {
	if packID == "" {
		a.kbdSoundMu.Lock()
		packID = a.kbdSoundConfig.PackID
		a.kbdSoundMu.Unlock()
	}
	if packID == "" {
		packID = defaultKeyboardSoundpackID
	}

	a.kbdSoundMu.Lock()
	cfg := a.kbdSoundConfig
	a.kbdSoundMu.Unlock()

	if isKeyUp {
		return nil
	}

	volPct := cfg.Volume
	if volPct <= 0 {
		volPct = 60
	}
	vol := float32(volPct) / 100.0
	pitch := float32(cfg.PitchVariance) / 100.0

	a.kbdSoundLoadMu.Lock()
	err := a.ensureKeyboardSoundPackLoadedLocked(packID)
	if err == nil {
		services.KbdSoundSetConfig(true, vol, pitch)
	}
	a.kbdSoundLoadMu.Unlock()
	if err != nil {
		return err
	}

	services.KbdSoundTrigger(makeCode, isKeyUp)

	seq := a.kbdPreviewSeq.Add(1)
	if !cfg.Enabled || (cfg.PackID != "" && cfg.PackID != packID) {
		go func() {
			time.Sleep(500 * time.Millisecond)
			if a.kbdPreviewSeq.Load() != seq {
				return
			}
			a.kbdSoundMu.Lock()
			stillEnabled := a.kbdSoundConfig.Enabled
			activePack := a.kbdSoundConfig.PackID
			curVol := float32(a.kbdSoundConfig.Volume) / 100.0
			curPitch := float32(a.kbdSoundConfig.PitchVariance) / 100.0
			a.kbdSoundMu.Unlock()

			a.kbdSoundLoadMu.Lock()
			if !stillEnabled {
				services.KbdSoundSetConfig(false, curVol, curPitch)
			} else if activePack != "" && activePack != packID {
				_ = a.ensureKeyboardSoundPackLoadedLocked(activePack)
				services.KbdSoundSetConfig(true, curVol, curPitch)
			}
			a.kbdSoundLoadMu.Unlock()
		}()
	}

	return nil
}

// ImportKeyboardSoundpack opens a native file dialog to import a .vintasound or .zip archive.
func (a *App) ImportKeyboardSoundpack() (string, error) {
	wailsApp := application.Get()
	if wailsApp == nil {
		return "", fmt.Errorf("application instance not available")
	}

	dialog := wailsApp.Dialog.OpenFile()
	dialog.SetTitle("Import Keyboard Soundpack")
	dialog.AddFilter("Keyboard Soundpacks (*.vintasound;*.zip)", "*.vintasound;*.zip")
	if lastDir := getLastDialogFolder(); lastDir != "" {
		dialog.SetDirectory(lastDir)
	}

	selectedPath, err := dialog.PromptForSingleSelection()
	if err != nil {
		return "", err
	}
	if selectedPath == "" {
		return "", nil
	}
	setLastDialogFolder(selectedPath)

	return extractSoundpackZip(selectedPath, soundpacksDir())
}

// extractSoundpackZip validates and extracts a .vintasound or .zip archive into soundpacksRoot.
func extractSoundpackZip(archivePath, soundpacksRoot string) (string, error) {
	r, err := zip.OpenReader(archivePath)
	if err != nil {
		return "", fmt.Errorf("failed to open soundpack archive: %w", err)
	}
	defer func() { _ = r.Close() }()

	var validFiles []*zip.File
	for _, f := range r.File {
		rawName := strings.ReplaceAll(f.Name, "\\", "/")
		if strings.HasPrefix(rawName, "__MACOSX/") || strings.HasSuffix(rawName, "/.DS_Store") || rawName == ".DS_Store" {
			continue
		}
		if strings.Contains(rawName, "..") || strings.HasPrefix(rawName, "/") || filepath.IsAbs(f.Name) {
			return "", fmt.Errorf("zip-slip path traversal detected: %q", f.Name)
		}
		cleanRel := filepath.Clean(filepath.FromSlash(rawName))
		if cleanRel == "." || cleanRel == ".." || strings.HasPrefix(cleanRel, ".."+string(filepath.Separator)) || filepath.IsAbs(cleanRel) {
			return "", fmt.Errorf("zip-slip path traversal detected: %q", f.Name)
		}
		if f.FileInfo().IsDir() || strings.HasSuffix(rawName, "/") {
			continue
		}
		ext := strings.ToLower(filepath.Ext(cleanRel))
		if !allowedSoundpackExts[ext] {
			return "", fmt.Errorf("disallowed file extension %q in soundpack archive", ext)
		}
		validFiles = append(validFiles, f)
	}

	if len(validFiles) == 0 {
		return "", fmt.Errorf("soundpack archive is empty")
	}

	// Detect optional single top-level directory prefix (common in Mechvibes zips).
	stripPrefix := detectCommonArchivePrefix(validFiles)

	var (
		manifestBytes []byte
		configBytes   []byte
	)
	for _, f := range validFiles {
		rel := normalizedArchiveRelPath(f.Name, stripPrefix)
		lowerRel := strings.ToLower(rel)
		if lowerRel == "manifest.json" || lowerRel == "config.json" {
			rc, openErr := f.Open()
			if openErr != nil {
				return "", openErr
			}
			data, readErr := io.ReadAll(io.LimitReader(rc, 2*1024*1024))
			_ = rc.Close()
			if readErr != nil {
				return "", readErr
			}
			if lowerRel == "manifest.json" {
				manifestBytes = data
			} else {
				configBytes = data
			}
		}
	}

	if len(manifestBytes) == 0 && len(configBytes) == 0 {
		return "", fmt.Errorf("archive must contain manifest.json or Mechvibes config.json")
	}

	rawID := strings.TrimSuffix(filepath.Base(archivePath), filepath.Ext(archivePath))
	if len(manifestBytes) > 0 {
		var m vintaSoundpackManifest
		if err := json.Unmarshal(manifestBytes, &m); err != nil {
			return "", fmt.Errorf("invalid manifest.json: %w", err)
		}
		if strings.TrimSpace(m.ID) != "" {
			rawID = m.ID
		} else if strings.TrimSpace(m.Name) != "" {
			rawID = m.Name
		}
	} else {
		var c mechvibesConfig
		if err := json.Unmarshal(configBytes, &c); err != nil {
			return "", fmt.Errorf("invalid config.json: %w", err)
		}
		if strings.TrimSpace(c.ID) != "" {
			rawID = c.ID
		} else if strings.TrimSpace(c.Name) != "" {
			rawID = c.Name
		}
	}

	packID := sanitizeSoundpackID(rawID)
	if err := os.MkdirAll(soundpacksRoot, 0755); err != nil {
		return "", err
	}

	tmpDir, err := os.MkdirTemp(soundpacksRoot, ".import-*")
	if err != nil {
		return "", err
	}
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.RemoveAll(tmpDir)
		}
	}()

	var totalWritten int64
	cleanTmp := filepath.Clean(tmpDir)
	for _, f := range validFiles {
		rel := normalizedArchiveRelPath(f.Name, stripPrefix)
		cleanRel := filepath.Clean(filepath.FromSlash(rel))
		if cleanRel == "." || cleanRel == ".." || strings.HasPrefix(cleanRel, ".."+string(filepath.Separator)) || filepath.IsAbs(cleanRel) {
			return "", fmt.Errorf("zip-slip path traversal detected: %q", f.Name)
		}

		destPath := filepath.Join(cleanTmp, cleanRel)
		if !strings.HasPrefix(strings.ToLower(destPath), strings.ToLower(cleanTmp+string(filepath.Separator))) {
			return "", fmt.Errorf("zip-slip path traversal detected: %q", f.Name)
		}

		if f.UncompressedSize64 > uint64(maxSoundpackUnpackedBytes) || totalWritten+int64(f.UncompressedSize64) > maxSoundpackUnpackedBytes {
			return "", fmt.Errorf("soundpack exceeds maximum unpacked size of 20 MB")
		}

		if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
			return "", err
		}

		rc, openErr := f.Open()
		if openErr != nil {
			return "", openErr
		}
		outFile, createErr := os.OpenFile(destPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
		if createErr != nil {
			_ = rc.Close()
			return "", createErr
		}

		remaining := maxSoundpackUnpackedBytes - totalWritten + 1
		n, copyErr := io.Copy(outFile, io.LimitReader(rc, remaining))
		_ = rc.Close()
		closeErr := outFile.Close()
		if copyErr != nil {
			return "", copyErr
		}
		if closeErr != nil {
			return "", closeErr
		}
		totalWritten += n
		if totalWritten > maxSoundpackUnpackedBytes {
			return "", fmt.Errorf("soundpack exceeds maximum unpacked size of 20 MB")
		}
	}

	if _, err := loadSoundpackFromDir(tmpDir); err != nil {
		return "", err
	}

	destDir, err := resolveSoundpackDir(soundpacksRoot, packID)
	if err != nil {
		return "", err
	}
	backupDir := destDir + ".bak"
	_ = os.RemoveAll(backupDir)
	hadExisting := false
	if _, statErr := os.Stat(destDir); statErr == nil {
		if rErr := os.Rename(destDir, backupDir); rErr != nil {
			return "", rErr
		}
		hadExisting = true
	}
	if err := os.Rename(tmpDir, destDir); err != nil {
		if hadExisting {
			_ = os.Rename(backupDir, destDir)
		}
		return "", err
	}
	cleanupTmp = false
	if hadExisting {
		_ = os.RemoveAll(backupDir)
	}
	return packID, nil
}

func detectCommonArchivePrefix(files []*zip.File) string {
	var prefix string
	for _, f := range files {
		norm := strings.ReplaceAll(f.Name, "\\", "/")
		idx := strings.IndexByte(norm, '/')
		if idx <= 0 {
			return ""
		}
		seg := norm[:idx+1]
		if prefix == "" {
			prefix = seg
		} else if prefix != seg {
			return ""
		}
	}
	return prefix
}

func normalizedArchiveRelPath(name, stripPrefix string) string {
	norm := strings.ReplaceAll(name, "\\", "/")
	if stripPrefix != "" && strings.HasPrefix(norm, stripPrefix) {
		norm = strings.TrimPrefix(norm, stripPrefix)
	}
	return norm
}

// DeleteKeyboardSoundpack removes a user-installed custom soundpack from disk.
func (a *App) DeleteKeyboardSoundpack(packID string) error {
	if isBuiltInSoundpackID(packID) {
		return fmt.Errorf("cannot delete built-in soundpack %q", packID)
	}
	targetDir, err := resolveSoundpackDir(soundpacksDir(), packID)
	if err != nil {
		return err
	}
	info, err := os.Stat(targetDir)
	if err != nil {
		return fmt.Errorf("soundpack %q not found", packID)
	}
	if !info.IsDir() {
		return fmt.Errorf("soundpack %q is not a directory", packID)
	}

	if err := os.RemoveAll(targetDir); err != nil {
		return err
	}

	a.kbdSoundLoadMu.Lock()
	if a.kbdSoundLoadedPack == packID {
		a.kbdSoundLoadedPack = ""
		a.kbdSoundMu.Lock()
		enabled := a.kbdSoundConfig.Enabled
		if a.kbdSoundConfig.PackID == packID {
			a.kbdSoundConfig.PackID = defaultKeyboardSoundpackID
		}
		a.kbdSoundMu.Unlock()
		if enabled {
			_ = a.ensureKeyboardSoundPackLoadedLocked(defaultKeyboardSoundpackID)
		}
	}
	a.kbdSoundLoadMu.Unlock()
	return nil
}

// OpenKeyboardSoundpacksFolder opens %APPDATA%/FreeMatrix Studios/Vinta/soundpacks in Windows Explorer.
func (a *App) OpenKeyboardSoundpacksFolder() error {
	dir := soundpacksDir()
	_ = os.MkdirAll(dir, 0755)
	return exec.Command("explorer.exe", dir).Start()
}
