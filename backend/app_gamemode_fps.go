// Package backend provides the optional, non-injecting Game Mode FPS monitor.
package backend

import (
	"math"
	"os/user"
	"runtime"
	"sort"
	"strings"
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
	errorAccessDenied         = 5
	errorAlreadyExists        = 183
	dxgiPresentStartEventID   = 42
	dxgiPresentMultiEventID   = 43
	dxgKrnlPresentInfoEventID = 184
	dxgiEventsKeyword         = 0x2
)

var (
	// Microsoft-Windows-DXGI {CA11C036-0102-4A2D-A6AD-F03CFED5D3C9}
	dxgiProviderGUID = windows.GUID{
		Data1: 0xCA11C036,
		Data2: 0x0102,
		Data3: 0x4A2D,
		Data4: [8]byte{0xA6, 0xAD, 0xF0, 0x3C, 0xFE, 0xD5, 0xD3, 0xC9},
	}

	// Microsoft-Windows-DxgKrnl {802EC45A-1E99-4B83-9920-87C98277BA9D}
	dxgKrnlProviderGUID = windows.GUID{
		Data1: 0x802EC45A,
		Data2: 0x1E99,
		Data3: 0x4B83,
		Data4: [8]byte{0x99, 0x20, 0x87, 0xC9, 0x82, 0x77, 0xBA, 0x9D},
	}

	fpsMu           sync.Mutex
	fpsRunning      bool
	fpsTraceHandle  = invalidTraceHandle
	fpsSessionHnd   uintptr
	fpsStopCh       chan struct{}
	fpsFrameCount   atomic.Uint64
	fpsTargetPID    atomic.Uint32
	fpsLastDxgiNs   atomic.Int64
	fpsCallbackOnce sync.Once
	fpsCallbackPtr  uintptr
	fpsSamplesMu    sync.Mutex
	fpsLastFrameNs  int64
	fpsFrameDeltas  []float64
)

const maxFpsDeltaSamples = 512

func getFpsRecordCallback() uintptr {
	fpsCallbackOnce.Do(func() {
		fpsCallbackPtr = syscall.NewCallback(fpsEventRecordCallback)
	})
	return fpsCallbackPtr
}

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

func emitFpsEvent(fps int, available bool, permissionRequired bool, onePercentLow int, stutters int, avgFrameMs float64, p99FrameMs float64) {
	if app := application.Get(); app != nil && app.Event != nil {
		app.Event.Emit("gamemode:fps", map[string]any{
			"fps":                fps,
			"available":          available,
			"permissionRequired": permissionRequired,
			"onePercentLow":      onePercentLow,
			"stutters":           stutters,
			"avgFrameMs":         avgFrameMs,
			"p99FrameMs":         p99FrameMs,
		})
	}
}

func roundOneDecimal(v float64) float64 {
	if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return math.Round(v*10) / 10
}

func computeFramePacingMetrics(deltasMs []float64) (onePercentLow int, stutters int, avgFrameMs float64, p99FrameMs float64) {
	n := len(deltasMs)
	if n == 0 {
		return 0, 0, 0, 0
	}

	var sum float64
	for _, d := range deltasMs {
		sum += d
	}
	avgFrameMs = roundOneDecimal(sum / float64(n))

	sorted := make([]float64, n)
	copy(sorted, deltasMs)
	sort.Float64s(sorted)

	p99Idx := int(float64(n-1) * 0.99)
	p99Ms := sorted[p99Idx]
	p99FrameMs = roundOneDecimal(p99Ms)

	if n < 10 {
		return 0, 0, avgFrameMs, p99FrameMs
	}

	median := sorted[n/2]
	if p99Ms > 0 {
		onePercentLow = int(1000.0 / p99Ms)
	}
	hitchThreshold := median * 2.0
	if hitchThreshold < 16.0 {
		hitchThreshold = 16.0
	}
	for _, d := range sorted {
		if d > hitchThreshold {
			stutters++
		}
	}
	return onePercentLow, stutters, avgFrameMs, p99FrameMs
}

// EnableGameModeFpsPermission triggers a one-time UAC prompt to add the current Windows
// user to the built-in "Performance Log Users" group so non-admin ETW FPS tracking works
// after the next sign-in.
func (a *App) EnableGameModeFpsPermission() error {
	cur, err := user.Current()
	if err != nil || cur.Username == "" {
		return err
	}
	verb, _ := syscall.UTF16PtrFromString("runas")
	exe, _ := syscall.UTF16PtrFromString("net.exe")
	params, _ := syscall.UTF16PtrFromString(`localgroup "Performance Log Users" "` + cur.Username + `" /add`)
	shell32 := syscall.NewLazyDLL("shell32.dll")
	ret, _, callErr := shell32.NewProc("ShellExecuteW").Call(
		0,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(exe)),
		uintptr(unsafe.Pointer(params)),
		0,
		0,
	)
	if ret <= 32 {
		return callErr
	}
	return nil
}

