package domain

import (
	"errors"
	"regexp"
)

var deviceNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

// IsValidDeviceName returns true if the input string is valid for a DeviceName.
// It returns false if the input string does not match the documented regular expression.
func IsValidDeviceName(s string) bool {
	return deviceNamePattern.MatchString(s)
}

// DeviceName contains a string validated for use as a device name.
type DeviceName struct {
	value string
}

// NewDeviceName constructs a validated DeviceName from a string.
// Returns ErrInvalidDeviceName if the input string does not match the documented regular expression.
func NewDeviceName(s string) (DeviceName, error) {
	if !IsValidDeviceName(s) {
		return DeviceName{}, ErrInvalidDeviceName
	}
	return DeviceName{s}, nil
}

// String returns the device name as a string.
func (d DeviceName) String() string { return d.value }

// StationName is an alias for DeviceName as they use the same validation rules.
type StationName = DeviceName

// NewStationName constructs a validated DeviceName aliased as a StationName
func NewStationName(s string) (StationName, error) {
	name, err := NewDeviceName(s)
	if errors.Is(err, ErrInvalidDeviceName) {
		err = ErrInvalidStationIdentifier
	}
	return name, err
}
