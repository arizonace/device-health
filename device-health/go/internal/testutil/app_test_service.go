package testutil

import (
	"context"
	"errors"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/app"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
)

type AppTestService struct {
	RecordReadingCalls      int
	FindCurrentReadingCalls int
	GetReadingRangeCalls    int
	GetDeviceHealthCalls    int
	PingCalls               int
	GetServiceHealthCalls   int
	ServiceErr              error
	Store                   *AppTestStore
	Config                  *AppTestSettingsProvider
	ServiceClock            app.Clock
	StartTimeUTC            time.Time
}

func NewAppTestServiceWithArgs(store *AppTestStore, config *AppTestSettingsProvider, clock app.Clock) *AppTestService {
	if store == nil {
		store = NewAppTestStore()
	}
	if config == nil {
		config = NewAppTestSettingsProvider()
	}
	if clock == nil {
		clock = BaseClock
	}
	startTime := clock()
	return &AppTestService{
		RecordReadingCalls:      0,
		FindCurrentReadingCalls: 0,
		GetReadingRangeCalls:    0,
		GetDeviceHealthCalls:    0,
		PingCalls:               0,
		GetServiceHealthCalls:   0,
		ServiceErr:              nil,
		Store:                   store,
		Config:                  config,
		ServiceClock:            clock,
		StartTimeUTC:            startTime,
	}
}

func NewAppTestService() *AppTestService {
	return NewAppTestServiceWithArgs(nil, nil, nil)
}

func (a *AppTestService) ResponsesAnswered() int {
	return a.RecordReadingCalls + a.FindCurrentReadingCalls + a.GetReadingRangeCalls + a.GetDeviceHealthCalls + a.PingCalls + a.GetServiceHealthCalls
}

func (a *AppTestService) RecordReading(ctx context.Context, submission domain.ReadingSubmission) (domain.Reading, error) {
	a.RecordReadingCalls++
	if a.ServiceErr != nil {
		return domain.Reading{}, a.ServiceErr
	}
	reading, err := a.Store.InsertReading(ctx, submission)
	return reading, err
}

func (a *AppTestService) FindCurrentReading(ctx context.Context, device domain.DeviceName) (*domain.Reading, error) {
	a.FindCurrentReadingCalls++
	if a.ServiceErr != nil {
		return nil, a.ServiceErr
	}
	return a.Store.FindCurrentReading(ctx, device)
}

func (a *AppTestService) GetReadingRange(ctx context.Context, device domain.DeviceName, timeRange domain.TimeRange) ([]domain.Reading, error) {
	a.GetReadingRangeCalls++
	if a.ServiceErr != nil {
		return nil, a.ServiceErr
	}
	return a.Store.GetReadingRange(ctx, device, timeRange)
}

func (a *AppTestService) GetDeviceHealth(ctx context.Context, device domain.DeviceName) (domain.DeviceHealth, error) {
	a.GetDeviceHealthCalls++
	if a.ServiceErr != nil {
		return domain.DeviceHealth{}, a.ServiceErr
	}

	settings, err := a.Config.Settings()
	if err != nil {
		return domain.DeviceHealth{}, app.ErrConfigurationUnavailable
	}

	reading, err := a.Store.FindCurrentReading(ctx, device)
	if errors.Is(err, app.ErrDatabaseUnavailable) {
		return domain.DeviceHealth{}, err
	} else if err != nil && !errors.Is(err, ErrReadingNotFound) {
		return domain.DeviceHealth{}, app.ErrUnclassifiedDatabaseError
	}

	healthTimestamp, err := domain.NewTimestamp(a.ServiceClock())
	if err != nil {
		return domain.DeviceHealth{}, app.ErrServiceInternalError
	}
	health := domain.EvaluateDeviceHealth(healthTimestamp, reading, settings)
	return health, nil
}

func (a *AppTestService) Ping(ctx context.Context) error {
	a.PingCalls++
	if a.ServiceErr != nil {
		return a.ServiceErr
	}
	return a.Store.Ping(ctx)
}

func (a *AppTestService) GetServiceHealth(ctx context.Context) domain.ServiceHealth {
	a.GetServiceHealthCalls++
	status := domain.Down
	databaseStatus := domain.Down

	pingErr := a.Store.Ping(ctx)
	if pingErr == nil {
		databaseStatus = domain.Up
	}

	stationIdentifier := domain.StationName{}
	settings, err := a.Config.Settings()
	if err == nil {
		stationIdentifier = settings.StationIdentifier()
		status = databaseStatus
	}

	now, _ := domain.NewTimestamp(a.ServiceClock())
	upSeconds := now.Value().Sub(a.StartTimeUTC).Seconds()
	return domain.NewServiceHealth(status, stationIdentifier, now, int(upSeconds), databaseStatus, a.ResponsesAnswered())
}
