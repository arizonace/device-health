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
		{"Good Settings", goodMinimumTemperature.Value(), goodMaximumTemperature.Value(), goodOfflineThresholdSeconds, goodPostingPeriodSeconds, goodStationIDValue, true, nil},
		{"False LogSanitizedContent", goodMinimumTemperature.Value(), goodMaximumTemperature.Value(), goodOfflineThresholdSeconds, goodPostingPeriodSeconds, goodStationIDValue, false, nil},
		{"Inverted Temperatures", goodMaximumTemperature.Value(), goodMinimumTemperature.Value(), goodOfflineThresholdSeconds, goodPostingPeriodSeconds, goodStationIDValue, true, ErrInvertedTemperatureRange},
		{"NaN Min Temperature", math.NaN(), goodMaximumTemperature.Value(), goodOfflineThresholdSeconds, goodPostingPeriodSeconds, goodStationIDValue, true, ErrNonFiniteTemperature},
		{"Neg Inf Min Temperature", math.Inf(-1), goodMaximumTemperature.Value(), goodOfflineThresholdSeconds, goodPostingPeriodSeconds, goodStationIDValue, true, ErrNonFiniteTemperature},
		{"Pos Inv Min Temperature", math.Inf(1), goodMaximumTemperature.Value(), goodOfflineThresholdSeconds, goodPostingPeriodSeconds, goodStationIDValue, true, ErrNonFiniteTemperature},
		{"NaN Max Temperature", goodMinimumTemperature.Value(), math.NaN(), goodOfflineThresholdSeconds, goodPostingPeriodSeconds, goodStationIDValue, true, ErrNonFiniteTemperature},
		{"Neg Inf Max Temperature", goodMinimumTemperature.Value(), math.Inf(-1), goodOfflineThresholdSeconds, goodPostingPeriodSeconds, goodStationIDValue, true, ErrNonFiniteTemperature},
		{"Pos Inf Max Temperature", goodMinimumTemperature.Value(), math.Inf(1), goodOfflineThresholdSeconds, goodPostingPeriodSeconds, goodStationIDValue, true, ErrNonFiniteTemperature},
		{"Max Temperature Extremes", -math.MaxFloat64, math.MaxFloat64, goodOfflineThresholdSeconds, goodPostingPeriodSeconds, goodStationIDValue, true, nil},
		{"Equal Zero Temperatures", 0, 0, goodOfflineThresholdSeconds, goodPostingPeriodSeconds, goodStationIDValue, true, nil},
		{"Zero Offline Threshold", goodMinimumTemperature.Value(), goodMaximumTemperature.Value(), 0, goodPostingPeriodSeconds, goodStationIDValue, true, ErrNonPositivePeriod},
		{"Negative Offline Threshold", goodMinimumTemperature.Value(), goodMaximumTemperature.Value(), -1, goodPostingPeriodSeconds, goodStationIDValue, true, ErrNonPositivePeriod},
		{"Max Offline Threshold", goodMinimumTemperature.Value(), goodMaximumTemperature.Value(), maxOfflineThresholdSeconds, goodPostingPeriodSeconds, goodStationIDValue, true, nil},
		{"Overflow Offline Threshold", goodMinimumTemperature.Value(), goodMaximumTemperature.Value(), maxOfflineThresholdSeconds + 1, goodPostingPeriodSeconds, goodStationIDValue, true, ErrPeriodOverflow},
		{"Zero Posting Period", goodMinimumTemperature.Value(), goodMaximumTemperature.Value(), goodOfflineThresholdSeconds, 0, goodStationIDValue, true, ErrNonPositivePeriod},
		{"Negative Posting Period", goodMinimumTemperature.Value(), goodMaximumTemperature.Value(), goodOfflineThresholdSeconds, -1, goodStationIDValue, true, ErrNonPositivePeriod},
		{"Empty Station Identifier", goodMinimumTemperature.Value(), goodMaximumTemperature.Value(), goodOfflineThresholdSeconds, goodPostingPeriodSeconds, "", true, ErrInvalidStationIdentifier},
		{"Bad Station Identifier", goodMinimumTemperature.Value(), goodMaximumTemperature.Value(), goodOfflineThresholdSeconds, goodPostingPeriodSeconds, "^bad-name$", true, ErrInvalidStationIdentifier},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actual, err := NewFunctionalSettingsFromData(c.minimum, c.maximum, c.offlineThreshold, c.postingPeriod, c.stationIdentifier, c.logSanitizedContent)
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
					t.Errorf("Wrong LogSanitizedContent %v instead of %v ", c.logSanitizedContent, actual.LogSanitizedContent())
				}
			}
		})
	}
}

func TestEvaluateDeviceHealth_WithFunctionalSettings(t *testing.T) {
	goodSettings, err := NewFunctionalSettingsFromData(goodMinimumTemperature.Value(), goodMaximumTemperature.Value(), goodOfflineThresholdSeconds, goodPostingPeriodSeconds, goodStationIDValue, true)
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

func TestFunctionalSettings_ValueEquality(t *testing.T) {
	a, err := NewFunctionalSettingsFromData(goodMinimumTemperature.Value(), goodMaximumTemperature.Value(), goodOfflineThresholdSeconds, goodPostingPeriodSeconds, goodStationIDValue, true)
	if err != nil {
		t.Fatalf("NewFunctionalSettingsFromData() unexpected error: %v", err)
	}
	b, err := NewFunctionalSettingsFromData(goodMinimumTemperature.Value(), goodMaximumTemperature.Value(), goodOfflineThresholdSeconds, goodPostingPeriodSeconds, goodStationIDValue, true)
	if err != nil {
		t.Fatalf("NewFunctionalSettingsFromData() unexpected error: %v", err)
	}
	if a != b {
		t.Error("FunctionalSettings constructed equally do not compare equal.")
	}
}
