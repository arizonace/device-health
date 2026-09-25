package domain

import "errors"

var ErrInvalidDeviceName = errors.New("invalid device name")
var ErrTimestampNotUTC = errors.New("timestamp not UTC")
var ErrTimeRangeInverted = errors.New("time range inverted")
