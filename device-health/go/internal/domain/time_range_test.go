package domain

import (
	"errors"
	"testing"
	"time"
)

func TestNewTimeRange_ValidTimes_Succeed(t *testing.T) {
	// Use a time in the past to avoid any test of future time acceptance.
	// Use the same instant for the nonUTC time as the UTC time to avoid inadvertently testing range inversion.
	nonUTC := time.Now().AddDate(0, 0, 1).Truncate(time.Millisecond)
	var baseTime = nonUTC.UTC().Truncate(time.Millisecond) // truncate again after TZ conversion per Truncate doc comment

	var cases = []struct {
		name     string
		from     time.Time
		to       time.Time
		expected error
	}{
		{"equal UTC millisecond endpoints", baseTime, baseTime, nil},
		{"ascending UTC endpoints", baseTime, baseTime.Add(time.Millisecond), nil},
		{"full-millisecond inverted range", baseTime.Add(time.Millisecond), baseTime, ErrTimeRangeInverted},
		{"non-UTC from", nonUTC, baseTime.Add(time.Millisecond), ErrTimestampNotUTC},
		{"non-UTC to", baseTime.Add(-time.Millisecond), nonUTC, ErrTimestampNotUTC},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var _, err = NewTimeRange(c.from, c.to)
			if c.expected == nil && err != nil {
				t.Errorf("NewTimeRange returned unexpected error %v", err)
			} else if c.expected != nil && !errors.Is(err, c.expected) {
				t.Error("NewTimeRange did not return expected error.")
			}
		})
	}
}

func TestNewTimeRange_SubMillisecondInputs(t *testing.T) {
	baseTime := time.Now().UTC().Truncate(time.Millisecond)
	justAbove := baseTime.Add(time.Microsecond)
	nearTheNext := baseTime.Add(time.Microsecond * 999)
	var timeRange, err = NewTimeRange(justAbove, nearTheNext)
	if err != nil {
		t.Error("Unexpected error creating TimeRange with endpoints within the same millisecond.")
	}

	t.Run("sub-millisecond inputs truncate, never round", func(t *testing.T) {
		if timeRange.fromInclusive != baseTime {
			t.Error("TimeRange 'from' endpoint was not truncated to milliseconds.")
		}
		if timeRange.toInclusive != baseTime {
			t.Error("TimeRange 'to' endpoint was not truncated to milliseconds.")
		}
	})

	t.Run("two inputs that collapse to the same millisecond are accepted", func(t *testing.T) {
		if timeRange.fromInclusive != timeRange.toInclusive {
			t.Error("TimeRange within the same millisecond did not collapse to the same value.")
		}
	})
}
