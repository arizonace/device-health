package domain

import (
	"regexp"
)

var deviceNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

type DeviceName struct {
	value string
}

func NewDeviceName(s string) (DeviceName, error) {
	if !deviceNamePattern.MatchString(s) {
		return DeviceName{}, ErrInvalidDeviceName
	}
	return DeviceName{s}, nil
}

func (d DeviceName) Name() string { return d.value }
