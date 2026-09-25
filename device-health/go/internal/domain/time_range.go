package domain

import "time"

type TimeRange struct {
	fromInclusive time.Time
	toInclusive   time.Time
}

func NewTimeRange(from, to time.Time) (TimeRange, error) {
	if from.Location() != time.UTC {
		return TimeRange{}, ErrTimestampNotUTC
	}
	if to.Location() != time.UTC {
		return TimeRange{}, ErrTimestampNotUTC
	}
	if from.After(to) {
		return TimeRange{}, ErrTimeRangeInverted
	}
	return TimeRange{
		from.Truncate(time.Millisecond),
		to.Truncate(time.Millisecond),
	}, nil
}
