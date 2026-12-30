// Package backend provides application icon extraction, caching, and resolution services.
package backend

import (
	"container/list"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"Vinta/backend/services"
)

const (
	maxIconMemoryEntries = 256
	iconNegativeTTL      = 5 * time.Minute
)

type iconCacheEntry struct {
	key       string
	val       string
	expiresAt time.Time
}

var (
	iconCacheMu     sync.Mutex
	iconCacheList   = list.New()
	iconCacheMap    = make(map[string]*list.Element)
	iconFlightGroup sync.Map
)

type iconFlightCall struct {
	wg  sync.WaitGroup
	val string
}

func getIconMemory(key string) (string, bool) {
	iconCacheMu.Lock()
	defer iconCacheMu.Unlock()
	elem, ok := iconCacheMap[key]
	if !ok {
		return "", false
	}
	entry := elem.Value.(*iconCacheEntry)
	if !entry.expiresAt.IsZero() && time.Now().After(entry.expiresAt) {
		iconCacheList.Remove(elem)
		delete(iconCacheMap, key)
		return "", false
	}
	iconCacheList.MoveToFront(elem)
	return entry.val, true
}

func setIconMemory(key, val string, ttl time.Duration) {
	iconCacheMu.Lock()
	defer iconCacheMu.Unlock()
	var expiresAt time.Time
	if ttl > 0 {
		expiresAt = time.Now().Add(ttl)
	}
	if elem, ok := iconCacheMap[key]; ok {
		entry := elem.Value.(*iconCacheEntry)
		entry.val = val
		entry.expiresAt = expiresAt
		iconCacheList.MoveToFront(elem)
		return
	}
	elem := iconCacheList.PushFront(&iconCacheEntry{
		key:       key,
		val:       val,
		expiresAt: expiresAt,
	})
	iconCacheMap[key] = elem
	for iconCacheList.Len() > maxIconMemoryEntries {
		back := iconCacheList.Back()
		if back == nil {
			break
		}
		old := back.Value.(*iconCacheEntry)
		iconCacheList.Remove(back)
		delete(iconCacheMap, old.key)
	}
}

// FlushIconMemoryCache clears the in-memory icon cache map.
func FlushIconMemoryCache() {
	iconCacheMu.Lock()
	iconCacheList.Init()
	iconCacheMap = make(map[string]*list.Element)
	iconCacheMu.Unlock()
}

func getIconCacheDir() string {
	dir := filepath.Join(GetAppDataDir(), "cache", "icons")
	_ = os.MkdirAll(dir, 0755)
	return dir
}

