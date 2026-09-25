package domain

import "math"

type Temperature float64

func NewTemperature(f float64) (Temperature, error) {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0, ErrNonFiniteTemperature
	}
	return Temperature(f), nil
}

func (t Temperature) Value() float64 { return float64(t) }
