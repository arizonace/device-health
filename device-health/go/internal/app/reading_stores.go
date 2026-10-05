package app

import "github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"

type ReadingStores interface {
	InsertReading(submission domain.ReadingSubmission) (domain.Reading, error)
	FindCurrentReading(deviceName domain.DeviceName) (*domain.Reading, error)
	GetReadingRange(deviceName domain.DeviceName, timeRange domain.TimeRange) ([]domain.Reading, error)
}
