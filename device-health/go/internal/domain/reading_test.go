package domain

import (
	"errors"
	"math"
	"testing"
	"time"
)

func TestNewReading_DefaultDeviceName(t *testing.T) {
	_, err := NewReading(readingID, defaultDeviceName, goodTemperature, goodTimestamp)
	if err == nil {
		t.Errorf("NewReading did not return error when default device name is missing")
	} else if !errors.Is(err, ErrEmptyArgument) {
		t.Errorf("NewReading returned wrong error: %v", err)
	}
}

func TestNewReading_Cases(t *testing.T) {
	cases := []struct {
		name        string
		device      DeviceName
		temperature Temperature
		timestamp   Timestamp
	}{
		{"Good Reading", goodDeviceName, goodTemperature, goodTimestamp},
		{"Default temperature", goodDeviceName, defaultTemperature, goodTimestamp},
		{"Default timestamp", goodDeviceName, goodTemperature, defaultTimestamp},
		{"Timestamp from default time", goodDeviceName, goodTemperature, timestampFromDefaultTime},
		{"Timestamp from explicit zeros", goodDeviceName, goodTemperature, timestampFromExplicitZerosUtc},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			reading, err := NewReading(readingID, c.device, c.temperature, c.timestamp)
			if err != nil {
				t.Fatalf("NewReading returned unexpected error %v", err)
			}
			if readingID != reading.ID() {
				t.Errorf("NewReading returned wrong readingID: expected %v, got %v", readingID, reading.ID())
			}
			if c.device != reading.Device() {
				t.Errorf("Wrong device name: expected %v", goodDeviceName)
			}
			if c.temperature != reading.Temperature() {
				t.Errorf("Wrong temperature: expected %v got %v", goodTemperature, reading.Temperature())
			}
			if c.timestamp != reading.Timestamp() {
				t.Errorf("Wrong timestamp: expected %v got %v", goodTimestamp, reading.Timestamp())
			}
		})
	}
}

