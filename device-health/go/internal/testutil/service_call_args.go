package testutil

import (
	"math"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
)

type ServiceCallArgs struct {
	LastDeviceNameArg  *domain.DeviceName
	LastTemperatureArg *domain.Temperature
	LastTimeRangeArg   *domain.TimeRange
}

type ServiceCallArgsChecker struct {
	CheckDeviceName  bool
	CheckTemperature bool
	CheckTimeRange   bool
	Args             ServiceCallArgs
}

func NewServiceCallArgsChecker(checkDevice bool, deviceName *domain.DeviceName, checkTemperature bool, temperature *domain.Temperature, checkTimeRange bool, timeRange *domain.TimeRange) *ServiceCallArgsChecker {
	return &ServiceCallArgsChecker{CheckDeviceName: checkDevice, CheckTemperature: checkTemperature, CheckTimeRange: checkTimeRange, Args: ServiceCallArgs{LastDeviceNameArg: deviceName, LastTemperatureArg: temperature, LastTimeRangeArg: timeRange}}
}

func NewServiceCallArgsCheckerFromData(checkDevice bool, deviceString string, checkTemperature bool, temperatureValue float64, checkTimeRange bool, timeRange *domain.TimeRange) *ServiceCallArgsChecker {
	var deviceName *domain.DeviceName = nil
	if deviceString != "" {
		localDeviceName, _ := domain.NewDeviceName(deviceString)
		deviceName = &localDeviceName
	}
	var temperature *domain.Temperature = nil
	if !math.IsNaN(temperatureValue) {
		localTemperature, _ := domain.NewTemperature(temperatureValue)
		temperature = &localTemperature
	}
	return NewServiceCallArgsChecker(checkDevice, deviceName, checkTemperature, temperature, checkTimeRange, timeRange)
}

func (a *ServiceCallArgsChecker) CheckCallArgs(s *AppTestService) bool {
	if a.CheckDeviceName {
		if a.Args.LastDeviceNameArg == nil || s.LastDeviceNameArg == nil {
			if a.Args.LastDeviceNameArg != s.LastDeviceNameArg {
				return false
			}
		} else {
			if *a.Args.LastDeviceNameArg != *s.LastDeviceNameArg {
				return false
			}
		}
	}
	if a.CheckTemperature {
		if a.Args.LastTemperatureArg == nil || s.LastTemperatureArg == nil {
			if a.Args.LastTemperatureArg != s.LastTemperatureArg {
				return false
			}
		} else {
			if *a.Args.LastTemperatureArg != *s.LastTemperatureArg {
				return false
			}
		}
	}
	if a.CheckTimeRange {
		if a.Args.LastTimeRangeArg == nil || s.LastTimeRangeArg == nil {
			if a.Args.LastTimeRangeArg != s.LastTimeRangeArg {
				return false
			}
		} else {
			if *a.Args.LastTimeRangeArg != *s.LastTimeRangeArg {
				return false
			}
		}
	}
	return true
}
