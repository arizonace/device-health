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
	if errors.Is(err, ErrMissingFromTimestamp) || errors.Is(err, ErrMissingToTimestamp) || errors.Is(err, ErrInvalidFromTimestamp) || errors.Is(err, ErrMissingToTimestamp) {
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

func HttpSafeCode(code int) int {
	if code <= 0 {
		return http.StatusInternalServerError
	}
	return code
}

func (s *ServiceHandler) respondWithError(w http.ResponseWriter, code ErrorCode, message string) {
	w.WriteHeader(HttpSafeCode(code.Code()))
	w.Header().Add("Content-Type", "application/json; charset=utf-8")
	dto := NewErrorResponseDTO(code.String(), message)
	err := json.NewEncoder(w).Encode(dto)
	if err != nil {
		s.logger.Printf("Error [%v] encoding error code %v with message '%s'.", err, code, message)
	}
}

func (s *ServiceHandler) respondWithJsonBytesAndCode(w http.ResponseWriter, jsonResponse []byte, code int) {
	w.WriteHeader(code)
	w.Header().Add("Content-Type", "application/json; charset=utf-8")
	_, err := w.Write(jsonResponse)
	if err != nil {
		s.logger.Printf("Error [%v] encoding response.", err)
	}
}

func (s *ServiceHandler) respondWithJsonBytes(w http.ResponseWriter, jsonResponse []byte) {
	s.respondWithJsonBytesAndCode(w, jsonResponse, http.StatusOK)
}

func (s *ServiceHandler) getRequestDeviceName(r *http.Request, when string) (domain.DeviceName, error, string) {
	deviceString := r.PathValue("deviceName")
	if deviceString == "" {
		return domain.DeviceName{}, ErrPathMissingDeviceName, fmt.Sprintf("Missing device name from request %s", when)
	}
	device, err := domain.NewDeviceName(deviceString)
	if err != nil {
		return domain.DeviceName{}, err, fmt.Sprintf("Error parsing device name from request %s", when)
	}
	return device, nil, ""
}

func (s *ServiceHandler) RecordReading(w http.ResponseWriter, r *http.Request) {
	dto, err, message := s._recordReading(r)
	if err != nil {
		s.respondWithError(w, s.logAndCategorizeErrorCode(err), message)
	} else {
		body, err := json.Marshal(dto)
		if err != nil {
			s.respondWithError(w, InternalError, "Error packaging response for RecordReading")
		}
		s.respondWithJsonBytesAndCode(w, body, http.StatusCreated)
	}
}

func (s *ServiceHandler) _recordReading(r *http.Request) (ReadingDTO, error, string) {
	device, err, message := s.getRequestDeviceName(r, "for RecordReading")
	if err != nil {
		return ReadingDTO{}, err, message
	}

	dto := ReadingRequestDTO{}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&dto)
	if err != nil {
		return ReadingDTO{}, errors.Join(ErrInvalidJsonBody, err), "Error decoding JSON body for RecordReading"
	}
	if dto.Temperature == nil {
		s.logger.Printf("Missing temperature in JSON body [%+v] for RecordReading", dto)
		return ReadingDTO{}, ErrRequestMissingTemperature, "Missing temperature in JSON body for RecordReading"
	}
	temperature, err := domain.NewTemperature(*dto.Temperature)
	if err != nil {
		s.logger.Printf("Error storing temperature from [%+v] for RecordReading", dto)
		return ReadingDTO{}, err, "Error storing temperature for RecordReading"
	}

	submission, err := domain.NewReadingSubmission(device, temperature)
	if err != nil {
		return ReadingDTO{}, err, "Error creating submission for RecordReading"
	}
	reading, err := s.service.RecordReading(r.Context(), submission)
	if err != nil {
		return ReadingDTO{}, err, "Error from service for RecordReading"
	}
	rDto := NewReadingDTOFromReading(reading)
	return rDto, nil, ""
}

func (s *ServiceHandler) FindCurrentReading(w http.ResponseWriter, r *http.Request) {
	dto, err, message := s._findCurrentReading(r)
	if err != nil {
		s.respondWithError(w, s.logAndCategorizeErrorCode(err), message)
	} else {
		body, err := json.Marshal(*dto)
		if err != nil {
			s.respondWithError(w, InternalError, "Error packaging response for FindCurrentReading")
		}
		s.respondWithJsonBytes(w, body)
	}
}

func (s *ServiceHandler) _findCurrentReading(r *http.Request) (*ReadingDTO, error, string) {
	device, err, message := s.getRequestDeviceName(r, "for FindCurrentReading")
	if err != nil {
		return nil, err, message
	}
	reading, err := s.service.FindCurrentReading(r.Context(), device)
	if errors.Is(err, app.ErrReadingNotFound) {
		return nil, app.ErrReadingNotFound, "no reading found for FindCurrentReading"
	} else if err != nil {
		return nil, err, "Error from service for FindCurrentReading"
	} else if reading == nil {
		return nil, app.ErrReadingNotFound, "no reading found for FindCurrentReading"
	}
	dto := NewReadingDTOFromReading(*reading)
	return &dto, nil, ""
}

