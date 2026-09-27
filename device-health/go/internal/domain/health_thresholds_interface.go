package domain

import "time"

type HealthThresholdsInterface interface {
	MinimumTemperature() Temperature
	MaximumTemperature() Temperature
	OfflineThreshold() time.Duration
}
