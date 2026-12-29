// Package backend provides core application services and state management for Vinta.
package backend

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows"
)

func readAppDataJSON(filename string) (string, error) {
	filePath := filepath.Join(GetAppDataDir(), filename)
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "{}", nil
	}
	return string(data), nil
}

func writeFileAtomic(filePath string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, filepath.Base(filePath)+".*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	_ = os.Chmod(tmpPath, perm)

	fromPtr, err := windows.UTF16PtrFromString(tmpPath)
	if err != nil {
		return err
	}
	toPtr, err := windows.UTF16PtrFromString(filePath)
	if err != nil {
		return err
	}
	if err := windows.MoveFileEx(fromPtr, toPtr, windows.MOVEFILE_REPLACE_EXISTING|windows.MOVEFILE_WRITE_THROUGH); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func writeAppDataJSON(filename string, content string) error {
	filePath := filepath.Join(GetAppDataDir(), filename)
	return writeFileAtomic(filePath, []byte(content), 0644)
}

// GetCalendarData reads calendar.json from %APPDATA%/FreeMatrix Studios/Vinta.
func (a *App) GetCalendarData() (string, error) {
	return readAppDataJSON("calendar.json")
}

// SaveCalendarData writes calendar.json to %APPDATA%/FreeMatrix Studios/Vinta.
func (a *App) SaveCalendarData(calendarJSON string) error {
	return writeAppDataJSON("calendar.json", calendarJSON)
}

// GetTimerData reads timer.json from %APPDATA%/FreeMatrix Studios/Vinta.
func (a *App) GetTimerData() (string, error) {
	return readAppDataJSON("timer.json")
}

// SaveTimerData writes timer.json to %APPDATA%/FreeMatrix Studios/Vinta.
func (a *App) SaveTimerData(timerJSON string) error {
	return writeAppDataJSON("timer.json", timerJSON)
}

// GetFlashcardsData reads flashcards.json from %APPDATA%/FreeMatrix Studios/Vinta.
func (a *App) GetFlashcardsData() (string, error) {
	return readAppDataJSON("flashcards.json")
}

// SaveFlashcardsData writes flashcards.json to %APPDATA%/FreeMatrix Studios/Vinta.
func (a *App) SaveFlashcardsData(flashcardsJSON string) error {
	return writeAppDataJSON("flashcards.json", flashcardsJSON)
}

// GetHabitsData reads habits.json from %APPDATA%/FreeMatrix Studios/Vinta.
func (a *App) GetHabitsData() (string, error) {
	return readAppDataJSON("habits.json")
}

// SaveHabitsData writes habits.json to %APPDATA%/FreeMatrix Studios/Vinta.
func (a *App) SaveHabitsData(habitsJSON string) error {
	return writeAppDataJSON("habits.json", habitsJSON)
}

var (
	dpapiNotificationHeader = []byte("VNDP")
	dpapiClipboardHeader    = []byte("VNCP")
)

// encryptDPAPI encrypts plaintext bytes using the Windows Data Protection API.
func encryptDPAPI(plaintext []byte) ([]byte, error) {
	if len(plaintext) == 0 {
		return nil, nil
	}
	var inBlob windows.DataBlob
	inBlob.Size = uint32(len(plaintext))
	inBlob.Data = &plaintext[0]

	var outBlob windows.DataBlob
	err := windows.CryptProtectData(&inBlob, nil, nil, 0, nil, 0, &outBlob)
	if err != nil {
		return nil, err
	}
	defer func() {
		_, _ = windows.LocalFree(windows.Handle(unsafe.Pointer(outBlob.Data)))
	}()

	ciphertext := unsafe.Slice(outBlob.Data, outBlob.Size)
	result := make([]byte, len(ciphertext))
	copy(result, ciphertext)
	return result, nil
}

// decryptDPAPI decrypts ciphertext bytes using the Windows Data Protection API.
func decryptDPAPI(ciphertext []byte) ([]byte, error) {
	if len(ciphertext) == 0 {
		return nil, nil
	}
	var inBlob windows.DataBlob
	inBlob.Size = uint32(len(ciphertext))
	inBlob.Data = &ciphertext[0]

	var outBlob windows.DataBlob
	err := windows.CryptUnprotectData(&inBlob, nil, nil, 0, nil, 0, &outBlob)
	if err != nil {
		return nil, err
	}
	defer func() {
		_, _ = windows.LocalFree(windows.Handle(unsafe.Pointer(outBlob.Data)))
	}()

	plaintext := unsafe.Slice(outBlob.Data, outBlob.Size)
	result := make([]byte, len(plaintext))
	copy(result, plaintext)
	return result, nil
}

func readDPAPIFile(filePath string, header []byte) ([]byte, error) {
	data, err := os.ReadFile(filePath)
	if err != nil || len(data) == 0 {
		return nil, err
	}
	if len(data) >= len(header) && string(data[:len(header)]) == string(header) {
		return decryptDPAPI(data[len(header):])
	}
	return data, nil
}

func writeDPAPIFile(filePath string, header []byte, plaintext []byte) error {
	encrypted, err := encryptDPAPI(plaintext)
	if err != nil {
		return err
	}
	payload := make([]byte, 0, len(header)+len(encrypted))
	payload = append(payload, header...)
	payload = append(payload, encrypted...)
	return writeFileAtomic(filePath, payload, 0600)
}

// GetNotifications reads notifications.json from %APPDATA%/FreeMatrix Studios/Vinta, decrypting DPAPI ciphertext if encrypted.
func (a *App) GetNotifications() (string, error) {
	filePath := filepath.Join(GetAppDataDir(), "notifications.json")
	data, err := readDPAPIFile(filePath, dpapiNotificationHeader)
	if err != nil || len(data) == 0 {
		return "[]", nil
	}
	return string(data), nil
}

// SaveNotifications encrypts and writes notifications.json to %APPDATA%/FreeMatrix Studios/Vinta using Windows DPAPI.
func (a *App) SaveNotifications(notificationsJSON string) error {
	filePath := filepath.Join(GetAppDataDir(), "notifications.json")
	return writeDPAPIFile(filePath, dpapiNotificationHeader, []byte(notificationsJSON))
}

// GetArchivedNotifications reads notifications_archive.json from %APPDATA%/FreeMatrix Studios/Vinta, decrypting DPAPI ciphertext if encrypted.
func (a *App) GetArchivedNotifications() (string, error) {
	filePath := filepath.Join(GetAppDataDir(), "notifications_archive.json")
	data, err := readDPAPIFile(filePath, dpapiNotificationHeader)
	if err != nil || len(data) == 0 {
		return "[]", nil
	}
	return string(data), nil
}

// SaveArchivedNotifications encrypts and writes notifications_archive.json to %APPDATA%/FreeMatrix Studios/Vinta using Windows DPAPI.
func (a *App) SaveArchivedNotifications(archiveJSON string) error {
	filePath := filepath.Join(GetAppDataDir(), "notifications_archive.json")
	return writeDPAPIFile(filePath, dpapiNotificationHeader, []byte(archiveJSON))
}

// GetClipboardHistory reads clipboard.json from %APPDATA%/FreeMatrix Studios/Vinta, decrypting DPAPI ciphertext if encrypted.
func (a *App) GetClipboardHistory() (string, error) {
	filePath := filepath.Join(GetAppDataDir(), "clipboard.json")
	data, err := readDPAPIFile(filePath, dpapiClipboardHeader)
	if err != nil || len(data) == 0 {
		return "[]", nil
	}
	return string(data), nil
}

// SaveClipboardHistory encrypts and writes clipboard.json to %APPDATA%/FreeMatrix Studios/Vinta using Windows DPAPI.
func (a *App) SaveClipboardHistory(clipboardJSON string) error {
	filePath := filepath.Join(GetAppDataDir(), "clipboard.json")
	return writeDPAPIFile(filePath, dpapiClipboardHeader, []byte(clipboardJSON))
}

func lyricsCachePath(key string) string {
	normalized := strings.ToLower(strings.TrimSpace(key))
	sum := sha256.Sum256([]byte(normalized))
	return filepath.Join(GetAppDataDir(), "lyrics", hex.EncodeToString(sum[:])+".json")
}

// GetCachedLyrics reads a cached lyric JSON payload from %APPDATA%/FreeMatrix Studios/Vinta/lyrics.
func (a *App) GetCachedLyrics(key string) (string, error) {
	if strings.TrimSpace(key) == "" {
		return "", nil
	}
	data, err := os.ReadFile(lyricsCachePath(key))
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	return string(data), nil
}

// SaveCachedLyrics writes a lyric JSON payload to %APPDATA%/FreeMatrix Studios/Vinta/lyrics.
func (a *App) SaveCachedLyrics(key string, content string) error {
	if strings.TrimSpace(key) == "" {
		return nil
	}
	filePath := lyricsCachePath(key)
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return err
	}
	return os.WriteFile(filePath, []byte(content), 0644)
}

