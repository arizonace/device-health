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
	from = from.Truncate(time.Millisecond)
	to = to.Truncate(time.Millisecond)
	if from.After(to) {
		return TimeRange{}, ErrTimeRangeInverted
	}
	return TimeRange{
		from,
		to,
	}, nil
}

func (t TimeRange) FromInclusive() time.Time { return t.fromInclusive }
func (t TimeRange) ToInclusive() time.Time   { return t.toInclusive }
