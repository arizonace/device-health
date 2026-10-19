package util

import (
	"testing"
	"time"
)

func TestNowUTC(t *testing.T) {
	nowBefore := time.Now().UTC()
	nowUtcNow := NowUTC()
	nowAfter := time.Now().UTC()
	if nowUtcNow.Before(nowBefore) || nowUtcNow.After(nowAfter) {
		t.Errorf("Unexpected anachronism, these should be monotonically non-decreasing, %v, %v, %v", nowBefore, nowUtcNow, nowAfter)
	}
}

func TestNowUTCIsClock(t *testing.T) {
	var _ Clock = NowUTC
}
