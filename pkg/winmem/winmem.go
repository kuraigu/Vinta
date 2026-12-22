// Package winmem provides standalone Windows memory cleaning utilities
// with zero dependencies outside the Go standard library and golang.org/x/sys/windows.
package winmem

import (
	"os"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Options selects which Windows memory regions Clean should attempt to flush or trim.
type Options struct {
	WorkingSets        bool     `json:"workingSets"`
	LowPriorityStandby bool     `json:"lowPriorityStandby"`
	StandbyList        bool     `json:"standbyList"`
	ModifiedPageList   bool     `json:"modifiedPageList"`
	SystemFileCache    bool     `json:"systemFileCache"`
	CombinedPageList   bool     `json:"combinedPageList"`
	RegistryCache      bool     `json:"registryCache"`
	ExcludeProcesses   []string `json:"excludeProcesses"`
}

// Result reports memory availability before and after Clean, along with which actions ran.
type Result struct {
	BeforeAvailableBytes uint64   `json:"beforeAvailableBytes"`
	AfterAvailableBytes  uint64   `json:"afterAvailableBytes"`
	FreedBytes           int64    `json:"freedBytes"`
	Applied              []string `json:"applied"`
	Skipped              []string `json:"skipped"`
}

const (
	systemMemoryListInformation             = 80
	systemCombinePhysicalMemoryInformation  = 130
	systemRegistryReconciliationInformation = 155
	memoryFlushModifiedList                 = 3
	memoryPurgeStandbyList                  = 4
	memoryPurgeLowPriorityStandbyList       = 5
	sePrivilegeEnabled                      = 0x00000002
)

type memoryCombineInformationEx struct {
	Handle        uintptr
	PagesCombined uint64
	Flags         uint32
}

type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

var (
	kernel32                 = syscall.NewLazyDLL("kernel32.dll")
	ntdll                    = syscall.NewLazyDLL("ntdll.dll")
	psapi                    = syscall.NewLazyDLL("psapi.dll")
	procGlobalMemoryStatusEx = kernel32.NewProc("GlobalMemoryStatusEx")
	procSetSystemFileCache   = kernel32.NewProc("SetSystemFileCacheSize")
	procNtSetSystemInfo      = ntdll.NewProc("NtSetSystemInformation")
	procEmptyWorkingSet      = psapi.NewProc("EmptyWorkingSet")
)

func availablePhysicalBytes() uint64 {
	var ms memoryStatusEx
	ms.Length = uint32(unsafe.Sizeof(ms))
	if ret, _, _ := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&ms))); ret == 0 {
		return 0
	}
	return ms.AvailPhys
}

// MemoryLoadPercent returns the current Windows physical memory usage percentage (0-100).
func MemoryLoadPercent() uint32 {
	var ms memoryStatusEx
	ms.Length = uint32(unsafe.Sizeof(ms))
	if ret, _, _ := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&ms))); ret == 0 {
		return 0
	}
	return ms.MemoryLoad
}

func enablePrivilege(name string) bool {
	var token windows.Token
	err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_ADJUST_PRIVILEGES|windows.TOKEN_QUERY, &token)
	if err != nil {
		return false
	}
	defer func() { _ = token.Close() }()

	var luid windows.LUID
	ptr, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return false
	}
	if err := windows.LookupPrivilegeValue(nil, ptr, &luid); err != nil {
		return false
	}

	tp := windows.Tokenprivileges{
		PrivilegeCount: 1,
		Privileges: [1]windows.LUIDAndAttributes{
			{Luid: luid, Attributes: sePrivilegeEnabled},
		},
	}
	return windows.AdjustTokenPrivileges(token, false, &tp, 0, nil, nil) == nil
}

func ntSetMemoryListCommand(cmd int32) bool {
	status, _, _ := procNtSetSystemInfo.Call(
		systemMemoryListInformation,
		uintptr(unsafe.Pointer(&cmd)),
		unsafe.Sizeof(cmd),
	)
	return status == 0
}

func combinePhysicalMemory() bool {
	var info memoryCombineInformationEx
	status, _, _ := procNtSetSystemInfo.Call(
		systemCombinePhysicalMemoryInformation,
		uintptr(unsafe.Pointer(&info)),
		unsafe.Sizeof(info),
	)
	return status == 0
}