func widgetCachePath(key string) string {
	normalized := strings.ToLower(strings.TrimSpace(key))
	sum := sha256.Sum256([]byte(normalized))
	return filepath.Join(GetAppDataDir(), "cache", "widgets", hex.EncodeToString(sum[:])+".json")
}

// GetWidgetCache reads a cached widget JSON payload from %APPDATA%/FreeMatrix Studios/Vinta/cache/widgets.
func (a *App) GetWidgetCache(key string) (string, error) {
	if strings.TrimSpace(key) == "" {
		return "", nil
	}
	data, err := os.ReadFile(widgetCachePath(key))
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	return string(data), nil
}

// SaveWidgetCache writes a widget JSON payload to %APPDATA%/FreeMatrix Studios/Vinta/cache/widgets.
func (a *App) SaveWidgetCache(key string, content string) error {
	if strings.TrimSpace(key) == "" {
		return nil
	}
	filePath := widgetCachePath(key)
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return err
	}
	return os.WriteFile(filePath, []byte(content), 0644)
}

const maxFlashcardImageBytes = 5 * 1024 * 1024

func flashcardsMediaDir() string {
	return filepath.Join(GetAppDataDir(), "flashcards-media")
}

func normalizeFlashcardImageExt(ext string) (string, string, error) {
	lower := strings.ToLower(strings.TrimSpace(ext))
	if !strings.HasPrefix(lower, ".") && lower != "" {
		lower = "." + lower
	}
	switch lower {
	case ".png":
		return ".png", "image/png", nil
	case ".jpg", ".jpeg":
		return ".jpg", "image/jpeg", nil
	case ".webp":
		return ".webp", "image/webp", nil
	case ".gif":
		return ".gif", "image/gif", nil
	default:
		return "", "", fmt.Errorf("unsupported image extension: %s", ext)
	}
}

