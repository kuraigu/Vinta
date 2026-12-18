package services

import (
	"encoding/json"
	"sync"
	"time"
)

var (
	hardwareWatchMu     sync.Mutex
	hardwareWatchCancel chan struct{}
	hardwareWatchWG     sync.WaitGroup
)

func startHardwareWatch() {
	hardwareWatchMu.Lock()
	defer hardwareWatchMu.Unlock()
	if hardwareWatchCancel != nil {
		return
	}
	cancel := make(chan struct{})
	hardwareWatchCancel = cancel
	hardwareWatchWG.Add(1)
	go func() {
		defer hardwareWatchWG.Done()
		runHardwareWatch(cancel)
	}()
}

func stopHardwareWatch() {
	hardwareWatchMu.Lock()
	cancel := hardwareWatchCancel
	hardwareWatchCancel = nil
	hardwareWatchMu.Unlock()
	if cancel != nil {
		close(cancel)
		hardwareWatchWG.Wait()
	}
}

// runHardwareWatch samples wireless and battery state, emitting an event only on change.
func runHardwareWatch(cancel <-chan struct{}) {
	wirelessTicker := time.NewTicker(20 * time.Second)
	batteryTicker := time.NewTicker(30 * time.Second)
	defer wirelessTicker.Stop()
	defer batteryTicker.Stop()

	var lastWireless string
	var lastBattery string

	sampleWireless := func() {
		if IsAppHidden() {
			return
		}
		status := GetWirelessStatus()
		encoded, err := json.Marshal(status)
		if err != nil {
			return
		}
		key := string(encoded)
		if key == lastWireless {
			return
		}
		lastWireless = key
		emitFrontendEvent("wireless-status", status)
	}

	sampleBattery := func() {
		if IsAppHidden() {
			return
		}
		status := GetBatteryStatus()
		encoded, err := json.Marshal(status)
		if err != nil {
			return
		}
		key := string(encoded)
		if key == lastBattery {
			return
		}
		lastBattery = key
		emitFrontendEvent("battery-status", status)
	}

	for {
		select {
		case <-cancel:
			return
		case <-wirelessTicker.C:
			sampleWireless()
		case <-batteryTicker.C:
			sampleBattery()
		}
	}
}
