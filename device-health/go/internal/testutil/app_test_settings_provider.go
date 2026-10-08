package testutil

import (
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
)

type SettingsValues struct {
	minimumTemperature      float64
	maximumTemperature      float64
	offlineThresholdSeconds int
	postingPeriodSeconds    int
	stationIdentifier       string
	logSanitizedContent     bool
}

var NormalSettingsValues = SettingsValues{0, 100, 300, 60, "alpha", true}

func (s *SettingsValues) WithTemperatures(minimum float64, maximum float64) *SettingsValues {
	return &SettingsValues{minimum, maximum, s.offlineThresholdSeconds, s.postingPeriodSeconds, s.stationIdentifier, s.logSanitizedContent}
}

func (s *SettingsValues) AsSettings() domain.FunctionalSettings {
	settings, _ := domain.NewFunctionalSettingsFromData(s.minimumTemperature, s.maximumTemperature, s.offlineThresholdSeconds, s.postingPeriodSeconds, s.stationIdentifier, s.logSanitizedContent)
	return settings
}

var NormalSettings = NormalSettingsValues.AsSettings()

type AppTestSettingsProvider struct {
	settings        domain.FunctionalSettings
	Err             error
	CallsToSettings int
}

func NewAppTestSettingsProvider() *AppTestSettingsProvider {
	return &AppTestSettingsProvider{settings: domain.FunctionalSettings{}, Err: ErrConfigurationUnavailable, CallsToSettings: 0}
}

func (sp *AppTestSettingsProvider) Settings() (domain.FunctionalSettings, error) {
	sp.CallsToSettings++
	return sp.settings, sp.Err
}

func (sp *AppTestSettingsProvider) WithError(err error) *AppTestSettingsProvider {
	sp.settings = domain.FunctionalSettings{}
	sp.Err = err
	return sp
}

func (sp *AppTestSettingsProvider) WithSettings(settings domain.FunctionalSettings) *AppTestSettingsProvider {
	sp.settings = settings
	sp.Err = nil
	return sp
}

func (sp *AppTestSettingsProvider) WithNormalSettings() *AppTestSettingsProvider {
	sp.settings = NormalSettings
	sp.Err = nil
	return sp
}

func (sp *AppTestSettingsProvider) ResetCallCounters() *AppTestSettingsProvider {
	sp.CallsToSettings = 0
	return sp
}
