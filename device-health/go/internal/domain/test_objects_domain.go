package domain

import (
	"time"
)

const readingID = int64(0)

const goodName = "test-device"

var defaultDeviceName = DeviceName{}

var goodDeviceName, _ = NewDeviceName(goodName)

const goodTempVal = 42.5
const goodMinTempVal = 0.0
const goodMaxTempVal = 100.0

var defaultTemperature = Temperature{}
var goodTemperature, _ = NewTemperature(goodTempVal)
var explicitZeroTemperature, _ = NewTemperature(0)
var goodMinimumTemperature, _ = NewTemperature(goodMinTempVal)
var goodMaximumTemperature, _ = NewTemperature(goodMaxTempVal)

var defaultTime = time.Time{}
var goodTime = time.Date(2026, time.September, 25, 12, 23, 34, 456_000_000, time.UTC)
var explicitAllZerosUtc = time.Date(0, 0, 0, 0, 0, 0, 0, time.UTC)

var defaultTimestamp = Timestamp{}
var timestampFromDefaultTime, _ = NewTimestamp(defaultTime)
var timestampFromExplicitZerosUtc, _ = NewTimestamp(explicitAllZerosUtc)
var goodTimestamp, _ = NewTimestamp(goodTime)

const goodOfflineThresholdSeconds = 300

var goodHealthThresholds, _ = NewHealthThresholdSettings(goodMinimumTemperature, goodMaximumTemperature, goodOfflineThresholdSeconds)

// ageAndTempTestReading returns a test reading using readingID, goodDeviceName,
// a temperature made from temperatureValue, and a timestamp based on goodTime and age.
func ageAndTempTestReading(ageInSeconds int, temperatureValue float64) Reading {
	temperature, _ := NewTemperature(temperatureValue)
	timestamp, _ := NewTimestamp(goodTime.Add(-time.Duration(ageInSeconds) * time.Second))
	reading, _ := NewReading(readingID, goodDeviceName, temperature, timestamp)
	return reading
}

const goodPostingPeriodSeconds = 60

const goodStationIDValue = "test-station"
