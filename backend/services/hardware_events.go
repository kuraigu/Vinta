package services

import (
	"encoding/json"
	"sync"
	"time"
)

var (
	hardwareWatchMu     sync.Mutex
	hardwareWatchCancel chan struct{}
	hardwareWatchDone   chan struct{}
)

func startHardwareWatch() {
	hardwareWatchMu.Lock()
	defer hardwareWatchMu.Unlock()
	if hardwareWatchCancel != nil {
		return
	}
	cancel := make(chan struct{})
	done := make(chan struct{})
	hardwareWatchCancel = cancel
	hardwareWatchDone = done
	go func() {
		defer close(done)
		runHardwareWatch(cancel)
	}()
}

func stopHardwareWatch() {
	hardwareWatchMu.Lock()
	cancel := hardwareWatchCancel
	done := hardwareWatchDone
	hardwareWatchCancel = nil
	hardwareWatchDone = nil
	hardwareWatchMu.Unlock()
	if cancel != nil {
		close(cancel)
		if done != nil {
			<-done
		}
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
