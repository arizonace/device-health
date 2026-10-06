package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNewTimeRange(t *testing.T) {
	// Use a time in the past to avoid any test of future time acceptance.
	// Use the same instant for the nonUTC time as the UTC time to avoid inadvertently testing range inversion.
	baseTime := goodTimestamp
	after, err := NewTimestamp(baseTime.Value().Add(time.Millisecond))
	if err != nil {
		t.Fatal("TestNewTimeRange failed to create after Timestamp.")
	}

	cases := []struct {
		name    string
		from    Timestamp
		to      Timestamp
		wantErr error
	}{
		{"equal endpoints", baseTime, baseTime, nil},
		{"ascending endpoints", baseTime, after, nil},
		{"descending endpoints", after, baseTime, ErrInvertedTimeRange},
		{"default endpoints", defaultTimestamp, defaultTimestamp, nil},
		{"default from", defaultTimestamp, baseTime, nil},
		{"default after", baseTime, defaultTimestamp, ErrInvertedTimeRange},
		{"Default Time", timestampFromDefaultTime, timestampFromDefaultTime, nil},
		{"Explicit Zeros UTC Time", timestampFromExplicitZerosUtc, timestampFromExplicitZerosUtc, nil},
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
		{"full-millisecond inverted range", baseTime.Add(time.Millisecond), baseTime, ErrInvertedTimeRange},
		{"sub-millisecond inverted range", baseTime.Add(time.Microsecond * 200), baseTime.Add(time.Microsecond * 100), nil},
		{"non-UTC from", nonUTC, baseTime.Add(time.Millisecond), ErrTimestampNotUTC},
		{"non-UTC to", baseTime.Add(-time.Millisecond), nonUTC, ErrTimestampNotUTC},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r, err := NewTimeRangeFromTimes(c.from, c.to)
			if c.wantErr == nil && err != nil {
				t.Fatalf("NewTimeRange returned unexpected error %v", err)
			} else if c.wantErr != nil && !errors.Is(err, c.wantErr) {
				t.Fatalf("NewTimeRange did not return expected error but %v", err)
			}
			if c.wantErr == nil {
				if c.from.Truncate(time.Millisecond) != r.FromInclusive().Value() {
					t.Errorf("NewTimeRangeFromTimes(from: %v) resulted in from: %v", c.from, r.FromInclusive().Value())
				}
				if c.to.Truncate(time.Millisecond) != r.ToInclusive().Value() {
					t.Errorf("NewTimeRangeFromTimes(to: %v) resulted in to: %v", c.to, r.ToInclusive().Value())
				}

				rStr := r.String()
				if strings.HasPrefix(rStr, "[") && strings.HasSuffix(rStr, "]") {
					rStr = strings.TrimSuffix(strings.TrimPrefix(rStr, "["), "]")
				} else {
					t.Errorf("Expected bracketed string not found in %s", rStr)
				}
				fromStr, toStr, found := strings.Cut(rStr, ">->")
				if !found {
					t.Errorf("Unexpected string %s", rStr)
				} else {
					if fromStr != r.FromInclusive().String() {
						t.Errorf("Unexpected from string %s instead of %s", fromStr, r.FromInclusive().String())
					}
					if toStr != r.ToInclusive().String() {
						t.Errorf("Unexpected to string %s instead of %s", toStr, r.ToInclusive().String())
					}
				}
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

func TestTimeRange_ValueEquality(t *testing.T) {
	a, _ := NewTimeRange(goodTimestamp, goodTimestamp)
	b, _ := NewTimeRange(goodTimestamp, goodTimestamp)
	if a != b {
		t.Error("TimeRange objects created from the same input did not compare as equal.")
	}
}

func TestTimeRange_Includes(t *testing.T) {
	// Create a 1 second time range
	baseTime := time.Date(2026, time.September, 16, 15, 15, 16, 0, time.UTC)
	timeRange1Second, err := NewTimeRangeFromTimes(baseTime, baseTime.Add(time.Second))
	if err != nil {
		t.Fatalf("Unexpected error creating TimeRange [%v]", err)
	}
	timeRangeInstant, err := NewTimeRangeFromTimes(baseTime, baseTime)
	if err != nil {
		t.Fatalf("Unexpected error creating TimeRange [%v]", err)
	}

	cases := []struct {
		name      string
		timeRange TimeRange
		moment    time.Time
		want      bool
	}{
		{"before start", timeRange1Second, timeRange1Second.FromInclusive().Value().Add(-500 * time.Millisecond), false},
		{"at start", timeRange1Second, timeRange1Second.FromInclusive().Value(), true},
		{"after start", timeRange1Second, timeRange1Second.FromInclusive().Value().Add(500 * time.Millisecond), true},
		{"at end", timeRange1Second, timeRange1Second.ToInclusive().Value(), true},
		{"after end", timeRange1Second, timeRange1Second.ToInclusive().Value().Add(500 * time.Millisecond), false},
		{"before instant", timeRangeInstant, timeRangeInstant.FromInclusive().Value().Add(-500 * time.Millisecond), false},
		{"at instant", timeRangeInstant, timeRangeInstant.FromInclusive().Value(), true},
		{"after instant", timeRangeInstant, timeRangeInstant.FromInclusive().Value().Add(500 * time.Millisecond), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {})
		if c.timeRange.IncludesTime(c.moment) != c.want {
			t.Errorf("TimeRange[%v].IncludesTime(%v) did not return the expected value %v", c.timeRange, c.moment, c.want)
		}
		moment, err := NewTimestamp(c.moment)
		if err != nil {
			t.Fatalf("Unexpected error creating TimeStamp [%v]", err)
		}
		if c.timeRange.Includes(moment) != c.want {
			t.Errorf("TimeRange[%v].Includes(%v) did not return the expected value %v", c.timeRange, moment, c.want)
		}
	}
}
