// Package backend provides core application services and state management for Vinta.
package backend

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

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

func writeAppDataJSON(filename string, content string) error {
	dir := GetAppDataDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	filePath := filepath.Join(dir, filename)
	return os.WriteFile(filePath, []byte(content), 0644)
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

var dpapiNotificationHeader = []byte("VNDP")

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
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return err
	}
	encrypted, err := encryptDPAPI(plaintext)
	if err != nil {
		return err
	}
	payload := make([]byte, 0, len(header)+len(encrypted))
	payload = append(payload, header...)
	payload = append(payload, encrypted...)
	return os.WriteFile(filePath, payload, 0600)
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
