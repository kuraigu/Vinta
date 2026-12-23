// Package backend provides native Windows Shell OLE drag-and-drop for the Vinta File Shelf.
package backend

import (
	"fmt"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows"
)

var (
	iidIUnknown = windows.GUID{
		Data1: 0x00000000,
		Data2: 0x0000,
		Data3: 0x0000,
		Data4: [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46},
	}
	iidIDataObject = windows.GUID{
		Data1: 0x0000010e,
		Data2: 0x0000,
		Data3: 0x0000,
		Data4: [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46},
	}
	iidIDropSource = windows.GUID{
		Data1: 0x00000121,
		Data2: 0x0000,
		Data3: 0x0000,
		Data4: [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46},
	}
	iidIEnumFORMATETC = windows.GUID{
		Data1: 0x00000103,
		Data2: 0x0000,
		Data3: 0x0000,
		Data4: [8]byte{0xC0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x46},
	}
	clsidDragDropHelper = windows.GUID{
		Data1: 0x4657278a,
		Data2: 0x411b,
		Data3: 0x11d2,
		Data4: [8]byte{0x83, 0x9a, 0x00, 0xc0, 0x4f, 0xd9, 0x18, 0xd0},
	}
	iidIDragSourceHelper = windows.GUID{
		Data1: 0xde5bf786,
		Data2: 0x477a,
		Data3: 0x11d2,
		Data4: [8]byte{0x83, 0x9d, 0x00, 0xc0, 0x4f, 0xd9, 0x18, 0xd0},
	}
)

type shDragImage struct {
	cx            int32
	cy            int32
	ptOffsetX     int32
	ptOffsetY     int32
	hbmpDragImage uintptr
	crColorKey    uint32
	_             [4]byte
}

type formatEtc struct {
	cfFormat uint16
	_        [6]byte
	ptd      uintptr
	dwAspect uint32
	lindex   int32
	tymed    uint32
	_        [4]byte
}

type stgMedium struct {
	tymed          uint32
	_              [4]byte
	hGlobal        uintptr
	pUnkForRelease uintptr
}

type dropFilesHeader struct {
	pFiles uint32
	ptX    int32
	ptY    int32
	fNC    int32
	fWide  int32
}

type comDropSourceVtbl struct {
	QueryInterface    uintptr
	AddRef            uintptr
	Release           uintptr
	QueryContinueDrag uintptr
	GiveFeedback      uintptr
}

type comDropSource struct {
	lpVtbl *comDropSourceVtbl
}

type comEnumFormatEtcVtbl struct {
	QueryInterface uintptr
	AddRef         uintptr
	Release        uintptr
	Next           uintptr
	Skip           uintptr
	Reset          uintptr
	Clone          uintptr
}

type comEnumFormatEtc struct {
	lpVtbl *comEnumFormatEtcVtbl
	index  uint32
}

type comDataObjectVtbl struct {
	QueryInterface        uintptr
	AddRef                uintptr
	Release               uintptr
	GetData               uintptr
	GetDataHere           uintptr
	QueryGetData          uintptr
	GetCanonicalFormatEtc uintptr
	SetData               uintptr
	EnumFormatEtc         uintptr
	DAdvise               uintptr
	DUnadvise             uintptr
	EnumDAdvise           uintptr
}

type comDataObject struct {
	lpVtbl *comDataObjectVtbl
}

var (
	comDragOnce         sync.Once
	dropSourceVtbl      comDropSourceVtbl
	dropSourceInst      comDropSource
	enumFormatEtcVtbl   comEnumFormatEtcVtbl
	dataObjectVtbl      comDataObjectVtbl
	activeDragMu        sync.RWMutex
	activeDragPaths     []string
	enumPoolMu          sync.Mutex
	activeEnums         []*comEnumFormatEtc
	dragSessionMu       sync.Mutex
	dragSessionActive   bool
	dragCancelRequested atomic.Bool
	activeIslandMu      sync.RWMutex
	activeIslandHwnd    uintptr
	activeIslandRects   []pillHitBounds
	isDragOverIsland    atomic.Bool
	hasLeftIsland       atomic.Bool
)

