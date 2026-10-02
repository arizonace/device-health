package config

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
)

type settingsValues struct {
	minimumTemperature      float64
	maximumTemperature      float64
	offlineThresholdSeconds int
	postingPeriodSeconds    int
	stationIdentifier       string
	logSanitizedContent     bool
}

func (s *settingsValues) withMinimum(minimum float64) settingsValues {
	return settingsValues{minimum, s.maximumTemperature, s.offlineThresholdSeconds, s.postingPeriodSeconds, s.stationIdentifier, s.logSanitizedContent}
}
func (s *settingsValues) withTemperatures(minimum float64, maximum float64) settingsValues {
	return settingsValues{minimum, maximum, s.offlineThresholdSeconds, s.postingPeriodSeconds, s.stationIdentifier, s.logSanitizedContent}
}
func (s *settingsValues) withPostingPeriod(postingPeriod int) settingsValues {
	return settingsValues{s.minimumTemperature, s.maximumTemperature, s.offlineThresholdSeconds, postingPeriod, s.stationIdentifier, s.logSanitizedContent}
}
func (s *settingsValues) withStationID(stationID string) settingsValues {
	return settingsValues{s.minimumTemperature, s.maximumTemperature, s.offlineThresholdSeconds, s.postingPeriodSeconds, stationID, s.logSanitizedContent}
}
func (s *settingsValues) withLogContent(logContent bool) settingsValues {
	return settingsValues{s.minimumTemperature, s.maximumTemperature, s.offlineThresholdSeconds, s.postingPeriodSeconds, s.stationIdentifier, logContent}
}

var normalSettings = settingsValues{0, 100, 300, 60, "test-station", false}

func checkSettings(t *testing.T, settings domain.FunctionalSettings, minimum, maximum float64, offlineThreshold, postingPeriod int, stationID string, logContent bool) {
	if settings.MinimumTemperature().Value() != minimum {
		t.Errorf("Unexpected MinimumTemperature '%v' instead of '%v'", settings.MinimumTemperature(), minimum)
	}
	if settings.MaximumTemperature().Value() != maximum {
		t.Errorf("Unexpected MaximumTemperature '%v' instead of '%v'", settings.MaximumTemperature(), maximum)
	}
	if settings.OfflineThreshold().Seconds() != float64(offlineThreshold) {
		t.Errorf("Unexpected OfflineThreshold '%v' instead of %v seconds", settings.OfflineThreshold(), offlineThreshold)
	}
	if settings.PostingPeriodSeconds() != postingPeriod {
		t.Errorf("Unexpected PostingPeriodSeconds '%v' instead of %v", settings.PostingPeriodSeconds(), postingPeriod)
	}
	if settings.StationIdentifier().String() != stationID {
		t.Errorf("Unexpected StationIdentifier '%v' instead of '%s'", settings.StationIdentifier(), stationID)
	}
	if settings.LogSanitizedContent() != logContent {
		t.Errorf("Unexpected LogSanitizedContent '%v' instead of %v", settings.LogSanitizedContent(), logContent)
	}
}

func checkSettingsValues(t *testing.T, settings domain.FunctionalSettings, wantSettings settingsValues) {
	checkSettings(t, settings,
		wantSettings.minimumTemperature,
		wantSettings.maximumTemperature,
		wantSettings.offlineThresholdSeconds,
		wantSettings.postingPeriodSeconds,
		wantSettings.stationIdentifier,
		wantSettings.logSanitizedContent)
}

type namedConfigLine struct {
	line string
	name string
	tags map[string]struct{}
}

