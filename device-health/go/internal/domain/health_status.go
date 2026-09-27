package domain

import "fmt"

// HealthStatus represents the state of a system's health.
type HealthStatus int

// Define the enum values using iota.
const (
	// UNKNOWN means no reading was found for the device
	UNKNOWN HealthStatus = iota // 0

	// OFFLINE means the most recent reading is older than the offline threshold
	OFFLINE // 1

	// UNHEALTHY means the current reading has a temperature outside the healthy limits
	UNHEALTHY // 2

	// HEALTHY means the current reading has a temperature at or within the healthy limits
	HEALTHY // 3
)

// String implements the fmt.Stringer interface so it prints text instead of numbers.
func (h HealthStatus) String() string {
	switch h {
	case UNKNOWN:
		return "UNKNOWN"
	case OFFLINE:
		return "OFFLINE"
	case UNHEALTHY:
		return "UNHEALTHY"
	case HEALTHY:
		return "HEALTHY"
	default:
		return fmt.Sprintf("HealthStatus(%d)", h)
	}
}