// isCursorOverIsland checks whether the cursor is currently over Vinta's island bounds.
func isCursorOverIsland() bool {
	var curPt point32
	if res, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&curPt))); res == 0 {
		return false
	}

	activeIslandMu.RLock()
	hwnd := activeIslandHwnd
	rects := activeIslandRects
	activeIslandMu.RUnlock()

	if hwnd == 0 || len(rects) == 0 {
		return false
	}

	clientPt := curPt
	if res, _, _ := procScreenToClient.Call(hwnd, uintptr(unsafe.Pointer(&clientPt))); res == 0 {
		return false
	}

	for _, r := range rects {
		if clientPt.X >= r.left && clientPt.X <= r.right &&
			clientPt.Y >= r.top && clientPt.Y <= r.bottom {
			return true
		}
	}
	return false
}

func initCOMDragObjects() {
	comDragOnce.Do(func() {
		dropSourceVtbl = comDropSourceVtbl{
			QueryInterface: syscall.NewCallback(func(this uintptr, riid *windows.GUID, ppv *uintptr) uintptr {
				if ppv == nil {
					return ePointer
				}
				if riid != nil && (*riid == iidIUnknown || *riid == iidIDropSource) {
					*ppv = this
					return sOK
				}
				*ppv = 0
				return eNoInterface
			}),
			AddRef: syscall.NewCallback(func(_ uintptr) uintptr {
				return 1
			}),
			Release: syscall.NewCallback(func(_ uintptr) uintptr {
				return 1
			}),
			QueryContinueDrag: syscall.NewCallback(func(_ uintptr, fEscapePressed int32, grfKeyState uint32) uintptr {
				if fEscapePressed != 0 || dragCancelRequested.Load() {
					return dragdropSCancel
				}
				if escState, _, _ := procGetAsyncKeyState.Call(0x1B); (escState & 0x8000) != 0 {
					return dragdropSCancel
				}

				// Right-clicking while left-dragging cancels the drag
				if (grfKeyState&0x0001) != 0 && (grfKeyState&0x0002) != 0 {
					return dragdropSCancel
				}

				// When the left mouse button is released, complete the drop (or cancel if over island)
				if (grfKeyState & 0x0001) == 0 {
					if isCursorOverIsland() {
						return dragdropSCancel
					}
					return dragdropSDrop
				}
				return sOK
			}),
			GiveFeedback: syscall.NewCallback(func(_ uintptr, _ uint32) uintptr {
				over := isCursorOverIsland()
				if !over {
					hasLeftIsland.Store(true)
				}

				draggedBack := over && hasLeftIsland.Load()
				prev := isDragOverIsland.Swap(draggedBack)
				if draggedBack != prev {
					if app := application.Get(); app != nil && app.Event != nil {
						app.Event.Emit("fileshelf:drag-over-shelf", draggedBack)
					}
				}

				if draggedBack {
					hCursor, _, _ := procLoadCursorW.Call(0, 32512) // IDC_NO
					if hCursor != 0 {
						_, _, _ = procSetCursor.Call(hCursor)
						return sOK
					}
				}
				return dragdropSDefault
			}),
		}
		dropSourceInst.lpVtbl = &dropSourceVtbl

		enumFormatEtcVtbl = comEnumFormatEtcVtbl{
			QueryInterface: syscall.NewCallback(func(this uintptr, riid *windows.GUID, ppv *uintptr) uintptr {
				if ppv == nil {
					return ePointer
				}
				if riid != nil && (*riid == iidIUnknown || *riid == iidIEnumFORMATETC) {
					*ppv = this
					return sOK
				}
				*ppv = 0
				return eNoInterface
			}),
			AddRef: syscall.NewCallback(func(_ uintptr) uintptr {
				return 1
			}),
			Release: syscall.NewCallback(func(_ uintptr) uintptr {
				return 1
			}),
			Next: syscall.NewCallback(func(this uintptr, celt uint32, rgelt *formatEtc, pceltFetched *uint32) uintptr {
				if rgelt == nil {
					return ePointer
				}
				//nolint:govet // Win32 COM this pointer
				enumObj := (*comEnumFormatEtc)(unsafe.Pointer(this))
				if enumObj.index == 0 && celt >= 1 {
					*rgelt = formatEtc{
						cfFormat: cfHDrop,
						ptd:      0,
						dwAspect: dvaspectContent,
						lindex:   -1,
						tymed:    tymedHGlobal,
					}
					enumObj.index = 1
					if pceltFetched != nil {
						*pceltFetched = 1
					}
					if celt == 1 {
						return sOK
					}
					return sFalse
				}
				if pceltFetched != nil {
					*pceltFetched = 0
				}
				return sFalse
			}),
			Skip: syscall.NewCallback(func(this uintptr, celt uint32) uintptr {
				//nolint:govet // Win32 COM this pointer
				enumObj := (*comEnumFormatEtc)(unsafe.Pointer(this))
				enumObj.index += celt
				if enumObj.index > 1 {
					return sFalse
				}
				return sOK
			}),
			Reset: syscall.NewCallback(func(this uintptr) uintptr {
				//nolint:govet // Win32 COM this pointer
				enumObj := (*comEnumFormatEtc)(unsafe.Pointer(this))
				enumObj.index = 0
				return sOK
			}),
			Clone: syscall.NewCallback(func(this uintptr, ppEnum *uintptr) uintptr {
				if ppEnum == nil {
					return ePointer
				}
				//nolint:govet // Win32 COM this pointer
				orig := (*comEnumFormatEtc)(unsafe.Pointer(this))
				cloned := &comEnumFormatEtc{
					lpVtbl: &enumFormatEtcVtbl,
					index:  orig.index,
				}
				enumPoolMu.Lock()
				activeEnums = append(activeEnums, cloned)
				enumPoolMu.Unlock()
				*ppEnum = uintptr(unsafe.Pointer(cloned))
				return sOK
			}),
		}

		dataObjectVtbl = comDataObjectVtbl{
			QueryInterface: syscall.NewCallback(func(this uintptr, riid *windows.GUID, ppv *uintptr) uintptr {
				if ppv == nil {
					return ePointer
				}
				if riid != nil && (*riid == iidIUnknown || *riid == iidIDataObject) {
					*ppv = this
					return sOK
				}
				*ppv = 0
				return eNoInterface
			}),
			AddRef: syscall.NewCallback(func(_ uintptr) uintptr {
				return 1
			}),
			Release: syscall.NewCallback(func(_ uintptr) uintptr {
				return 1
			}),
			GetData: syscall.NewCallback(func(_ uintptr, pFormatEtc *formatEtc, pMedium *stgMedium) uintptr {
				if pFormatEtc == nil || pMedium == nil {
					return ePointer
				}
				if pFormatEtc.cfFormat != cfHDrop {
					return dvEFormatEtc
				}
				if pFormatEtc.dwAspect != 0 && (pFormatEtc.dwAspect&dvaspectContent) == 0 {
					return dvEDvaspect
				}
				if (pFormatEtc.tymed & tymedHGlobal) == 0 {
					return dvETymed
				}
				activeDragMu.RLock()
				paths := make([]string, len(activeDragPaths))
				copy(paths, activeDragPaths)
				activeDragMu.RUnlock()

				hGlobal := buildCFHDropMedium(paths)
				if hGlobal == 0 {
					return dvEFormatEtc
				}
				pMedium.tymed = tymedHGlobal
				pMedium.hGlobal = hGlobal
				pMedium.pUnkForRelease = 0
				return sOK
			}),
			GetDataHere: syscall.NewCallback(func(_ uintptr, _ *formatEtc, _ *stgMedium) uintptr {
				return eNotImpl
			}),
			QueryGetData: syscall.NewCallback(func(_ uintptr, pFormatEtc *formatEtc) uintptr {
				if pFormatEtc == nil {
					return ePointer
				}
				if pFormatEtc.cfFormat != cfHDrop {
					return dvEFormatEtc
				}
				if pFormatEtc.dwAspect != 0 && (pFormatEtc.dwAspect&dvaspectContent) == 0 {
					return dvEDvaspect
				}
				if (pFormatEtc.tymed & tymedHGlobal) == 0 {
					return dvETymed
				}
				return sOK
			}),
			GetCanonicalFormatEtc: syscall.NewCallback(func(_ uintptr, _ *formatEtc, pFormatEtcOut *formatEtc) uintptr {
				if pFormatEtcOut == nil {
					return ePointer
				}
				pFormatEtcOut.ptd = 0
				return 0x00040130 // DATA_S_SAMEFORMATETC
			}),
			SetData: syscall.NewCallback(func(_ uintptr, _ *formatEtc, _ *stgMedium, _ int32) uintptr {
				return sOK
			}),
			EnumFormatEtc: syscall.NewCallback(func(_ uintptr, dwDirection uint32, ppEnumFormatEtc *uintptr) uintptr {
				if ppEnumFormatEtc == nil {
					return ePointer
				}
				if dwDirection != datadirGet {
					*ppEnumFormatEtc = 0
					return eNotImpl
				}
				enumInst := &comEnumFormatEtc{
					lpVtbl: &enumFormatEtcVtbl,
					index:  0,
				}
				enumPoolMu.Lock()
				activeEnums = append(activeEnums, enumInst)
				enumPoolMu.Unlock()
				*ppEnumFormatEtc = uintptr(unsafe.Pointer(enumInst))
				return sOK
			}),
			DAdvise: syscall.NewCallback(func(_ uintptr, _ *formatEtc, _ uint32, _ uintptr, _ *uint32) uintptr {
				return oleEAdviseNotSupp
			}),
			DUnadvise: syscall.NewCallback(func(_ uintptr, _ uint32) uintptr {
				return oleEAdviseNotSupp
			}),
			EnumDAdvise: syscall.NewCallback(func(_ uintptr, _ *uintptr) uintptr {
				return oleEAdviseNotSupp
			}),
		}
	})
}