// CheckGameModeFpsPermission probes whether the current user has rights to start
// the DXGI ETW session needed for non-injecting FPS monitoring.
func (a *App) CheckGameModeFpsPermission() bool {
	fpsMu.Lock()
	alreadyRunning := fpsRunning
	fpsMu.Unlock()
	if alreadyRunning {
		return true
	}

	probeName := windows.StringToUTF16Ptr(etwSessionName + "Probe")
	buf, props := buildTracePropertiesBuffer(probeName)
	var sessHandle uintptr
	ret, _, _ := procStartTraceW.Call(
		uintptr(unsafe.Pointer(&sessHandle)),
		uintptr(unsafe.Pointer(probeName)),
		uintptr(unsafe.Pointer(props)),
	)
	_ = buf
	if ret == errorAccessDenied {
		return false
	}
	if ret != 0 && ret != errorAlreadyExists {
		return false
	}
	if ret == 0 && sessHandle != 0 {
		stopBuf, stopProps := buildTracePropertiesBuffer(probeName)
		_, _, _ = procControlTraceW.Call(
			sessHandle,
			uintptr(unsafe.Pointer(probeName)),
			uintptr(unsafe.Pointer(stopProps)),
			eventTraceControlStop,
		)
		_ = stopBuf
	}
	return true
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

func findPIDByExeName(exeName string) uint32 {
	target := strings.ToLower(strings.TrimSpace(exeName))
	if target == "" {
		return 0
	}
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return 0
	}
	defer func() { _ = windows.CloseHandle(snap) }()

	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	if err := windows.Process32First(snap, &entry); err != nil {
		return 0
	}
	for {
		name := strings.ToLower(windows.UTF16ToString(entry.ExeFile[:]))
		if name == target {
			return entry.ProcessID
		}
		if err := windows.Process32Next(snap, &entry); err != nil {
			break
		}
	}
	return 0
}

// SetGameModeFpsTargetExe updates which game process PID the ETW FPS counter tracks.
func (a *App) SetGameModeFpsTargetExe(exeName string) {
	pid := findPIDByExeName(exeName)
	if pid == 0 {
		fg, _, _ := procGetForegroundWindow.Call()
		if fg != 0 {
			pid = winPID(fg)
		}
	}
	prev := fpsTargetPID.Swap(pid)
	if prev != pid {
		fpsFrameCount.Store(0)
		fpsLastDxgiNs.Store(0)
		fpsSamplesMu.Lock()
		fpsLastFrameNs = 0
		fpsFrameDeltas = nil
		fpsSamplesMu.Unlock()
	}
}

