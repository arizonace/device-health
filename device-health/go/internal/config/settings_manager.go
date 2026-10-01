package config

import "github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"

// SettingsManager serves a FunctionalSettings object as the service's functional settings configuration.
type SettingsManager interface {
	Settings() (domain.FunctionalSettings, error)
}
