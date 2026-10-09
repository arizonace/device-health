package domain

import "testing"

func TestServiceStatus_String(t *testing.T) {
	cases := []struct {
		name string
		s    ServiceStatus
	}{
		{"UP", Up},
		{"DOWN", Down},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.name != string(c.s) {
				t.Errorf("ServiceStatus name mismatch. Want %s, got %s", c.name, string(c.s))
			}
		})
	}
}