// buildCFHDropMedium allocates a global memory block containing a DROPFILES header and double-null-terminated UTF-16 file paths.
func buildCFHDropMedium(paths []string) uintptr {
	var utf16Units []uint16
	for _, p := range paths {
		encoded, err := syscall.UTF16FromString(p)
		if err != nil || len(encoded) == 0 {
			continue
		}
		utf16Units = append(utf16Units, encoded...)
	}
	if len(utf16Units) == 0 {
		return 0
	}
	// Append final terminating null character for the double-null-terminated list
	utf16Units = append(utf16Units, 0)

	headerSize := unsafe.Sizeof(dropFilesHeader{})
	payloadBytes := uintptr(len(utf16Units) * 2)
	totalBytes := headerSize + payloadBytes

	hGlobal, _, _ := procGlobalAlloc.Call(gmemMoveable|gmemZeroInit, totalBytes)
	if hGlobal == 0 {
		return 0
	}

	ptr, _, _ := procGlobalLock.Call(hGlobal)
	if ptr == 0 {
		_, _, _ = procGlobalFree.Call(hGlobal)
		return 0
	}

	//nolint:govet // Win32 HGLOBAL memory layout
	header := (*dropFilesHeader)(unsafe.Pointer(ptr))
	header.pFiles = uint32(headerSize)
	header.fWide = 1

	//nolint:govet // Win32 HGLOBAL memory layout
	dstSlice := unsafe.Slice((*uint16)(unsafe.Pointer(ptr+headerSize)), len(utf16Units))
	copy(dstSlice, utf16Units)

	_, _, _ = procGlobalUnlock.Call(hGlobal)
	return hGlobal
}

