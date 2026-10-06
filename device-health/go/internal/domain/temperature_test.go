package domain

import (
	"errors"
	"fmt"
	"math"
	"testing"
)

func TestNewTemperature(t *testing.T) {
	cases := []struct {
		name    string
		input   float64
		wantErr error
	}{
		{"NaN", math.NaN(), ErrNonFiniteTemperature},
		{"Negative Infinity", math.Inf(-1), ErrNonFiniteTemperature},
		{"Positive Infinity", math.Inf(1), ErrNonFiniteTemperature},
		{"Zero", 0, nil},
		{"One", 1, nil},
		{"NegativeOne", -1, nil},
		{"Fraction", 1.1, nil},
		{"NegativeFraction", -1.1, nil},
		{"MaxFloat64", math.MaxFloat64, nil},
		{"NegativeMaxFloat64", -math.MaxFloat64, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			temperature, err := NewTemperature(c.input)
			if c.wantErr == nil && err != nil {
				t.Fatalf("NewTemperature(%f) got unexpected error %v.", c.input, err)
			} else if c.wantErr != nil && !errors.Is(err, c.wantErr) {
				t.Errorf("NewTemperature(%f) did not get expected error %v", c.input, c.wantErr)
				if err != nil {
					t.Fatalf("NewTemperature(%f) in fact got a different error %v", c.input, err)
				}
			}

			if c.wantErr == nil {
				value := temperature.Value()
				if value != c.input {
					t.Errorf("NewTemperature((%f) returned Temperature with unexpected Value: %f", c.input, value)
				}

				vSprint := fmt.Sprintf("%v", value)
				tSprint := fmt.Sprintf("%s", temperature)
				if vSprint != tSprint {
					t.Errorf("Expected equal strings Sprintf(%%v)-value=%s, Sprintf(%%s)-temperature=%s", vSprint, tSprint)
				}
			}
		})
	}
}

func TestTemperature_ValueEquality(t *testing.T) {
	degrees := 42.5
	a, _ := NewTemperature(degrees)
	b, _ := NewTemperature(degrees)
	if a != b {
		t.Errorf("Temperatures from the same input %v did not compare as equal, %v vs %v", degrees, a, b)
	}
}
