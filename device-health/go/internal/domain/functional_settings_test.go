package domain

import (
	"errors"
	"math"
	"testing"
	"time"
)

func TestNewFunctionalSettingsFromData(t *testing.T) {
	cases := []struct {
		name                string
		minimum             float64
		maximum             float64
		offlineThreshold    int
		postingPeriod       int
		stationIdentifier   string
		logSanitizedContent bool
		wantErr             error
	}{
		{"Good Settings", goodMinimumTemperature.Value(), goodMaximumTemperature.Value(), goodOfflineThresholdSeconds, goodPostingPeriodSeconds, goodStationIDValue, goodLogSanitizedContent, nil},
		{"Inverted Temperatures", goodMaximumTemperature.Value(), goodMinimumTemperature.Value(), goodOfflineThresholdSeconds, goodPostingPeriodSeconds, goodStationIDValue, goodLogSanitizedContent, ErrInvertedTemperatureRange},
		{"NaN Min Temperature", math.NaN(), goodMaximumTemperature.Value(), goodOfflineThresholdSeconds, goodPostingPeriodSeconds, goodStationIDValue, goodLogSanitizedContent, ErrNonFiniteTemperature},
		{"NaN Max Temperature", goodMinimumTemperature.Value(), math.NaN(), goodOfflineThresholdSeconds, goodPostingPeriodSeconds, goodStationIDValue, goodLogSanitizedContent, ErrNonFiniteTemperature},
		{"Zero Offline Threshold", goodMinimumTemperature.Value(), goodMaximumTemperature.Value(), 0, goodPostingPeriodSeconds, goodStationIDValue, goodLogSanitizedContent, ErrNonPositivePeriod},
		{"Zero Posting Period", goodMinimumTemperature.Value(), goodMaximumTemperature.Value(), goodOfflineThresholdSeconds, 0, goodStationIDValue, goodLogSanitizedContent, ErrNonPositivePeriod},
		{"Empty Station Identifier", goodMinimumTemperature.Value(), goodMaximumTemperature.Value(), goodOfflineThresholdSeconds, goodPostingPeriodSeconds, "", goodLogSanitizedContent, ErrInvalidStationIdentifier},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actual, err := NewFunctionalSettingsFromData(c.minimum, c.maximum, c.OfflineThreshold(), c.postingPeriod, c.stationIdentifier, c.logSanitizedContent)
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("NewFunctionalSettingsFromData() unexpected error: %v, instead of: %v", err, c.wantErr)
			}
			if c.wantErr == nil {
				if c.minimum != actual.MinimumTemperature().Value() {
					t.Errorf("Wrong minimum temperature %v instead of %v ", actual.MinimumTemperature().Value(), c.minimum)
				}
				if c.maximum != actual.MaximumTemperature().Value() {
					t.Errorf("Wrong maximum temperature %v instead of %v ", actual.MaximumTemperature().Value(), c.maximum)
				}
				if time.Duration(c.offlineThreshold)*time.Second != actual.OfflineThreshold() {
					t.Errorf("Wrong Offline Threshold %v instead of %v ", actual.OfflineThreshold(), c.offlineThreshold)
				}
				if c.postingPeriod != actual.PostingPeriodSeconds() {
					t.Errorf("Wrong posting period %v instead of %v ", actual.PostingPeriodSeconds(), c.postingPeriod)
				}
				if c.stationIdentifier != actual.StationIdentifier().String() {
					t.Errorf("Wrong station identifier %v instead of %v ", actual.StationIdentifier().String(), c.stationIdentifier)
				}
				if c.logSanitizedContent != actual.LogSanitizedContent() {
					t.Errorf("Wrong LogSanitizedContnt %v instead of %v ", c.logSanitizedContent, actual.LogSanitizedContent())
				}
			}
		})
	}
}

func TestEvaluateDeviceHealth_WithFunctionalSettings(t *testing.T) {
	goodSettings, err := NewFunctionalSettingsFromData(goodMinimumTemperature.Value(), goodMaximumTemperature.Value(), goodOfflineThresholdSeconds, goodPostingPeriodSeconds, goodStationIDValue, goodLogSanitizedContent)
	if err != nil {
		t.Fatalf("NewFunctionalSettingsFromData() unexpected error: %v", err)
	}
	goodReading, err := NewReading(readingID, goodDeviceName, goodTemperature, goodTimestamp)
	if err != nil {
		t.Fatalf("Error %v creating reading for functional settings test.", err)
	}
	deviceHealth := EvaluateDeviceHealth(goodTimestamp, &goodReading, goodSettings)
	if deviceHealth.Status() != HEALTHY {
		t.Errorf("Wrong health status %v instead of HEALTHY", deviceHealth.Status())
	}
}
