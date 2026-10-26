package domain

import (
	"testing"
	"time"
)

func TestNewServiceHealth(t *testing.T) {
	serviceStatus := Up
	stationID, _ := NewStationName("moonBaseAlpha")
	now, _ := NewTimestamp(time.Now().UTC())
	uptimeSeconds := 1
	databaseStatus := Up
	var responsesAnswered uint64 = 1

	health := NewServiceHealth(serviceStatus, stationID, now, uptimeSeconds, databaseStatus, responsesAnswered)
	if health.status != serviceStatus {
		t.Errorf("Unexpected status %v when expecting %v", health.status, serviceStatus)
	}
	if health.stationIdentifier != stationID {
		t.Errorf("Unexpected station %v when expecting %v", health.stationIdentifier, stationID)
	}
	if health.now != now {
		t.Errorf("Unexpected now %v when expecting %v", health.now, now)
	}
	if health.uptimeSeconds != uptimeSeconds {
		t.Errorf("Unexpected uptime %v when expecting %v", health.uptimeSeconds, uptimeSeconds)
	}
	if health.databaseStatus != databaseStatus {
		t.Errorf("Unexpected database status %v when expecting %v", health.databaseStatus, databaseStatus)
	}
	if health.responsesAnswered != responsesAnswered {
		t.Errorf("Unexpected responses %v when expecting %v", health.responsesAnswered, responsesAnswered)
	}
}
