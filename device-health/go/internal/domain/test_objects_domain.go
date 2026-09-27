package domain

import (
	"time"
)

var readingID = int64(0)

var goodName = "test-device"
var defaultDeviceName = DeviceName{}
var goodDeviceName, _ = NewDeviceName(goodName)

var goodTempVal = 42.5
var defaultTemperature = Temperature{}
var goodTemperature, _ = NewTemperature(goodTempVal)
var explicitZeroTemperature, _ = NewTemperature(0)
var goodMinimumTemperature, _ = NewTemperature(0)
var goodMaximumTemperature, _ = NewTemperature(100)

var defaultTime = time.Time{}
var goodTime = time.Date(2026, time.September, 25, 12, 34, 56, 789_000_000, time.UTC)
var explicitAllZerosUtc = time.Date(0, 0, 0, 0, 0, 0, 0, time.UTC)

var defaultTimestamp = Timestamp{}
var timestampFromDefaultTime, _ = NewTimestamp(defaultTime)
var timestampFromExplicitZerosUtc, _ = NewTimestamp(explicitAllZerosUtc)
var goodTimestamp, _ = NewTimestamp(goodTime)

var goodOfflineThresholdSeconds = 300
var goodHealthThresholds, _ = NewHealthThresholds(goodMinimumTemperature, goodMaximumTemperature, goodOfflineThresholdSeconds)

// ageAndTempTestReading returns a test reading using readingID, goodDeviceName,
// a temperature made fromm temperatureValue, and a timestamp based on goodTime and age.
func ageAndTempTestReading(ageInSeconds int, temperatureValue float64) Reading {
	temperature, _ := NewTemperature(temperatureValue)
	timestamp, _ := NewTimestamp(goodTime.Add(-time.Duration(ageInSeconds) * time.Second))
	reading, _ := NewReading(readingID, goodDeviceName, temperature, timestamp)
	return reading
}

var goodPostingPeriodSeconds = 60

var goodStationIDValue = "test-station"
var goodLogSanitizedContent = true