// buildUnicodeTextMedium allocates a global memory block containing null-terminated UTF-16 text.
func buildUnicodeTextMedium(text string) uintptr {
	encoded, err := syscall.UTF16FromString(text)
	if err != nil || len(encoded) == 0 {
		return 0
	}
	totalBytes := uintptr(len(encoded) * 2)
	hGlobal, _, _ := procGlobalAlloc.Call(gmemMoveable|gmemZeroInit, totalBytes)
	if hGlobal == 0 {
		return 0
	}
	ptr, _, _ := procGlobalLock.Call(hGlobal)
	if ptr == 0 {
		_, _, _ = procGlobalFree.Call(hGlobal)
		return 0
	}
	//nolint:govet // Win32 HGLOBAL memory layout
	dstSlice := unsafe.Slice((*uint16)(unsafe.Pointer(ptr)), len(encoded))
	copy(dstSlice, encoded)
	_, _, _ = procGlobalUnlock.Call(hGlobal)
	return hGlobal
}

// createShellDataObject builds a native Windows Shell IDataObject for the specified file paths
// using SHCreateShellItemArrayFromIDLists and BindToHandler(BHID_DataObject),
// falling back to the internal CF_HDROP COM data object if Shell initialization fails.
func createShellDataObject(paths []string) (uintptr, func(), error) {
	initCOMDragObjects()

	activeDragMu.Lock()
	activeDragPaths = paths
	activeDragMu.Unlock()

	var pidls []uintptr
	for _, p := range paths {
		u16, err := syscall.UTF16PtrFromString(p)
		if err != nil {
			continue
		}
		var pidl uintptr
		var sfgao uint32
		hr, _, _ := procSHParseDisplayName.Call(
			uintptr(unsafe.Pointer(u16)),
			0,
			uintptr(unsafe.Pointer(&pidl)),
			0,
			uintptr(unsafe.Pointer(&sfgao)),
		)
		if int32(hr) >= 0 && pidl != 0 {
			pidls = append(pidls, pidl)
		}
	}

	freePidls := func() {
		for _, pidl := range pidls {
			_, _, _ = procCoTaskMemFree.Call(pidl)
		}
	}

	if len(pidls) > 0 {
		// The root must be the desktop (an empty ITEMIDLIST), not NULL. With a NULL root,
		// SHCreateDataObject returns an object with no formats and every drop target rejects it.
		var desktopPidl uint16
		var shellDataObj uintptr
		hr, _, _ := procSHCreateDataObject.Call(
			uintptr(unsafe.Pointer(&desktopPidl)),
			uintptr(len(pidls)),
			uintptr(unsafe.Pointer(&pidls[0])),
			0,
			uintptr(unsafe.Pointer(&iidIDataObject)),
			uintptr(unsafe.Pointer(&shellDataObj)),
		)
		if int32(hr) >= 0 && shellDataObj != 0 {
			cleanup := func() {
				//nolint:govet // Win32 COM vtable invocation
				objVtbl := *(*uintptr)(unsafe.Pointer(shellDataObj))
				//nolint:govet // Win32 COM vtable invocation
				objRelease := *(*uintptr)(unsafe.Pointer(objVtbl + 2*unsafe.Sizeof(uintptr(0))))
				_, _, _ = syscall.SyscallN(objRelease, shellDataObj)
				freePidls()
			}
			return shellDataObj, cleanup, nil
		}
	}
	freePidls()

	dataObjInst := &comDataObject{
		lpVtbl: &dataObjectVtbl,
	}
	cleanup := func() {
		goruntime.KeepAlive(dataObjInst)
		enumPoolMu.Lock()
		activeEnums = nil
		enumPoolMu.Unlock()
	}
	return uintptr(unsafe.Pointer(dataObjInst)), cleanup, nil
}

