package domain

import (
	"fmt"
	"time"
)

// TimeRange contains a pair of Timestamp endpoints pre-validated
// such that fromInclusive is not after toInclusive. Both endpoints
// are stored in UTC. The struct is value comparable.
type TimeRange struct {
	fromInclusive Timestamp
	toInclusive   Timestamp
}

// NewTimeRange constructs a TimeRange from a pair of pre-validated Timestamp endpoints
// and validates that fromInclusive is not after toInclusive.
// Returns ErrInvertedTimeRange if the input fromInclusive is after the input toInclusive.
func NewTimeRange(fromInclusive, toInclusive Timestamp) (TimeRange, error) {
	if fromInclusive.Value().After(toInclusive.Value()) {
		return TimeRange{}, ErrInvertedTimeRange
	}
	return TimeRange{fromInclusive: fromInclusive, toInclusive: toInclusive}, nil
}

// NewTimeRangeFromTimes constructs a TimeRange from a pair of time.Time endpoints performing
// all the validations of Timestamp and TimeRange objects.
// The endpoints are in millisecond precision and the from endpoint is not after the before endpoint.
// Returns ErrInvertedTimeRange from NewTimeRange if the time endpoints are out of order.
// Returns ErrTimestampNotUTC from Timestamp if either of the timestamps are not in UTC.
func NewTimeRangeFromTimes(from, to time.Time) (TimeRange, error) {
	fromInclusive, err := NewTimestamp(from)
	if err != nil {
		return TimeRange{}, err
	}
	toInclusive, err := NewTimestamp(to)
	if err != nil {
		return TimeRange{}, err
	}
	return NewTimeRange(fromInclusive, toInclusive)
}

// FromInclusive returns the TimeRange's From endpoint
func (t TimeRange) FromInclusive() Timestamp { return t.fromInclusive }

// ToInclusive returns the TimeRange's To endpoint
func (t TimeRange) ToInclusive() Timestamp { return t.toInclusive }

// IncludesTime returns true when the moment is inclusively between the TimeRange's endpoints.
func (t TimeRange) IncludesTime(moment time.Time) bool {
	return !(t.fromInclusive.value.After(moment) || t.toInclusive.value.Before(moment))
}

// Includes returns true when the moment is inclusively between the TimeRange's endpoints.
func (t TimeRange) Includes(moment Timestamp) bool {
	return t.IncludesTime(moment.value)
}

func (t TimeRange) String() string {
	return fmt.Sprintf("[%s>->%s]", t.fromInclusive.String(), t.toInclusive.String())
}
