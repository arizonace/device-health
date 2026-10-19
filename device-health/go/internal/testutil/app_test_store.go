package testutil

import (
	"context"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
)

type nameTimestampKey struct {
	name      string
	timestamp time.Time
}

type AppTestStore struct {
	_nextID                   int64
	_nextTime                 time.Time
	InsertInterval            time.Duration
	DeviceReadings            map[string][]domain.Reading
	nameTimestampMap          map[nameTimestampKey]*domain.Reading
	LastCtx                   context.Context
	TestErr                   error
	CallsToInsertReading      int
	CallsToFindCurrentReading int
	CallsToGetReadingRange    int
	CallsToPing               int
	LastDeviceNameArg         *domain.DeviceName
	LastSubmissionArg         *domain.ReadingSubmission
	LastTimeRangeArg          *domain.TimeRange
}

func NewAppTestStore() *AppTestStore {
	return &AppTestStore{
		_nextID:          int64(1000000),
		_nextTime:        BaseTime,
		InsertInterval:   time.Minute,
		DeviceReadings:   make(map[string][]domain.Reading),
		nameTimestampMap: make(map[nameTimestampKey]*domain.Reading),
		LastCtx:          nil,
		TestErr:          nil, CallsToInsertReading: 0, CallsToFindCurrentReading: 0, CallsToGetReadingRange: 0, CallsToPing: 0,
		LastDeviceNameArg: nil, LastSubmissionArg: nil, LastTimeRangeArg: nil}
}

func (s *AppTestStore) ClearRecordings() *AppTestStore {
	s.CallsToInsertReading = 0
	s.CallsToFindCurrentReading = 0
	s.CallsToGetReadingRange = 0
	s.LastDeviceNameArg = nil
	s.LastSubmissionArg = nil
	s.LastTimeRangeArg = nil
	return s
}

func (s *AppTestStore) InsertReading(ctx context.Context, submission domain.ReadingSubmission) (domain.Reading, error) {
	s.CallsToInsertReading += 1
	s.LastSubmissionArg = &submission
	s.LastCtx = ctx
	if s.TestErr != nil {
		return domain.Reading{}, s.TestErr
	}
	deviceNameString := submission.Device().String()
	reading, err := domain.NewReadingFromData(s.getNextID(), deviceNameString, submission.Temperature().Value(), s.getNextTime())
	if err != nil {
		return domain.Reading{}, err
	}

	key := nameTimestampKey{deviceNameString, reading.Timestamp().Value()}
	_, ok := s.nameTimestampMap[key]
	if ok {
		return domain.Reading{}, ErrReadingTimestampConflict
	} else {
		s.nameTimestampMap[key] = &reading
	}

	readings, found := s.DeviceReadings[deviceNameString]
	if found {
		s.DeviceReadings[deviceNameString] = append(readings, reading)
	} else {
		s.DeviceReadings[deviceNameString] = []domain.Reading{reading}
	}
	return reading, nil
}

func (s *AppTestStore) FindCurrentReading(ctx context.Context, deviceName domain.DeviceName) (*domain.Reading, error) {
	s.CallsToFindCurrentReading += 1
	s.LastDeviceNameArg = &deviceName
	s.LastCtx = ctx
	if s.TestErr != nil {
		return nil, s.TestErr
	}
	readings, found := s.DeviceReadings[deviceName.String()]
	if found {
		lenReadings := len(readings)
		if lenReadings > 0 {
			return &readings[lenReadings-1], nil
		}
	}
	return nil, ErrReadingNotFound
}

func (s *AppTestStore) GetReadingRange(ctx context.Context, deviceName domain.DeviceName, timeRange domain.TimeRange) ([]domain.Reading, error) {
	s.CallsToGetReadingRange += 1
	s.LastDeviceNameArg = &deviceName
	s.LastTimeRangeArg = &timeRange
	s.LastCtx = ctx
	if s.TestErr != nil {
		return nil, s.TestErr
	}
	readings, found := s.DeviceReadings[deviceName.String()]
	if found {
		startIndex := firstNotBefore(timeRange.FromInclusive().Value(), readings)
		if startIndex != -1 {
			endIndex := firstAfter(timeRange.ToInclusive().Value(), readings, startIndex)
			if endIndex == -1 {
				return readings[startIndex:], nil
			} else {
				return readings[startIndex:endIndex], nil
			}
		}
	}
	return []domain.Reading{}, nil
}

func (s *AppTestStore) Ping(ctx context.Context) error {
	s.CallsToPing += 1
	return s.TestErr
}

func (s *AppTestStore) getNextID() int64 {
	result := s._nextID
	s._nextID++
	return result
}

func (s *AppTestStore) getNextTime() time.Time {
	result := s._nextTime
	s._nextTime = s._nextTime.Add(s.InsertInterval)
	return result
}

func firstNotBefore(moment time.Time, readings []domain.Reading) int {
	for i, r := range readings {
		if !r.Timestamp().Value().Before(moment) {
			return i
		}
	}
	return -1
}

func firstAfter(moment time.Time, readings []domain.Reading, startIndex int) int {
	for i := startIndex; i < len(readings); i++ {
		if readings[i].Timestamp().Value().After(moment) {
			return i
		}
	}
	return -1
}

func (s *AppTestStore) isNameTimestampConflict(reading domain.Reading) bool {
	_, ok := s.nameTimestampMap[nameTimestampKey{reading.Device().String(), reading.Timestamp().Value()}]
	return ok
}

func (s *AppTestStore) appendReadings(deviceNameString string, newReadings []domain.Reading) error {
	for _, n := range newReadings {
		if s.isNameTimestampConflict(n) {
			return ErrReadingTimestampConflict
		}
	}

	oldReadings, found := s.DeviceReadings[deviceNameString]
	if found {
		s.DeviceReadings[deviceNameString] = append(oldReadings, newReadings...)
	} else {
		s.DeviceReadings[deviceNameString] = newReadings
	}
	return nil
}

func (s *AppTestStore) Clear() {
	s.DeviceReadings = make(map[string][]domain.Reading)
	s.nameTimestampMap = make(map[nameTimestampKey]*domain.Reading)
}

func (s *AppTestStore) GenerateReadingsFromConstantTemperature(
	deviceName domain.DeviceName,
	startTime time.Time,
	interval time.Duration,
	temperature float64,
	count int) error {
	deviceNameString := deviceName.String()
	startTime = startTime.UTC()
	newReadings := make([]domain.Reading, count)
	var err error
	for i := range count {
		newReadings[i], err = domain.NewReadingFromData(s.getNextID(), deviceNameString, temperature, startTime.Add(time.Duration(i)*interval))
		if err != nil {
			return err
		}
	}
	return s.appendReadings(deviceNameString, newReadings)
}

func (s *AppTestStore) GenerateReadingsFromTemperatureSequence(
	deviceName domain.DeviceName,
	startTime time.Time,
	interval time.Duration,
	temperatures []float64) error {
	deviceNameString := deviceName.String()
	startTime = startTime.UTC()
	newReadings := make([]domain.Reading, len(temperatures))
	var err error
	for i, t := range temperatures {
		newReadings[i], err = domain.NewReadingFromData(s.getNextID(), deviceNameString, t, startTime.Add(time.Duration(i)*interval))
		if err != nil {
			return err
		}
	}
	return s.appendReadings(deviceNameString, newReadings)
}

func (s *AppTestStore) Set_Private_NextTime(value time.Time) {
	s._nextTime = value
}
