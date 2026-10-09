package httpapi

import (
	"testing"
)

func TestErrorCode_String(t *testing.T) {
	cases := []struct {
		name string
		e    ErrorCode
		code int
	}{
		{"ValidationError", ValidationError, ValidationErrorCode},
		{"READING_NOT_FOUND", ReadingNotFound, ReadingNotFoundCode},
		{"READING_TIMESTAMP_CONFLICT", ReadingTimestampConflict, ReadingTimestampConflictCode},
		{"INTERNAL_ERROR", InternalError, InternalErrorCode},
		{"DATABASE_UNAVAILABLE", DatabaseUnavailable, DatabaseUnavailableCode},
		{"CONFIGURATION_UNAVAILABLE", ConfigurationUnavailable, ConfigurationUnavailableCode},
		{"UNKNOWN", ErrorCode("UNKNOWN"), 500},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.e.Code() != c.code {
				t.Errorf("Unexpected Code()=%d when expecting %d", c.e.Code(), c.code)
			}
			if c.e.String() != c.name {
				t.Errorf("Unexpected String()='%s' when expecting '%s'", c.e.String(), c.name)
			}
		})
	}
}
