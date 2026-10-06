package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNewTimestamp_Rounding(t *testing.T) {
	cases := []struct {
		name string
		t    time.Time
		want time.Time
	}{
		{"ExactMillisecond", goodTime, goodTime},
		{"OneMicrosecondAbove", goodTime.Add(time.Microsecond), goodTime},
		{"OneMicrosecondBelowTruncatesDown", goodTime.Add(-time.Microsecond), goodTime.Add(-time.Millisecond)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ts, err := NewTimestamp(c.t)
			if err != nil {
				t.Fatalf("NewTimestamp(%v) caused exception %v", c.t, err)
			}
			value := ts.Value()
			if c.want != value {
				t.Errorf("NewTimestamp(%v) produced Timestamp with Value %v", c.t, value)
			}
		})
	}
}

func TestNewTimestamp_Errors(t *testing.T) {
	cases := []struct {
		name string
		t    time.Time
	}{
		{"In-Non-UTC", goodTime.In(time.FixedZone("UTC-5", -5*60*60))},
		{"Constructed-Local", time.Date(2026, time.September, 25, 12, 34, 56, 789_000_000, time.Local)},
		{"Constructed-Non-UTC-Ahead", time.Date(2026, time.September, 25, 12, 34, 56, 789_000_000, time.FixedZone("UTC-5", 5*60*60))},
		{"Constructed-Non-UTC-Behind", time.Date(2026, time.September, 25, 12, 34, 56, 789_000_000, time.FixedZone("UTC-5", -5*60*60))},
		{"In-Non-UTC-0", goodTime.In(time.FixedZone("UTC-0", 0))},
		{"Constructed-Non-UTC-0", time.Date(2026, time.September, 25, 12, 34, 56, 789_000_000, time.FixedZone("UTC+0", 0))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := NewTimestamp(c.t)
			if !errors.Is(err, ErrTimestampNotUTC) {
				t.Errorf("NewTimestamp(%v) did not produce the expected error", c.t)
			}
		})
	}
}

func TestNewTimestamp_Zeros(t *testing.T) {
	var defaultTimeNonUtc0 = defaultTime.In(time.FixedZone("NonUTC", 0))
	var defaultTimeNonUtc5 = defaultTime.In(time.FixedZone("NonUTC5", 5*60*600))
	var defaultTimeNonUtcMinus5 = defaultTime.In(time.FixedZone("NonUTC5", -5*60*600))
	var defaultTimeFakeUtc0 = defaultTime.In(time.FixedZone("UTC", 0))
	var defaultTimeFakeUtc5 = defaultTime.In(time.FixedZone("UTC", 5*60*60))

	cases := []struct {
		name    string
		t       time.Time
		wantErr error
	}{
		{"Default Time", defaultTime, nil},
		{"Default Time in Non UTC 0", defaultTimeNonUtc0, ErrTimestampNotUTC},
		{"Default Time in Non UTC 5", defaultTimeNonUtc5, ErrTimestampNotUTC},
		{"Default Time in Non UTC -5", defaultTimeNonUtcMinus5, ErrTimestampNotUTC},
		{"Default Time in Fake UTC 0", defaultTimeFakeUtc0, ErrTimestampNotUTC},
		{"Default Time in Fake UTC 5", defaultTimeFakeUtc5, ErrTimestampNotUTC},
		{"Explicit All Zeros UTC", explicitAllZerosUtc, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ts, err := NewTimestamp(c.t)
			if c.wantErr == nil && err != nil {
				t.Fatalf("NewTimestamp(%v) produced unexpected error %v", c.t, err)
			} else if c.wantErr != nil && err == nil {
				t.Fatalf("NewTimestamp(%v) did not produce expected error %v", c.t, c.wantErr)
			} else if c.wantErr != nil && !errors.Is(err, c.wantErr) {
				t.Fatalf("NewTimestamp(%v) produced unexpected error %v", c.t, err)
			}
			if c.wantErr == nil {
				if ts.Value() != c.t {
					t.Errorf("NewTimestamp(%v) produced Timestamp with Value %v", c.t, ts.Value())
				}
			}
		})
	}
}

func TestDefaultTimeIsUtc_Confirmation(t *testing.T) {
	if defaultTime.Location() != time.UTC {
		t.Errorf("DefaultTime.Location() did not produce UTC")
	}

	if defaultTime.UTC() != defaultTime {
		t.Errorf("defaultTime.UTC() did not produce defaultTime")
	}

	if !defaultTime.IsZero() {
		t.Errorf("DefaultTime.IsZero() is not true")
	}

	var explicitDefault = time.Date(1, 1, 1, 0, 0, 0, 0, time.UTC)
	if explicitDefault != defaultTime {
		t.Errorf("ExplicitTime is %+v and default time is %#v", explicitDefault, defaultTime)
	}
}

func TestNewTimestamp_Strings(t *testing.T) {
	cases := []struct {
		name string
		t    time.Time
	}{
		{"ExactSecond", goodTime.Truncate(time.Second)},
		{"ExactSecond plus microsecond", goodTime.Truncate(time.Second).Add(time.Microsecond)},
		{"ExactSecond minus microsecond", goodTime.Truncate(time.Second).Add(-time.Microsecond)},
		{"ExactMillisecond", goodTime},
		{"OneMicrosecondAbove", goodTime.Add(time.Microsecond)},
		{"OneMicrosecondBelowTruncatesDown", goodTime.Add(-time.Microsecond)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ts, err := NewTimestamp(c.t)
			if err != nil {
				t.Fatalf("NewTimestamp(%v) caused exception %v", c.t, err)
			}

			tStr := ts.String()
			if !strings.HasSuffix(tStr, "Z") {
				t.Errorf("Timestamp string %s does not end in Z", tStr)
			}
			_, fraction, found := strings.Cut(tStr, ".")
			if !found {
				t.Errorf("NewTimestamp(%v) did not produce fraction in string %s", c.t, tStr)
			} else {
				if len(fraction) != 4 {
					t.Errorf("NewTimestamp(%v) produced fraction of unexpected length in string %s", c.t, fraction)
				}
			}

			tParsed, err := time.Parse(time.RFC3339Nano, tStr)
			if err != nil {
				t.Errorf("Error [%v] parsing %s for %s", err, tStr, c.t)
			} else if tParsed != ts.Value() {
				t.Errorf("Parsed time %s unequal to stored time %s", tParsed, ts.Value())
			}
		})
	}
}

func TestTimestamp_ValueEquality(t *testing.T) {
	a, _ := NewTimestamp(goodTime.Add(time.Microsecond * 100))
	b, _ := NewTimestamp(goodTime.Add(time.Microsecond * 200))
	if a != b {
		t.Error("Timestamps equal to the millisecond did not compare equal.")
	}
}
