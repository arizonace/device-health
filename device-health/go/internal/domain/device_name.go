package domain

import (
	"fmt"
	"regexp"
)

var deviceNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

type DeviceName string

func NewDeviceName(s string) (DeviceName, error) {
	if !deviceNamePattern.MatchString(s) {
		return "", fmt.Errorf("%w: %s", ErrInvalidDeviceName, s)
	}
	return DeviceName(s), nil
}

func (d DeviceName) String() string { return string(d) }
