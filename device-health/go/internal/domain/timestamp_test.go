package domain

import (
	"errors"
	"testing"
	"time"
)

func TestNewTimestamp(t *testing.T) {
	baseTime := time.Date(2026, time.September, 25, 12, 34, 56, 789_000_000, time.UTC)
	cases := []struct {
		name string
		t    time.Time
		want time.Time
	}{
		{"ExcactMillisecond", baseTime, baseTime},
		{"OneMicrosecondAbove", baseTime.Add(time.Microsecond), baseTime},
		{"OneMicrosecondBelowTruncatesDown", baseTime.Add(-time.Microsecond), baseTime.Add(-time.Millisecond)},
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
	baseTime := time.Date(2026, time.September, 25, 12, 34, 56, 789_000_000, time.UTC)
	cases := []struct {
		name string
		t    time.Time
	}{
		{"In-Non-UTC", baseTime.In(time.FixedZone("UTC-5", -5*60*60))},
		{"Constructed-Local", time.Date(2026, time.September, 25, 12, 34, 56, 789_000_000, time.Local)},
		{"Constructed-Non-UTC-Ahead", time.Date(2026, time.September, 25, 12, 34, 56, 789_000_000, time.FixedZone("UTC-5", 5*60*60))},
		{"Constructed-Non-UTC-Behind", time.Date(2026, time.September, 25, 12, 34, 56, 789_000_000, time.FixedZone("UTC-5", -5*60*60))},
		{"In-Non-UTC-0", baseTime.In(time.FixedZone("UTC-0", 0))},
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
