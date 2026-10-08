package httpapi

// ErrorCode is returned as the HTTP error code
type ErrorCode string

const (
	// VALIDATION_ERROR means the input was invalid or unparseable
	VALIDATION_ERROR ErrorCode = "VALIDATION_ERROR"

	// READING_NOT_FOUND means the reading was not found in the database
	READING_NOT_FOUND ErrorCode = "READING_NOT_FOUND"

	// READING_TIMESTAMP_CONFLICT means
	READING_TIMESTAMP_CONFLICT ErrorCode = "READING_TIMESTAMP_CONFLICT"

	// INTERNAL_ERROR means
	INTERNAL_ERROR ErrorCode = "INTERNAL_ERROR"

	// DATABASE_UNAVAILABLE means
	DATABASE_UNAVAILABLE ErrorCode = "DATABASE_UNAVAILABLE"

	// CONFIGURATION_UNAVAILABLE means
	CONFIGURATION_UNAVAILABLE ErrorCode = "CONFIGURATION_UNAVAILABLE"
)

// Define the enum values using iota.
const (
	VALIDATION_ERROR_CODE           int = 400
	READING_NOT_FOUND_CODE          int = 404
	READING_TIMESTAMP_CONFLICT_CODE int = 409
	INTERNAL_ERROR_CODE             int = 500
	DATABASE_UNAVAILABLE_CODE       int = 503
	CONFIGURATION_UNAVAILABLE_CODE  int = 503
)

func (e ErrorCode) Code() int {
	switch e {
	case VALIDATION_ERROR:
		return VALIDATION_ERROR_CODE
	case READING_NOT_FOUND:
		return READING_NOT_FOUND_CODE
	case READING_TIMESTAMP_CONFLICT:
		return READING_TIMESTAMP_CONFLICT_CODE
	case INTERNAL_ERROR:
		return INTERNAL_ERROR_CODE
	case DATABASE_UNAVAILABLE:
		return DATABASE_UNAVAILABLE_CODE
	case CONFIGURATION_UNAVAILABLE:
		return CONFIGURATION_UNAVAILABLE_CODE
	default:
		return 500
	}
}

func (e ErrorCode) String() string { return string(e) }
