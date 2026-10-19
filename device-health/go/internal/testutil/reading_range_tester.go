package testutil

import (
	"fmt"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
)

type ReadingRangeTester struct {
	Temperatures             []float64
	StartTime                time.Time
	Interval                 time.Duration
	DeviceName               domain.DeviceName
	AllOfTime                domain.TimeRange
	TimeRangeEnveloping      domain.TimeRange
	TimeRangeEncompassing    domain.TimeRange
	SubTimeRangeOnIntervals  domain.TimeRange
	SubTimeRangeOffIntervals domain.TimeRange
	TimeRangeOverlapStart    domain.TimeRange
	TimeRangeOverlapEnd      domain.TimeRange
	InstantOnInterval        domain.TimeRange
	InstantOffInterval       domain.TimeRange

	AllOfTimeQuery                string
	TimeRangeEnvelopingQuery      string
	TimeRangeEncompassingQuery    string
	SubTimeRangeOnIntervalsQuery  string
	SubTimeRangeOffIntervalsQuery string
	TimeRangeOverlapStartQuery    string
	TimeRangeOverlapEndQuery      string
	InstantOnIntervalQuery        string
	InstantOffIntervalQuery       string
	SetupErrors                   []error
}

func (rrt *ReadingRangeTester) appendError(err error) *ReadingRangeTester {
	rrt.SetupErrors = append(rrt.SetupErrors, err)
	return rrt
}

func (rrt *ReadingRangeTester) PrepStore(s *AppTestStore) *ReadingRangeTester {
	if len(rrt.SetupErrors) > 0 {
		return rrt.appendError(fmt.Errorf("errors already present in PrepStore"))
	}
	if len(rrt.Temperatures) < 7 {
		return rrt.appendError(fmt.Errorf("at least 7 Temperature values are required"))
	}

	// Insert similar readings for a device with a different name
	notDeviceName, err := domain.NewDeviceName("not-" + rrt.DeviceName.String())
	if err != nil {
		return rrt.appendError(err)
	}
	err = s.GenerateReadingsFromTemperatureSequence(notDeviceName, rrt.StartTime, rrt.Interval, rrt.Temperatures)
	if err != nil {
		return rrt.appendError(err)
	}

	err = s.GenerateReadingsFromTemperatureSequence(rrt.DeviceName, rrt.StartTime, rrt.Interval, rrt.Temperatures)
	if err != nil {
		return rrt.appendError(err)
	}
	return rrt
}

func (rrt *ReadingRangeTester) makeTimeRangeFromTimes(startTime time.Time, endTime time.Time) domain.TimeRange {
	timeRange, err := domain.NewTimeRangeFromTimes(startTime, endTime)
	if err != nil {
		rrt.SetupErrors = append(rrt.SetupErrors, err)
	}
	return timeRange
}

func NewReadingRangeTester(deviceNameString string, startTime time.Time, interval time.Duration, temperatures []float64) *ReadingRangeTester {
	result := &ReadingRangeTester{}
	result.SetupErrors = make([]error, 0)

	if len(temperatures) < 7 {
		return result.appendError(fmt.Errorf("at least 7 Temperature values are required"))
	}
	deviceName, err := domain.NewDeviceName(deviceNameString)
	if err != nil {
		return result.appendError(err)
	}
	result.DeviceName = deviceName
	result.Temperatures = temperatures
	result.StartTime = startTime
	result.Interval = interval

	lenTemperatures := len(temperatures)
	intervalsAsDuration := time.Duration(lenTemperatures - 1) // Number of intervals is 1 less than number of readings.
	result.AllOfTime = AllOfTimeRange
	result.TimeRangeEnveloping = result.makeTimeRangeFromTimes(startTime.Add(-10*interval), startTime.Add(interval*intervalsAsDuration+10*interval))
	result.TimeRangeEncompassing = result.makeTimeRangeFromTimes(startTime, startTime.Add(interval*intervalsAsDuration))
	result.SubTimeRangeOnIntervals = result.makeTimeRangeFromTimes(startTime.Add(interval*2), startTime.Add(interval*5))
	result.SubTimeRangeOffIntervals = result.makeTimeRangeFromTimes(startTime.Add(interval*2+interval/2), startTime.Add(interval*5+interval/2))
	result.TimeRangeOverlapStart = result.makeTimeRangeFromTimes(startTime.Add(interval*-2), startTime.Add(interval*2))
	result.TimeRangeOverlapEnd = result.makeTimeRangeFromTimes(startTime.Add(interval*time.Duration(lenTemperatures-3)), startTime.Add(interval*time.Duration(lenTemperatures+1)))
	result.InstantOnInterval = result.makeTimeRangeFromTimes(startTime.Add(interval*2), startTime.Add(interval*2))
	result.InstantOffInterval = result.makeTimeRangeFromTimes(startTime.Add(interval*2+interval/2), startTime.Add(interval*2+interval/2))

	result.AllOfTimeQuery = UrlEncodeTimeRange(result.AllOfTime)
	result.TimeRangeEnvelopingQuery = UrlEncodeTimeRange(result.TimeRangeEnveloping)
	result.TimeRangeEncompassingQuery = UrlEncodeTimeRange(result.TimeRangeEncompassing)
	result.SubTimeRangeOnIntervalsQuery = UrlEncodeTimeRange(result.SubTimeRangeOnIntervals)
	result.SubTimeRangeOffIntervalsQuery = UrlEncodeTimeRange(result.SubTimeRangeOffIntervals)
	result.TimeRangeOverlapStartQuery = UrlEncodeTimeRange(result.TimeRangeOverlapStart)
	result.TimeRangeOverlapEndQuery = UrlEncodeTimeRange(result.TimeRangeOverlapEnd)
	result.InstantOnIntervalQuery = UrlEncodeTimeRange(result.InstantOnInterval)
	result.InstantOffIntervalQuery = UrlEncodeTimeRange(result.InstantOffInterval)
	return result
}

func (rrt *ReadingRangeTester) LastTimestamp() domain.Timestamp {
	return rrt.TimeRangeEncompassing.ToInclusive()
}

func (rrt *ReadingRangeTester) OfflineTimestamp(s SettingsValues) *domain.Timestamp {
	offline := Advance(rrt.TimeRangeEncompassing.ToInclusive(), time.Duration(s.offlineThresholdSeconds+1)*time.Second)
	return &offline
}

func (rrt *ReadingRangeTester) LastTimestampString() string {
	return rrt.TimeRangeEncompassing.ToInclusive().String()
}

func SimpleReadingRangeTemperatures() []float64 {
	return []float64{30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40}
}

func MakeSimpleReadingRangeTester() *ReadingRangeTester {
	return NewReadingRangeTester("nice-device", BaseTime, time.Minute, SimpleReadingRangeTemperatures())
}

var SimpleReadingRangeTester = MakeSimpleReadingRangeTester()
