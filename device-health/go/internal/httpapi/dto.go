package httpapi

import "github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"

type ReadingRequestDTO struct {
	Temperature *float64 `json:"temperature"`
}

type ReadingValueDTO struct {
	Temperature float64          `json:"temperature"`
	Timestamp   domain.Timestamp `json:"timestamp"`
}

type ReadingDTO struct {
	Device  string          `json:"device"`
	Reading ReadingValueDTO `json:"reading"`
}

type ReadingRangeDTO struct {
	Device   string            `json:"device"`
	Readings []ReadingValueDTO `json:"readings"`
}

type DeviceHealthDTO struct {
	Device             string           `json:"device"`
	Status             string           `json:"status"`
	LastReadingIfKnown *ReadingValueDTO `json:"lastReadingIfKnown,omitempty"`
}

type ErrorDTO struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
