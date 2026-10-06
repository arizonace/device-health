package domain

import (
	"fmt"
	"math"
)

// Temperature contains a float64 pre-valiated to be a finite number, not NaN and not either infinity.
type Temperature struct {
	value float64
}

// NewTemperature creates a validated Temperature from a float64 after validating
// that the input is a valid fininte number, not NaN and not either infinity.
// Returns ErrNonFiniteTemperature if the input is a not a valid finite number.
func NewTemperature(f float64) (Temperature, error) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return Temperature{}, ErrNonFiniteTemperature
	}
	return Temperature{f}, nil
}

// Value returns the Temperature's validated numeric value.
func (t Temperature) Value() float64 { return t.value }

func (t Temperature) String() string { return fmt.Sprintf("%v", t.value) }
