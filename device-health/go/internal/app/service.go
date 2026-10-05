package app

import (
	"errors"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
)

type Clock func() time.Time

type Service struct {
	clock            Clock
	settingsProvider SettingsProvider
	store            ReadingStores
}

func NewService(clock Clock, settingsProvider SettingsProvider, readingStore ReadingStores) *Service {
	return &Service{clock: clock, settingsProvider: settingsProvider, store: readingStore}
}

func (s *Service) RecordReading(submission domain.ReadingSubmission) (domain.Reading, error) {
	if (submission == domain.ReadingSubmission{}) {
		return domain.Reading{}, ErrInvalidArgument
	}

	_, err := s.settingsProvider.Settings()
	if err != nil {
		return domain.Reading{}, ErrConfigurationUnavailable
	}
	reading, err := s.store.InsertReading(submission)
	if errors.Is(err, ErrDatabaseUnavailable) || errors.Is(err, ErrReadingTimestampConflict) {
		return domain.Reading{}, err
	}
	if err != nil {
		return domain.Reading{}, ErrUnclassifiedDatabaseError
	}
	return reading, nil
}

func (s *Service) FindCurrentReading(device domain.DeviceName) (*domain.Reading, error) {
	if (device == domain.DeviceName{}) {
		return nil, ErrInvalidArgument
	}

	_, err := s.settingsProvider.Settings()
	if err != nil {
		return nil, ErrConfigurationUnavailable
	}
	reading, err := s.store.FindCurrentReading(device)
	if errors.Is(err, ErrReadingNotFound) || errors.Is(err, ErrDatabaseUnavailable) {
		return nil, err
	} else if err != nil {
		return nil, ErrUnclassifiedDatabaseError
	}
	return reading, nil
}

func (s *Service) GetReadingRange(device domain.DeviceName, timeRange domain.TimeRange) ([]domain.Reading, error) {
	if (device == domain.DeviceName{} || timeRange == domain.TimeRange{}) {
		return nil, ErrInvalidArgument
	}

	_, err := s.settingsProvider.Settings()
	if err != nil {
		return []domain.Reading{}, ErrConfigurationUnavailable
	}
	readings, err := s.store.GetReadingRange(device, timeRange)
	if errors.Is(err, ErrDatabaseUnavailable) {
		return nil, err
	}

	return readings, err
}
