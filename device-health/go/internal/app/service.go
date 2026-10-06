package app

import (
	"context"
	"errors"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
)

type Clock func() time.Time

type Service struct {
	clock            Clock
	settingsProvider SettingsProvider
	store            ReadingStore
}

func NewService(clock Clock, settingsProvider SettingsProvider, readingStore ReadingStore) *Service {
	return &Service{clock: clock, settingsProvider: settingsProvider, store: readingStore}
}

func (s *Service) RecordReading(ctx context.Context, submission domain.ReadingSubmission) (domain.Reading, error) {
	if (submission == domain.ReadingSubmission{}) {
		return domain.Reading{}, ErrInvalidArgument
	}

	_, err := s.settingsProvider.Settings()
	if err != nil {
		return domain.Reading{}, ErrConfigurationUnavailable
	}
	if s.store == nil {
		return domain.Reading{}, ErrDatabaseUnavailable
	}

	reading, err := s.store.InsertReading(ctx, submission)
	if errors.Is(err, ErrDatabaseUnavailable) || errors.Is(err, ErrReadingTimestampConflict) {
		return domain.Reading{}, err
	}
	if err != nil {
		return domain.Reading{}, ErrUnclassifiedDatabaseError
	}
	return reading, nil
}

func (s *Service) FindCurrentReading(ctx context.Context, device domain.DeviceName) (*domain.Reading, error) {
	if (device == domain.DeviceName{}) {
		return nil, ErrInvalidArgument
	}

	_, err := s.settingsProvider.Settings()
	if err != nil {
		return nil, ErrConfigurationUnavailable
	}
	if s.store == nil {
		return nil, ErrDatabaseUnavailable
	}

	reading, err := s.store.FindCurrentReading(ctx, device)
	if errors.Is(err, ErrReadingNotFound) || errors.Is(err, ErrDatabaseUnavailable) {
		return nil, err
	} else if err != nil {
		return nil, ErrUnclassifiedDatabaseError
	}
	return reading, nil
}

func (s *Service) GetReadingRange(ctx context.Context, device domain.DeviceName, timeRange domain.TimeRange) ([]domain.Reading, error) {
	if (device == domain.DeviceName{}) {
		return nil, ErrInvalidArgument
	}

	_, err := s.settingsProvider.Settings()
	if err != nil {
		return nil, ErrConfigurationUnavailable
	}
	if s.store == nil {
		return nil, ErrDatabaseUnavailable
	}

	readings, err := s.store.GetReadingRange(ctx, device, timeRange)
	if errors.Is(err, ErrDatabaseUnavailable) {
		return nil, err
	} else if err != nil {
		return nil, ErrUnclassifiedDatabaseError
	}

	return readings, nil
}

func (s *Service) GetDeviceHealth(ctx context.Context, device domain.DeviceName) (domain.DeviceHealth, error) {
	if (device == domain.DeviceName{}) {
		return domain.DeviceHealth{}, ErrInvalidArgument
	}

	settings, err := s.settingsProvider.Settings()
	if err != nil {
		return domain.DeviceHealth{}, ErrConfigurationUnavailable
	}
	if s.store == nil {
		return domain.DeviceHealth{}, ErrDatabaseUnavailable
	}

	reading, err := s.store.FindCurrentReading(ctx, device)
	if errors.Is(err, ErrDatabaseUnavailable) {
		return domain.DeviceHealth{}, err
	} else if err != nil && !errors.Is(err, ErrReadingNotFound) {
		return domain.DeviceHealth{}, ErrUnclassifiedDatabaseError
	}

	healthTimestamp, err := domain.NewTimestamp(s.clock())
	if err != nil {
		return domain.DeviceHealth{}, ErrServiceInternalError
	}
	health := domain.EvaluateDeviceHealth(healthTimestamp, reading, settings)
	return health, nil
}