var testConfig = []namedConfigLine{
	{"# Device Health Monitor Service Configuration", "header", map[string]struct{}{"comment": {}}},
	{"	# Health threshold settings", "header", map[string]struct{}{"comment": {}}},
	{" temperature_minimum=0", "temperature_minimum", map[string]struct{}{"config": {}, "temperature_minimum": {}}},
	{" temperature_maximum=100", "temperature_maximum", map[string]struct{}{"config": {}, "temperature_maximum": {}}},
	{" offline_threshold_seconds=300; 5 minutes # must be positive integer", "offline_threshold_seconds", map[string]struct{}{"config": {}, "offline_threshold_seconds": {}, "end_comment": {}}},
	{"", "blank_line", map[string]struct{}{"blank": {}}},
	{"# Other settings", "header", map[string]struct{}{"comment": {}}},
	{"posting_period_seconds = 60", "posting_period_seconds", map[string]struct{}{"config": {}, "posting_period_seconds": {}}},
	{"station_identifier = test-station ", "station_identifier", map[string]struct{}{"config": {}, "station_identifier": {}}},
	{" # station_identifier = old-station", "old_station_identifier", map[string]struct{}{"comment": {}, "station_identifier": {}}},
	{" ", "empty_line", map[string]struct{}{"empty": {}}},
	{"# log_sanitized_content is optional, defaults to false", "log_sanitized_content_comment", map[string]struct{}{"comment": {}, "log_sanitized_content": {}}},
	{"log_sanitized_content=0", "log_sanitized_content", map[string]struct{}{"config": {}, "log_sanitized_content": {}}},
	{"", "blank_line_finished_config", map[string]struct{}{"blank": {}, "tail": {}}},
	{"# That's all folks.", "that_is_all", map[string]struct{}{"comment": {}, "tail": {}}},
	{"", "end_blank_line", map[string]struct{}{"blank": {}, "tail": {}}},
}

var emptyReplacements = map[string]string{}
var emptySkipList = []string{}
var emptyFilterList = []string{}
var emptyAdditions = []string{}

type configFileTestCase struct {
	name         string
	skips        []string
	filters      []string
	replacements map[string]string
	additions    []string
	wantErr      error
	wantSettings settingsValues
}

