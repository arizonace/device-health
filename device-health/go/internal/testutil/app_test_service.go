package testutil

import (
	"context"
	"errors"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/util"
)

type AppTestService struct {
	Store                   *AppTestStore
	Config                  *AppTestSettingsProvider
	ServiceClock            util.Clock
	StartTimeUTC            time.Time
	ServiceErr              error
	RecordReadingCalls      uint64
	FindCurrentReadingCalls uint64
	GetReadingRangeCalls    uint64
	GetDeviceHealthCalls    uint64
	PingCalls               uint64
	GetServiceHealthCalls   uint64
	UnroutedCalls           uint64
	LastDeviceNameArg       *domain.DeviceName
	LastTemperatureArg      *domain.Temperature
	LastTimeRangeArg        *domain.TimeRange
}

func NewAppTestServiceWithArgs(store *AppTestStore, config *AppTestSettingsProvider, clock util.Clock) *AppTestService {
	if store == nil {
		store = NewAppTestStore()
	}
	if config == nil {
		config = NewAppTestSettingsProvider().WithNormalSettings()
	}
	if clock == nil {
		clock = BaseClock
	}
	startTime := clock()
	return &AppTestService{
		Store:                   store,
		Config:                  config,
		ServiceClock:            clock,
		StartTimeUTC:            startTime,
		ServiceErr:              nil,
		RecordReadingCalls:      0,
		FindCurrentReadingCalls: 0,
		GetReadingRangeCalls:    0,
		GetDeviceHealthCalls:    0,
		PingCalls:               0,
		GetServiceHealthCalls:   0,
		UnroutedCalls:           0,
		LastDeviceNameArg:       nil,
		LastTemperatureArg:      nil,
		LastTimeRangeArg:        nil,
	}
}

func NewAppTestService() *AppTestService {
	return NewAppTestServiceWithArgs(nil, nil, nil)
}

func (s *AppTestService) ClearRecordings() *AppTestService {
	s.RecordReadingCalls = 0
	s.FindCurrentReadingCalls = 0
	s.GetReadingRangeCalls = 0
	s.GetDeviceHealthCalls = 0
	s.PingCalls = 0
	s.GetServiceHealthCalls = 0
	s.UnroutedCalls = 0
	s.LastDeviceNameArg = nil
	s.LastTemperatureArg = nil
	s.LastTimeRangeArg = nil
	return s
}

func (s *AppTestService) GetCallCounts() *ServiceCallCounter {
	return NewServiceCallCounter(s.RecordReadingCalls, s.FindCurrentReadingCalls, s.GetReadingRangeCalls, s.GetDeviceHealthCalls, s.PingCalls, s.GetServiceHealthCalls, s.UnroutedCalls)
}

func (s *AppTestService) GetCallArgs() *ServiceCallArgs {
	return &ServiceCallArgs{LastDeviceNameArg: s.LastDeviceNameArg, LastTemperatureArg: s.LastTemperatureArg, LastTimeRangeArg: s.LastTimeRangeArg}
}

func (s *AppTestService) ResponsesAnswered() uint64 {
	return s.RecordReadingCalls + s.FindCurrentReadingCalls + s.GetReadingRangeCalls + s.GetDeviceHealthCalls + s.PingCalls + s.GetServiceHealthCalls + s.UnroutedCalls
}

func (s *AppTestService) RecordReading(ctx context.Context, submission domain.ReadingSubmission) (domain.Reading, error) {
	s.RecordReadingCalls++
	subDev, subTemp := submission.Device(), submission.Temperature()
	s.LastDeviceNameArg = &subDev
	s.LastTemperatureArg = &subTemp
	if s.ServiceErr != nil {
		return domain.Reading{}, s.ServiceErr
	}
	reading, err := s.Store.InsertReading(ctx, submission)
	return reading, err
}

func (s *AppTestService) FindCurrentReading(ctx context.Context, device domain.DeviceName) (*domain.Reading, error) {
	s.FindCurrentReadingCalls++
	s.LastDeviceNameArg = &device
	if s.ServiceErr != nil {
		return nil, s.ServiceErr
	}
	return s.Store.FindCurrentReading(ctx, device)
}

func (s *AppTestService) GetReadingRange(ctx context.Context, device domain.DeviceName, timeRange domain.TimeRange) ([]domain.Reading, error) {
	s.GetReadingRangeCalls++
	s.LastDeviceNameArg = &device
	s.LastTimeRangeArg = &timeRange
	if s.ServiceErr != nil {
		return nil, s.ServiceErr
	}
	return s.Store.GetReadingRange(ctx, device, timeRange)
}

func (s *AppTestService) GetDeviceHealth(ctx context.Context, device domain.DeviceName) (domain.DeviceHealth, error) {
	s.GetDeviceHealthCalls++
	s.LastDeviceNameArg = &device
	if s.ServiceErr != nil {
		return domain.DeviceHealth{}, s.ServiceErr
	}

	settings, err := s.Config.Settings()
	if err != nil {
		return domain.DeviceHealth{}, ErrConfigurationUnavailable
	}

	reading, err := s.Store.FindCurrentReading(ctx, device)
	if errors.Is(err, ErrDatabaseUnavailable) {
		return domain.DeviceHealth{}, err
	} else if err != nil && !errors.Is(err, ErrReadingNotFound) {
		return domain.DeviceHealth{}, ErrUnclassifiedDatabaseError
	}

	healthTimestamp, err := domain.NewTimestamp(s.ServiceClock())
	if err != nil {
		return domain.DeviceHealth{}, ErrServiceInternalError
	}
	health := domain.EvaluateDeviceHealth(healthTimestamp, reading, settings)
	return health, nil
}

func (s *AppTestService) Ping(ctx context.Context) error {
	s.PingCalls++
	if s.ServiceErr != nil {
		return s.ServiceErr
	}
	return s.Store.Ping(ctx)
}

func (s *AppTestService) GetServiceHealth(ctx context.Context, callsInclusive uint64) domain.ServiceHealth {
	s.GetServiceHealthCalls++
	status := domain.Down
	databaseStatus := domain.Down

	pingErr := s.Store.Ping(ctx)
	if pingErr == nil {
		databaseStatus = domain.Up
	}

	stationIdentifier := domain.StationName{}
	settings, err := s.Config.Settings()
	if err == nil {
		stationIdentifier = settings.StationIdentifier()
		status = databaseStatus
	}

	now, _ := domain.NewTimestamp(s.ServiceClock())
	upSeconds := now.Value().Sub(s.StartTimeUTC).Seconds()
	return domain.NewServiceHealth(status, stationIdentifier, now, int(upSeconds), databaseStatus, callsInclusive)
}

func (s *AppTestService) Unrouted(ctx context.Context) {
	s.UnroutedCalls++
}