// attachDragPreviewBitmap creates a 32-bit premultiplied ARGB drag preview card bitmap in memory
// with the file's authentic Windows icon and name, and attaches it via IDragSourceHelper::InitializeFromBitmap.
func attachDragPreviewBitmap(dataObj uintptr, paths []string) {
	if len(paths) == 0 || dataObj == 0 {
		return
	}

	const (
		cardW = 200
		cardH = 50
		rad   = 10
		pad   = 2
	)

	bmi := bitmapInfoHeader{
		biSize:     uint32(unsafe.Sizeof(bitmapInfoHeader{})),
		biWidth:    cardW,
		biHeight:   -cardH, // top-down DIB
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
		return
	}

	//nolint:govet // Win32 DIB memory buffer
	pixels := unsafe.Slice((*uint32)(unsafe.Pointer(bitsPtr)), cardW*cardH)

	// Draw rounded rectangle card into premultiplied ARGB
	setPixelPremul := func(x, y int, r, g, b, a uint8) {
		if x < 0 || x >= cardW || y < 0 || y >= cardH {
			return
		}
		pr := (uint32(r) * uint32(a)) / 255
		pg := (uint32(g) * uint32(a)) / 255
		pb := (uint32(b) * uint32(a)) / 255
		pixels[y*cardW+x] = (uint32(a) << 24) | (pr << 16) | (pg << 8) | pb
	}

	for y := pad; y < cardH-pad; y++ {
		for x := pad; x < cardW-pad; x++ {
			dx, dy := 0, 0
			if x < pad+rad {
				dx = (pad + rad) - x
			} else if x >= cardW-pad-rad {
				dx = x - (cardW - pad - rad - 1)
			}
			if y < pad+rad {
				dy = (pad + rad) - y
			} else if y >= cardH-pad-rad {
				dy = y - (cardH - pad - rad - 1)
			}
			distSq := dx*dx + dy*dy
			if distSq > rad*rad {
				continue
			}
			isBorder := x <= pad+1 || x >= cardW-pad-2 || y <= pad+1 || y >= cardH-pad-2 || distSq >= (rad-2)*(rad-2)
			if isBorder {
				setPixelPremul(x, y, 16, 185, 129, 235) // emerald border
			} else {
				setPixelPremul(x, y, 24, 25, 30, 225) // dark frosted island slate
			}
		}
	}

	// Render the native Windows file icon and filename text using GDI
	hdc, _, _ := procCreateCompatibleDC.Call(0)
	if hdc != 0 {
		oldBmp, _, _ := procSelectObject.Call(hdc, hbmp)

		firstPath := paths[0]
		u16Path, err := syscall.UTF16PtrFromString(firstPath)
		if err == nil {
			var sfi shFileInfoW
			ret, _, _ := procSHGetFileInfoW.Call(
				uintptr(unsafe.Pointer(u16Path)),
				0,
				uintptr(unsafe.Pointer(&sfi)),
				uintptr(unsafe.Sizeof(sfi)),
				0x00000100, // SHGFI_ICON
			)
			if ret != 0 && sfi.hIcon != 0 {
				_, _, _ = procDrawIconEx.Call(hdc, 10, 9, sfi.hIcon, 32, 32, 0, 0, 3)
				_, _, _ = procDestroyIcon.Call(sfi.hIcon)
			}
		}

		fileName := filepath.Base(firstPath)
		u16Text, errText := syscall.UTF16PtrFromString(fileName)
		if errText == nil {
			_, _, _ = procSetBkMode.Call(hdc, 1) // TRANSPARENT
			_, _, _ = procSetTextColor.Call(hdc, 0x00FFFFFF)
			textRight := int32(cardW - 12)
			if len(paths) > 1 {
				textRight = int32(cardW - 38)
			}
			rc := rect32{Left: 48, Top: 8, Right: textRight, Bottom: 42}
			_, _, _ = procDrawTextW.Call(
				hdc,
				uintptr(unsafe.Pointer(u16Text)),
				^uintptr(0),
				uintptr(unsafe.Pointer(&rc)),
				0x00000000|0x00000004|0x00000020|0x00008000, // DT_LEFT | DT_VCENTER | DT_SINGLELINE | DT_END_ELLIPSIS
			)
		}

		_, _, _ = procSelectObject.Call(hdc, oldBmp)
		_, _, _ = procDeleteDC.Call(hdc)
	}

	// Post-process pixels inside the card bounds: ensure icon and text pixels have full premultiplied alpha
	for y := pad; y < cardH-pad; y++ {
		for x := pad; x < cardW-pad; x++ {
			p := pixels[y*cardW+x]
			a := uint8(p >> 24)
			r := uint8(p >> 16)
			g := uint8(p >> 8)
			b := uint8(p)
			if a == 0 && (r != 0 || g != 0 || b != 0) {
				// GDI blitted icon or text pixels with alpha 0; restore alpha to 245 and premultiply
				setPixelPremul(x, y, r, g, b, 245)
			}
		}
	}

	// If dragging multiple files, draw an emerald stack badge in the top-right corner
	if len(paths) > 1 {
		const bx, by, br = cardW - 20, 16, 11
		for y := by - br; y <= by+br; y++ {
			for x := bx - br; x <= bx+br; x++ {
				dx := x - bx
				dy := y - by
				if dx*dx+dy*dy <= br*br {
					setPixelPremul(x, y, 16, 185, 129, 255)
				}
			}
		}

		// Draw file count text into badge
		countStr := fmt.Sprintf("%d", len(paths))
		if u16Count, err := syscall.UTF16PtrFromString(countStr); err == nil {
			hdcBadge, _, _ := procCreateCompatibleDC.Call(0)
			if hdcBadge != 0 {
				oldBmp, _, _ := procSelectObject.Call(hdcBadge, hbmp)
				_, _, _ = procSetBkMode.Call(hdcBadge, 1)
				_, _, _ = procSetTextColor.Call(hdcBadge, 0x00000000) // black text inside emerald badge
				rcBadge := rect32{Left: bx - br, Top: by - br + 1, Right: bx + br, Bottom: by + br + 1}
				_, _, _ = procDrawTextW.Call(
					hdcBadge,
					uintptr(unsafe.Pointer(u16Count)),
					^uintptr(0),
					uintptr(unsafe.Pointer(&rcBadge)),
					0x00000001|0x00000004|0x00000020, // DT_CENTER | DT_VCENTER | DT_SINGLELINE
				)
				_, _, _ = procSelectObject.Call(hdcBadge, oldBmp)
				_, _, _ = procDeleteDC.Call(hdcBadge)
			}
		}
	}

	var dsh uintptr
	hr, _, _ := procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidDragDropHelper)),
		0,
		1, // CLSCTX_INPROC_SERVER
		uintptr(unsafe.Pointer(&iidIDragSourceHelper)),
		uintptr(unsafe.Pointer(&dsh)),
	)
	if int32(hr) < 0 || dsh == 0 {
		_, _, _ = procDeleteObject.Call(hbmp)
		return
	}
	defer func() {
		//nolint:govet // Win32 COM vtable invocation
		dshVtbl := *(*uintptr)(unsafe.Pointer(dsh))
		//nolint:govet // Win32 COM vtable invocation
		dshRelease := *(*uintptr)(unsafe.Pointer(dshVtbl + 2*unsafe.Sizeof(uintptr(0))))
		_, _, _ = syscall.SyscallN(dshRelease, dsh)
	}()

	shdi := shDragImage{
		cx:            int32(cardW),
		cy:            int32(cardH),
		ptOffsetX:     24,
		ptOffsetY:     24,
		hbmpDragImage: hbmp,
		crColorKey:    0xFFFFFFFF,
	}
	//nolint:govet // Win32 COM vtable invocation
	dshVtbl := *(*uintptr)(unsafe.Pointer(dsh))
	//nolint:govet // Win32 COM vtable invocation
	dshInitFromBitmap := *(*uintptr)(unsafe.Pointer(dshVtbl + 3*unsafe.Sizeof(uintptr(0))))
	hrInit, _, _ := syscall.SyscallN(
		dshInitFromBitmap,
		dsh,
		uintptr(unsafe.Pointer(&shdi)),
		dataObj,
	)
	if int32(hrInit) < 0 {
		_, _, _ = procDeleteObject.Call(hbmp)
	}
}

