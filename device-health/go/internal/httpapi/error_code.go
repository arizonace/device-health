package httpapi

import "net/http"

// ErrorCode is returned as the HTTP error code
type ErrorCode string

const (
	// ValidationError means the input was invalid or unparseable
	ValidationError ErrorCode = "VALIDATION_ERROR"

	// ReadingNotFound means the reading was not found in the database
	ReadingNotFound ErrorCode = "READING_NOT_FOUND"

	// ReadingTimestampConflict means that the timestamp was the same as another reading for the same device.
	// For server assigned timestamps, that means the readings were added within the system granularity
	// of one millisecond.
	ReadingTimestampConflict ErrorCode = "READING_TIMESTAMP_CONFLICT"

	// InternalError means an error occurred that cannot be classified as one of the other errors.
	InternalError ErrorCode = "INTERNAL_ERROR"

	// DatabaseUnavailable means the service cannot reach the database.
	DatabaseUnavailable ErrorCode = "DATABASE_UNAVAILABLE"

	// ConfigurationUnavailable means the service has not loaded a configuration.
	ConfigurationUnavailable ErrorCode = "CONFIGURATION_UNAVAILABLE"
)

// Define the enum values.
const (
	// ValidationErrorCode == 400 == http.StatusBadRequest is the http code returned for ValidationError
	ValidationErrorCode int = http.StatusBadRequest
	// ReadingNotFoundCode == 404 == http.StatusNotFound is the http code returned for ReadingNotFound
	ReadingNotFoundCode int = http.StatusNotFound
	// ReadingTimestampConflictCode == 409 == http.StatusConflict is the http code returned for ReadingTimestampConflict
	ReadingTimestampConflictCode int = http.StatusConflict
	// InternalErrorCode == 500 == http.StatusInternalServerError is the http code returned for InternalError
	InternalErrorCode int = http.StatusInternalServerError
	// DatabaseUnavailableCode == 503 == http.StatusServiceUnavailable is the http code returned for DatabaseUnavailable
	DatabaseUnavailableCode int = http.StatusServiceUnavailable
	// ConfigurationUnavailableCode == 503 == http.StatusServiceUnavailable is the http code returned for ConfigurationUnavailable
	ConfigurationUnavailableCode int = http.StatusServiceUnavailable
)

func (e ErrorCode) Code() int {
	switch e {
	case ValidationError:
		return ValidationErrorCode
	case ReadingNotFound:
		return ReadingNotFoundCode
	case ReadingTimestampConflict:
		return ReadingTimestampConflictCode
	case InternalError:
		return InternalErrorCode
	case DatabaseUnavailable:
		return DatabaseUnavailableCode
	case ConfigurationUnavailable:
		return ConfigurationUnavailableCode
	default:
		return 0 // Invalid ErrorCode
	}
}

func (e ErrorCode) String() string { return string(e) }
