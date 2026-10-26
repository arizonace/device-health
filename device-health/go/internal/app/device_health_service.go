package app

import (
	"context"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
)

type DeviceHealthService interface {
	RecordReading(ctx context.Context, submission domain.ReadingSubmission) (domain.Reading, error)
	FindCurrentReading(ctx context.Context, device domain.DeviceName) (*domain.Reading, error)
	GetReadingRange(ctx context.Context, device domain.DeviceName, timeRange domain.TimeRange) ([]domain.Reading, error)
	GetDeviceHealth(ctx context.Context, device domain.DeviceName) (domain.DeviceHealth, error)
	Ping(ctx context.Context) error
	GetServiceHealth(ctx context.Context, callsInclusive uint64) domain.ServiceHealth
}
