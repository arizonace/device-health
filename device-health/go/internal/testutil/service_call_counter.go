package testutil

import (
	"net/http"
)

type ServiceCallCounter struct {
	RecordReadingCalls      uint64
	FindCurrentReadingCalls uint64
	GetReadingRangeCalls    uint64
	GetDeviceHealthCalls    uint64
	PingCalls               uint64
	GetServiceHealthCalls   uint64
	UnroutedCalls           uint64
}

func NewServiceCallCounter(rr uint64, fcr uint64, grr uint64, gdh uint64, ping uint64, gsh uint64, u uint64) *ServiceCallCounter {
	return &ServiceCallCounter{RecordReadingCalls: rr, FindCurrentReadingCalls: fcr, GetReadingRangeCalls: grr, GetDeviceHealthCalls: gdh, PingCalls: ping, GetServiceHealthCalls: gsh, UnroutedCalls: u}
}

func (c *ServiceCallCounter) WithRR(val uint64) *ServiceCallCounter {
	c.RecordReadingCalls = val
	return c
}

func (c *ServiceCallCounter) WithFCR(val uint64) *ServiceCallCounter {
	c.FindCurrentReadingCalls = val
	return c
}

func (c *ServiceCallCounter) WithGRR(val uint64) *ServiceCallCounter {
	c.GetReadingRangeCalls = val
	return c
}

func (c *ServiceCallCounter) WithGDH(val uint64) *ServiceCallCounter {
	c.GetDeviceHealthCalls = val
	return c
}

func (c *ServiceCallCounter) WithPing(val uint64) *ServiceCallCounter {
	c.PingCalls = val
	return c
}

func (c *ServiceCallCounter) WithGSH(val uint64) *ServiceCallCounter {
	c.GetServiceHealthCalls = val
	return c
}

func (c *ServiceCallCounter) WithUnrouted(val uint64) *ServiceCallCounter {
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

func (c *ServiceCallCounter) CallCount() uint64 {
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
