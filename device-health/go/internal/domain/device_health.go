package domain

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
func EvaluateDeviceHealth(now Timestamp, current *Reading, thresholds HealthThreshold) DeviceHealth {
	if current == nil {
		return DeviceHealth{status: UNKNOWN, lastReadingIfKnown: nil}
	}
	age := now.Value().Sub(current.timestamp.Value())
	if age > thresholds.offlineThreshold {
		return DeviceHealth{status: OFFLINE, lastReadingIfKnown: current}
	}
	if current.Temperature().Value() >= thresholds.minimumTemperature.Value() && current.Temperature().Value() <= thresholds.maximumTemperature.Value() {
		return DeviceHealth{status: HEALTHY, lastReadingIfKnown: current}
	} else {
		return DeviceHealth{status: UNHEALTHY, lastReadingIfKnown: current}
	}
}
