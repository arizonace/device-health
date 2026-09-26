package domain

import "fmt"

// HealthStatus represents the state of a system's health.
type HealthStatus int

// Define the enum values using iota.
const (
	UNKNOWN   HealthStatus = iota // 0
	OFFLINE                       // 1
	UNHEALTHY                     // 2
	HEALTHY                       // 3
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
