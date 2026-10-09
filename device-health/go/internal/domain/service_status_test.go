package domain

import (
	"testing"
)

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

func TestServiceStatus_IsStatusUp(t *testing.T) {
	cases := []struct {
		name string
		s    ServiceStatus
		want bool
	}{
		{"UP", Up, true},
		{"DOWN", Down, false},
		{"Empty", ServiceStatus(""), false},
		{"Whitespace", ServiceStatus(" "), false},
		{"Literal UP", ServiceStatus("UP"), true},
		{"Literal DOWN", ServiceStatus("DOWN"), false},
		{"Literal Up", ServiceStatus("Up"), false},
		{"Literal Down", ServiceStatus("Down"), false},
		{"Nonsense", ServiceStatus("Nonsense"), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.s.IsStatusUp(); got != c.want {
				t.Errorf("IsStatusUp got %v, want %v", got, c.want)
			}
		})
	}
}

func TestBoolToServiceStatus(t *testing.T) {
	cases := []struct {
		name string
		b    bool
		want ServiceStatus
	}{
		{"true", true, Up},
		{"false", false, Down},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := BoolToServiceStatus(c.b)
			if got != c.want {
				t.Errorf("BoolToServiceStatus got %v, want %v", got, c.want)
			}
		})
	}
}
