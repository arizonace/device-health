package domain

import "errors"

var ErrInvalidDeviceName = errors.New("invalid device name")
var ErrInvalidStationIdentifier = errors.New("invalid station identifier")
var ErrTimestampNotUTC = errors.New("timestamp not UTC")
var ErrInvertedTimeRange = errors.New("inverted time range")
var ErrNonFiniteTemperature = errors.New("temperature is not a finite number")
var ErrUnparseableTemperature = errors.New("could not parse temperature")
var ErrEmptyArgument = errors.New("invalid empty arguments received")
var ErrInvertedTemperatureRange = errors.New("inverted temperature range")
var ErrNonPositivePeriod = errors.New("non positive period")
var ErrPeriodOverflow = errors.New("period exceeds maximum duration")
