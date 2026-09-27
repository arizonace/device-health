package domain

import (
	"math"
	"time"
)

const maxOfflineThresholdSeconds = int(math.MaxInt64 / int64(time.Second))

// A HealthThresholdSettings object stores the settings for determining the health of a device.
// A reading value exactly at any of the thresholds is okay.
// A device with a temperature strictly below the minimumTemperature is unhealthy.
// A device with a temperature strictly above the maximumTemperature is unhealthy.
// A device with a most current reading strictly older than offlineThreshold is offline.
type HealthThresholdSettings struct {
	minimumTemperature Temperature
	maximumTemperature Temperature
	offlineThreshold   time.Duration
}

// NewHealthThresholdSettings creates and returns a HealthThresholdSettings object.
// The temperatures are validated to not be in descending order.
// The offlineDurationSeconds must be positive.
// Returns ErrInvertedTemperatureRange when the minimum temperature is greater than the maximum temperature.
// Returns ErrNonPositivePeriod when the offlineDurationSeconds is less than or equal to zero.
func NewHealthThresholdSettings(minimumTemperature Temperature, maximumTemperature Temperature, offlineThresholdSeconds int) (HealthThresholdSettings, error) {
	if minimumTemperature.Value() > maximumTemperature.Value() {
		return HealthThresholdSettings{}, ErrInvertedTemperatureRange
	}
	if offlineThresholdSeconds <= 0 {
		return HealthThresholdSettings{}, ErrNonPositivePeriod
	}
	if offlineThresholdSeconds > maxOfflineThresholdSeconds {
		return HealthThresholdSettings{}, ErrPeriodOverflow
	}
	return HealthThresholdSettings{
		minimumTemperature: minimumTemperature,
		maximumTemperature: maximumTemperature,
		offlineThreshold:   time.Second * time.Duration(offlineThresholdSeconds),
	}, nil
}

// MinimumTemperature returns the minimum temperature of the HealthThresholdSettings's range
func (h HealthThresholdSettings) MinimumTemperature() Temperature { return h.minimumTemperature }

// MaximumTemperature returns the maximum temperature of the HealthThresholdSettings's range
func (h HealthThresholdSettings) MaximumTemperature() Temperature { return h.maximumTemperature }

// OfflineThreshold returns the offlineThreshold setting of the HealthThresholdSettings object.
// A device is not offline when the age of the most current reading is exactly equal to the threshold.
// A device becomes offline when the most current reading is older than the threshold
func (h HealthThresholdSettings) OfflineThreshold() time.Duration { return h.offlineThreshold }