func saveFlashcardImageBytes(raw []byte, ext string) (string, error) {
	if len(raw) == 0 {
		return "", fmt.Errorf("empty image data")
	}
	if len(raw) > maxFlashcardImageBytes {
		return "", fmt.Errorf("image exceeds 5 MB limit")
	}
	normExt, _, err := normalizeFlashcardImageExt(ext)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	filename := hex.EncodeToString(sum[:16]) + normExt
	dir := flashcardsMediaDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	dest := filepath.Join(dir, filename)
	if _, statErr := os.Stat(dest); os.IsNotExist(statErr) {
		if err := os.WriteFile(dest, raw, 0644); err != nil {
			return "", err
		}
	}
	return filename, nil
}

// SaveFlashcardImage validates and stores a base64-encoded image under %APPDATA%/FreeMatrix Studios/Vinta/flashcards-media.
func (a *App) SaveFlashcardImage(dataBase64 string, ext string) (string, error) {
	cleaned := strings.TrimSpace(dataBase64)
	if idx := strings.Index(cleaned, ","); idx >= 0 && strings.HasPrefix(cleaned, "data:") {
		cleaned = cleaned[idx+1:]
	}
	raw, err := base64.StdEncoding.DecodeString(cleaned)
	if err != nil {
		return "", err
	}
	return saveFlashcardImageBytes(raw, ext)
}

// GetFlashcardImageDataURL loads a flashcard image by sanitized filename and returns a data URL.
func (a *App) GetFlashcardImageDataURL(filename string) (string, error) {
	base := filepath.Base(strings.TrimSpace(filename))
	if base == "" || base == "." || base == ".." {
		return "", fmt.Errorf("invalid image filename")
	}
	_, mime, err := normalizeFlashcardImageExt(filepath.Ext(base))
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(filepath.Join(flashcardsMediaDir(), base)) // #nosec G304 -- basename sanitized
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("data:%s;base64,%s", mime, base64.StdEncoding.EncodeToString(data)), nil
}

// PickFlashcardImage opens a native image picker and stores the chosen file in flashcards-media.
func (a *App) PickFlashcardImage() (string, error) {
	app := application.Get()
	if app == nil || app.Dialog == nil {
		return "", fmt.Errorf("dialog service unavailable")
	}
	dialog := app.Dialog.OpenFile().
		SetTitle("Choose Flashcard Image").
		AddFilter("Images (*.png;*.jpg;*.jpeg;*.webp;*.gif)", "*.png;*.jpg;*.jpeg;*.webp;*.gif")
	if lastDir := getLastDialogFolder(); lastDir != "" {
		dialog.SetDirectory(lastDir)
	}
	selected, err := dialog.PromptForSingleSelection()
	if err != nil || strings.TrimSpace(selected) == "" {
		return "", err
	}
	cleanPath := filepath.Clean(selected)
	setLastDialogFolder(cleanPath)
	raw, err := os.ReadFile(cleanPath) // #nosec G304 -- user-selected local image
	if err != nil {
		return "", err
	}
	return saveFlashcardImageBytes(raw, filepath.Ext(cleanPath))
}

// DeleteFlashcardImage removes a stored flashcard image by sanitized filename.
func (a *App) DeleteFlashcardImage(filename string) error {
	base := filepath.Base(strings.TrimSpace(filename))
	if base == "" || base == "." || base == ".." {
		return fmt.Errorf("invalid image filename")
	}
	err := os.Remove(filepath.Join(flashcardsMediaDir(), base))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
