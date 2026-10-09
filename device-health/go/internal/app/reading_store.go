package app

import (
	"context"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
)

type ReadingStore interface {
	InsertReading(ctx context.Context, submission domain.ReadingSubmission) (domain.Reading, error)
	FindCurrentReading(ctx context.Context, deviceName domain.DeviceName) (*domain.Reading, error)
	GetReadingRange(ctx context.Context, deviceName domain.DeviceName, timeRange domain.TimeRange) ([]domain.Reading, error)
	Ping(ctx context.Context) error
}
