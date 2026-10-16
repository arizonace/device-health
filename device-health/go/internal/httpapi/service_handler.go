package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/app"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/util"
)

type ServiceHandler struct {
	service app.DeviceHealthService
	logger  util.ErrorLogger
}

func NewServiceHandler(service app.DeviceHealthService, logger util.ErrorLogger) *ServiceHandler {
	return &ServiceHandler{service: service, logger: logger}
}

func (s *ServiceHandler) logAndCategorizeErrorCode(err error) ErrorCode {
	ec := s._categorizeErrorCode(err)
	s.logger.Printf("Error [%v] categorized as ErrorCode %v", strings.Replace(err.Error(), "\n", " + ", -1), ec)
	return ec
}

func (s *ServiceHandler) _categorizeErrorCode(err error) ErrorCode {
	if errors.Is(ErrPathMissingDeviceName, err) || errors.Is(ErrRequestMissingTemperature, err) || errors.Is(err, ErrInvalidJsonBody) {
		return ValidationError
	}

	if errors.Is(err, domain.ErrEmptyArgument) || errors.Is(err, domain.ErrInvalidDeviceName) {
		return ValidationError
	}
	if errors.Is(err, domain.ErrInvertedTimeRange) || errors.Is(err, domain.ErrTimestampNotUTC) {
		return ValidationError
	}
	if errors.Is(err, domain.ErrUnparseableTemperature) || errors.Is(err, domain.ErrNonFiniteTemperature) {
		return ValidationError
	}
	if errors.Is(err, domain.ErrInvalidStationIdentifier) || errors.Is(err, domain.ErrNonPositivePeriod) {
		return ValidationError
	}

	if errors.Is(err, app.ErrInvalidArgument) {
		return ValidationError
	}
	if errors.Is(err, app.ErrConfigurationUnavailable) {
		return ConfigurationUnavailable
	}
	if errors.Is(err, app.ErrDatabaseUnavailable) {
		return DatabaseUnavailable
	}
	if errors.Is(err, app.ErrReadingNotFound) {
		return ReadingNotFound
	}
	if errors.Is(err, app.ErrReadingTimestampConflict) {
		return ReadingTimestampConflict
	}
	if errors.Is(err, app.ErrUnclassifiedDatabaseError) {
		return InternalError
	}
	if errors.Is(err, app.ErrServiceInternalError) {
		return InternalError
	}
	return InternalError
}

func (s *ServiceHandler) respondWithError(w http.ResponseWriter, code ErrorCode, message string) {
	w.WriteHeader(code.Code())
	w.Header().Add("Content-Type", "application/json; charset=utf-8")
	dto := ErrorDTO{Code: code.String(), Message: message}
	err := json.NewEncoder(w).Encode(dto)
	if err != nil {
		s.logger.Printf("Error [%v] encoding error response %v", err, code)
	}
}

func (s *ServiceHandler) respondWithJsonBytes(w http.ResponseWriter, jsonResponse []byte) {
	w.WriteHeader(http.StatusOK)
	w.Header().Add("Content-Type", "application/json; charset=utf-8")
	_, err := w.Write(jsonResponse)
	if err != nil {
		s.logger.Printf("Error [%v] encoding response.", err)
	}
}

func (s *ServiceHandler) recordReading(w http.ResponseWriter, r *http.Request) {
	dto, err, message := s._recordReading(r)
	if err != nil {
		s.respondWithError(w, s.logAndCategorizeErrorCode(err), message)
	} else {
		body, err := json.Marshal(dto)
		if err != nil {
			s.respondWithError(w, InternalError, "packaging response")
		}
		s.respondWithJsonBytes(w, body)
	}
}

func (s *ServiceHandler) _recordReading(r *http.Request) (ReadingDTO, error, string) {
	deviceString := r.PathValue("deviceName")
	if deviceString == "" {
		return ReadingDTO{}, ErrPathMissingDeviceName, "getting device name for recordReading"
	}
	device, err := domain.NewDeviceName(deviceString)
	if err != nil {
		return ReadingDTO{}, err, "storing device name for recordReading"
	}

	dto := ReadingRequestDTO{}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&dto)
	if err != nil {
		return ReadingDTO{}, errors.Join(ErrInvalidJsonBody, err), "decoding JSON body for recordReading"
	}
	if dto.Temperature == nil {
		return ReadingDTO{}, ErrRequestMissingTemperature, fmt.Sprintf("decoding JSON body [%+v] for recordReading", dto)
	}
	temperature, err := domain.NewTemperature(*dto.Temperature)
	if err != nil {
		return ReadingDTO{}, err, fmt.Sprintf("storing temperature from [%+v]", dto)
	}

	submission, err := domain.NewReadingSubmission(device, temperature)
	if err != nil {
		return ReadingDTO{}, err, "creating submission for recordReading"
	}
	reading, err := s.service.RecordReading(r.Context(), submission)
	if err != nil {
		return ReadingDTO{}, err, "recording reading"
	}
	rDto := ReadingDTO{Device: device.String(), Reading: ReadingValueDTO{Temperature: reading.Temperature().Value(), Timestamp: reading.Timestamp().String()}}
	return rDto, nil, ""
}

