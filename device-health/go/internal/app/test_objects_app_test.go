package app

import (
	"context"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
)

var baseTime = time.Date(2026, time.September, 25, 12, 34, 56, 789_000_000, time.UTC)

func baseClock() time.Time {
	return baseTime
}

type settableClock struct {
	now time.Time
}

func (s *settableClock) Now() time.Time {
	return s.now
}

type settingsValues struct {
	minimumTemperature      float64
	maximumTemperature      float64
	offlineThresholdSeconds int
	postingPeriodSeconds    int
	stationIdentifier       string
	logSanitizedContent     bool
}

var normalSettingsValues = settingsValues{0, 100, 300, 60, "alpha", true}

func (s *settingsValues) withTemperatures(minimum float64, maximum float64) *settingsValues {
	return &settingsValues{minimum, maximum, s.offlineThresholdSeconds, s.postingPeriodSeconds, s.stationIdentifier, s.logSanitizedContent}
}

func (s *settingsValues) asSettings() domain.FunctionalSettings {
	settings, _ := domain.NewFunctionalSettingsFromData(s.minimumTemperature, s.maximumTemperature, s.offlineThresholdSeconds, s.postingPeriodSeconds, s.stationIdentifier, s.logSanitizedContent)
	return settings
}

var normalSettings = normalSettingsValues.asSettings()

type nameTimestampKey struct {
	name      string
	timestamp time.Time
}

type appTestStore struct {
	_nextID                   int64
	_nextTime                 time.Time
	insertInterval            time.Duration
	deviceReadings            map[string][]domain.Reading
	nameTimestampMap          map[nameTimestampKey]*domain.Reading
	lastCtx                   context.Context
	testErr                   error
	callsToInsertReading      int
	callsToFindCurrentReading int
	callsToGetReadingRange    int
}

func newAppTestStore() *appTestStore {
	return &appTestStore{
		_nextID:          int64(1000000),
		_nextTime:        baseTime,
		insertInterval:   time.Minute,
		deviceReadings:   make(map[string][]domain.Reading),
		nameTimestampMap: make(map[nameTimestampKey]*domain.Reading),
		lastCtx:          nil,
		testErr:          nil, callsToInsertReading: 0, callsToFindCurrentReading: 0, callsToGetReadingRange: 0}
}

func (s *appTestStore) InsertReading(ctx context.Context, submission domain.ReadingSubmission) (domain.Reading, error) {
	s.callsToInsertReading += 1
	s.lastCtx = ctx
	if s.testErr != nil {
		return domain.Reading{}, s.testErr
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

	readings, found := s.deviceReadings[deviceNameString]
	if found {
		s.deviceReadings[deviceNameString] = append(readings, reading)
	} else {
		s.deviceReadings[deviceNameString] = []domain.Reading{reading}
	}
	return reading, nil
}

func (s *appTestStore) FindCurrentReading(ctx context.Context, deviceName domain.DeviceName) (*domain.Reading, error) {
	s.callsToFindCurrentReading += 1
	s.lastCtx = ctx
	if s.testErr != nil {
		return nil, s.testErr
	}
	readings, found := s.deviceReadings[deviceName.String()]
	if found {
		lenReadings := len(readings)
		if lenReadings > 0 {
			return &readings[lenReadings-1], nil
		}
	}
	return nil, ErrReadingNotFound
}

func (s *appTestStore) GetReadingRange(ctx context.Context, deviceName domain.DeviceName, timeRange domain.TimeRange) ([]domain.Reading, error) {
	s.callsToGetReadingRange += 1
	s.lastCtx = ctx
	if s.testErr != nil {
		return nil, s.testErr
	}
	readings, found := s.deviceReadings[deviceName.String()]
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

func (s *appTestStore) getNextID() int64 {
	result := s._nextID
	s._nextID++
	return result
}

func (s *appTestStore) getNextTime() time.Time {
	result := s._nextTime
	s._nextTime = s._nextTime.Add(s.insertInterval)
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

func (s *appTestStore) isNameTimestampConflict(reading domain.Reading) bool {
	_, ok := s.nameTimestampMap[nameTimestampKey{reading.Device().String(), reading.Timestamp().Value()}]
	return ok
}

func (s *appTestStore) appendReadings(deviceNameString string, newReadings []domain.Reading) error {
	for _, n := range newReadings {
		if s.isNameTimestampConflict(n) {
			return ErrReadingTimestampConflict
		}
	}

	oldReadings, found := s.deviceReadings[deviceNameString]
	if found {
		s.deviceReadings[deviceNameString] = append(oldReadings, newReadings...)
	} else {
		s.deviceReadings[deviceNameString] = newReadings
	}
	return nil
}

func (s *appTestStore) clear() {
	s.deviceReadings = make(map[string][]domain.Reading)
	s.nameTimestampMap = make(map[nameTimestampKey]*domain.Reading)
}

func (s *appTestStore) generateReadingsFromConstantTemperature(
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

func (s *appTestStore) generateReadingsFromTemperatureSequence(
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

type appTestSettingsProvider struct {
	settings        domain.FunctionalSettings
	err             error
	callsToSettings int
}

func newAppTestSettingsProvider() *appTestSettingsProvider {
	return &appTestSettingsProvider{settings: domain.FunctionalSettings{}, err: ErrConfigurationUnavailable, callsToSettings: 0}
}

func (sp *appTestSettingsProvider) Settings() (domain.FunctionalSettings, error) {
	sp.callsToSettings++
	return sp.settings, sp.err
}

func (sp *appTestSettingsProvider) withError(err error) *appTestSettingsProvider {
	sp.settings = domain.FunctionalSettings{}
	sp.err = err
	return sp
}

func (sp *appTestSettingsProvider) withSettings(settings domain.FunctionalSettings) *appTestSettingsProvider {
	sp.settings = settings
	sp.err = nil
	return sp
}

func (sp *appTestSettingsProvider) withNormalSettings() *appTestSettingsProvider {
	sp.settings = normalSettings
	sp.err = nil
	return sp
}

func (sp *appTestSettingsProvider) resetCallCounters() *appTestSettingsProvider {
	sp.callsToSettings = 0
	return sp
}
