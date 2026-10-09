package testutil

import (
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
)

var BaseTime = time.Date(2026, time.September, 25, 12, 23, 34, 456_000_000, time.UTC)
var BaseTimestamp, _ = domain.NewTimestamp(BaseTime)

func BaseClock() time.Time {
	return BaseTime
}

type SettableClock struct {
	now time.Time
}

func NewSettableClock() SettableClock { return SettableClock{now: BaseTime} }

func (s *SettableClock) Now() time.Time {
	return s.now
}

func (s *SettableClock) SetNow(value time.Time) {
	s.now = value
}

func (s *SettableClock) WithNow(value time.Time) *SettableClock {
	s.now = value
	return s
}

func (s *SettableClock) Advance(d time.Duration) *SettableClock {
	s.now = s.now.Add(d)
	return s
}

func Advance(t domain.Timestamp, d time.Duration) domain.Timestamp {
	result, _ := domain.NewTimestamp(t.Value().Add(d))
	return result
}
