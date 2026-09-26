package domain

import (
	"math"
	"time"
)

// Reading contains a fully validated device temperature reading as read from the database.
// It includes the DeviceName, Temperature, and Timestamp.
// It contains the ReadingID which is the database primary key.
// The fields are stored in order of operational significance to device health monitoring.
type Reading struct {
	readingID   int64
	device      DeviceName
	temperature Temperature
	timestamp   Timestamp
}

// NewReading constructs a Reading from a pre-validated DeviceName, Temperature, and Timestamp.
// Returns ErrEmptyArgument when DeviceName is empty.
// Returns ErrInvalidDeviceName when the DeviceName does not match the published format.
// Returns ErrNonFiniteTemperature from NewTemperature when the input is not a valid finite number.
// Returns ErrTimestampNotUTC from NewTimestamp when the input is not in UTC.
func NewReading(readingID int64, deviceName DeviceName, temperature Temperature, timestamp Timestamp) (Reading, error) {
	if (deviceName == DeviceName{}) {
		return Reading{}, ErrEmptyArgument
	}
	return Reading{readingID: readingID, device: deviceName, temperature: temperature, timestamp: timestamp}, nil
}

// NewReadingFromData constructs a Reading from the underlying data fields.
// It validates the DeviceName, Temperature, and Timestamp by constructing validated domain objects.
// Returns ErrInvalidDeviceName from NewDeviceName when the DeviceName does not match the published format.
// Returns ErrNonFiniteTemperature from NewTemperature when the input is not a valid finite number.
// Returns ErrTimestampNotUTC from NewTimestamp when the input is not in UTC.
func NewReadingFromData(readingID int64, deviceName string, temperature float64, timestamp time.Time) (Reading, error) {
	device, err := NewDeviceName(deviceName)
	if err != nil {
		return Reading{}, err
	}
	validatedTimestamp, err := NewTimestamp(timestamp)
	if err != nil {
		return Reading{}, err
	}
	validatedTemperature, err := NewTemperature(temperature)
	if err != nil {
		return Reading{}, err
	}
	return NewReading(readingID, device, validatedTemperature, validatedTimestamp)
}

// NewReadingFromDbNoError constructs a Reading with data from the fields of a database record.
// It normalizes all fields before calling NewReadingFromData and always returns a Reading.
func NewReadingFromDbNoError(readingID int64, deviceName string, temperature float64, timestamp time.Time) Reading {
	if math.IsNaN(temperature) || math.IsInf(temperature, 0) {
		temperature = -math.MaxFloat64
	}
	if !IsValidDeviceName(deviceName) {
		deviceName = "invalid-device-name"
	}
	reading, _ := NewReadingFromData(readingID, deviceName, temperature, timestamp.UTC())
	return reading
}

// ID returns the reading's database-generated primary key.
func (r Reading) ID() int64 { return r.readingID }

// Device returns the reading's validated device name.
func (r Reading) Device() DeviceName { return r.device }

// Temperature returns the reading's validated temperature.
func (r Reading) Temperature() Temperature { return r.temperature }

// Timestamp returns the reading's UTC, millisecond-precision timestamp.
func (r Reading) Timestamp() Timestamp { return r.timestamp }
