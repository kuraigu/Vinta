// Package services provides Windows WMI display brightness controls.
package services

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const brightnessPowerShellTimeout = 5 * time.Second

var (
	brightnessMu      sync.Mutex
	brightnessRunning bool
	brightnessPending = -1
	brightnessLastOK  bool
)

// DisplayBrightnessStatus reports whether internal display brightness control is available and its level.
type DisplayBrightnessStatus struct {
	Supported bool `json:"supported"`
	Level     int  `json:"level"`
}

// GetDisplayBrightness reads the current monitor brightness level via Windows WMI.
// Returns Supported: false cleanly on desktop monitors that do not expose WmiMonitorBrightness.
func GetDisplayBrightness() DisplayBrightnessStatus {
	ctx, cancel := context.WithTimeout(context.Background(), brightnessPowerShellTimeout)
	defer cancel()
	cmd := exec.CommandContext(
		ctx,
		"powershell",
		"-NoProfile",
		"-NonInteractive",
		"-Command",
		"(Get-CimInstance -Namespace root/WMI -ClassName WmiMonitorBrightness -ErrorAction Stop | Select-Object -First 1 -ExpandProperty CurrentBrightness)",
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	if err != nil {
		return DisplayBrightnessStatus{Supported: false, Level: 0}
	}
	raw := strings.TrimSpace(string(out))
	if raw == "" {
		return DisplayBrightnessStatus{Supported: false, Level: 0}
	}
	level, err := strconv.Atoi(raw)
	if err != nil {
		return DisplayBrightnessStatus{Supported: false, Level: 0}
	}
	if level < 0 {
		level = 0
	} else if level > 100 {
		level = 100
	}
	return DisplayBrightnessStatus{Supported: true, Level: level}
}

func applyDisplayBrightness(level int) bool {
	script := fmt.Sprintf(
		"$m = Get-CimInstance -Namespace root/WMI -ClassName WmiMonitorBrightnessMethods -ErrorAction Stop | Select-Object -First 1; if ($null -eq $m) { exit 1 }; Invoke-CimMethod -InputObject $m -MethodName WmiSetBrightness -Arguments @{ Timeout = 1; Brightness = %d } | Out-Null",
		level,
	)
	ctx, cancel := context.WithTimeout(context.Background(), brightnessPowerShellTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Run() == nil
}

// SetDisplayBrightness sets the monitor brightness percentage (0-100) via Windows WMI,
// coalescing overlapping slider drags so only the latest requested value runs next.
func SetDisplayBrightness(level int) bool {
	if level < 0 {
		level = 0
	} else if level > 100 {
		level = 100
	}
	brightnessMu.Lock()
	if brightnessRunning {
		brightnessPending = level
		brightnessMu.Unlock()
		return brightnessLastOK
	}
	brightnessRunning = true
	brightnessPending = level
	brightnessMu.Unlock()

	ok := false
	for {
		brightnessMu.Lock()
		next := brightnessPending
		brightnessPending = -1
		if next < 0 {
			brightnessRunning = false
			brightnessLastOK = ok
			brightnessMu.Unlock()
			return ok
		}
		brightnessMu.Unlock()
		ok = applyDisplayBrightness(next)
	}
}
