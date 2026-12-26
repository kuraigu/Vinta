package backend

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
)

const (
	clipboardImageDataPrefix = "data:image/png;base64,"
	clipboardThumbMaxDim     = 240
)

var dpapiClipboardImageHeader = []byte("VNCI")

// ClipboardImageSaveResult describes a captured clipboard PNG persisted to disk.
type ClipboardImageSaveResult struct {
	FilePath  string `json:"filePath"`
	ThumbData string `json:"thumbData"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	Size      int64  `json:"size"`
}

func getClipboardCacheDir() string {
	return filepath.Join(GetAppDataDir(), "clipboard")
}

func isInsideClipboardDir(filePath string) (string, bool) {
	if strings.TrimSpace(filePath) == "" {
		return "", false
	}
	baseDir := filepath.Clean(getClipboardCacheDir())
	cleanPath := filepath.Clean(filePath)
	rel, err := filepath.Rel(baseDir, cleanPath)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		return "", false
	}
	return cleanPath, true
}

func generatePNGThumbnailDataURL(src image.Image, maxDim int) string {
	bounds := src.Bounds()
	srcW := bounds.Dx()
	srcH := bounds.Dy()
	if srcW <= 0 || srcH <= 0 {
		return ""
	}

	dstW, dstH := srcW, srcH
	if srcW > maxDim || srcH > maxDim {
		if srcW >= srcH {
			dstW = maxDim
			dstH = int(float64(srcH) * float64(maxDim) / float64(srcW))
		} else {
			dstH = maxDim
			dstW = int(float64(srcW) * float64(maxDim) / float64(srcH))
		}
		if dstW < 1 {
			dstW = 1
		}
		if dstH < 1 {
			dstH = 1
		}
	}

	dst := image.NewNRGBA(image.Rect(0, 0, dstW, dstH))
	for y := 0; y < dstH; y++ {
		srcY := bounds.Min.Y + y*srcH/dstH
		for x := 0; x < dstW; x++ {
			srcX := bounds.Min.X + x*srcW/dstW
			dst.Set(x, y, color.NRGBAModel.Convert(src.At(srcX, srcY)))
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return ""
	}
	return clipboardImageDataPrefix + base64.StdEncoding.EncodeToString(buf.Bytes())
}

// SaveClipboardImageFile persists a base64 PNG data URL under %APPDATA%/FreeMatrix Studios/Vinta/clipboard
// keyed by its SHA-256 hash and returns metadata plus a lightweight thumbnail data URL.
func (a *App) SaveClipboardImageFile(dataURL string) (*ClipboardImageSaveResult, error) {
	if !strings.HasPrefix(dataURL, clipboardImageDataPrefix) {
		return nil, fmt.Errorf("unsupported image format")
	}
	rawPng, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(dataURL, clipboardImageDataPrefix))
	if err != nil {
		return nil, err
	}
	img, err := png.Decode(bytes.NewReader(rawPng))
	if err != nil {
		return nil, err
	}

	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("invalid image dimensions")
	}

	sum := sha256.Sum256(rawPng)
	fileName := hex.EncodeToString(sum[:12]) + ".png"
	dir := getClipboardCacheDir()
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	filePath := filepath.Join(dir, fileName)
	if _, statErr := os.Stat(filePath); os.IsNotExist(statErr) {
		if writeErr := writeDPAPIFile(filePath, dpapiClipboardImageHeader, rawPng); writeErr != nil {
			return nil, writeErr
		}
	}

	return &ClipboardImageSaveResult{
		FilePath:  filePath,
		ThumbData: generatePNGThumbnailDataURL(img, clipboardThumbMaxDim),
		Width:     width,
		Height:    height,
		Size:      int64(len(rawPng)),
	}, nil
}

// CopyClipboardImageFile reads a persisted clipboard PNG from disk (decrypting DPAPI if encrypted) and places it on the Windows clipboard.
func (a *App) CopyClipboardImageFile(filePath string) error {
	cleanPath, ok := isInsideClipboardDir(filePath)
	if !ok {
		return fmt.Errorf("invalid clipboard image path")
	}
	rawPng, err := readDPAPIFile(cleanPath, dpapiClipboardImageHeader)
	if err != nil {
		return err
	}
	return copyPNGBytesToClipboard(rawPng)
}

// DeleteClipboardImageFile deletes a single persisted clipboard PNG file if it resides in the clipboard cache directory.
func (a *App) DeleteClipboardImageFile(filePath string) error {
	cleanPath, ok := isInsideClipboardDir(filePath)
	if !ok {
		return nil
	}
	if err := os.Remove(cleanPath); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// ClearClipboardImagesDir removes all cached clipboard image files from disk.
func (a *App) ClearClipboardImagesDir() error {
	dir := getClipboardCacheDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, entry := range entries {
		_ = os.RemoveAll(filepath.Join(dir, entry.Name()))
	}
	return nil
}
