package httpapi

import "net/http"

// ErrorCode is returned as the HTTP error code
type ErrorCode string

const (
	// ValidationError means the input was invalid or unparseable
	ValidationError ErrorCode = "ValidationError"

	// ReadingNotFound means the reading was not found in the database
	ReadingNotFound ErrorCode = "READING_NOT_FOUND"

	// ReadingTimestampConflict means
	ReadingTimestampConflict ErrorCode = "READING_TIMESTAMP_CONFLICT"

	// InternalError means
	InternalError ErrorCode = "INTERNAL_ERROR"

	// DatabaseUnavailable means
	DatabaseUnavailable ErrorCode = "DATABASE_UNAVAILABLE"

	// ConfigurationUnavailable means
	ConfigurationUnavailable ErrorCode = "CONFIGURATION_UNAVAILABLE"
)

// Define the enum values using iota.
const (
	ValidationErrorCode          int = http.StatusBadRequest
	ReadingNotFoundCode          int = http.StatusNotFound
	ReadingTimestampConflictCode int = http.StatusConflict
	InternalErrorCode            int = http.StatusInternalServerError
	DatabaseUnavailableCode      int = http.StatusServiceUnavailable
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
		return http.StatusInternalServerError
	}
}

func (e ErrorCode) String() string { return string(e) }