func fpsEventRecordCallback(rec *eventRecord) uintptr {
	if rec == nil {
		return 0
	}
	targetPID := fpsTargetPID.Load()
	if targetPID != 0 && rec.EventHeader.ProcessID != targetPID {
		return 0
	}
	id := rec.EventHeader.EventDescriptor.ID
	provider := rec.EventHeader.ProviderID

	isDxgi := provider == dxgiProviderGUID && (id == dxgiPresentStartEventID || id == dxgiPresentMultiEventID)
	isDxgKrnl := provider == dxgKrnlProviderGUID && id == dxgKrnlPresentInfoEventID
	if !isDxgi && !isDxgKrnl {
		return 0
	}

	nowNs := time.Now().UnixNano()

	if isDxgi {
		fpsLastDxgiNs.Store(nowNs)
	} else {
		// Avoid double-counting when DXGI present events are already arriving for the target process.
		lastDxgi := fpsLastDxgiNs.Load()
		if lastDxgi > 0 && nowNs-lastDxgi < int64(2*time.Second) {
			return 0
		}
	}

	fpsFrameCount.Add(1)
	fpsSamplesMu.Lock()
	if fpsLastFrameNs > 0 {
		deltaMs := float64(nowNs-fpsLastFrameNs) / 1e6
		if deltaMs >= 0.2 && deltaMs <= 1000.0 && len(fpsFrameDeltas) < maxFpsDeltaSamples {
			fpsFrameDeltas = append(fpsFrameDeltas, deltaMs)
		}
	}
	fpsLastFrameNs = nowNs
	fpsSamplesMu.Unlock()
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
		runtime.KeepAlive(buf)
	}
	if wasRunning {
		fpsSamplesMu.Lock()
		fpsLastFrameNs = 0
		fpsFrameDeltas = nil
		fpsSamplesMu.Unlock()
		emitFpsEvent(0, false, false, 0, 0, 0, 0)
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
		runtime.KeepAlive(stopBuf)
		ret, _, _ = procStartTraceW.Call(
			uintptr(unsafe.Pointer(&sessionHandle)),
			uintptr(unsafe.Pointer(sessionNamePtr)),
			uintptr(unsafe.Pointer(props)),
		)
	}
	runtime.KeepAlive(buf)

	if ret != 0 || sessionHandle == 0 {
		fpsMu.Lock()
		if fpsStopCh == stopCh {
			fpsRunning = false
			fpsStopCh = nil
		}
		fpsMu.Unlock()
		emitFpsEvent(0, false, ret == errorAccessDenied, 0, 0, 0, 0)
		return
	}

	retEnable, _, _ := procEnableTraceEx2.Call(
		sessionHandle,
		uintptr(unsafe.Pointer(&dxgiProviderGUID)),
		eventControlCodeEnable,
		traceLevelInformation,
		dxgiEventsKeyword,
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
		runtime.KeepAlive(stopBuf)
		fpsMu.Lock()
		if fpsStopCh == stopCh {
			fpsRunning = false
			fpsStopCh = nil
		}
		fpsMu.Unlock()
		emitFpsEvent(0, false, retEnable == errorAccessDenied, 0, 0, 0, 0)
		return
	}

	// Best-effort DxgKrnl provider for DX9/OpenGL/Vulkan and swapchains that bypass DXGI event 42.
	_, _, _ = procEnableTraceEx2.Call(
		sessionHandle,
		uintptr(unsafe.Pointer(&dxgKrnlProviderGUID)),
		eventControlCodeEnable,
		traceLevelInformation,
		0xFFFFFFFFFFFFFFFF,
		0,
		0,
		0,
	)

	var logfile eventTraceLogfileW
	logfile.LoggerName = sessionNamePtr
	logfile.ProcessTraceMode = 0x10000000 | 0x00000100 // PROCESS_TRACE_MODE_EVENT_RECORD | PROCESS_TRACE_MODE_REAL_TIME
	logfile.EventRecordCallback = getFpsRecordCallback()

	traceHnd, _, _ := procOpenTraceW.Call(uintptr(unsafe.Pointer(&logfile)))
	if traceHnd == invalidTraceHandle || traceHnd == 0 {
		stopBuf, stopProps := buildTracePropertiesBuffer(sessionNamePtr)
		_, _, _ = procControlTraceW.Call(
			sessionHandle,
			uintptr(unsafe.Pointer(sessionNamePtr)),
			uintptr(unsafe.Pointer(stopProps)),
			eventTraceControlStop,
		)
		runtime.KeepAlive(stopBuf)
		fpsMu.Lock()
		if fpsStopCh == stopCh {
			fpsRunning = false
			fpsStopCh = nil
		}
		fpsMu.Unlock()
		emitFpsEvent(0, false, false, 0, 0, 0, 0)
		return
	}

	fpsMu.Lock()
	if !fpsRunning || fpsStopCh != stopCh {
		fpsMu.Unlock()
		_, _, _ = procCloseTrace.Call(traceHnd)
		stopBuf, stopProps := buildTracePropertiesBuffer(sessionNamePtr)
		_, _, _ = procControlTraceW.Call(
			sessionHandle,
			uintptr(unsafe.Pointer(sessionNamePtr)),
			uintptr(unsafe.Pointer(stopProps)),
			eventTraceControlStop,
		)
		runtime.KeepAlive(stopBuf)
		return
	}
	fpsSessionHnd = sessionHandle
	fpsTraceHandle = traceHnd
	fpsMu.Unlock()
	emitFpsEvent(0, true, false, 0, 0, 0, 0)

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

	idleTicks := 0
	selfPID := windows.GetCurrentProcessId()

	for {
		select {
		case <-stopCh:
			return
		case <-ticker.C:
			frames := fpsFrameCount.Swap(0)
			fpsSamplesMu.Lock()
			samples := fpsFrameDeltas
			fpsFrameDeltas = nil
			fpsSamplesMu.Unlock()
			if frames > 0 {
				idleTicks = 0
				onePercentLow, stutters, avgFrameMs, p99FrameMs := computeFramePacingMetrics(samples)
				emitFpsEvent(int(frames), true, false, onePercentLow, stutters, avgFrameMs, p99FrameMs)
				continue
			}

			idleTicks++
			if idleTicks >= 3 {
				// Fall back to the active foreground PID when a launcher/wrapper PID emits no frames.
				fg, _, _ := procGetForegroundWindow.Call()
				if fg != 0 {
					fgPID := winPID(fg)
					if fgPID != 0 && fgPID != selfPID && fgPID != fpsTargetPID.Load() {
						fpsTargetPID.Store(fgPID)
						fpsLastDxgiNs.Store(0)
					}
				}
				emitFpsEvent(0, true, false, 0, 0, 0, 0)
			}
		}
	}
}
