package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/app"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/util"
)

const (
	errMsgNoSuchRoute        = "No such route"
	errMsgExtraBodyDataRR    = "Extra data in body for RecordReading"
	errMsgDecodingJsonRR     = "Error decoding JSON body for RecordReading"
	errMsgParsingDeviceNameF = "Error parsing device name from request for %s"
	errMsgMissingDeviceNameF = "Missing device name from request for %s"
	errMsgGettingFromGRR     = "Error getting 'from' timestamp from request for GetReadingRange"
	errMsgParsingFromGRR     = "Error parsing 'from' timestamp for GetReadingRange"
	errMsgGettingToGRR       = "Error getting 'to' timestamp from request for GetReadingRange"
	errMsgParsingToGRR       = "Error parsing 'to' timestamp for GetReadingRange"
)

type ServiceHandler struct {
	service app.DeviceHealthService
	logger  util.ServiceLogger
}

func (s *ServiceHandler) Unrouted(w http.ResponseWriter, r *http.Request) {
	s.respondWithError(w, ValidationError, errMsgNoSuchRoute)
}

func NewServiceHandler(service app.DeviceHealthService, logger util.ServiceLogger) *ServiceHandler {
	return &ServiceHandler{service: service, logger: logger}
}

func (s *ServiceHandler) logAndCategorizeErrorCode(err error) ErrorCode {
	ec := s._categorizeErrorCode(err)
	s.logger.Printf("Error [%v] categorized as ErrorCode %v", strings.Replace(err.Error(), "\n", " + ", -1), ec)
	return ec
}

func (s *ServiceHandler) _categorizeErrorCode(err error) ErrorCode {
	if errors.Is(ErrPathMissingDeviceName, err) || errors.Is(ErrRequestMissingTemperature, err) || errors.Is(err, ErrInvalidJsonBody) || errors.Is(err, ErrInvalidRequest) {
		return ValidationError
	}
	if errors.Is(err, ErrMissingFromTimestamp) || errors.Is(err, ErrMissingToTimestamp) || errors.Is(err, ErrInvalidFromTimestamp) || errors.Is(err, ErrInvalidToTimestamp) {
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

func bodyBytesAvailable(r *http.Request) bool {
	bytes := make([]byte, 1)
	read, err := r.Body.Read(bytes)
	if err == nil && read > 0 {
		return true
	}
	return false
}

func checkRequest(r *http.Request, wantQueryValues int, canHaveBody bool, route string) (error, string) {
	messages := make([]string, 0)
	if len(r.URL.Query()) != wantQueryValues {
		messages = append(messages, fmt.Sprintf("%d query parameters", wantQueryValues))
	}
	if len(r.PostForm) != 0 {
		messages = append(messages, "0 post form parameters")
	}
	if !canHaveBody {
		if bodyBytesAvailable(r) {
			messages = append(messages, "no body")
		}
	}
	if wantQueryValues > 0 {
		for param, values := range r.URL.Query() {
			if len(values) != 1 {
				messages = append(messages, fmt.Sprintf("parameter '%s' to appear once", param))
			}
		}
	}
	if len(messages) > 0 {
		message := fmt.Sprintf("%s expects %s.", route, strings.Join(messages, " and "))
		return ErrInvalidRequest, message
	}
	return nil, ""
}

func (s *ServiceHandler) respondWithError(w http.ResponseWriter, code ErrorCode, message string) {
	w.Header().Add("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(HttpSafeCode(code.Code()))
	dto := NewErrorResponseDTO(code.String(), message)
	err := json.NewEncoder(w).Encode(dto)
	if err != nil {
		s.logger.Printf("Error [%v] encoding error code %v with message '%s'.", err, code, message)
	}
}

func (s *ServiceHandler) respondWithJsonBytesAndCode(w http.ResponseWriter, jsonResponse []byte, code int) {
	w.Header().Add("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_, err := w.Write(jsonResponse)
	if err != nil {
		s.logger.Printf("Error [%v] encoding response.", err)
	}
}

func (s *ServiceHandler) respondWithJsonBytes(w http.ResponseWriter, jsonResponse []byte) {
	s.respondWithJsonBytesAndCode(w, jsonResponse, http.StatusOK)
}

func (s *ServiceHandler) getRequestDeviceName(r *http.Request, wantQueryValues int, canHaveBody bool, route string) (domain.DeviceName, error, string) {
	err, message := checkRequest(r, wantQueryValues, canHaveBody, route)
	if err != nil {
		return domain.DeviceName{}, err, message
	}
	deviceString := r.PathValue("deviceName")
	if deviceString == "" {
		return domain.DeviceName{}, ErrPathMissingDeviceName, fmt.Sprintf(errMsgMissingDeviceNameF, route)
	}
	device, err := domain.NewDeviceName(deviceString)
	if err != nil {
		return domain.DeviceName{}, err, fmt.Sprintf(errMsgParsingDeviceNameF, route)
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
	device, err, message := s.getRequestDeviceName(r, 0, true, "RecordReading")
	if err != nil {
		return ReadingDTO{}, err, message
	}

	dto := ReadingRequestDTO{}
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&dto)
	if err != nil {
		return ReadingDTO{}, errors.Join(ErrInvalidJsonBody, err), errMsgDecodingJsonRR
	}
	err = decoder.Decode(&dto)
	if !errors.Is(err, io.EOF) {
		return ReadingDTO{}, errors.Join(ErrInvalidJsonBody, err), errMsgExtraBodyDataRR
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
	device, err, message := s.getRequestDeviceName(r, 0, false, "FindCurrentReading")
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
	device, err, message := s.getRequestDeviceName(r, 2, false, "GetReadingRange")
	if err != nil {
		return ReadingRangeDTO{}, err, message
	}
	fromValue := r.FormValue("from")
	if fromValue == "" {
		return ReadingRangeDTO{}, ErrMissingFromTimestamp, errMsgGettingFromGRR
	}
	if !strings.HasSuffix(fromValue, "Z") {
		return ReadingRangeDTO{}, ErrInvalidFromTimestamp, "Timestamps must end in Z"
	}
	from, err := time.Parse(time.RFC3339, fromValue)
	if err != nil {
		return ReadingRangeDTO{}, errors.Join(ErrInvalidFromTimestamp, err), errMsgParsingFromGRR
	}
	toValue := r.FormValue("to")
	if toValue == "" {
		return ReadingRangeDTO{}, ErrMissingToTimestamp, errMsgGettingToGRR
	}
	if !strings.HasSuffix(toValue, "Z") {
		return ReadingRangeDTO{}, ErrInvalidToTimestamp, "Timestamps must end in Z"
	}
	to, err := time.Parse(time.RFC3339, toValue)
	if err != nil {
		return ReadingRangeDTO{}, errors.Join(ErrInvalidToTimestamp, err), errMsgParsingToGRR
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
	device, err, message := s.getRequestDeviceName(r, 0, false, "GetDeviceHealth")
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
	err, message := checkRequest(r, 0, false, "GetServiceHealth")
	if err != nil {
		s.respondWithError(w, s.logAndCategorizeErrorCode(err), message)
		return
	}

	callCount := r.Context().Value(callCountKey{}).(uint64)
	health := s.service.GetServiceHealth(r.Context(), callCount)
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
		return
	}
	code := http.StatusServiceUnavailable
	if health.Status().String() == domain.Up.String() && health.DatabaseStatus().String() == domain.Up.String() {
		code = http.StatusOK
	}
	s.respondWithJsonBytesAndCode(w, body, code)
}
