// Package backend provides the optional, non-injecting Game Mode FPS monitor.
package backend

import (
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows"
)

var (
	advapi32           = syscall.NewLazyDLL("advapi32.dll")
	procStartTraceW    = advapi32.NewProc("StartTraceW")
	procControlTraceW  = advapi32.NewProc("ControlTraceW")
	procEnableTraceEx2 = advapi32.NewProc("EnableTraceEx2")
	procOpenTraceW     = advapi32.NewProc("OpenTraceW")
	procProcessTrace   = advapi32.NewProc("ProcessTrace")
	procCloseTrace     = advapi32.NewProc("CloseTrace")
)

const (
	etwSessionName            = "VintaGameModeFPS"
	eventTraceControlStop     = 1
	eventTraceRealTimeMode    = 0x00000100
	eventControlCodeEnable    = 1
	traceLevelInformation     = 4
	wnodeFlagTracedGUID       = 0x00020000
	invalidTraceHandle        = ^uintptr(0)
	errorAlreadyExists        = 183
	dxgiPresentStartEventID   = 42
	dxgiPresentMultiEventID   = 43
	dxgKrnlPresentInfoEventID = 184
)

var (
	// Microsoft-Windows-DXGI {CA11C036-0102-4A2D-A6AD-F03CFED5D3C9}
	dxgiProviderGUID = windows.GUID{
		Data1: 0xCA11C036,
		Data2: 0x0102,
		Data3: 0x4A2D,
		Data4: [8]byte{0xA6, 0xAD, 0xF0, 0x3C, 0xFE, 0xD5, 0xD3, 0xC9},
	}

	fpsMu          sync.Mutex
	fpsRunning     bool
	fpsTraceHandle = invalidTraceHandle
	fpsSessionHnd  uintptr
	fpsStopCh      chan struct{}
	fpsFrameCount  atomic.Uint64
)

type wnodeHeader struct {
	BufferSize        uint32
	ProviderID        uint32
	HistoricalContext uint64
	TimeStamp         int64
	GUID              windows.GUID
	ClientContext     uint32
	Flags             uint32
}

type eventTraceProperties struct {
	Wnode             wnodeHeader
	BufferSize        uint32
	MinimumBuffers    uint32
	MaximumBuffers    uint32
	MaximumFileSize   uint32
	LogFileMode       uint32
	FlushTimer        uint32
	EnableFlags       uint32
	AgeLimit          int32
	NumberOfBuffers   uint32
	FreeBuffers       uint32
	EventsLost        uint32
	LogBuffersWritten uint32
	LogFileNameOffset uint32
	LoggerNameOffset  uint32
}

type eventHeader struct {
	Size            uint16
	HeaderType      uint16
	Flags           uint16
	EventProperty   uint16
	ThreadID        uint32
	ProcessID       uint32
	TimeStamp       int64
	ProviderID      windows.GUID
	EventDescriptor struct {
		ID      uint16
		Version uint8
		Channel uint8
		Level   uint8
		Opcode  uint8
		Task    uint16
		Keyword uint64
	}
	KernelTime uint32
	UserTime   uint32
	ActivityID windows.GUID
}

type eventRecord struct {
	EventHeader eventHeader
	BufferCtx   struct {
		ProcessorNumber uint8
		Alignment       uint8
		LoggerID        uint16
	}
	ExtendedDataCount uint16
	UserDataLength    uint16
	ExtendedData      uintptr
	UserData          uintptr
	UserContext       uintptr
}

type eventTraceLogfileW struct {
	LogFileName         *uint16
	LoggerName          *uint16
	CurrentTime         int64
	BuffersRead         uint32
	ProcessTraceMode    uint32
	CurrentEvent        [88]byte
	LogfileHeader       [280]byte
	BufferCallback      uintptr
	BufferSize          uint32
	Filled              uint32
	EventsLost          uint32
	EventRecordCallback uintptr
	IsKernelTrace       uint32
	Context             uintptr
}

func emitFpsEvent(fps int, available bool) {
	if app := application.Get(); app != nil && app.Event != nil {
		app.Event.Emit("gamemode:fps", map[string]any{
			"fps":       fps,
			"available": available,
		})
	}
}

func buildTracePropertiesBuffer(sessionName *uint16) ([]byte, *eventTraceProperties) {
	nameBytes := (len(windows.UTF16PtrToString(sessionName)) + 1) * 2
	propSize := int(unsafe.Sizeof(eventTraceProperties{})) + nameBytes + 64
	buf := make([]byte, propSize)
	props := (*eventTraceProperties)(unsafe.Pointer(&buf[0]))
	props.Wnode.BufferSize = uint32(propSize)
	props.Wnode.Flags = wnodeFlagTracedGUID
	props.Wnode.ClientContext = 1 // QPC
	props.BufferSize = 64
	props.MinimumBuffers = 2
	props.MaximumBuffers = 8
	props.LogFileMode = eventTraceRealTimeMode
	props.FlushTimer = 1
	props.LoggerNameOffset = uint32(unsafe.Sizeof(eventTraceProperties{}))
	return buf, props
}

func fpsEventRecordCallback(rec *eventRecord) uintptr {
	if rec == nil {
		return 0
	}
	id := rec.EventHeader.EventDescriptor.ID
	if id == dxgiPresentStartEventID || id == dxgiPresentMultiEventID || id == dxgKrnlPresentInfoEventID {
		fpsFrameCount.Add(1)
	}
	return 0
}

// SetGameModeFpsMonitor starts or stops the non-injecting ETW Present counter for Game Mode.
func (a *App) SetGameModeFpsMonitor(enabled bool) {
	if !enabled {
		a.stopGameModeFpsMonitor()
		return
	}

	fpsMu.Lock()
	if fpsRunning {
		fpsMu.Unlock()
		return
	}
	fpsRunning = true
	stopCh := make(chan struct{})
	fpsStopCh = stopCh
	fpsFrameCount.Store(0)
	fpsMu.Unlock()

	go runGameModeFpsMonitor(stopCh)
}

