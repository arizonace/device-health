package domain

import "time"

type HealthThresholds interface {
	MinimumTemperature() Temperature
	MaximumTemperature() Temperature
	OfflineThreshold() time.Duration
}
