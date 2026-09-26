package domain

import (
	"errors"
	"testing"
	"time"
)

func TestNewTimeRange(t *testing.T) {
	// Use a time in the past to avoid any test of future time acceptance.
	// Use the same instant for the nonUTC time as the UTC time to avoid inadvertently testing range inversion.
	baseTime, err := NewTimestamp(time.Date(2026, time.September, 16, 15, 15, 16, 123_000_000, time.UTC))
	if err != nil {
		t.Fatal("TestNewTimeRange failed to create base Timestamp.")
	}
	after, err := NewTimestamp(baseTime.Value().Add(time.Millisecond))
	if err != nil {
		t.Fatal("TestNewTimeRange failed to create after Timestamp.")
	}
	zero := Timestamp{}

	cases := []struct {
		name    string
		from    Timestamp
		to      Timestamp
		wantErr error
	}{
		{"equal endpoints", baseTime, baseTime, nil},
		{"ascending endpoints", baseTime, after, nil},
		{"descending endpoints", after, baseTime, ErrTimeRangeInverted},
		{"zero endpoints", zero, zero, nil},
		{"zero from", zero, baseTime, nil},
		{"zero after", baseTime, zero, ErrTimeRangeInverted},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actual, err := NewTimeRange(c.from, c.to)
			if c.wantErr == nil && err != nil {
				t.Errorf("NewTimeRange returned unexpected error %v", err)
			} else if c.wantErr != nil && !errors.Is(err, c.wantErr) {
				t.Error("NewTimeRange did not return expected error.")
			}

			if c.wantErr == nil {
				actualFromInclusive := actual.FromInclusive()
				actualToInclusive := actual.ToInclusive()
				if c.from != actualFromInclusive {
					t.Errorf("NewTimeRange(%v,%v) produced a TimeRage with unexpected FromInclusive %v", c.from, c.to, actualFromInclusive)
				}
				if c.to != actualToInclusive {
					t.Errorf("NewTimeRange(%v,%v) produced a TimeRage with unexpected ToInclusive %v", c.from, c.to, actualToInclusive)
				}
			}
		})
	}
}

func TestNewTimeRangeFromTimes(t *testing.T) {
	// Use a time in the past to avoid any test of future time acceptance.
	// Use the same instant for the nonUTC time as the UTC time to avoid inadvertently testing range inversion.
	baseTime := time.Date(2026, time.September, 16, 15, 15, 16, 123_000_000, time.UTC)
	nonUTC := baseTime.In(time.FixedZone("UTC-5", -5*60*60))

	cases := []struct {
		name    string
		from    time.Time
		to      time.Time
		wantErr error
	}{
		{"equal UTC millisecond endpoints", baseTime, baseTime, nil},
		{"ascending UTC endpoints", baseTime, baseTime.Add(time.Millisecond), nil},
		{"full-millisecond inverted range", baseTime.Add(time.Millisecond), baseTime, ErrTimeRangeInverted},
		{"sub-millisecond inverted range", baseTime.Add(time.Microsecond * 200), baseTime.Add(time.Microsecond * 100), nil},
		{"non-UTC from", nonUTC, baseTime.Add(time.Millisecond), ErrTimestampNotUTC},
		{"non-UTC to", baseTime.Add(-time.Millisecond), nonUTC, ErrTimestampNotUTC},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := NewTimeRangeFromTimes(c.from, c.to)
			if c.wantErr == nil && err != nil {
				t.Errorf("NewTimeRange returned unexpected error %v", err)
			} else if c.wantErr != nil && !errors.Is(err, c.wantErr) {
				t.Error("NewTimeRange did not return expected error.")
			}
		})
	}
}

func TestNewTimeRangeFromTimes_SubMillisecondInputs(t *testing.T) {
	baseTime := time.Date(2026, time.September, 16, 15, 15, 16, 123_000_000, time.UTC)
	justAbove := baseTime.Add(time.Microsecond)
	nearTheNext := baseTime.Add(time.Microsecond * 999)
	timeRange, err := NewTimeRangeFromTimes(justAbove, nearTheNext)
	if err != nil {
		t.Error("Unexpected error creating TimeRange with endpoints within the same millisecond.")
	}

	t.Run("sub-millisecond inputs truncate, never round", func(t *testing.T) {
		if timeRange.FromInclusive().Value() != baseTime {
			t.Error("TimeRange 'from' endpoint was not truncated to milliseconds.")
		}
		if timeRange.ToInclusive().Value() != baseTime {
			t.Error("TimeRange 'to' endpoint was not truncated to milliseconds.")
		}
	})

	t.Run("two inputs that collapse to the same millisecond are accepted", func(t *testing.T) {
		if timeRange.FromInclusive() != timeRange.ToInclusive() {
			t.Error("TimeRange within the same millisecond did not collapse to the same value.")
		}
	})
}
