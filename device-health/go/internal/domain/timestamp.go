package domain

import (
	"strings"
	"time"
)

// Timestamp contains a time.Time value pre-valiated to be in millisecond precision in the UTC time zone.
// Timestamp is struct equality safe because all times are in the same timezone and are truncated to milliseconds.
type Timestamp struct {
	value time.Time
}

// NewTimestamp constructs a Timestamp by validating the timezone of
// the input time.Time object and truncating it to milliseconds.
// Common timezone and millisecond normalization make the struct equality comparable.
// Returns ErrTimestampNotUTC if the input is not in UTC.
func NewTimestamp(t time.Time) (Timestamp, error) {
	if t.Location() != time.UTC {
		return Timestamp{}, ErrTimestampNotUTC
	}

	return Timestamp{t.Truncate(time.Millisecond)}, nil
}

// Value returns the Timestamp's validated time.Time value.
func (t Timestamp) Value() time.Time {
	return t.value
}

func (t Timestamp) String() string {
	if t.value.Truncate(time.Second) == t.value {
		return strings.Replace(t.value.Format(time.RFC3339Nano), "Z", ".000Z", 1)
	}
	return t.value.Format(time.RFC3339Nano)
}
