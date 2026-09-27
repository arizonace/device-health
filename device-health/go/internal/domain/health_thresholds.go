package domain

import (
	"math"
	"time"
)

const maxOfflineThresholdSeconds = int(math.MaxInt64 / int64(time.Second))

// A HealthThresholds object stores the settings for determining the health of a device.
// A reading value exactly at any of the thresholds is okay.
// A device with a temperature strictly below the minimumTemperature is unhealthy.
// A device with a temperature strictly above the maximumTemperature is unhealthy.
// A device with a most current reading strictly older than offlineThreshold is offline.
type HealthThresholds struct {
	minimumTemperature Temperature
	maximumTemperature Temperature
	offlineThreshold   time.Duration
}

// NewHealthThresholds creates and returns a HealthThresholds object.
// The temperatures are validated to not be in descending order.
// The offlineDurationSeconds must be positive.
// Returns ErrInvertedTemperatureRange when the minimum temperature is greater than the maximum temperature.
// Returns ErrNonPositivePeriod when the offlineDurationSeconds is less than or equal to zero.
func NewHealthThresholds(minimumTemperature Temperature, maximumTemperature Temperature, offlineThresholdSeconds int) (HealthThresholds, error) {
	if minimumTemperature.Value() > maximumTemperature.Value() {
		return HealthThresholds{}, ErrInvertedTemperatureRange
	}
	if offlineThresholdSeconds <= 0 {
		return HealthThresholds{}, ErrNonPositivePeriod
	}
	if offlineThresholdSeconds > maxOfflineThresholdSeconds {
		return HealthThresholds{}, ErrPeriodOverflow
	}
	return HealthThresholds{
		minimumTemperature: minimumTemperature,
		maximumTemperature: maximumTemperature,
		offlineThreshold:   time.Second * time.Duration(offlineThresholdSeconds),
	}, nil
}

// MinimumTemperature returns the minimum temperature of the HealthThresholds's range
func (h HealthThresholds) MinimumTemperature() Temperature { return h.minimumTemperature }

// MaximumTemperature returns the maximum temperature of the HealthThresholds's range
func (h HealthThresholds) MaximumTemperature() Temperature { return h.maximumTemperature }

// OfflineThreshold returns the offlineThreshold setting of the HealthThresholds object.
// A device is not offline when the age of the most current reading is exactly equal to the threshold.
// A device becomes offline when the most current reading is older than the threshold
func (h HealthThresholds) OfflineThreshold() time.Duration { return h.offlineThreshold }
