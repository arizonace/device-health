package domain

import (
	"fmt"
)

// DeviceHealth contains the result of evaluating the latest reading for a device
// See the comments for HealthStatus for what each of the statuses mean.
// The reading on which the status is based is included if present.
// There is no reading if the last status is UNKNOWN
type DeviceHealth struct {
	status             HealthStatus
	lastReadingIfKnown *Reading
}

// EvaluateDeviceHealth evaluates the current reading for a device against the age and temperature thresholds
// It returns a DeviceHealth object with the status and, if present, the reading on which the status is based.
func EvaluateDeviceHealth(now Timestamp, current *Reading, thresholds HealthThresholds) DeviceHealth {
	if current == nil {
		return DeviceHealth{status: UNKNOWN, lastReadingIfKnown: nil}
	}
	age := now.Value().Sub(current.timestamp.Value())
	if age > thresholds.OfflineThreshold() {
		return DeviceHealth{status: OFFLINE, lastReadingIfKnown: current}
	}
	if current.Temperature().Value() >= thresholds.MinimumTemperature().Value() && current.Temperature().Value() <= thresholds.MaximumTemperature().Value() {
		return DeviceHealth{status: HEALTHY, lastReadingIfKnown: current}
	} else {
		return DeviceHealth{status: UNHEALTHY, lastReadingIfKnown: current}
	}
}

// Status represents the health status of the device at the reading
func (h DeviceHealth) Status() HealthStatus { return h.status }

// LastReading returns the reading on which Status is based, if there is one.
func (h DeviceHealth) LastReading() *Reading { return h.lastReadingIfKnown }

func (h DeviceHealth) String() string { return fmt.Sprintf("(%s:%v)", h.status, h.lastReadingIfKnown) }
