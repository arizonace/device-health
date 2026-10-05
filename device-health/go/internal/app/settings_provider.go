package app

import "github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"

type SettingsProvider interface {
	Settings() (*domain.FunctionalSettings, error)
}
