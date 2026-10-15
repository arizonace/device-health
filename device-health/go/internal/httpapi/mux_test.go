package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/testutil"
)

type HandlerCallCounter struct {
	RecordReadingCalls      int
	FindCurrentReadingCalls int
	GetReadingRangeCalls    int
	GetDeviceHealthCalls    int
	GetServiceHealthCalls   int
}

func (c *HandlerCallCounter) recordReading(w http.ResponseWriter, r *http.Request) {
	c.RecordReadingCalls++
}

func (c *HandlerCallCounter) findCurrentReading(w http.ResponseWriter, r *http.Request) {
	c.FindCurrentReadingCalls++
}

func (c *HandlerCallCounter) getReadingRange(w http.ResponseWriter, r *http.Request) {
	c.GetReadingRangeCalls++
}

func (c *HandlerCallCounter) getDeviceHealth(w http.ResponseWriter, r *http.Request) {
	c.GetDeviceHealthCalls++
}

func (c *HandlerCallCounter) getServiceHealth(w http.ResponseWriter, r *http.Request) {
	c.GetServiceHealthCalls++
}

func (c *HandlerCallCounter) CallCount() int {
	return c.RecordReadingCalls + c.FindCurrentReadingCalls + c.GetReadingRangeCalls + c.GetDeviceHealthCalls + c.GetServiceHealthCalls
}

func TestNewMux(t *testing.T) {
	testWriter := NewTestHttpWriter(testutil.NewCaptureLogger())
	handler := HandlerCallCounter{0, 0, 0, 0, 0}
	mux := NewMux(&handler)

	mux.ServeHTTP(testWriter, httptest.NewRequest("POST", "/", nil))
	if handler.CallCount() != 0 {
		t.Errorf("mux handler called %d times, want %d", handler.CallCount(), 0)
	}

	body := strings.NewReader("{\"temperature\":0.0}")
	mux.ServeHTTP(testWriter, httptest.NewRequest("POST", "/devices/red-device/readings", body))
	if handler.RecordReadingCalls != 1 {
		t.Errorf("RecordReadingCalls should be 1, got %d", handler.RecordReadingCalls)
	}

	mux.ServeHTTP(testWriter, httptest.NewRequest("GET", "/devices/red-device/reading", nil))
	if handler.FindCurrentReadingCalls != 1 {
		t.Errorf("FindCurrentReadingCalls should be 1, got %d", handler.FindCurrentReadingCalls)
	}

	mux.ServeHTTP(testWriter, httptest.NewRequest("GET", "/devices/red-device/readings", nil))
	if handler.GetReadingRangeCalls != 1 {
		t.Errorf("GetReadingRangeCalls should be 1, got %d", handler.GetReadingRangeCalls)
	}

	mux.ServeHTTP(testWriter, httptest.NewRequest("GET", "/devices/red-device/health", nil))
	if handler.GetDeviceHealthCalls != 1 {
		t.Errorf("GetDeviceHealthCalls should be 1, got %d", handler.GetDeviceHealthCalls)
	}

	mux.ServeHTTP(testWriter, httptest.NewRequest("GET", "/health", nil))
	if handler.GetServiceHealthCalls != 1 {
		t.Errorf("GetServiceHealthCalls should be 1, got %d", handler.GetServiceHealthCalls)
	}
}