func (s *ServiceHandler) findCurrentReading(w http.ResponseWriter, r *http.Request) {
	dto, err, message := s._findCurrentReading(r)
	if err != nil {
		s.respondWithError(w, s.logAndCategorizeErrorCode(err), message)
	} else {
		body, err := json.Marshal(dto)
		if err != nil {
			s.respondWithError(w, InternalError, "Error packaging response")
		}
		s.respondWithJsonBytes(w, body)
	}
}

func (s *ServiceHandler) _findCurrentReading(r *http.Request) (ReadingDTO, error, string) {
	device, err := domain.NewDeviceName(r.PathValue("deviceName"))
	if err != nil {
		return ReadingDTO{}, err, "Unable to parse device name"
	}
	reading, err := s.service.FindCurrentReading(r.Context(), device)
	if err != nil {
		return ReadingDTO{}, err, "Unable to find current reading"
	}
	dto := ReadingDTO{Device: device.String(), Reading: ReadingValueDTO{Temperature: reading.Temperature().Value(), Timestamp: reading.Timestamp().String()}}
	return dto, nil, ""
}

func (s *ServiceHandler) getReadingRange(w http.ResponseWriter, r *http.Request) {
	dto, err, message := s._getReadingRange(r)
	if err != nil {
		s.respondWithError(w, s.logAndCategorizeErrorCode(err), message)
	} else {
		body, err := json.Marshal(dto)
		if err != nil {
			s.respondWithError(w, InternalError, "Error packaging response")
		}
		s.respondWithJsonBytes(w, body)
	}
}

func (s *ServiceHandler) _getReadingRange(r *http.Request) (ReadingRangeDTO, error, string) {
	device, err := domain.NewDeviceName(r.PathValue("deviceName"))
	if err != nil {
		return ReadingRangeDTO{}, err, "Unable to parse device name"
	}
	from, err := time.Parse(time.RFC3339, r.FormValue("from"))
	if err != nil {
		return ReadingRangeDTO{}, err, "Unable to parse from time"
	}
	to, err := time.Parse(time.RFC3339, r.FormValue("to"))
	if err != nil {
		return ReadingRangeDTO{}, err, "Unable to parse to time"
	}
	timeRange, err := domain.NewTimeRangeFromTimes(from, to)
	if err != nil {
		return ReadingRangeDTO{}, err, "Invalid time range"
	}
	readingRange, err := s.service.GetReadingRange(r.Context(), device, timeRange)
	if err != nil {
		return ReadingRangeDTO{}, err, "Unable to get reading range"
	}
	dto := ReadingRangeDTO{Device: device.String(), Readings: make([]ReadingValueDTO, len(readingRange))}
	for _, r := range readingRange {
		dto.Readings = append(dto.Readings, ReadingValueDTO{Temperature: r.Temperature().Value(), Timestamp: r.Timestamp().String()})
	}
	return dto, nil, ""
}

func (s *ServiceHandler) getDeviceHealth(w http.ResponseWriter, r *http.Request) {
	dto, err, message := s._getDeviceHealth(r)
	if err != nil {
		s.respondWithError(w, s.logAndCategorizeErrorCode(err), message)
	} else {
		body, err := json.Marshal(dto)
		if err != nil {
			s.respondWithError(w, InternalError, "Error packaging response")
		}
		s.respondWithJsonBytes(w, body)
	}
}

func (s *ServiceHandler) _getDeviceHealth(r *http.Request) (DeviceHealthDTO, error, string) {
	device, err := domain.NewDeviceName(r.PathValue("deviceName"))
	if err != nil {
		return DeviceHealthDTO{}, err, "Unable to parse device name"
	}
	health, err := s.service.GetDeviceHealth(r.Context(), device)
	if err != nil {
		return DeviceHealthDTO{}, err, "Unable to get device health"
	}
	dto := DeviceHealthDTO{Device: device.String(), Status: health.Status().String(), LastReadingIfKnown: nil}
	if health.LastReading() != nil {
		dto.LastReadingIfKnown = &ReadingValueDTO{Temperature: health.LastReading().Temperature().Value(), Timestamp: health.LastReading().Timestamp().String()}
	}
	return dto, nil, ""
}

func (s *ServiceHandler) getServiceHealth(w http.ResponseWriter, r *http.Request) {
	health := s.service.GetServiceHealth(r.Context())
	dto := ServiceHealthDTO{
		ServiceStatus:     health.Status().String(),
		StationIdentifier: health.StationIdentifier().String(),
		Now:               health.Now().String(),
		UptimeSeconds:     health.UptimeSeconds(),
		DatabaseStatus:    health.DatabaseStatus().String(),
		ResponsesAnswered: health.ResponsesAnswered(),
	}
	body, err := json.Marshal(dto)
	if err != nil {
		s.respondWithError(w, InternalError, "Error packaging response")
	}
	s.respondWithJsonBytes(w, body)
}
