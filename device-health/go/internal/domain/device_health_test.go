package domain

import (
	"testing"
	"time"
)

func TestEvaluateDeviceHealth_UnknownDevice(t *testing.T) {
	actual := EvaluateDeviceHealth(goodTimestamp, nil, goodHealthThresholds)
	if actual.status != UNKNOWN {
		t.Errorf("Got unexpected status: %v instead of UNKNOWN", actual.status)
	}
	if actual.lastReadingIfKnown != nil {
		t.Error("Got unexpected lastReadingIfKnown for UNKNOWN status")
	}
}

func TestEvaluateDeviceHealth_AgainstGoodThreshold(t *testing.T) {
	tooCold := goodMinimumTemperature.Value() - 1 // just below the minimum
	borderLineCold := goodMinimumTemperature.Value()
	almostTooCold := goodMinimumTemperature.Value() + 1 // just above the minimum
	tooHot := goodMaximumTemperature.Value() + 1        // just above the maximum
	borderLineHot := goodMaximumTemperature.Value()
	almostTooHot := goodMaximumTemperature.Value() - 1 // just below the maximum
	tooOld := goodOfflineThresholdSeconds + 1          // just over the age limit

	cases := []struct {
		name        string
		ageSeconds  int
		temperature float64
		wantStatus  HealthStatus
	}{
		{"Healthy", 0, goodTempVal, HEALTHY},
		{"Almost Too Old", goodOfflineThresholdSeconds - 1, goodTempVal, HEALTHY},
		{"Borderline Old", goodOfflineThresholdSeconds, goodTempVal, HEALTHY},
		{"Too Old", tooOld, goodTempVal, OFFLINE},
		{"Almost Too Cold", 0, almostTooCold, HEALTHY},
		{"Borderline Cold", 0, borderLineCold, HEALTHY},
		{"Too Cold", 0, tooCold, UNHEALTHY},
		{"Almost Too Hot", 0, almostTooHot, HEALTHY},
		{"Borderline Hot", 0, borderLineHot, HEALTHY},
		{"Too Hot", 0, tooHot, UNHEALTHY},
		{"Too Old And Too Cold is Offline", tooOld, tooCold, OFFLINE},
		{"Too Old And Too Hot is Offline", tooOld, tooHot, OFFLINE},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			reading := ageAndTempTestReading(c.ageSeconds, c.temperature)
			actual := EvaluateDeviceHealth(goodTimestamp, &reading, goodHealthThresholds)
			if actual.status != c.wantStatus {
				t.Errorf("Got unexpected status: %v instead of %v", actual.status, c.wantStatus)
			}
			if &reading != actual.lastReadingIfKnown {
				t.Error("Got unexpected lastReadingIfKnown pointer value.")
			}
		})
	}
}

func TestEvaluateDeviceHealth_AgainstTightTemperatureThresholds(t *testing.T) {
	// Make a HealthThresholdSettings using equal temperatures and minimum period
	threshold, _ := NewHealthThresholdSettings(goodTemperature, goodTemperature, 1)
	reading := ageAndTempTestReading(0, goodTemperature.Value())
	actual := EvaluateDeviceHealth(goodTimestamp, &reading, threshold)
	if actual.status != HEALTHY {
		t.Errorf("Got unexpected status: %v instead of %v", actual.status, HEALTHY)
	}
}

func TestEvaluateDeviceHealth_AgainstTightTimeThresholds(t *testing.T) {
	readingTime := goodTime
	borderlineTime := readingTime.Add(time.Second)
	microsecondPast := borderlineTime.Add(-time.Microsecond) // will be truncated and be ok.
	millisecondPast := borderlineTime.Add(time.Millisecond)

	// Make a healthy temperature reading dated now
	readingTimestamp, err := NewTimestamp(readingTime)
	if err != nil {
		t.Errorf("Failed to create timestamp for EvaluateDeviceHealth test. %v", err)
	}
	reading, err := NewReading(readingID, goodDeviceName, goodTemperature, readingTimestamp)
	if err != nil {
		t.Errorf("Failed to create reading for EvaluateDeviceHealth test. %v", err)
	}

	// Make a HealthThresholdSettings with a 1 second offline threshold
	threshold, _ := NewHealthThresholdSettings(goodTemperature, goodTemperature, 1)
	if err != nil {
		t.Errorf("Failed to create threshold for EvaluateDeviceHealth test. %v", err)
	}

	cases := []struct {
		name       string
		now        time.Time
		wantStatus HealthStatus
	}{
		{"Reading Time", readingTime, HEALTHY},
		{"Borderline Time", borderlineTime, HEALTHY},
		{"Microsecond Past Borderline", microsecondPast, HEALTHY}, // will be truncated and be ok.
		{"Millisecond Past Borderline", millisecondPast, OFFLINE},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			evaluationTime, err := NewTimestamp(c.now)
			if err != nil {
				t.Errorf("Failed to create evaluationTime for EvaluateDeviceHealth test. %v", err)
			}
			actual := EvaluateDeviceHealth(evaluationTime, &reading, threshold)
			if actual.status != c.wantStatus {
				t.Errorf("Got unexpected status: %v instead of %v", actual.status, c.wantStatus)
			}
		})
	}
}
