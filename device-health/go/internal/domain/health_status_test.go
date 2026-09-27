package domain

import "testing"

func TestHealthStatus_String(t *testing.T) {
	cases := []struct {
		name string
		h    HealthStatus
	}{
		{"UNKNOWN", UNKNOWN},
		{"OFFLINE", OFFLINE},
		{"UNHEALTHY", UNHEALTHY},
		{"HEALTHY", HEALTHY},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.name != c.h.String() {
				t.Errorf("HealthStatus name mismatch. Want %s, got %s", c.name, c.h.String())
			}
		})
	}
}
