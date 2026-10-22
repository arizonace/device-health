package testutil

import (
	"net/http"
)

type ServiceCallCounter struct {
	RecordReadingCalls      int
	FindCurrentReadingCalls int
	GetReadingRangeCalls    int
	GetDeviceHealthCalls    int
	PingCalls               int
	GetServiceHealthCalls   int
	UnroutedCalls           int
}

func NewServiceCallCounter(rr int, fcr int, grr int, gdh int, ping int, gsh int, u int) *ServiceCallCounter {
	return &ServiceCallCounter{RecordReadingCalls: rr, FindCurrentReadingCalls: fcr, GetReadingRangeCalls: grr, GetDeviceHealthCalls: gdh, PingCalls: ping, GetServiceHealthCalls: gsh, UnroutedCalls: u}
}

func (c *ServiceCallCounter) WithRR(val int) *ServiceCallCounter {
	c.RecordReadingCalls = val
	return c
}

func (c *ServiceCallCounter) WithFCR(val int) *ServiceCallCounter {
	c.FindCurrentReadingCalls = val
	return c
}

func (c *ServiceCallCounter) WithGRR(val int) *ServiceCallCounter {
	c.GetReadingRangeCalls = val
	return c
}

func (c *ServiceCallCounter) WithGDH(val int) *ServiceCallCounter {
	c.GetDeviceHealthCalls = val
	return c
}

func (c *ServiceCallCounter) WithPing(val int) *ServiceCallCounter {
	c.PingCalls = val
	return c
}

func (c *ServiceCallCounter) WithGSH(val int) *ServiceCallCounter {
	c.GetServiceHealthCalls = val
	return c
}

func (c *ServiceCallCounter) WithUnrouted(val int) *ServiceCallCounter {
	c.UnroutedCalls = val
	return c
}

func (c *ServiceCallCounter) RecordReading(w http.ResponseWriter, r *http.Request) {
	c.RecordReadingCalls++
}

func (c *ServiceCallCounter) FindCurrentReading(w http.ResponseWriter, r *http.Request) {
	c.FindCurrentReadingCalls++
}

func (c *ServiceCallCounter) GetReadingRange(w http.ResponseWriter, r *http.Request) {
	c.GetReadingRangeCalls++
}

func (c *ServiceCallCounter) GetDeviceHealth(w http.ResponseWriter, r *http.Request) {
	c.GetDeviceHealthCalls++
}

func (c *ServiceCallCounter) GetServiceHealth(w http.ResponseWriter, r *http.Request) {
	c.GetServiceHealthCalls++
}

func (c *ServiceCallCounter) Ping(w http.ResponseWriter, r *http.Request) {
	c.PingCalls++
}

func (c *ServiceCallCounter) Unrouted(w http.ResponseWriter, r *http.Request) {
	c.UnroutedCalls++
}

func (c *ServiceCallCounter) CallCount() int {
	return c.RecordReadingCalls + c.FindCurrentReadingCalls + c.GetReadingRangeCalls + c.GetDeviceHealthCalls + c.PingCalls + c.GetServiceHealthCalls + c.UnroutedCalls
}

func (c *ServiceCallCounter) Clear() {
	c.RecordReadingCalls = 0
	c.FindCurrentReadingCalls = 0
	c.GetReadingRangeCalls = 0
	c.GetDeviceHealthCalls = 0
	c.PingCalls = 0
	c.GetServiceHealthCalls = 0
	c.UnroutedCalls = 0
}

func (c *ServiceCallCounter) CheckCallCounts(s *AppTestService) bool {
	if c.RecordReadingCalls != s.RecordReadingCalls {
		return false
	}
	if c.FindCurrentReadingCalls != s.FindCurrentReadingCalls {
		return false
	}
	if c.GetReadingRangeCalls != s.GetReadingRangeCalls {
		return false
	}
	if c.GetDeviceHealthCalls != s.GetDeviceHealthCalls {
		return false
	}
	if c.PingCalls != s.PingCalls {
		return false
	}
	if c.GetServiceHealthCalls != s.GetServiceHealthCalls {
		return false
	}
	if c.UnroutedCalls != s.UnroutedCalls {
		return false
	}
	return true
}
