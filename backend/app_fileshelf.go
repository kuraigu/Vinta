// Package backend provides file shelf staging, native OLE drag-and-drop, and media utilities.
package backend

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows"
)

var (
	procOleInitialize            = ole32.NewProc("OleInitialize")
	procOleUninitialize          = ole32.NewProc("OleUninitialize")
	procCoCreateInstance         = ole32.NewProc("CoCreateInstance")
	procCoTaskMemFree            = ole32.NewProc("CoTaskMemFree")
	procSHParseDisplayName       = shell32.NewProc("SHParseDisplayName")
	procSHCreateDataObject       = shell32.NewProc("SHCreateDataObject")
	procSHGetFileInfoW           = shell32.NewProc("SHGetFileInfoW")
	procSHDoDragDrop             = shell32.NewProc("SHDoDragDrop")
	procCreateDIBSection         = gdi32.NewProc("CreateDIBSection")
	procDeleteObject             = gdi32.NewProc("DeleteObject")
	procCreateCompatibleDC       = gdi32.NewProc("CreateCompatibleDC")
	procDeleteDC                 = gdi32.NewProc("DeleteDC")
	procSelectObject             = gdi32.NewProc("SelectObject")
	procDrawIconEx               = user32.NewProc("DrawIconEx")
	procDestroyIcon              = user32.NewProc("DestroyIcon")
	procDrawTextW                = user32.NewProc("DrawTextW")
	procSetBkMode                = gdi32.NewProc("SetBkMode")
	procSetTextColor             = gdi32.NewProc("SetTextColor")
	procGlobalAlloc              = kernel32.NewProc("GlobalAlloc")
	procGlobalLock               = kernel32.NewProc("GlobalLock")
	procGlobalUnlock             = kernel32.NewProc("GlobalUnlock")
	procGlobalFree               = kernel32.NewProc("GlobalFree")
	procOpenClipboard            = user32.NewProc("OpenClipboard")
	procEmptyClipboard           = user32.NewProc("EmptyClipboard")
	procSetClipboardData         = user32.NewProc("SetClipboardData")
	procGetClipboardData         = user32.NewProc("GetClipboardData")
	procCloseClipboard           = user32.NewProc("CloseClipboard")
	procIsClipboardFormatAvail   = user32.NewProc("IsClipboardFormatAvailable")
	procRegisterClipboardFormatW = user32.NewProc("RegisterClipboardFormatW")
	procAddClipboardFormatList   = user32.NewProc("AddClipboardFormatListener")
	procRemoveClipboardFormatLst = user32.NewProc("RemoveClipboardFormatListener")
	procPostQuitMessage          = user32.NewProc("PostQuitMessage")
	procPostMessageW             = user32.NewProc("PostMessageW")
	procGlobalSize               = kernel32.NewProc("GlobalSize")
	procLoadCursorW              = user32.NewProc("LoadCursorW")
	procSetCursor                = user32.NewProc("SetCursor")
)

const (
	dropEffectCopy = 1
	dropEffectMove = 2
	dropEffectLink = 4

	cfHDrop           = 15
	cfUnicodeText     = 13
	cfDIB             = 8
	dvaspectContent   = 1
	tymedHGlobal      = 1
	datadirGet        = 1
	gmemMoveable      = 0x0002
	gmemZeroInit      = 0x0040
	wmCancelMode      = 0x001F
	wmMouseMove       = 0x0200
	sOK               = 0x00000000
	sFalse            = 0x00000001
	eNotImpl          = 0x80004001
	eNoInterface      = 0x80004002
	ePointer          = 0x80004003
	eInvalidArg       = 0x80070057
	dvEFormatEtc      = 0x80040064
	dvETymed          = 0x80040069
	dvEDvaspect       = 0x8004006B
	oleEAdviseNotSupp = 0x80040003
	dragdropSDrop     = 0x00040100
	dragdropSCancel   = 0x00040101
	dragdropSDefault  = 0x00040102
)

type shFileInfoW struct {
	hIcon         uintptr
	iIcon         int32
	dwAttributes  uint32
	szDisplayName [260]uint16
	szTypeName    [80]uint16
}