// computeIconHashKey generates a deterministic SHA-256 hash filename for a given app identifier.
func computeIconHashKey(sourceApp, aumid string) string {
	raw := "v4|" + strings.ToLower(strings.TrimSpace(sourceApp)) + "|" + strings.ToLower(strings.TrimSpace(aumid))
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// normalizeIconFile trims excessive transparent margins and upscales tiny icons to fill 128x128 cleanly.
func normalizeIconFile(filePath string) {
	f, err := os.Open(filePath)
	if err != nil {
		return
	}
	src, err := png.Decode(f)
	_ = f.Close()
	if err != nil {
		return
	}

	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= 0 || h <= 0 {
		return
	}

	// Skip outer 6px perimeter on large canvases to ignore Windows Explorer thumbnail borders.
	margin := 0
	if w >= 64 && h >= 64 {
		margin = 6
	}
	minX, minY := w, h
	maxX, maxY := -1, -1
	rowHits := make([]int, h)
	colHits := make([]int, w)
	for y := margin; y < h-margin; y++ {
		for x := margin; x < w-margin; x++ {
			_, _, _, a := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			if (a >> 8) > 32 {
				rowHits[y]++
				colHits[x]++
			}
		}
	}
	for y := margin; y < h-margin; y++ {
		if rowHits[y] >= 2 {
			if y < minY {
				minY = y
			}
			if y > maxY {
				maxY = y
			}
		}
	}
	for x := margin; x < w-margin; x++ {
		if colHits[x] >= 2 {
			if x < minX {
				minX = x
			}
			if x > maxX {
				maxX = x
			}
		}
	}

	if maxX < minX || maxY < minY {
		return
	}

	cw := maxX - minX + 1
	ch := maxY - minY + 1
	const outSize = 128
	const targetSpan = 112.0
	if w == outSize && h == outSize && cw >= 98 && ch >= 98 {
		return
	}
	if w >= outSize && h >= outSize && float64(cw) >= float64(w)*0.78 && float64(ch) >= float64(h)*0.78 {
		return
	}

	scale := targetSpan / math.Max(float64(cw), float64(ch))
	dstW := math.Round(float64(cw) * scale)
	dstH := math.Round(float64(ch) * scale)
	offX := (float64(outSize) - dstW) / 2.0
	offY := (float64(outSize) - dstH) / 2.0

	dst := image.NewNRGBA(image.Rect(0, 0, outSize, outSize))
	nrgba := image.NewNRGBA(image.Rect(0, 0, cw, ch))
	for y := 0; y < ch; y++ {
		for x := 0; x < cw; x++ {
			nrgba.Set(x, y, color.NRGBAModel.Convert(src.At(b.Min.X+minX+x, b.Min.Y+minY+y)))
		}
	}

	for dy := 0; dy < outSize; dy++ {
		sy := (float64(dy)+0.5-offY)/scale - 0.5
		if sy < -0.5 || sy > float64(ch)-0.5 {
			continue
		}
		y0 := int(math.Floor(sy))
		y1 := y0 + 1
		wy := sy - float64(y0)
		if y0 < 0 {
			y0 = 0
		}
		if y1 >= ch {
			y1 = ch - 1
		}
		for dx := 0; dx < outSize; dx++ {
			sx := (float64(dx)+0.5-offX)/scale - 0.5
			if sx < -0.5 || sx > float64(cw)-0.5 {
				continue
			}
			x0 := int(math.Floor(sx))
			x1 := x0 + 1
			wx := sx - float64(x0)
			if x0 < 0 {
				x0 = 0
			}
			if x1 >= cw {
				x1 = cw - 1
			}

			c00 := nrgba.NRGBAAt(x0, y0)
			c10 := nrgba.NRGBAAt(x1, y0)
			c01 := nrgba.NRGBAAt(x0, y1)
			c11 := nrgba.NRGBAAt(x1, y1)

			clampByte := func(v float64) uint8 {
				r := math.Round(v)
				if r < 0 {
					return 0
				}
				if r > 255 {
					return 255
				}
				return uint8(r)
			}

			// Interpolate in premultiplied alpha space to avoid dark/colored edge halos.
			a00, a10 := float64(c00.A)/255.0, float64(c10.A)/255.0
			a01, a11 := float64(c01.A)/255.0, float64(c11.A)/255.0

			topA := a00*(1-wx) + a10*wx
			topR := (float64(c00.R)*a00)*(1-wx) + (float64(c10.R)*a10)*wx
			topG := (float64(c00.G)*a00)*(1-wx) + (float64(c10.G)*a10)*wx
			topB := (float64(c00.B)*a00)*(1-wx) + (float64(c10.B)*a10)*wx

			botA := a01*(1-wx) + a11*wx
			botR := (float64(c01.R)*a01)*(1-wx) + (float64(c11.R)*a11)*wx
			botG := (float64(c01.G)*a01)*(1-wx) + (float64(c11.G)*a11)*wx
			botB := (float64(c01.B)*a01)*(1-wx) + (float64(c11.B)*a11)*wx

			outA := topA*(1-wy) + botA*wy
			if outA <= 0.0 {
				dst.SetNRGBA(dx, dy, color.NRGBA{})
				continue
			}

			dst.SetNRGBA(dx, dy, color.NRGBA{
				R: clampByte((topR*(1-wy) + botR*wy) / outA),
				G: clampByte((topG*(1-wy) + botG*wy) / outA),
				B: clampByte((topB*(1-wy) + botB*wy) / outA),
				A: clampByte(outA * 255.0),
			})
		}
	}

	outFile, err := os.Create(filePath)
	if err != nil {
		return
	}
	_ = png.Encode(outFile, dst)
	_ = outFile.Close()
}

// ResolveNativeAppIcon resolves the icon for sourceApp or aumid, caching in memory and persistent disk.
func (a *App) ResolveNativeAppIcon(sourceApp, aumid string) string {
	sApp := strings.TrimSpace(sourceApp)
	sAumid := strings.TrimSpace(aumid)

	if sApp == "" && sAumid == "" {
		return ""
	}

	lowerApp := strings.ToLower(sApp)
	lowerAumid := strings.ToLower(sAumid)
	if strings.Contains(lowerApp, "vinta") || strings.Contains(lowerAumid, "vinta") {
		return ""
	}

	hashKey := computeIconHashKey(sApp, sAumid)

	// 1. Check in-memory LRU cache (includes short-lived negative entries)
	if val, ok := getIconMemory(hashKey); ok {
		return val
	}

	// 2. Request deduplication (singleflight) to prevent concurrent extractions of the same app
	newCall := &iconFlightCall{}
	newCall.wg.Add(1)
	callInterface, loaded := iconFlightGroup.LoadOrStore(hashKey, newCall)
	call := callInterface.(*iconFlightCall)

	if loaded {
		call.wg.Wait()
		return call.val
	}

	defer func() {
		iconFlightGroup.Delete(hashKey)
		call.wg.Done()
	}()

	cacheDir := getIconCacheDir()
	filePath := filepath.Join(cacheDir, hashKey+".png")

	// 3. Check persistent disk cache (rejecting zero-byte or empty files)
	if info, err := os.Stat(filePath); err == nil && info.Size() > 0 {
		if data, err := os.ReadFile(filePath); err == nil && len(data) > 0 {
			uri := "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)
			setIconMemory(hashKey, uri, 0)
			call.val = uri
			return uri
		}
	}

	// 4. Native extraction via C++/WinRT bridge with 2-second timeout
	doneChan := make(chan bool, 1)
	go func() {
		extracted := services.ExtractAppIconToFile(sApp, sAumid, filePath, 128)
		doneChan <- extracted
	}()

	select {
	case success := <-doneChan:
		if success {
			normalizeIconFile(filePath)
			if data, err := os.ReadFile(filePath); err == nil && len(data) > 0 {
				uri := "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)
				setIconMemory(hashKey, uri, 0)
				call.val = uri
				return uri
			}
		}
	case <-time.After(2 * time.Second):
		// Extraction timed out; degrade gracefully
	}

	// Cache negative result briefly to avoid thrashing C++/WinRT on missing icons
	setIconMemory(hashKey, "", iconNegativeTTL)
	call.val = ""
	return ""
}

// GetAppIcon is the Wails frontend binding to fetch the native application icon as a data URI.
func (a *App) GetAppIcon(sourceApp string, aumid string) string {
	return a.ResolveNativeAppIcon(sourceApp, aumid)
}
