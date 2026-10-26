package app

import (
	"context"
	"errors"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/util"
)

// Service is the main business logic implementation of the app.
type Service struct {
	store             ReadingStore
	settingsProvider  SettingsProvider
	clock             util.Clock
	startTimeUTC      time.Time
	responsesAnswered uint64
}

// NewService creates a new service object depending on a ReadingStore, as SettingsProvider and a Clock.
// Returns ErrInvalidArgument if the readingStore or settingsProvider are nil
func NewService(readingStore ReadingStore, settingsProvider SettingsProvider, clock util.Clock) (*Service, error) {
	if readingStore == nil || settingsProvider == nil {
		return nil, ErrInvalidArgument
	}
	if clock == nil {
		clock = util.NowUTC
	}
	return &Service{store: readingStore, settingsProvider: settingsProvider, clock: clock, startTimeUTC: clock(), responsesAnswered: 0}, nil
}

// RecordReading stores a reading submission in the store.
// Returns ErrInvalidArgument if the submission is malformed
// Returns ErrConfigurationUnavailable if the app has not loaded its configuration
// Returns ErrDatabaseUnavailable if the app is not connected to the database
// Returns ErrReadingTimestampConflict if the submission has the same device name and timestamp as an existing reading.
// Returns ErrUnclassifiedDatabaseError for other database errors.
func (s *Service) RecordReading(ctx context.Context, submission domain.ReadingSubmission) (domain.Reading, error) {
	s.responsesAnswered++
	if (submission == domain.ReadingSubmission{}) {
		return domain.Reading{}, ErrInvalidArgument
	}

	_, err := s.settingsProvider.Settings()
	if err != nil {
		return domain.Reading{}, ErrConfigurationUnavailable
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

// FindCurrentReading returns the most recently recorded reading for a device, not necessarily the one with the most recent timestamp.
// Returns ErrInvalidArgument if the device argument is malformed
// Returns ErrConfigurationUnavailable if the app has not loaded its configuration
// Returns ErrDatabaseUnavailable if the app is not connected to the database
// Returns ErrReadingNotFound if no reading was found for the device.
// Returns ErrUnclassifiedDatabaseError for other database errors.
func (s *Service) FindCurrentReading(ctx context.Context, device domain.DeviceName) (*domain.Reading, error) {
	s.responsesAnswered++
	if (device == domain.DeviceName{}) {
		return nil, ErrInvalidArgument
	}

	_, err := s.settingsProvider.Settings()
	if err != nil {
		return nil, ErrConfigurationUnavailable
	}

	reading, err := s.store.FindCurrentReading(ctx, device)
	if errors.Is(err, ErrReadingNotFound) || errors.Is(err, ErrDatabaseUnavailable) {
		return nil, err
	} else if err != nil {
		return nil, ErrUnclassifiedDatabaseError
	}
	return reading, nil
}

// GetReadingRange returns a possibly empty list of all readings for a device with timestamps between the specified inclusive range.
// Readings with timestamps at both exact endpoints are included.
// Returns an empty list if no reading was found for the device within the time range.
// Returns ErrInvalidArgument if the device argument is malformed. The timeRange may be zero-valued.
// Returns ErrConfigurationUnavailable if the app has not loaded its configuration
// Returns ErrDatabaseUnavailable if the app is not connected to the database
// Returns ErrUnclassifiedDatabaseError for other database errors.
func (s *Service) GetReadingRange(ctx context.Context, device domain.DeviceName, timeRange domain.TimeRange) ([]domain.Reading, error) {
	s.responsesAnswered++
	if (device == domain.DeviceName{}) {
		return nil, ErrInvalidArgument
	}

	_, err := s.settingsProvider.Settings()
	if err != nil {
		return nil, ErrConfigurationUnavailable
	}

	readings, err := s.store.GetReadingRange(ctx, device, timeRange)
	if errors.Is(err, ErrDatabaseUnavailable) {
		return nil, err
	} else if err != nil {
		return nil, ErrUnclassifiedDatabaseError
	}

	return readings, nil
}

// GetDeviceHealth returns the device health evaluation for a device based on the most recently submitted reading.
// The most recently submitted reading is not necessarily the one with the most recent timestamp as is the case with FindCurrentReading.
// If no reading is found for the device then the health status will be UNKNOWN
// If the most recent reading is older than the configured offline threshold then the status will be OFFLINE.
// The status will not be OFFLINE for a reading that is exactly at the OFFLINE threshold.
// The status will be HEALTHY if the reading temperature is inclusively within the configured temperature threshold.
// Readings at exactly the boundaries of the temperature threshold will be considered HEALTHY.
// Readings strictly outside the boundaries of the temperature threshold will be considered UNHEALTHY.
// Returns ErrInvalidArgument if the device argument is malformed.
// Returns ErrConfigurationUnavailable if the app has not loaded its configuration
// Returns ErrDatabaseUnavailable if the app is not connected to the database
// Returns ErrUnclassifiedDatabaseError for other database errors.
func (s *Service) GetDeviceHealth(ctx context.Context, device domain.DeviceName) (domain.DeviceHealth, error) {
	s.responsesAnswered++
	if (device == domain.DeviceName{}) {
		return domain.DeviceHealth{}, ErrInvalidArgument
	}

	settings, err := s.settingsProvider.Settings()
	if err != nil {
		return domain.DeviceHealth{}, ErrConfigurationUnavailable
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

func (s *Service) Ping(ctx context.Context) error {
	s.responsesAnswered++
	err := s.store.Ping(ctx)
	if err != nil {
		return ErrDatabaseUnavailable
	}
	return nil
}

// GetServiceHealth gets the responsiveness status and current attributes of the Service as a domain.ServiceHealth object.
func (s *Service) GetServiceHealth(ctx context.Context) domain.ServiceHealth {
	s.responsesAnswered++
	status := domain.Down
	databaseStatus := domain.Down

	pingErr := s.store.Ping(ctx)
	if pingErr == nil {
		databaseStatus = domain.Up
	}

	stationIdentifier := domain.StationName{}
	settings, err := s.settingsProvider.Settings()
	if err == nil {
		stationIdentifier = settings.StationIdentifier()
		status = databaseStatus
	}

	now, _ := domain.NewTimestamp(s.clock())
	upSeconds := now.Value().Sub(s.startTimeUTC).Seconds()
	return domain.NewServiceHealth(status, stationIdentifier, now, int(upSeconds), databaseStatus, s.responsesAnswered)
}