var parseConfigTestCases = []configFileTestCase{
	{"Good Settings", emptySkipList, emptyFilterList, emptyReplacements, emptyAdditions, nil, normalSettings},
	{"Minimal", emptySkipList, []string{"comment", "blank", "tail", "log_sanitized_content"}, emptyReplacements, emptyAdditions, nil, normalSettings},

	// Duplicate keys don't matter what values they contain
	{"Extra temperature_minimum", emptySkipList, emptyFilterList, emptyReplacements, []string{"temperature_minimum=1000"}, ErrDuplicateConfigKey, normalSettings},
	{"Extra temperature_maximum", emptySkipList, emptyFilterList, emptyReplacements, []string{"temperature_maximum=NaN"}, ErrDuplicateConfigKey, normalSettings},
	{"Extra offline_threshold_seconds", emptySkipList, emptyFilterList, emptyReplacements, []string{"offline_threshold_seconds=complete nonsense"}, ErrDuplicateConfigKey, normalSettings},
	{"Extra posting_period_seconds", emptySkipList, emptyFilterList, emptyReplacements, []string{"posting_period_seconds=NA"}, ErrDuplicateConfigKey, normalSettings},
	{"Extra station_identifier", emptySkipList, emptyFilterList, emptyReplacements, []string{"station_identifier=NA"}, ErrDuplicateConfigKey, normalSettings},
	{"Extra log_sanitized_content", emptySkipList, emptyFilterList, emptyReplacements, []string{"log_sanitized_content=NA"}, ErrDuplicateConfigKey, normalSettings},

	// Unrecognized key
	{"Unrecognized: other=NA", emptySkipList, emptyFilterList, emptyReplacements, []string{"other=NA"}, ErrUnrecognizedConfigKey, normalSettings},

	// Missing keys
	{"Missing temperature_minimum", []string{"temperature_minimum"}, emptyFilterList, emptyReplacements, emptyAdditions, ErrMissingConfigKey, normalSettings},
	{"Missing temperature_maximum", []string{"temperature_maximum"}, emptyFilterList, emptyReplacements, emptyAdditions, ErrMissingConfigKey, normalSettings},
	{"Missing offline_threshold_seconds", []string{"offline_threshold_seconds"}, emptyFilterList, emptyReplacements, emptyAdditions, ErrMissingConfigKey, normalSettings},
	{"Missing posting_period_seconds", []string{"posting_period_seconds"}, emptyFilterList, emptyReplacements, emptyAdditions, ErrMissingConfigKey, normalSettings},
	{"Missing station_identifier", []string{"station_identifier"}, emptyFilterList, emptyReplacements, emptyAdditions, ErrMissingConfigKey, normalSettings},
	// Missing log_sanitized_content defaults to false
	{"Missing log_sanitized_content", []string{"log_sanitized_content"}, emptyFilterList, emptyReplacements, emptyAdditions, nil, normalSettings},

	// Empty keys
	{"Empty temperature_minimum key", emptySkipList, emptyFilterList, map[string]string{
		"temperature_minimum": "=0",
	}, emptyAdditions, ErrEmptyConfigKey, normalSettings},
	{"Empty temperature_maximum key", emptySkipList, emptyFilterList, map[string]string{
		"temperature_maximum": "= 100",
	}, emptyAdditions, ErrEmptyConfigKey, normalSettings},
	{"Empty offline_threshold_seconds key", emptySkipList, emptyFilterList, map[string]string{
		"offline_threshold_seconds": " = 300",
	}, emptyAdditions, ErrEmptyConfigKey, normalSettings},
	{"Empty posting_period_seconds key", emptySkipList, emptyFilterList, map[string]string{
		"posting_period_seconds": "=",
	}, emptyAdditions, ErrEmptyConfigKey, normalSettings},
	{"Empty station_identifier key", emptySkipList, emptyFilterList, map[string]string{
		"station_identifier": " =",
	}, emptyAdditions, ErrEmptyConfigKey, normalSettings},
	{"Empty log_sanitized_content key", emptySkipList, emptyFilterList, map[string]string{
		"log_sanitized_content": " = ",
	}, emptyAdditions, ErrEmptyConfigKey, normalSettings},

	// Empty values
	{"Empty temperature_minimum", emptySkipList, emptyFilterList, map[string]string{
		"temperature_minimum": "temperature_minimum=",
	}, emptyAdditions, ErrEmptyConfigValue, normalSettings},
	{"Empty temperature_maximum", emptySkipList, emptyFilterList, map[string]string{
		"temperature_maximum": "temperature_maximum=",
	}, emptyAdditions, ErrEmptyConfigValue, normalSettings},
	{"Empty offline_threshold_seconds", emptySkipList, emptyFilterList, map[string]string{
		"offline_threshold_seconds": "offline_threshold_seconds=",
	}, emptyAdditions, ErrEmptyConfigValue, normalSettings},
	{"Empty posting_period_seconds", emptySkipList, emptyFilterList, map[string]string{
		"posting_period_seconds": "posting_period_seconds=",
	}, emptyAdditions, ErrEmptyConfigValue, normalSettings},
	{"Empty station_identifier", emptySkipList, emptyFilterList, map[string]string{
		"station_identifier": "station_identifier=",
	}, emptyAdditions, ErrEmptyConfigValue, normalSettings},
	{"Empty log_sanitized_content", emptySkipList, emptyFilterList, map[string]string{
		"log_sanitized_content": "log_sanitized_content=",
	}, emptyAdditions, ErrEmptyConfigValue, normalSettings},

	// Other temperatures
	{"Inverted Temperatures", emptySkipList, emptyFilterList, map[string]string{
		"temperature_minimum": "temperature_minimum=100",
		"temperature_maximum": "temperature_maximum=0"}, emptyAdditions,
		domain.ErrInvertedTemperatureRange, normalSettings},
	{"Extreme Temperatures", emptySkipList, emptyFilterList, map[string]string{
		"temperature_minimum": "temperature_minimum=-1.7976931348623157e+308",
		"temperature_maximum": "temperature_maximum=1.7976931348623157e+308"}, emptyAdditions,
		nil, normalSettings.withTemperatures(-math.MaxFloat64, math.MaxFloat64)},
	{"Equal Temperatures", emptySkipList, emptyFilterList, map[string]string{
		"temperature_minimum": "temperature_minimum=100"}, emptyAdditions, nil,
		normalSettings.withMinimum(100)},

	// Unparseable temperatures
	{"Unparseable Minimum Temperature", emptySkipList, emptyFilterList, map[string]string{
		"temperature_minimum": "temperature_minimum=not-a-number",
	}, emptyAdditions, ErrParseFloatConfigValue, normalSettings},
	{"Minimum Temperature - 0", emptySkipList, emptyFilterList, map[string]string{
		"temperature_minimum": "temperature_minimum=- 0",
	}, emptyAdditions, ErrParseFloatConfigValue, normalSettings},

	// Invalid parseable temperatures
	{"NaN Minimum Temperature", emptySkipList, emptyFilterList, map[string]string{
		"temperature_minimum": "temperature_minimum=NaN",
	}, emptyAdditions, domain.ErrNonFiniteTemperature, normalSettings},
	{"Inf Minimum Temperature", emptySkipList, emptyFilterList, map[string]string{
		"temperature_minimum": "temperature_minimum=Inf",
	}, emptyAdditions, domain.ErrNonFiniteTemperature, normalSettings},
	{"NaN Maximum Temperature", emptySkipList, emptyFilterList, map[string]string{
		"temperature_maximum": "temperature_maximum=NaN",
	}, emptyAdditions, domain.ErrNonFiniteTemperature, normalSettings},
	{"Neg Inf Maximum Temperature", emptySkipList, emptyFilterList, map[string]string{
		"temperature_maximum": "temperature_maximum=-Inf",
	}, emptyAdditions, domain.ErrNonFiniteTemperature, normalSettings},

	// Non-positive seconds
	{"Zero Offline Threshold", emptySkipList, emptyFilterList, map[string]string{
		"offline_threshold_seconds": "offline_threshold_seconds=0",
	}, emptyAdditions, domain.ErrNonPositivePeriod, normalSettings},
	{"Negative Offline Threshold", emptySkipList, emptyFilterList, map[string]string{
		"offline_threshold_seconds": "offline_threshold_seconds=-1",
	}, emptyAdditions, domain.ErrNonPositivePeriod, normalSettings},
	{"Zero Posting Period", emptySkipList, emptyFilterList, map[string]string{
		"posting_period_seconds": "posting_period_seconds=0",
	}, emptyAdditions, domain.ErrNonPositivePeriod, normalSettings},
	{"Negative Posting Period", emptySkipList, emptyFilterList, map[string]string{
		"posting_period_seconds": "posting_period_seconds=-1",
	}, emptyAdditions, domain.ErrNonPositivePeriod, normalSettings},

	// Unparseable seconds
	{"Unparseable Offline Threshold", emptySkipList, emptyFilterList, map[string]string{
		"offline_threshold_seconds": "offline_threshold_seconds=not-a-number",
	}, emptyAdditions, ErrParseIntegerConfigValue, normalSettings},
	{"Integer Overflow Offline Threshold", emptySkipList, emptyFilterList, map[string]string{
		"offline_threshold_seconds": "offline_threshold_seconds=9223372036854775808",
	}, emptyAdditions, ErrParseIntegerConfigValue, normalSettings},
	{"Unparseable Posting Period", emptySkipList, emptyFilterList, map[string]string{
		"posting_period_seconds": "posting_period_seconds=60.0",
	}, emptyAdditions, ErrParseIntegerConfigValue, normalSettings},
	{"Integer Overflow Posting Period", emptySkipList, emptyFilterList, map[string]string{
		"posting_period_seconds": "posting_period_seconds=-9223372036854775809",
	}, emptyAdditions, ErrParseIntegerConfigValue, normalSettings},

	// Period Overflow with valid integer
	{"Period Overflow Offline Threshold", emptySkipList, emptyFilterList, map[string]string{
		"offline_threshold_seconds": fmt.Sprintf("offline_threshold_seconds=%d", math.MaxInt),
	}, emptyAdditions, domain.ErrPeriodOverflow, normalSettings},
	{"Max Posting Period", emptySkipList, emptyFilterList, map[string]string{
		"posting_period_seconds": fmt.Sprintf("posting_period_seconds=%d", math.MaxInt),
	}, emptyAdditions, nil, normalSettings.withPostingPeriod(math.MaxInt)},

	// Station Identifier tests
	{"Spaces in station identifier", emptySkipList, emptyFilterList, map[string]string{
		"station_identifier": "station_identifier=station identifier",
	}, emptyAdditions, domain.ErrInvalidStationIdentifier, normalSettings},
	{"Punctuation in station identifier", emptySkipList, emptyFilterList, map[string]string{
		"station_identifier": "station_identifier=test-station!",
	}, emptyAdditions, domain.ErrInvalidStationIdentifier, normalSettings},
	{"Too long station identifier", emptySkipList, emptyFilterList, map[string]string{
		"station_identifier": fmt.Sprintf("station_identifier=%s", strings.Repeat("a", 65)),
	}, emptyAdditions, domain.ErrInvalidStationIdentifier, normalSettings},
	{"Max length station identifier", emptySkipList, emptyFilterList, map[string]string{
		"station_identifier": fmt.Sprintf("station_identifier=%s", strings.Repeat("a", 64)),
	}, emptyAdditions, nil, normalSettings.withStationID(strings.Repeat("a", 64))},

	// Unparseable truths
	{"Unparseable Log Sanitized Content", emptySkipList, emptyFilterList, map[string]string{
		"log_sanitized_content": "log_sanitized_content=not-a-bool",
	}, emptyAdditions, ErrParseBoolConfigValue, normalSettings},
	{"Bad: log_sanitized_content=fALSe", emptySkipList, emptyFilterList, map[string]string{
		"log_sanitized_content": "log_sanitized_content=fALSe",
	}, emptyAdditions, ErrParseBoolConfigValue, normalSettings},

	// Other truths
	{"log_sanitized_content=true", emptySkipList, emptyFilterList, map[string]string{
		"log_sanitized_content": "log_sanitized_content=true",
	}, emptyAdditions, nil, normalSettings.withLogContent(true)},
	{"log_sanitized_content=false", emptySkipList, emptyFilterList, map[string]string{
		"log_sanitized_content": "log_sanitized_content=false",
	}, emptyAdditions, nil, normalSettings},
}