type bitmapInfoHeader struct {
	biSize          uint32
	biWidth         int32
	biHeight        int32
	biPlanes        uint16
	biBitCount      uint16
	biCompression   uint32
	biSizeImage     uint32
	biXPelsPerMeter int32
	biYPelsPerMeter int32
	biClrUsed       uint32
	biClrImportant  uint32
}

// ShelfFileItem represents a local file or folder staged in the Vinta File Holding Shelf.
type ShelfFileItem struct {
	Path         string `json:"path"`
	Name         string `json:"name"`
	Size         int64  `json:"size"`
	Extension    string `json:"extension"`
	IsDir        bool   `json:"isDir"`
	Category     string `json:"category"`
	PreviewData  string `json:"previewData,omitempty"`
	ModifiedTime int64  `json:"modifiedTime"`
	AddedAt      int64  `json:"addedAt"`
}

// classifyFileCategory maps a file extension or directory flag to a semantic shelf category.
func classifyFileCategory(ext string, isDir bool) string {
	if isDir {
		return "folder"
	}
	switch strings.ToLower(ext) {
	case ".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp", ".ico", ".svg":
		return "image"
	case ".zip", ".rar", ".7z", ".tar", ".gz", ".tgz", ".bz2", ".xz":
		return "archive"
	case ".pdf", ".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx", ".txt", ".md", ".csv", ".rtf":
		return "document"
	case ".mp3", ".wav", ".flac", ".ogg", ".m4a", ".aac":
		return "audio"
	case ".mp4", ".mkv", ".webm", ".mov", ".avi":
		return "video"
	case ".go", ".ts", ".js", ".svelte", ".py", ".rs", ".c", ".cpp", ".h", ".json", ".yaml", ".yml", ".toml", ".html", ".css", ".sql", ".sh", ".bat", ".ps1":
		return "code"
	default:
		return "other"
	}
}