// CancelNativeFileDrag interrupts any in-progress native shell drag-and-drop session.
func (a *App) CancelNativeFileDrag() {
	dragCancelRequested.Store(true)
}

// StartNativeFileDrag initiates a native Windows Shell OLE drag-and-drop operation for the given file paths.
//
// The drag loop runs on the Wails main UI thread. That thread shares its input queue with the
// WebView2 child windows, so DoDragDrop can take over the mouse capture the webview holds from
// the initial click. Running it on any other thread makes Windows cancel the drag immediately.
func (a *App) StartNativeFileDrag(paths []string) error {
	validPaths := make([]string, 0, len(paths))
	for _, raw := range paths {
		clean := filepath.Clean(strings.TrimSpace(raw))
		if clean == "" {
			continue
		}
		if _, err := os.Stat(clean); err == nil {
			validPaths = append(validPaths, clean)
		}
	}
	if len(validPaths) == 0 {
		return fmt.Errorf("no valid files to drag")
	}

	dragSessionMu.Lock()
	if dragSessionActive {
		dragSessionMu.Unlock()
		return nil
	}
	dragSessionActive = true
	dragSessionMu.Unlock()

	initCOMDragObjects()
	dragCancelRequested.Store(false)

	application.InvokeAsync(func() {
		a.runNativeFileDrag(validPaths)
	})
	return nil
}

