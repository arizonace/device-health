package domain

import (
	"regexp"
)

var deviceNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

type DeviceName string

func NewDeviceName(s string) (DeviceName, error) {
	if !deviceNamePattern.MatchString(s) {
		return "", ErrInvalidDeviceName
	}
	return DeviceName(s), nil
}

func (d DeviceName) String() string { return string(d) }
