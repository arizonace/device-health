package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/testutil"
)

func TestNewMux(t *testing.T) {
	testWriter := httptest.NewRecorder()
	handler := testutil.NewServiceCallCounter(0, 0, 0, 0, 0, 0, 0)
	mux := newMuxHandler(handler)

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

	mux.ServeHTTP(testWriter, httptest.NewRequest("GET", "/", nil))
	if handler.UnroutedCalls != 1 {
		t.Errorf("UnroutedCalls should be 1, got %d", handler.UnroutedCalls)
	}

	mux.ServeHTTP(testWriter, httptest.NewRequest("POST", "/", nil))
	if handler.UnroutedCalls != 2 {
		t.Errorf("UnroutedCalls should be 2, got %d", handler.UnroutedCalls)
	}

	if handler.CallCount() != 7 {
		t.Errorf("CallCount should be 7, got %d", handler.CallCount())
	}
}