// buildImagePreviewData generates a compact base64 data URI thumbnail for supported image files.
func buildImagePreviewData(path string, ext string, size int64) string {
	const maxImageBytes = 15 * 1024 * 1024
	if size <= 0 || size > maxImageBytes {
		return ""
	}

	extLower := strings.ToLower(ext)
	// For small vector/icon/webp formats under 512KB, encode directly
	if (extLower == ".svg" || extLower == ".ico" || extLower == ".webp" || extLower == ".bmp") && size <= 512*1024 {
		raw, err := os.ReadFile(path) // #nosec G304 -- user-dropped local file path
		if err != nil || len(raw) == 0 {
			return ""
		}
		mime := "image/png"
		switch extLower {
		case ".svg":
			mime = "image/svg+xml"
		case ".ico":
			mime = "image/x-icon"
		case ".webp":
			mime = "image/webp"
		case ".bmp":
			mime = "image/bmp"
		}
		return fmt.Sprintf("data:%s;base64,%s", mime, base64.StdEncoding.EncodeToString(raw))
	}

	if extLower != ".png" && extLower != ".jpg" && extLower != ".jpeg" && extLower != ".gif" {
		return ""
	}

	f, err := os.Open(path) // #nosec G304 -- user-dropped local file path
	if err != nil {
		return ""
	}
	defer func() {
		_ = f.Close()
	}()

	var src image.Image
	switch extLower {
	case ".png":
		src, err = png.Decode(f)
	case ".jpg", ".jpeg":
		src, err = jpeg.Decode(f)
	case ".gif":
		src, err = gif.Decode(f)
	}
	if err != nil || src == nil {
		return ""
	}

	bounds := src.Bounds()
	srcW := bounds.Dx()
	srcH := bounds.Dy()
	if srcW <= 0 || srcH <= 0 {
		return ""
	}

	const maxThumbDim = 96
	dstW := srcW
	dstH := srcH
	if srcW > maxThumbDim || srcH > maxThumbDim {
		if srcW >= srcH {
			dstW = maxThumbDim
			dstH = (srcH * maxThumbDim) / srcW
			if dstH < 1 {
				dstH = 1
			}
		} else {
			dstH = maxThumbDim
			dstW = (srcW * maxThumbDim) / srcH
			if dstW < 1 {
				dstW = 1
			}
		}
	}

	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	for y := 0; y < dstH; y++ {
		sy := bounds.Min.Y + (y*srcH)/dstH
		for x := 0; x < dstW; x++ {
			sx := bounds.Min.X + (x*srcW)/dstW
			dst.Set(x, y, src.At(sx, sy))
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

// extractFileNativeIcon retrieves the authentic Windows Shell 32x32 icon for the given path,
// rendering it onto a 32-bit DIB section and encoding as a transparent PNG base64 data URI.
func extractFileNativeIcon(path string, isDir bool) string {
	u16Path, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return ""
	}

	var sfi shFileInfoW
	flags := uint32(0x00000100) // SHGFI_ICON
	var fileAttr uint32
	if isDir {
		fileAttr = 0x00000010 // FILE_ATTRIBUTE_DIRECTORY
	}

	ret, _, _ := procSHGetFileInfoW.Call(
		uintptr(unsafe.Pointer(u16Path)),
		uintptr(fileAttr),
		uintptr(unsafe.Pointer(&sfi)),
		uintptr(unsafe.Sizeof(sfi)),
		uintptr(flags),
	)
	if ret == 0 || sfi.hIcon == 0 {
		ret, _, _ = procSHGetFileInfoW.Call(
			uintptr(unsafe.Pointer(u16Path)),
			uintptr(fileAttr),
			uintptr(unsafe.Pointer(&sfi)),
			uintptr(unsafe.Sizeof(sfi)),
			uintptr(flags|0x00000010), // SHGFI_USEFILEATTRIBUTES
		)
		if ret == 0 || sfi.hIcon == 0 {
			return ""
		}
	}
	defer func() { _, _, _ = procDestroyIcon.Call(sfi.hIcon) }()

	const iconSize = 32
	bmi := bitmapInfoHeader{
		biSize:     uint32(unsafe.Sizeof(bitmapInfoHeader{})),
		biWidth:    iconSize,
		biHeight:   -iconSize, // top-down DIB
		biPlanes:   1,
		biBitCount: 32,
	}

	var bitsPtr uintptr
	hbmp, _, _ := procCreateDIBSection.Call(
		0,
		uintptr(unsafe.Pointer(&bmi)),
		0,
		uintptr(unsafe.Pointer(&bitsPtr)),
		0,
		0,
	)
	if hbmp == 0 || bitsPtr == 0 {
		return ""
	}
	defer func() { _, _, _ = procDeleteObject.Call(hbmp) }()

	hdc, _, _ := procCreateCompatibleDC.Call(0)
	if hdc == 0 {
		return ""
	}
	defer func() { _, _, _ = procDeleteDC.Call(hdc) }()

	oldBmp, _, _ := procSelectObject.Call(hdc, hbmp)
	defer func() { _, _, _ = procSelectObject.Call(hdc, oldBmp) }()

	res, _, _ := procDrawIconEx.Call(
		hdc,
		0,
		0,
		sfi.hIcon,
		iconSize,
		iconSize,
		0,
		0,
		3, // DI_NORMAL
	)
	if res == 0 {
		return ""
	}

	//nolint:govet // Win32 DIB memory buffer
	pixels := unsafe.Slice((*uint32)(unsafe.Pointer(bitsPtr)), iconSize*iconSize)
	img := image.NewRGBA(image.Rect(0, 0, iconSize, iconSize))

	hasAlpha := false
	for _, p := range pixels {
		if (p >> 24) != 0 {
			hasAlpha = true
			break
		}
	}

	for y := 0; y < iconSize; y++ {
		for x := 0; x < iconSize; x++ {
			p := pixels[y*iconSize+x]
			a := uint8(p >> 24)
			r := uint8(p >> 16)
			g := uint8(p >> 8)
			b := uint8(p)

			if hasAlpha {
				if a > 0 {
					unR := uint8((uint32(r) * 255) / uint32(a))
					unG := uint8((uint32(g) * 255) / uint32(a))
					unB := uint8((uint32(b) * 255) / uint32(a))
					img.SetRGBA(x, y, color.RGBA{R: unR, G: unG, B: unB, A: a})
				} else {
					img.SetRGBA(x, y, color.RGBA{R: 0, G: 0, B: 0, A: 0})
				}
			} else {
				if r != 0 || g != 0 || b != 0 {
					img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
				} else {
					img.SetRGBA(x, y, color.RGBA{R: 0, G: 0, B: 0, A: 0})
				}
			}
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

// InspectShelfFiles validates local file paths and returns their metadata and thumbnail previews.
func (a *App) InspectShelfFiles(paths []string) []ShelfFileItem {
	now := time.Now().UnixMilli()
	seen := make(map[string]bool, len(paths))
	items := make([]ShelfFileItem, 0, len(paths))

	for _, rawPath := range paths {
		trimmed := strings.TrimSpace(rawPath)
		if trimmed == "" {
			continue
		}
		cleanPath := filepath.Clean(trimmed)
		lowerKey := strings.ToLower(cleanPath)
		if seen[lowerKey] {
			continue
		}

		info, err := os.Stat(cleanPath)
		if err != nil {
			continue
		}
		seen[lowerKey] = true

		ext := ""
		if !info.IsDir() {
			ext = strings.ToLower(filepath.Ext(cleanPath))
		}
		category := classifyFileCategory(ext, info.IsDir())
		preview := ""
		if category == "image" && !info.IsDir() {
			preview = buildImagePreviewData(cleanPath, ext, info.Size())
		}
		if preview == "" {
			preview = extractFileNativeIcon(cleanPath, info.IsDir())
		}

		items = append(items, ShelfFileItem{
			Path:         cleanPath,
			Name:         filepath.Base(cleanPath),
			Size:         info.Size(),
			Extension:    ext,
			IsDir:        info.IsDir(),
			Category:     category,
			PreviewData:  preview,
			ModifiedTime: info.ModTime().UnixMilli(),
			AddedAt:      now,
		})
	}

	return items
}

const lastDialogDirSettingsKey = "vinta_last_dialog_dir"

func getLastDialogFolder() string {
	settingsMap, _ := readSettingsMap(GetAppDataDir())
	raw, ok := settingsMap[lastDialogDirSettingsKey].(string)
	if !ok {
		return ""
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	clean := filepath.Clean(trimmed)
	info, err := os.Stat(clean)
	if err != nil || !info.IsDir() {
		return ""
	}
	return clean
}

func setLastDialogFolder(path string) {
	trimmed := strings.TrimSpace(path)
	if trimmed == "" {
		return
	}
	clean := filepath.Clean(trimmed)
	dir := clean
	if info, err := os.Stat(clean); err == nil {
		if !info.IsDir() {
			dir = filepath.Dir(clean)
		}
	} else {
		dir = filepath.Dir(clean)
	}
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return
	}

	appDir := GetAppDataDir()
	if err := os.MkdirAll(appDir, 0755); err != nil {
		return
	}
	settingsMap, _ := readSettingsMap(appDir)
	settingsMap[lastDialogDirSettingsKey] = dir
	out, err := json.Marshal(settingsMap)
	if err != nil {
		return
	}
	filePath := filepath.Join(appDir, "settings.json")
	tmpPath := filepath.Join(appDir, "settings.json.tmp")
	if err := os.WriteFile(tmpPath, out, 0644); err != nil {
		return
	}
	_ = os.Remove(filePath)
	if err := os.Rename(tmpPath, filePath); err != nil {
		_ = os.WriteFile(filePath, out, 0644)
	}
}

// PromptChooseShelfFiles opens a native multi-file selection dialog and returns the inspected shelf items.
func (a *App) PromptChooseShelfFiles() ([]ShelfFileItem, error) {
	app := application.Get()
	if app == nil || app.Dialog == nil {
		return nil, fmt.Errorf("dialog service unavailable")
	}
	dialog := app.Dialog.OpenFile().
		SetTitle("Add Files to Vinta Shelf").
		CanChooseFiles(true).
		CanChooseDirectories(true)
	if lastDir := getLastDialogFolder(); lastDir != "" {
		dialog.SetDirectory(lastDir)
	}
	paths, err := dialog.PromptForMultipleSelection()
	if err != nil || len(paths) == 0 {
		return nil, nil
	}
	setLastDialogFolder(paths[0])
	return a.InspectShelfFiles(paths), nil
}

// CopyShelfPathsToClipboard copies the files to the system clipboard both as text and as native CF_HDROP file objects.
func (a *App) CopyShelfPathsToClipboard(paths []string) error {
	clean := make([]string, 0, len(paths))
	for _, p := range paths {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			clean = append(clean, filepath.Clean(trimmed))
		}
	}
	if len(clean) == 0 {
		return fmt.Errorf("no file paths to copy")
	}

	app := application.Get()
	if app != nil && app.Clipboard != nil {
		app.Clipboard.SetText(strings.Join(clean, "\r\n"))
	}

	// Also write CF_HDROP and CF_UNICODETEXT to the Win32 clipboard so Windows Explorer and text targets recognize them
	hGlobal := buildCFHDropMedium(clean)
	hGlobalText := buildUnicodeTextMedium(strings.Join(clean, "\r\n"))

	if res, _, _ := procOpenClipboard.Call(0); res != 0 {
		_, _, _ = procEmptyClipboard.Call()
		if hGlobal != 0 {
			if setRes, _, _ := procSetClipboardData.Call(cfHDrop, hGlobal); setRes == 0 {
				_, _, _ = procGlobalFree.Call(hGlobal)
			}
		}
		if hGlobalText != 0 {
			if setRes, _, _ := procSetClipboardData.Call(cfUnicodeText, hGlobalText); setRes == 0 {
				_, _, _ = procGlobalFree.Call(hGlobalText)
			}
		}
		_, _, _ = procCloseClipboard.Call()
	} else {
		if hGlobal != 0 {
			_, _, _ = procGlobalFree.Call(hGlobal)
		}
		if hGlobalText != 0 {
			_, _, _ = procGlobalFree.Call(hGlobalText)
		}
	}

	return nil
}

// RevealShelfFileInExplorer opens Windows Explorer with the specified file or folder selected.
func (a *App) RevealShelfFileInExplorer(path string) error {
	clean := filepath.Clean(strings.TrimSpace(path))
	if clean == "" {
		return fmt.Errorf("empty path")
	}
	return exec.Command("explorer.exe", fmt.Sprintf("/select,%s", clean)).Start()
}

// OpenShelfFile opens a file with its default Windows application or opens a folder in Explorer.
func (a *App) OpenShelfFile(path string) error {
	clean := filepath.Clean(strings.TrimSpace(path))
	if clean == "" {
		return fmt.Errorf("empty path")
	}
	if _, err := os.Stat(clean); err != nil {
		return err
	}
	verb, err := windows.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	target, err := windows.UTF16PtrFromString(clean)
	if err != nil {
		return err
	}
	return windows.ShellExecute(0, verb, target, nil, nil, windows.SW_SHOWNORMAL)
}

// OpenShelfFileWith opens the native Windows "Open with" application picker for a file.
func (a *App) OpenShelfFileWith(path string) error {
	clean := filepath.Clean(strings.TrimSpace(path))
	if clean == "" {
		return fmt.Errorf("empty path")
	}
	info, err := os.Stat(clean)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return fmt.Errorf("cannot use open with on a directory")
	}
	return exec.Command("rundll32.exe", "shell32.dll,OpenAs_RunDLL", clean).Start()
}

// BundleShelfZip compresses the specified files and directories into a timestamped .zip archive.
func (a *App) BundleShelfZip(paths []string) (ShelfFileItem, error) {
	validPaths := make([]string, 0, len(paths))
	for _, p := range paths {
		clean := filepath.Clean(strings.TrimSpace(p))
		if clean == "" {
			continue
		}
		if _, err := os.Stat(clean); err == nil {
			validPaths = append(validPaths, clean)
		}
	}
	if len(validPaths) == 0 {
		return ShelfFileItem{}, fmt.Errorf("no valid files to bundle")
	}

	baseDir := filepath.Dir(validPaths[0])
	zipName := fmt.Sprintf("Vinta_Shelf_%s.zip", time.Now().Format("20060102_150405"))
	zipPath := filepath.Join(baseDir, zipName)

	outFile, err := os.Create(zipPath) // #nosec G304 -- user-initiated zip bundle in local folder
	if err != nil {
		return ShelfFileItem{}, err
	}

	zw := zip.NewWriter(outFile)
	writeErr := func() error {
		for _, itemPath := range validPaths {
			info, statErr := os.Stat(itemPath)
			if statErr != nil {
				continue
			}
			parentDir := filepath.Dir(itemPath)
			if info.IsDir() {
				walkErr := filepath.Walk(itemPath, func(p string, fi os.FileInfo, err error) error {
					if err != nil || fi.IsDir() {
						return err
					}
					rel, relErr := filepath.Rel(parentDir, p)
					if relErr != nil {
						rel = fi.Name()
					}
					return addFileToZip(zw, p, filepath.ToSlash(rel), fi)
				})
				if walkErr != nil {
					return walkErr
				}
			} else {
				if err := addFileToZip(zw, itemPath, filepath.Base(itemPath), info); err != nil {
					return err
				}
			}
		}
		return nil
	}()

	closeZipErr := zw.Close()
	closeFileErr := outFile.Close()
	if writeErr != nil {
		_ = os.Remove(zipPath)
		return ShelfFileItem{}, writeErr
	}
	if closeZipErr != nil {
		_ = os.Remove(zipPath)
		return ShelfFileItem{}, closeZipErr
	}
	if closeFileErr != nil {
		return ShelfFileItem{}, closeFileErr
	}

	inspected := a.InspectShelfFiles([]string{zipPath})
	if len(inspected) == 0 {
		return ShelfFileItem{}, fmt.Errorf("failed to inspect created archive")
	}
	return inspected[0], nil
}

func addFileToZip(zw *zip.Writer, srcPath string, zipRelPath string, info os.FileInfo) error {
	header, err := zip.FileInfoHeader(info)
	if err != nil {
		return err
	}
	header.Name = zipRelPath
	header.Method = zip.Deflate

	writer, err := zw.CreateHeader(header)
	if err != nil {
		return err
	}
	srcFile, err := os.Open(srcPath) // #nosec G304 -- user-staged local file
	if err != nil {
		return err
	}
	defer func() {
		_ = srcFile.Close()
	}()
	_, err = io.Copy(writer, srcFile)
	return err
}

// StripShelfImageMetadata re-encodes supported images (.jpg, .jpeg, .png) without EXIF or ancillary metadata.
func (a *App) StripShelfImageMetadata(paths []string) ([]ShelfFileItem, error) {
	cleanedPaths := make([]string, 0, len(paths))

	for _, raw := range paths {
		cleanPath := filepath.Clean(strings.TrimSpace(raw))
		if cleanPath == "" {
			continue
		}
		ext := strings.ToLower(filepath.Ext(cleanPath))
		if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
			continue
		}

		srcFile, err := os.Open(cleanPath) // #nosec G304 -- user-staged local image
		if err != nil {
			continue
		}
		var img image.Image
		if ext == ".png" {
			img, err = png.Decode(srcFile)
		} else {
			img, err = jpeg.Decode(srcFile)
		}
		_ = srcFile.Close()
		if err != nil || img == nil {
			continue
		}

		baseName := strings.TrimSuffix(filepath.Base(cleanPath), filepath.Ext(cleanPath))
		outPath := filepath.Join(filepath.Dir(cleanPath), fmt.Sprintf("%s_clean%s", baseName, ext))

		outFile, err := os.Create(outPath) // #nosec G304 -- user-requested clean copy
		if err != nil {
			continue
		}
		if ext == ".png" {
			err = png.Encode(outFile, img)
		} else {
			err = jpeg.Encode(outFile, img, &jpeg.Options{Quality: 95})
		}
		_ = outFile.Close()
		if err != nil {
			_ = os.Remove(outPath)
			continue
		}
		cleanedPaths = append(cleanedPaths, outPath)
	}

	if len(cleanedPaths) == 0 {
		return nil, fmt.Errorf("no supported JPEG or PNG images found to strip")
	}
	return a.InspectShelfFiles(cleanedPaths), nil
}

// ComputeFileSHA256 returns the lowercase hex SHA-256 digest of the specified file.
func (a *App) ComputeFileSHA256(path string) (string, error) {
	clean := filepath.Clean(strings.TrimSpace(path))
	if clean == "" {
		return "", fmt.Errorf("empty path")
	}
	f, err := os.Open(clean) // #nosec G304 -- user-selected shelf file
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// CopyShelfTextToClipboard copies plain text (e.g. file path or SHA-256 hash) to the system clipboard.
func (a *App) CopyShelfTextToClipboard(text string) error {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return fmt.Errorf("empty text")
	}
	if app := application.Get(); app != nil && app.Clipboard != nil {
		app.Clipboard.SetText(trimmed)
	}
	return nil
}
