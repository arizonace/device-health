package httpapi

import (
	"fmt"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
)

type ReadingRequestDTO struct {
	Temperature *float64 `json:"temperature"`
}

type ReadingValueDTO struct {
	Temperature float64 `json:"temperature"`
	Timestamp   string  `json:"timestamp"`
}

func NewReadingValueDTO(temperature float64, timestamp string) ReadingValueDTO {
	return ReadingValueDTO{Temperature: temperature, Timestamp: timestamp}
}

type ReadingDTO struct {
	Device  string          `json:"device"`
	Reading ReadingValueDTO `json:"reading"`
}

func NewReadingDTO(device string, temperature float64, timestamp string) ReadingDTO {
	return ReadingDTO{Device: device, Reading: NewReadingValueDTO(temperature, timestamp)}
}

func NewReadingDTOFromReading(reading domain.Reading) ReadingDTO {
	return NewReadingDTO(reading.Device().String(), reading.Temperature().Value(), reading.Timestamp().String())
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

func (dto DeviceHealthDTO) String() string {
	return fmt.Sprintf("{%s, %s, %v}", dto.Device, dto.Status, dto.LastReadingIfKnown)
}

type ServiceHealthDTO struct {
	ServiceStatus     string  `json:"status"`
	StationIdentifier *string `json:"station_identifier"`
	Now               string  `json:"now"`
	UptimeSeconds     int     `json:"uptime_seconds"`
	DatabaseStatus    string  `json:"database"`
	ResponsesAnswered uint64  `json:"responses_answered"`
}

type ErrorDTO struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func NewErrorDTO(code string, message string) ErrorDTO {
	return ErrorDTO{Code: code, Message: message}
}

type ErrorResponseDTO struct {
	Error ErrorDTO `json:"error"`
}

func NewErrorResponseDTO(errorCode string, message string) ErrorResponseDTO {
	return ErrorResponseDTO{Error: NewErrorDTO(errorCode, message)}
}