func findConfigFileTestCase(name string) configFileTestCase {
	for _, c := range parseConfigTestCases {
		if c.name == name {
			return c
		}
	}
	return configFileTestCase{}
}

func intersectCount(setA, setB map[string]struct{}) int {
	// Performance optimization: iterate over the smaller set
	if len(setA) > len(setB) {
		setA, setB = setB, setA
	}

	result := 0

	// Loop through the smaller set and check the larger set
	for key := range setA {
		if _, exists := setB[key]; exists {
			result++
		}
	}

	return result
}

func setFromList(items []string) map[string]struct{} {
	set := make(map[string]struct{}, len(items))
	for _, item := range items {
		set[item] = struct{}{}
	}
	return set
}

func filterTags(configLines []namedConfigLine, tags map[string]struct{}) []namedConfigLine {
	filteredLines := make([]namedConfigLine, 0, len(configLines))
	for _, configLine := range configLines {
		if intersectCount(tags, configLine.tags) == 0 {
			filteredLines = append(filteredLines, configLine)
		}
	}
	return filteredLines
}

func buildConfig(skipList []string, filterList []string, replacements map[string]string, additions []string) string {
	configLines := filterTags(testConfig, setFromList(filterList))
	skips := setFromList(skipList)
	lines := make([]string, 0, len(configLines))
	for _, configLine := range configLines {
		if _, ok := skips[configLine.name]; ok {
			continue
		} else {
			if replacement, found := replacements[configLine.name]; found {
				lines = append(lines, replacement)
			} else {
				lines = append(lines, configLine.line)
			}
		}
	}
	for _, addition := range additions {
		lines = append(lines, addition)
	}
	return strings.Join(lines, "\n")
}

func buildConfigCase(c configFileTestCase) string {
	return buildConfig(c.skips, c.filters, c.replacements, c.additions)
}

func buildTestConfig() string {
	lines := make([]string, 0, len(testConfig))
	for _, configLine := range testConfig {
		lines = append(lines, configLine.line)
	}
	return strings.Join(lines, "\n")
}