func (a *App) stopGameModeFpsMonitor() {
	fpsMu.Lock()
	wasRunning := fpsRunning
	fpsRunning = false
	stopCh := fpsStopCh
	fpsStopCh = nil
	sessHnd := fpsSessionHnd
	fpsSessionHnd = 0
	traceHnd := fpsTraceHandle
	fpsTraceHandle = invalidTraceHandle
	fpsMu.Unlock()

	if stopCh != nil {
		close(stopCh)
	}
	if traceHnd != invalidTraceHandle && traceHnd != 0 {
		_, _, _ = procCloseTrace.Call(traceHnd)
	}
	if sessHnd != 0 {
		sessionNamePtr := windows.StringToUTF16Ptr(etwSessionName)
		buf, props := buildTracePropertiesBuffer(sessionNamePtr)
		_, _, _ = procControlTraceW.Call(
			sessHnd,
			uintptr(unsafe.Pointer(sessionNamePtr)),
			uintptr(unsafe.Pointer(props)),
			eventTraceControlStop,
		)
		_ = buf
	}
	if wasRunning {
		emitFpsEvent(0, false)
	}
}

func runGameModeFpsMonitor(stopCh chan struct{}) {
	sessionNamePtr := windows.StringToUTF16Ptr(etwSessionName)
	buf, props := buildTracePropertiesBuffer(sessionNamePtr)

	var sessionHandle uintptr
	ret, _, _ := procStartTraceW.Call(
		uintptr(unsafe.Pointer(&sessionHandle)),
		uintptr(unsafe.Pointer(sessionNamePtr)),
		uintptr(unsafe.Pointer(props)),
	)
	if ret == errorAlreadyExists {
		stopBuf, stopProps := buildTracePropertiesBuffer(sessionNamePtr)
		_, _, _ = procControlTraceW.Call(
			0,
			uintptr(unsafe.Pointer(sessionNamePtr)),
			uintptr(unsafe.Pointer(stopProps)),
			eventTraceControlStop,
		)
		_ = stopBuf
		ret, _, _ = procStartTraceW.Call(
			uintptr(unsafe.Pointer(&sessionHandle)),
			uintptr(unsafe.Pointer(sessionNamePtr)),
			uintptr(unsafe.Pointer(props)),
		)
	}
	_ = buf

	if ret != 0 || sessionHandle == 0 {
		fpsMu.Lock()
		fpsRunning = false
		fpsStopCh = nil
		fpsMu.Unlock()
		emitFpsEvent(0, false)
		return
	}

	retEnable, _, _ := procEnableTraceEx2.Call(
		sessionHandle,
		uintptr(unsafe.Pointer(&dxgiProviderGUID)),
		eventControlCodeEnable,
		traceLevelInformation,
		0xFFFFFFFFFFFFFFFF,
		0,
		0,
		0,
	)
	if retEnable != 0 {
		stopBuf, stopProps := buildTracePropertiesBuffer(sessionNamePtr)
		_, _, _ = procControlTraceW.Call(
			sessionHandle,
			uintptr(unsafe.Pointer(sessionNamePtr)),
			uintptr(unsafe.Pointer(stopProps)),
			eventTraceControlStop,
		)
		_ = stopBuf
		fpsMu.Lock()
		fpsRunning = false
		fpsStopCh = nil
		fpsMu.Unlock()
		emitFpsEvent(0, false)
		return
	}

	var logfile eventTraceLogfileW
	logfile.LoggerName = sessionNamePtr
	logfile.ProcessTraceMode = 0x10000000 | 0x00000100 // PROCESS_TRACE_MODE_EVENT_RECORD | PROCESS_TRACE_MODE_REAL_TIME
	logfile.EventRecordCallback = syscall.NewCallback(fpsEventRecordCallback)

	traceHnd, _, _ := procOpenTraceW.Call(uintptr(unsafe.Pointer(&logfile)))
	if traceHnd == invalidTraceHandle || traceHnd == 0 {
		stopBuf, stopProps := buildTracePropertiesBuffer(sessionNamePtr)
		_, _, _ = procControlTraceW.Call(
			sessionHandle,
			uintptr(unsafe.Pointer(sessionNamePtr)),
			uintptr(unsafe.Pointer(stopProps)),
			eventTraceControlStop,
		)
		_ = stopBuf
		fpsMu.Lock()
		fpsRunning = false
		fpsStopCh = nil
		fpsMu.Unlock()
		emitFpsEvent(0, false)
		return
	}

	fpsMu.Lock()
	if !fpsRunning {
		fpsMu.Unlock()
		_, _, _ = procCloseTrace.Call(traceHnd)
		stopBuf, stopProps := buildTracePropertiesBuffer(sessionNamePtr)
		_, _, _ = procControlTraceW.Call(
			sessionHandle,
			uintptr(unsafe.Pointer(sessionNamePtr)),
			uintptr(unsafe.Pointer(stopProps)),
			eventTraceControlStop,
		)
		_ = stopBuf
		return
	}
	fpsSessionHnd = sessionHandle
	fpsTraceHandle = traceHnd
	fpsMu.Unlock()

	go func() {
		_, _, _ = procProcessTrace.Call(
			uintptr(unsafe.Pointer(&traceHnd)),
			1,
			0,
			0,
		)
	}()

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-stopCh:
			return
		case <-ticker.C:
			frames := fpsFrameCount.Swap(0)
			if frames > 0 {
				emitFpsEvent(int(frames), true)
			}
		}
	}
}
