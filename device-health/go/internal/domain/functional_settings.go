package domain

import (
	"time"
)

// StationName is an alias for DeviceName as they use the same validation rules.
type StationName = DeviceName

// FunctionalSettings are the settings that the service operates by, including the HealthThresholdSettings.
// FunctionalSettings implicitly implements HealthThresholdsInterface.
type FunctionalSettings struct {
	minimumTemperature   Temperature
	maximumTemperature   Temperature
	offlineThreshold     time.Duration
	postingPeriodSeconds int
	stationIdentifier    StationName
	logSanitizedContent  bool
}

// NewFunctionalSettingsFromData creates a FunctionalSettings object from the data in the settings file.
// It accepts native types and validates them by creating validated domain types.
// Returns ErrNonFiniteTemperature from NewTemperature if any of the temperatures are invalid.
// Returns ErrInvertedTemperatureRange from NewHealthThresholdSettings in the minimum temperature is greater than the maximum temperature.
// Returns ErrNonPositivePeriod if either offlineThresholdSeconds or postingPeriodSeconds is less than or equal to zero.
// Returns ErrInvalidStationIdentifier if the station name is empty, or too long, or contains invalid characters.
func NewFunctionalSettingsFromData(minimum, maximum float64, offlineThresholdSeconds, postingPeriodSeconds int, stationIdentifier string, logSanitizedContent bool) (FunctionalSettings, error) {
	minimumTemperature, err := NewTemperature(minimum)
	if err != nil {
		return FunctionalSettings{}, err
	}
	maximumTemperature, err := NewTemperature(maximum)
	if err != nil {
		return FunctionalSettings{}, err
	}
	thresholds, err := NewHealthThresholdSettings(minimumTemperature, maximumTemperature, offlineThresholdSeconds)
	if err != nil {
		return FunctionalSettings{}, err
	}
	if postingPeriodSeconds <= 0 {
		return FunctionalSettings{}, ErrNonPositivePeriod
	}
	stationID, err := NewDeviceName(stationIdentifier)
	if err != nil {
		return FunctionalSettings{}, ErrInvalidStationIdentifier
	}

	return FunctionalSettings{
		minimumTemperature:   thresholds.MinimumTemperature(),
		maximumTemperature:   thresholds.MaximumTemperature(),
		offlineThreshold:     thresholds.OfflineThreshold(),
		postingPeriodSeconds: postingPeriodSeconds,
		stationIdentifier:    stationID,
		logSanitizedContent:  logSanitizedContent,
	}, nil
}

// MinimumTemperature returns the minimum temperature of the object's range
func (s FunctionalSettings) MinimumTemperature() Temperature { return s.minimumTemperature }

// MaximumTemperature returns the maximum temperature of the object's range
func (s FunctionalSettings) MaximumTemperature() Temperature { return s.maximumTemperature }

// OfflineThreshold returns the offlineThreshold setting of the object.
// A device is not offline when the age of the most current reading is exactly equal to the threshold.
// A device becomes offline when the most current reading is older than the threshold
func (s FunctionalSettings) OfflineThreshold() time.Duration { return s.offlineThreshold }

// PostingPeriodSeconds defines in seconds the expected interval between device postings
func (s FunctionalSettings) PostingPeriodSeconds() int { return s.postingPeriodSeconds }

// StationIdentifier is a StationName object that contains a string that identifies
// the instance of the service. StationName obeys the same naming rules as DeviceName.
func (s FunctionalSettings) StationIdentifier() StationName { return s.stationIdentifier }

// LogSanitizedContent controls whether sanitized details are included in logs
func (s FunctionalSettings) LogSanitizedContent() bool { return s.logSanitizedContent }