func flushRegistryCache() bool {
	status, _, _ := procNtSetSystemInfo.Call(
		systemRegistryReconciliationInformation,
		0,
		0,
	)
	return status == 0
}

func trimWorkingSets(exclude []string) int {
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

	excluded := make(map[string]struct{}, len(exclude))
	for _, name := range exclude {
		norm := strings.ToLower(strings.TrimSpace(name))
		if norm != "" {
			excluded[norm] = struct{}{}
		}
	}

	selfPID := uint32(os.Getpid())
	trimmed := 0
	for {
		pid := entry.ProcessID
		if pid > 4 && pid != selfPID {
			exe := strings.ToLower(windows.UTF16ToString(entry.ExeFile[:]))
			if _, skip := excluded[exe]; !skip {
				h, openErr := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.PROCESS_SET_QUOTA, false, pid)
				if openErr == nil {
					if ret, _, _ := procEmptyWorkingSet.Call(uintptr(h)); ret != 0 {
						trimmed++
					}
					_ = windows.CloseHandle(h)
				}
			}
		}
		if err := windows.Process32Next(snap, &entry); err != nil {
			break
		}
	}
	return trimmed
}

// Clean runs the requested Windows memory cleaning operations and returns
// physical memory availability before and after the pass. Operations that
// require elevation degrade gracefully and are recorded in Result.Skipped.
func Clean(opts Options) (Result, error) {
	before := availablePhysicalBytes()
	res := Result{
		BeforeAvailableBytes: before,
		Applied:              make([]string, 0, 5),
		Skipped:              make([]string, 0, 5),
	}

	if opts.WorkingSets {
		if trimWorkingSets(opts.ExcludeProcesses) > 0 {
			res.Applied = append(res.Applied, "working_sets")
		} else {
			res.Skipped = append(res.Skipped, "working_sets")
		}
	}

	if opts.ModifiedPageList || opts.LowPriorityStandby || opts.StandbyList {
		_ = enablePrivilege("SeProfileSingleProcessPrivilege")
	}

	if opts.ModifiedPageList {
		if ntSetMemoryListCommand(memoryFlushModifiedList) {
			res.Applied = append(res.Applied, "modified_page_list")
		} else {
			res.Skipped = append(res.Skipped, "modified_page_list")
		}
	}

	if opts.LowPriorityStandby {
		if ntSetMemoryListCommand(memoryPurgeLowPriorityStandbyList) {
			res.Applied = append(res.Applied, "low_priority_standby")
		} else {
			res.Skipped = append(res.Skipped, "low_priority_standby")
		}
	}

	if opts.StandbyList {
		if ntSetMemoryListCommand(memoryPurgeStandbyList) {
			res.Applied = append(res.Applied, "standby_list")
		} else {
			res.Skipped = append(res.Skipped, "standby_list")
		}
	}

	if opts.SystemFileCache {
		_ = enablePrivilege("SeIncreaseQuotaPrivilege")
		negOne := ^uintptr(0)
		if ret, _, _ := procSetSystemFileCache.Call(negOne, negOne, 0); ret != 0 {
			res.Applied = append(res.Applied, "system_file_cache")
		} else {
			res.Skipped = append(res.Skipped, "system_file_cache")
		}
	}

	if opts.CombinedPageList {
		_ = enablePrivilege("SeProfileSingleProcessPrivilege")
		if combinePhysicalMemory() {
			res.Applied = append(res.Applied, "combined_page_list")
		} else {
			res.Skipped = append(res.Skipped, "combined_page_list")
		}
	}

	if opts.RegistryCache {
		_ = enablePrivilege("SeProfileSingleProcessPrivilege")
		if flushRegistryCache() {
			res.Applied = append(res.Applied, "registry_cache")
		} else {
			res.Skipped = append(res.Skipped, "registry_cache")
		}
	}

	after := availablePhysicalBytes()
	res.AfterAvailableBytes = after
	if after >= before {
		res.FreedBytes = int64(after - before)
	}
	return res, nil
}
