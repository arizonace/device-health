package domain

import "time"

type HealthThresholdInterface interface {
	MinimumTemperature() Temperature
	MaximumTemperature() Temperature
	OfflineThreshold() time.Duration
}