func (s *ServiceHandler) GetReadingRange(w http.ResponseWriter, r *http.Request) {
	dto, err, message := s._getReadingRange(r)
	if err != nil {
		s.respondWithError(w, s.logAndCategorizeErrorCode(err), message)
	} else {
		body, err := json.Marshal(dto)
		if err != nil {
			s.respondWithError(w, InternalError, "Error packaging response for GetReadingRange")
		}
		s.respondWithJsonBytes(w, body)
	}
}

func (s *ServiceHandler) _getReadingRange(r *http.Request) (ReadingRangeDTO, error, string) {
	device, err, message := s.getRequestDeviceName(r, "for GetReadingRange")
	if err != nil {
		return ReadingRangeDTO{}, err, message
	}
	fromValue := r.FormValue("from")
	if fromValue == "" {
		return ReadingRangeDTO{}, ErrMissingFromTimestamp, "Error getting from timestamp from request for GetReadingRange"
	}
	from, err := time.Parse(time.RFC3339, fromValue)
	if err != nil {
		return ReadingRangeDTO{}, errors.Join(ErrInvalidFromTimestamp, err), "Error parsing from time for GetReadingRange"
	}
	toValue := r.FormValue("to")
	if toValue == "" {
		return ReadingRangeDTO{}, ErrMissingToTimestamp, "Error getting to timestamp from request for GetReadingRange"
	}
	to, err := time.Parse(time.RFC3339, toValue)
	if err != nil {
		return ReadingRangeDTO{}, errors.Join(ErrInvalidToTimestamp, err), "Error parsing to time for GetReadingRange"
	}
	timeRange, err := domain.NewTimeRangeFromTimes(from, to)
	if err != nil {
		return ReadingRangeDTO{}, err, "Invalid time range for GetReadingRange"
	}
	readingRange, err := s.service.GetReadingRange(r.Context(), device, timeRange)
	if err != nil {
		return ReadingRangeDTO{}, err, "Error from Service for GetReadingRange"
	}
	dto := ReadingRangeDTO{Device: device.String(), Readings: make([]ReadingValueDTO, len(readingRange))}
	for i, r := range readingRange {
		dto.Readings[i] = ReadingValueDTO{Temperature: r.Temperature().Value(), Timestamp: r.Timestamp().String()}
	}
	return dto, nil, ""
}

func (s *ServiceHandler) GetDeviceHealth(w http.ResponseWriter, r *http.Request) {
	dto, err, message := s._getDeviceHealth(r)
	if err != nil {
		s.respondWithError(w, s.logAndCategorizeErrorCode(err), message)
	} else {
		body, err := json.Marshal(dto)
		if err != nil {
			s.respondWithError(w, InternalError, "Error packaging response for GetDeviceHealth")
		}
		s.respondWithJsonBytes(w, body)
	}
}

func (s *ServiceHandler) _getDeviceHealth(r *http.Request) (DeviceHealthDTO, error, string) {
	device, err, message := s.getRequestDeviceName(r, "for GetDeviceHealth")
	if err != nil {
		return DeviceHealthDTO{}, err, message
	}
	health, err := s.service.GetDeviceHealth(r.Context(), device)
	if err != nil {
		return DeviceHealthDTO{}, err, "Error from service for GetDeviceHealth"
	}
	dto := DeviceHealthDTO{Device: device.String(), Status: health.Status().String(), LastReadingIfKnown: nil}
	if health.LastReading() != nil {
		dto.LastReadingIfKnown = &ReadingValueDTO{Temperature: health.LastReading().Temperature().Value(), Timestamp: health.LastReading().Timestamp().String()}
	}
	return dto, nil, ""
}

func (s *ServiceHandler) GetServiceHealth(w http.ResponseWriter, r *http.Request) {
	health := s.service.GetServiceHealth(r.Context())
	stationID := health.StationIdentifier().String()
	var pStationID *string = nil
	if health.StationIdentifier().String() != "" {
		pStationID = &stationID
	}
	dto := ServiceHealthDTO{
		ServiceStatus:     health.Status().String(),
		StationIdentifier: pStationID,
		Now:               health.Now().String(),
		UptimeSeconds:     health.UptimeSeconds(),
		DatabaseStatus:    health.DatabaseStatus().String(),
		ResponsesAnswered: health.ResponsesAnswered(),
	}
	body, err := json.Marshal(dto)
	if err != nil {
		s.respondWithError(w, InternalError, "Error packaging response for GetServiceHealth")
	}
	s.respondWithJsonBytes(w, body)
}
