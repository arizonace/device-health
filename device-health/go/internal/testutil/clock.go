package testutil

import "time"

var BaseTime = time.Date(2026, time.September, 25, 12, 23, 34, 456_000_000, time.UTC)

func BaseClock() time.Time {
	return BaseTime
}

type SettableClock struct {
	now time.Time
}

func NewSettableClock() SettableClock { return SettableClock{now: BaseTime} }

func (s SettableClock) Now() time.Time {
	return s.now
}

func (s SettableClock) SetNow(value time.Time) {
	s.now = value
}

func (s SettableClock) WithNow(value time.Time) SettableClock {
	s.now = value
	return s
}