func TestNewReading_FromDataCases(t *testing.T) {
	cases := []struct {
		name        string
		device      string
		temperature float64
		timestamp   time.Time
		wantErr     error
		dbDevice    string
		dbTemp      float64
		dbTime      time.Time
	}{
		{"Good Reading", goodName, goodTempVal, goodTime, nil, goodName, goodTempVal, goodTime},
		{"Empty Name", "", goodTempVal, goodTime, ErrInvalidDeviceName, "invalid-device-name", goodTempVal, goodTime},
		{"Bad Name", "^bad$", goodTempVal, goodTime, ErrInvalidDeviceName, "invalid-device-name", goodTempVal, goodTime},
		{"Zero temperature", goodName, 0, goodTime, nil, goodName, 0, goodTime},
		{"Max temperature", goodName, math.MaxFloat64, goodTime, nil, goodName, math.MaxFloat64, goodTime},
		{"Min temperature", goodName, -math.MaxFloat64, goodTime, nil, goodName, -math.MaxFloat64, goodTime},
		{"NaN temperature", goodName, math.NaN(), goodTime, ErrNonFiniteTemperature, goodName, -math.MaxFloat64, goodTime},
		{"Negative Infinity temperature", goodName, math.Inf(-1), goodTime, ErrNonFiniteTemperature, goodName, -math.MaxFloat64, goodTime},
		{"Positive Infinity temperature", goodName, math.Inf(1), goodTime, ErrNonFiniteTemperature, goodName, -math.MaxFloat64, goodTime},
		{"Default time", goodName, goodTempVal, defaultTime, nil, goodName, goodTempVal, defaultTime},
		{"Explicit zero time", goodName, goodTempVal, explicitAllZerosUtc, nil, goodName, goodTempVal, explicitAllZerosUtc},
		{"Good time in fake UTC 0", goodName, goodTempVal, goodTime.In(time.FixedZone("UTC", 0)), ErrTimestampNotUTC, goodName, goodTempVal, goodTime},
		{"Default time in fake UTC 0", goodName, goodTempVal, defaultTime.In(time.FixedZone("UTC", 0)), ErrTimestampNotUTC, goodName, goodTempVal, defaultTime},
		{"Good time in TZ+1", goodName, goodTempVal, goodTime.In(time.FixedZone("NotUTC", 1*60*60)), ErrTimestampNotUTC, goodName, goodTempVal, goodTime},
		{"Default time TZ+1", goodName, goodTempVal, defaultTime.In(time.FixedZone("NotUTC", 1*60*60)), ErrTimestampNotUTC, goodName, goodTempVal, defaultTime},
		{"Good Time with microseconds", goodName, goodTempVal, goodTime.Add(time.Microsecond * 100), nil, goodName, goodTempVal, goodTime},
		{"Default Time with microseconds", goodName, goodTempVal, defaultTime.Add(time.Microsecond * 100), nil, goodName, goodTempVal, defaultTime},
		{"Good time in TZ+1 with microseconds", goodName, goodTempVal, goodTime.In(time.FixedZone("NotUTC", 1*60*60)).Add(time.Microsecond * 100), ErrTimestampNotUTC, goodName, goodTempVal, goodTime},
		{"Default time TZ+1 with microseconds", goodName, goodTempVal, defaultTime.In(time.FixedZone("NotUTC", 1*60*60)).Add(time.Microsecond * 100), ErrTimestampNotUTC, goodName, goodTempVal, defaultTime},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			reading := NewReadingFromDbNoError(readingID, c.device, c.temperature, c.timestamp)
			if readingID != reading.ID() {
				t.Errorf("NewReadingFromDbNoError returned wrong readingID: expected %v, got %v", readingID, reading.ID())
			}
			if c.dbDevice != reading.Device().String() {
				t.Errorf("NewReadingFromDbNoError returned wrong device name: expected %v", c.dbDevice)
			}
			if c.dbTemp != reading.Temperature().Value() {
				t.Errorf("NewReadingFromDbNoError returned wrong temperature: expected %v got %v", c.dbTemp, reading.Temperature())
			}
			if c.dbTime != reading.Timestamp().Value() {
				t.Errorf("NewReadingFromDbNoError returned wrong timestamp: expected %v got %v", c.dbTime, reading.Timestamp())
			}

			//var err error
			reading, err := NewReadingFromData(readingID, c.device, c.temperature, c.timestamp)
			if c.wantErr == nil && err != nil {
				t.Fatalf("NewReading returned unexpected error %v", err)
			} else if c.wantErr != nil && !errors.Is(err, c.wantErr) {
				t.Fatalf("NewReading returned wrong error %v instead of %v", err, c.wantErr)
			}
			if c.wantErr == nil {
				if err != nil {
					t.Fatalf("NewReadingFromData returned unexpected error %v", err)
				}
				if readingID != reading.ID() {
					t.Errorf("NewReadingFromData returned wrong readingID: expected %v, got %v", readingID, reading.ID())
				}
				if c.device != reading.Device().String() {
					t.Errorf("Wrong device name: expected %v", c.device)
				}
				if c.temperature != reading.Temperature().Value() {
					t.Errorf("Wrong temperature: expected %v got %v", c.temperature, reading.Temperature())
				}
				expectedTimestamp := c.timestamp.Truncate(time.Millisecond)
				if expectedTimestamp != reading.Timestamp().Value() {
					t.Errorf("Wrong timestamp: expected %v got %v", expectedTimestamp, reading.Timestamp())
				}
			}
		})
	}
}

func TestReading_ValueEquality(t *testing.T) {
	a, _ := NewReading(readingID, goodDeviceName, goodTemperature, goodTimestamp)
	b, _ := NewReading(readingID, goodDeviceName, goodTemperature, goodTimestamp)
	if a != b {
		t.Errorf("Reading values created from the same inputs do not compare as equal.")
	}
}

func TestReadingFromData_ValueEquality(t *testing.T) {
	a, _ := NewReadingFromData(readingID, goodName, goodTempVal, goodTime)
	b, _ := NewReadingFromData(readingID, goodName, goodTempVal, goodTime)
	if a != b {
		t.Errorf("Reading values created from the same inputs do not compare as equal.")
	}
}