// runNativeFileDrag performs the modal SHDoDragDrop loop. It must be called on the main UI thread.
func (a *App) runNativeFileDrag(validPaths []string) {
	var hrDrop uintptr
	var effect uint32
	started := false

	hasLeftIsland.Store(false)
	isDragOverIsland.Store(false)

	a.pillHitMu.RLock()
	rects := make([]pillHitBounds, len(a.pillHitRects))
	copy(rects, a.pillHitRects)
	a.pillHitMu.RUnlock()

	activeIslandMu.Lock()
	activeIslandHwnd = a.getHwnd()
	activeIslandRects = rects
	activeIslandMu.Unlock()

	defer func() {
		hasLeftIsland.Store(false)
		if isDragOverIsland.Swap(false) {
			if app := application.Get(); app != nil && app.Event != nil {
				app.Event.Emit("fileshelf:drag-over-shelf", false)
			}
		}

		activeIslandMu.Lock()
		activeIslandHwnd = 0
		activeIslandRects = nil
		activeIslandMu.Unlock()

		removed := resolveDroppedPaths(validPaths, started, hrDrop, effect)
		if app := application.Get(); app != nil && app.Event != nil {
			app.Event.Emit("fileshelf:drag-ended", map[string]interface{}{
				"paths":   removed,
				"dropped": len(removed) > 0,
				"effect":  effect,
			})
		}
		dragSessionMu.Lock()
		dragSessionActive = false
		dragSessionMu.Unlock()
	}()

	// The UI thread is already an STA for WebView2; OleInitialize adds the OLE drag-drop layer.
	if hrInit, _, _ := procOleInitialize.Call(0); int32(hrInit) >= 0 {
		defer func() { _, _, _ = procOleUninitialize.Call() }()
	}

	dataObj, cleanupDataObj, err := createShellDataObject(validPaths)
	if err != nil || dataObj == 0 {
		return
	}
	defer cleanupDataObj()

	attachDragPreviewBitmap(dataObj, validPaths)

	a.setOutboundDragging(true)
	defer a.setOutboundDragging(false)

	if app := application.Get(); app != nil && app.Event != nil {
		app.Event.Emit("fileshelf:drag-started", validPaths)
	}

	started = true
	allowedEffects := uintptr(dropEffectCopy | dropEffectMove | dropEffectLink)

	hrDrop, _, _ = procSHDoDragDrop.Call(
		0,
		dataObj,
		uintptr(unsafe.Pointer(&dropSourceInst)),
		allowedEffects,
		uintptr(unsafe.Pointer(&effect)),
	)
}

// resolveDroppedPaths returns the shelf paths that actually changed location (moved or removed from original path).
func resolveDroppedPaths(paths []string, started bool, hrDrop uintptr, effect uint32) []string {
	if !started || hrDrop == dragdropSCancel {
		return []string{}
	}
	isDrop := hrDrop == dragdropSDrop || hrDrop == sOK
	if !isDrop {
		return []string{}
	}

	// If effect was an explicit move, or if the original file no longer exists at path, clear it
	if effect == dropEffectMove {
		return paths
	}
	moved := make([]string, 0, len(paths))
	for _, p := range paths {
		if _, err := os.Stat(p); os.IsNotExist(err) {
			moved = append(moved, p)
		}
	}
	return moved
}
