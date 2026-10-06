package domain

import (
	"errors"
	"math"
	"strconv"
	"strings"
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

			rStr := reading.String()
			parts := strings.Split(rStr, ",")
			if len(parts) != 4 {
				t.Errorf("Wrong number of fields in reading string: expected 4 got %v for %s", len(parts), reading)
			} else {
				parsedID, err := strconv.Atoi(parts[0])
				if err != nil {
					t.Errorf("Error [%v] parsing readingID %s", err, parts[0])
				} else if int64(parsedID) != readingID {
					t.Errorf("Wrong readingID: expected %v, got %v", readingID, parsedID)
				}
				if parts[1] != goodDeviceName.String() {
					t.Errorf("Wrong deviceName: expected %v, got %v", goodDeviceName, parts[1])
				}
				parsedTemperature, err := strconv.ParseFloat(parts[2], 64)
				if err != nil {
					t.Errorf("Error [%v] parsing readingTemperature %s", err, parts[2])
				} else if parsedTemperature != c.temperature.Value() {
					t.Errorf("Wrong temperature: expected %v got %v", c.temperature.Value(), parsedTemperature)
				}
				parsedTimestamp, err := time.Parse(time.RFC3339Nano, parts[3])
				if err != nil {
					if c.timestamp.Value().Year() >= 0 { // Don't report errors for invalid times.
						t.Errorf("Error [%v] parsing readingTimestamp %s", err, parts[3])
					}
				} else if parsedTimestamp != c.timestamp.Value() {
					t.Errorf("Wrong timestamp: expected %v got %v", c.timestamp.Value(), parsedTimestamp)
				}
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
	}{
		{"Good Reading", goodName, goodTempVal, goodTime, nil},
		{"Empty Name", "", goodTempVal, goodTime, ErrInvalidDeviceName},
		{"Bad Name", "^bad$", goodTempVal, goodTime, ErrInvalidDeviceName},
		{"Zero temperature", goodName, 0, goodTime, nil},
		{"Max temperature", goodName, math.MaxFloat64, goodTime, nil},
		{"Min temperature", goodName, -math.MaxFloat64, goodTime, nil},
		{"NaN temperature", goodName, math.NaN(), goodTime, ErrNonFiniteTemperature},
		{"Negative Infinity temperature", goodName, math.Inf(-1), goodTime, ErrNonFiniteTemperature},
		{"Positive Infinity temperature", goodName, math.Inf(1), goodTime, ErrNonFiniteTemperature},
		{"Default time", goodName, goodTempVal, defaultTime, nil},
		{"Explicit zero time", goodName, goodTempVal, explicitAllZerosUtc, nil},
		{"Good time in fake UTC 0", goodName, goodTempVal, goodTime.In(time.FixedZone("UTC", 0)), ErrTimestampNotUTC},
		{"Default time in fake UTC 0", goodName, goodTempVal, defaultTime.In(time.FixedZone("UTC", 0)), ErrTimestampNotUTC},
		{"Good time in TZ+1", goodName, goodTempVal, goodTime.In(time.FixedZone("NotUTC", 1*60*60)), ErrTimestampNotUTC},
		{"Default time TZ+1", goodName, goodTempVal, defaultTime.In(time.FixedZone("NotUTC", 1*60*60)), ErrTimestampNotUTC},
		{"Good Time with microseconds", goodName, goodTempVal, goodTime.Add(time.Microsecond * 100), nil},
		{"Default Time with microseconds", goodName, goodTempVal, defaultTime.Add(time.Microsecond * 100), nil},
		{"Good time in TZ+1 with microseconds", goodName, goodTempVal, goodTime.In(time.FixedZone("NotUTC", 1*60*60)).Add(time.Microsecond * 100), ErrTimestampNotUTC},
		{"Default time TZ+1 with microseconds", goodName, goodTempVal, defaultTime.In(time.FixedZone("NotUTC", 1*60*60)).Add(time.Microsecond * 100), ErrTimestampNotUTC},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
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
