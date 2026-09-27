package domain

import (
	"errors"
	"testing"
	"time"
)

func TestNewHealthThresholds(t *testing.T) {
	cases := []struct {
		name    string
		minimum Temperature
		maximum Temperature
		seconds int
		wantErr error
	}{
		{"Good Threshold", goodMinimumTemperature, goodMaximumTemperature, goodOfflineThresholdSeconds, nil},
		{"Equal Temperatures", goodMinimumTemperature, goodMinimumTemperature, goodOfflineThresholdSeconds, nil},
		{"Inverted Temperatures", goodMaximumTemperature, goodMinimumTemperature, goodOfflineThresholdSeconds, ErrInvertedTemperatureRange},
		{"Zero Temperatures", explicitZeroTemperature, explicitZeroTemperature, goodOfflineThresholdSeconds, nil},
		{"Shortest Period", goodMinimumTemperature, goodMaximumTemperature, 1, nil},
		{"Zero Seconds", goodMinimumTemperature, goodMaximumTemperature, 0, ErrNonPositivePeriod},
		{"Negative Seconds", goodMinimumTemperature, goodMaximumTemperature, -1, ErrNonPositivePeriod},
		{"Max Seconds", goodMinimumTemperature, goodMaximumTemperature, maxOfflineThresholdSeconds, nil},
		{"Overflow Seconds", goodMinimumTemperature, goodMaximumTemperature, maxOfflineThresholdSeconds + 1, ErrPeriodOverflow},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h, err := NewHealthThresholdSettings(c.minimum, c.maximum, c.seconds)
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("NewHealthThresholdSettings() unexpected error %v, wantErr %v", err, c.wantErr)
			}
			if c.wantErr == nil {
				if h.MinimumTemperature() != c.minimum {
					t.Errorf("Wrong minimum temperature, expected %v got %v", c.minimum, h.MinimumTemperature())
				}
				if h.MaximumTemperature() != c.maximum {
					t.Errorf("Wrong maximum temperature, expected %v got %v", c.maximum, h.MaximumTemperature())
				}
				expectedThreshold := time.Second * time.Duration(c.seconds)
				if expectedThreshold != h.OfflineThreshold() {
					t.Errorf("Wrong offline threshold, expected %v got %v", expectedThreshold, h.OfflineThreshold())
				}
			}
		})
	}
}

func TestEvaluateDeviceHealth_WithHealthThresholdSettings(t *testing.T) {
	goodSettings, err := NewHealthThresholdSettings(goodMinimumTemperature, goodMaximumTemperature, goodOfflineThresholdSeconds)
	if err != nil {
		t.Fatalf("NewHealthThresholdSettings() unexpected error: %v", err)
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

func TestHealthThresholds_ValueEquality(t *testing.T) {
	a, _ := NewHealthThresholdSettings(goodMinimumTemperature, goodMaximumTemperature, goodOfflineThresholdSeconds)
	b, _ := NewHealthThresholdSettings(goodMinimumTemperature, goodMaximumTemperature, goodOfflineThresholdSeconds)
	if a != b {
		t.Error("HealthThresholdSettings objects constructed equally do not compare equal")
	}
}
