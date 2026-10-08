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
		{"VALIDATION_ERROR", VALIDATION_ERROR, VALIDATION_ERROR_CODE},
		{"READING_NOT_FOUND", READING_NOT_FOUND, READING_NOT_FOUND_CODE},
		{"READING_TIMESTAMP_CONFLICT", READING_TIMESTAMP_CONFLICT, READING_TIMESTAMP_CONFLICT_CODE},
		{"INTERNAL_ERROR", INTERNAL_ERROR, INTERNAL_ERROR_CODE},
		{"DATABASE_UNAVAILABLE", DATABASE_UNAVAILABLE, DATABASE_UNAVAILABLE_CODE},
		{"CONFIGURATION_UNAVAILABLE", CONFIGURATION_UNAVAILABLE, CONFIGURATION_UNAVAILABLE_CODE},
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
