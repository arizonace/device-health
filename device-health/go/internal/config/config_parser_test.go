package config

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
)

// This test avoids needing multiple cases for different in-line whitespace combinations in the tests below.
// Combinatorially tests an inclusive combination of spaces and tabs in all allowable whitespace positions including
// leading, trailing, and before and after comment markers.
// A single space in the tests below is equivalent to any in-line whitespace string.
func TestConfigParser_CommentWhitespaceEquivalence(t *testing.T) {
	ws := []string{"", " ", "  ", "\t", " \t", "\t ", " \t "}
	text := []string{"", "text", "key=value", "key = value", "key\t=\tvalue", "key \t = \t value"}
	afterMarkerStrings := []string{"", "unimportant"}
	markers := []string{"#", ";"}

	tests := 0
	for _, wsLeading := range ws {
		for _, beforeComment := range text {
			for _, wsAfterText := range ws {
				for _, markerAfterText := range markers {
					for _, wsAfterMarker := range ws {
						for _, textAfterMarker := range afterMarkerStrings {
							for _, wsTrailing := range ws {
								tests++
								line := wsLeading + beforeComment + wsAfterText + markerAfterText + wsAfterMarker + textAfterMarker + wsTrailing
								uncommented := strings.TrimSpace(trimLineComment(line))
								if uncommented != beforeComment {
									t.Errorf("Uexpected text '%s' instead of '%s' from line '%s' in test %d", uncommented, beforeComment, line, tests)
								}
							}
						}
					}
				}
			}
		}
	}
	t.Logf("TestConfigParser_CommentWhitespaceEquivalence ran %d tests\n", tests) // 19208 on 2026-09-28
}

// This test avoids needing multiple cases for different comment starters in the tests below.
// In the event of multiple comment markers, whether the same or different markers,
// uncommented text stops at the first marker.
func TestConfigParser_CommentMarkerEquivalence(t *testing.T) {
	beforeStrings := []string{"before", " before", "before ", " before "}
	afters := []string{"after", " after", "after ", " after "}
	markers := []string{"#", ";", "#;", ";#", "##", ";;", "# ", "; "}

	tests := 0
	for _, beforeComment := range beforeStrings {
		for _, firstMarker := range markers {
			for _, second := range afters {
				for _, secondMarker := range markers {
					for _, third := range afters {
						tests++
						line := beforeComment + firstMarker + second + secondMarker + third
						uncommented := strings.TrimSpace(trimLineComment(line))
						// In all cases, the return value should be the text before the first comment marker that appears.
						if uncommented != strings.TrimSpace(beforeComment) {
							t.Errorf("Uexpected text '%s' instead of '%s' from line '%s' in test %d", uncommented, beforeComment, line, tests)
						}
					}
				}
			}
		}
	}
	t.Logf("TestConfigParser_MarkerEquivalence ran %d tests\n", tests)
}

// This test includes an exhaustive combination of leading space, whole line comment marker, key, equal sign, value, line end comment, and trailing space
func TestConfigParser_KeyValueSeparation(t *testing.T) {
	markerOrNot := []string{"", "#"}
	keyOrNot := []string{"", "Key"}
	equals := []string{"", "=", " =", "= ", " = "}
	valueOrNot := []string{"", "Value"}
	spaceOrNot := []string{"", " "}
	endingComments := []string{"", ";", "# = equal sign."}

	tests := 0
	for _, leadingSpace := range spaceOrNot {
		for _, wholeLineCommentMarker := range markerOrNot {
			for _, wsPreKey := range spaceOrNot {
				for _, keyIn := range keyOrNot {
					for _, equal := range equals {
						for _, valueIn := range valueOrNot {
							for _, wsPostValue := range spaceOrNot {
								for _, endingComment := range endingComments {
									for _, trailingSpace := range spaceOrNot {
										tests++
										line := leadingSpace + wholeLineCommentMarker + wsPreKey + keyIn + equal + valueIn + wsPostValue + endingComment + trailingSpace
										key, value, err := lineKeyValue(line, tests)

										// Ensure that key and value are both empty when we receive an error
										if err != nil && (key != "" || value != "") {
											t.Errorf("Error and Results: Uexpected key(%s) and value(%s) with error(%v) in test %d for line '%s'", key, value, err, tests, line)
										}

										// Ensure that key, value, and err are all empty when the whole line is a comment
										if wholeLineCommentMarker != "" {
											if key != "" || value != "" || err != nil {
												t.Errorf("Comment Line: Uexpected key(%s) and value(%s) with error(%v) in test %d on line '%s'", key, value, err, tests, line)
											}
											continue // Only evaluate the returned values when the whole line is not a comment
										}

										// If we sent no `=` then expect air or an invalid configuration
										if strings.TrimSpace(equal) == "" {
											if keyIn == "" && valueIn == "" { // air - should be ignored
												if err != nil {
													t.Errorf("Air: Unexpected error [%v] in test %d for line '%s'", err, tests, line)
												}
											} else {
												if !errors.Is(err, ErrInvalidConfigLine) {
													t.Errorf("No equal: Missing expected error [%v] in test %d for line '%s'", ErrInvalidConfigLine, tests, line)
												}
											}
											continue
										}
										// Below this means we sent an equal with some combination of key and value

										if keyIn != "" && valueIn != "" { // we went both
											// If we sent both a key and a value then the results should be equal to those, with no error.
											if key != keyIn || value != valueIn || err != nil {
												t.Errorf("Wrong key(%v) and value(%v) in test %d from line '%s' and error %v", key, value, tests, line, err)
											}
											continue
										}
										// Below this means either or both of key and value are empty

										if keyIn == "" {
											// If we sent an empty key we should get ErrMissingConfigKey regardless of whether we sent a value
											if !errors.Is(err, ErrMissingConfigKey) {
												t.Errorf("UnExpected error %v instead of %v for line '%s'", err, ErrMissingConfigKey, line)
											}
										} else {
											if !errors.Is(err, ErrEmptyConfigValue) {
												t.Errorf("UnExpected error %v instead of %v for line '%s'", err, ErrEmptyConfigValue, line)
											}
										}
									}
								}
							}
						}

					}
				}
			}
		}
	}
	t.Logf("TestConfigParser_KeyValueSeparation ran %d tests.\n", tests)
}

type namedConfigLineCase struct {
	name        string
	line        string
	uncommented string
	key         string
	value       string
	wantErr     error
}

var testConfigFileLines = []namedConfigLineCase{
	{"empty line", "", "", "", "", nil},
	{"white space", " ", "", "", "", nil},
	{"empty comment", "#", "", "", "", nil},
	{"simple comment", "#comment follows", "", "", "", nil},
	{"Invalid text before comment", "text #", "text", "", "", ErrInvalidConfigLine},
	{"text hash ws comment with semi", "text # comment ; follows ", "text", "", "", ErrInvalidConfigLine},
	{"text semi ws comment with hash", "text ; comment # follows ", "text", "", "", ErrInvalidConfigLine},
	{"key-eq-value-hash", "key=value#", "key=value", "key", "value", nil},
	{"key eq value semi", "key = value ;", "key = value", "key", "value", nil},
	{"key eq value semi hash comment", "key = value ; # comment", "key = value", "key", "value", nil},
	{"key-tab-eq-tab-value-semi-tab-hash comment", "key\t=\tvalue;\t# comment", "key\t=\tvalue", "key", "value", nil},
	{"tab-key-eq-value-hash", "\tkey=value#", "key=value", "key", "value", nil},
	{"tab-key-tab-eq-tab-value-semi-tab-hash comment", "\tkey\t=\tvalue;\t# comment", "key\t=\tvalue", "key", "value", nil},
	{"tab key tab eq tab value-semi tab hash comment", "\t key \t = \t value; \t # comment", "key \t = \t value", "key", "value", nil},
	{"eq", "=", "=", "", "", ErrMissingConfigKey},
	{"eq-hash", "=#", "=", "", "", ErrMissingConfigKey},
	{"hash-eq", "#=", "", "", "", nil},
	{"key-eq", "key=", "key=", "", "", ErrEmptyConfigValue},
	{"eq-value", "=value", "=value", "", "", ErrMissingConfigKey},
	{"key eq", "key =", "key =", "", "", ErrEmptyConfigValue},
	{"eq value", "= value", "= value", "", "", ErrMissingConfigKey},
	{"key eq semi", "key = ;", "key =", "", "", ErrEmptyConfigValue},
	{"eq value semi", "= value ;", "= value", "", "", ErrMissingConfigKey},

	// minimum temperature
	{"integer 0 minimumTemperature", "minimum_temperature=0; # liquid water", "minimum_temperature=0", "minimum_temperature", "0", nil},
	{"float 0.0 minimumTemperature", "minimum_temperature=0.0; # liquid water", "minimum_temperature=0.0", "minimum_temperature", "0.0", nil},
	{"Trailing dot 0. minimumTemperature", "minimum_temperature=0.; # liquid water", "minimum_temperature=0.", "minimum_temperature", "0.", nil},
	{"Leading dot .0 minimumTemperature", "minimum_temperature=.0; # liquid water", "minimum_temperature=.0", "minimum_temperature", ".0", nil},
	{"Bracketing dots .0. minimumTemperature", "minimum_temperature=.0.; # liquid water", "minimum_temperature=.0.", "minimum_temperature", ".0.", nil},
	{"Two dots 0.0.0 minimumTemperature", "minimum_temperature=0.0.0; # liquid water", "minimum_temperature=0.0.0", "minimum_temperature", "0.0.0", nil},
	{"empty minimumTemperature", "minimum_temperature=; # liquid water", "minimum_temperature=", "", "", ErrEmptyConfigValue},
	{"text minimumTemperature", "minimum_temperature=text; # liquid water", "minimum_temperature=text", "minimum_temperature", "text", nil},

	// maximum temperature
	{"integer 0 maximumTemperature", "maximum_temperature=0; # liquid water", "maximum_temperature=0", "maximum_temperature", "0", nil},
	{"float 0.0 maximumTemperature", "maximum_temperature=0.0; # liquid water", "maximum_temperature=0.0", "maximum_temperature", "0.0", nil},
	{"Trailing dot 0. maximumTemperature", "maximum_temperature=0.; # liquid water", "maximum_temperature=0.", "maximum_temperature", "0.", nil},
	{"Leading dot .0 maximumTemperature", "maximum_temperature=.0; # liquid water", "maximum_temperature=.0", "maximum_temperature", ".0", nil},
	{"Bracketing dots .0. maximumTemperature", "maximum_temperature=.0.; # liquid water", "maximum_temperature=.0.", "maximum_temperature", ".0.", nil},
	{"Two dots 0.0.0 maximumTemperature", "maximum_temperature=0.0.0; # liquid water", "maximum_temperature=0.0.0", "maximum_temperature", "0.0.0", nil},
	{"empty maximumTemperature", "maximum_temperature=; # liquid water", "maximum_temperature=", "", "", ErrEmptyConfigValue},
	{"text maximumTemperature", "maximum_temperature=text; # liquid water", "maximum_temperature=text", "maximum_temperature", "text", nil},
}

func TestConfigParser_FileLineCases(t *testing.T) {
	tests := 0
	for i, c := range testConfigFileLines {
		tests++
		t.Run(c.name, func(t *testing.T) {
			uncommented := strings.TrimSpace(trimLineComment(c.line))
			if uncommented != c.uncommented {
				t.Errorf("Unexpected uncommented value '%s' instead of '%s'", uncommented, c.uncommented)
			}

			key, value, err := lineKeyValue(c.line, i)
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("Unexpected error '%v' instead of '%v'", err, c.wantErr)
			}
			if c.wantErr == nil {
				if key != c.key {
					t.Errorf("Unexpected key '%s' instead of '%s'", key, c.key)
				}
				if value != c.value {
					t.Errorf("Unexpected value '%s' instead of '%s'", value, c.value)
				}
			}
		})
	}
	t.Logf("TestConfigParser_LineCases ran %d tests.", tests)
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
	{"", "blank_line_finished_config", map[string]struct{}{"blank": {}}},
	{"# That's all folks.", "that_is_all", map[string]struct{}{"comment": {}}},
	{"", "end_blank_line", map[string]struct{}{"blank": {}}},
}

var emptySkipSet = map[string]struct{}{}
var emptyReplacements = map[string]string{}
var emptySkipList = []string{}
var emptyAdditions = []string{}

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

func TestConfigParser_GoodFile(t *testing.T) {
	lines := extractLines(testConfig, emptySkipSet, emptyReplacements)
	scanner := newTestLineScanner(lines)
	settings, err := ParseConfig(scanner)
	if err != nil {
		t.Fatalf("Unexpected error getting settings '%v' instead of '%v'", err, nil)
	}
	checkSettings(t, settings, 0, 100, 300, 60, "test-station", false)
}

func TestConfigParser_TemperatureSwap(t *testing.T) {
	lines := extractLines(testConfig, emptySkipSet, map[string]string{
		"temperature_minimum": "temperature_minimum=100",
		"temperature_maximum": "temperature_maximum=0",
	})
	scanner := newTestLineScanner(lines)
	_, err := ParseConfig(scanner)
	if !errors.Is(err, domain.ErrInvertedTemperatureRange) {
		t.Fatalf("Got wrong error [%v]", err)
	}
}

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

var configTestCases = []struct {
	name         string
	skips        []string
	replacements map[string]string
	additions    []string
	wantErr      error
	wantSettings settingsValues
}{
	{"Good Settings", emptySkipList, emptyReplacements, emptyAdditions, nil, normalSettings},

	// Duplicate keys don't matter what values they contain
	{"Extra temperature_minimum", emptySkipList, emptyReplacements, []string{"temperature_minimum=1000"}, ErrDuplicateConfigKey, normalSettings},
	{"Extra temperature_maximum", []string{}, emptyReplacements, []string{"temperature_maximum=NaN"}, ErrDuplicateConfigKey, normalSettings},
	{"Extra offline_threshold_seconds", []string{}, emptyReplacements, []string{"offline_threshold_seconds=complete nonsense"}, ErrDuplicateConfigKey, normalSettings},
	{"Extra posting_period_seconds", []string{}, emptyReplacements, []string{"posting_period_seconds=NA"}, ErrDuplicateConfigKey, normalSettings},
	{"Extra station_identifier", []string{}, emptyReplacements, []string{"station_identifier=NA"}, ErrDuplicateConfigKey, normalSettings},
	{"Extra log_sanitized_content", []string{}, emptyReplacements, []string{"log_sanitized_content=NA"}, ErrDuplicateConfigKey, normalSettings},

	// Unrecognized key
	{"Unrecognized: other=NA", []string{}, emptyReplacements, []string{"other=NA"}, ErrUnrecognizedConfigKey, normalSettings},

	// Missing keys
	{"Missing temperature_minimum", []string{"temperature_minimum"}, emptyReplacements, emptyAdditions, ErrMissingConfigKey, normalSettings},
	{"Missing temperature_maximum", []string{"temperature_maximum"}, emptyReplacements, emptyAdditions, ErrMissingConfigKey, normalSettings},
	{"Missing offline_threshold_seconds", []string{"offline_threshold_seconds"}, emptyReplacements, emptyAdditions, ErrMissingConfigKey, normalSettings},
	{"Missing posting_period_seconds", []string{"posting_period_seconds"}, emptyReplacements, emptyAdditions, ErrMissingConfigKey, normalSettings},
	{"Missing station_identifier", []string{"station_identifier"}, emptyReplacements, emptyAdditions, ErrMissingConfigKey, normalSettings},
	// Missing log_sanitized_content defaults to false
	{"Missing log_sanitized_content", []string{"log_sanitized_content"}, emptyReplacements, emptyAdditions, nil, normalSettings},

	// Empty keys
	{"Empty temperature_minimum", emptySkipList, map[string]string{
		"temperature_minimum": "temperature_minimum=",
	}, emptyAdditions, ErrEmptyConfigValue, normalSettings},
	{"Empty temperature_maximum", emptySkipList, map[string]string{
		"temperature_maximum": "temperature_maximum=",
	}, emptyAdditions, ErrEmptyConfigValue, normalSettings},
	{"Empty offline_threshold_seconds", emptySkipList, map[string]string{
		"offline_threshold_seconds": "offline_threshold_seconds=",
	}, emptyAdditions, ErrEmptyConfigValue, normalSettings},
	{"Empty posting_period_seconds", emptySkipList, map[string]string{
		"posting_period_seconds": "posting_period_seconds=",
	}, emptyAdditions, ErrEmptyConfigValue, normalSettings},
	{"Empty station_identifier", emptySkipList, map[string]string{
		"station_identifier": "station_identifier=",
	}, emptyAdditions, ErrEmptyConfigValue, normalSettings},
	{"Empty log_sanitized_content", emptySkipList, map[string]string{
		"log_sanitized_content": "log_sanitized_content=",
	}, emptyAdditions, ErrEmptyConfigValue, normalSettings},

	// Other temperatures
	{"Inverted Temperatures", emptySkipList, map[string]string{
		"temperature_minimum": "temperature_minimum=100",
		"temperature_maximum": "temperature_maximum=0"}, emptyAdditions,
		domain.ErrInvertedTemperatureRange, normalSettings},
	{"Extreme Temperatures", emptySkipList, map[string]string{
		"temperature_minimum": "temperature_minimum=-1.7976931348623157e+308",
		"temperature_maximum": "temperature_maximum=1.7976931348623157e+308"}, emptyAdditions,
		nil, normalSettings.withTemperatures(-math.MaxFloat64, math.MaxFloat64)},
	{"Equal Temperatures", emptySkipList, map[string]string{
		"temperature_minimum": "temperature_minimum=100"}, emptyAdditions, nil,
		normalSettings.withMinimum(100)},

	// Unparseable temperatures
	{"Unparseable Minimum Temperature", emptySkipList, map[string]string{
		"temperature_minimum": "temperature_minimum=not-a-number",
	}, emptyAdditions, ErrInvalidNumericConfigValue, normalSettings},
	{"Minimum Temperature - 0", emptySkipList, map[string]string{
		"temperature_minimum": "temperature_minimum=- 0",
	}, emptyAdditions, ErrInvalidNumericConfigValue, normalSettings},

	// Invalid parseable temperatures
	{"NaN Minimum Temperature", emptySkipList, map[string]string{
		"temperature_minimum": "temperature_minimum=NaN",
	}, emptyAdditions, domain.ErrNonFiniteTemperature, normalSettings},
	{"Inf Minimum Temperature", emptySkipList, map[string]string{
		"temperature_minimum": "temperature_minimum=Inf",
	}, emptyAdditions, domain.ErrNonFiniteTemperature, normalSettings},
	{"NaN Maximum Temperature", emptySkipList, map[string]string{
		"temperature_maximum": "temperature_maximum=NaN",
	}, emptyAdditions, domain.ErrNonFiniteTemperature, normalSettings},
	{"Neg Inf Maximum Temperature", emptySkipList, map[string]string{
		"temperature_maximum": "temperature_maximum=-Inf",
	}, emptyAdditions, domain.ErrNonFiniteTemperature, normalSettings},

	// Non-positive seconds
	{"Zero Offline Threshold", emptySkipList, map[string]string{
		"offline_threshold_seconds": "offline_threshold_seconds=0",
	}, emptyAdditions, domain.ErrNonPositivePeriod, normalSettings},
	{"Negative Offline Threshold", emptySkipList, map[string]string{
		"offline_threshold_seconds": "offline_threshold_seconds=-1",
	}, emptyAdditions, domain.ErrNonPositivePeriod, normalSettings},
	{"Zero Posting Period", emptySkipList, map[string]string{
		"posting_period_seconds": "posting_period_seconds=0",
	}, emptyAdditions, domain.ErrNonPositivePeriod, normalSettings},
	{"Negative Posting Period", emptySkipList, map[string]string{
		"posting_period_seconds": "posting_period_seconds=-1",
	}, emptyAdditions, domain.ErrNonPositivePeriod, normalSettings},

	// Unparseable seconds
	{"Unparseable Offline Threshold", emptySkipList, map[string]string{
		"offline_threshold_seconds": "offline_threshold_seconds=not-a-number",
	}, emptyAdditions, ErrInvalidIntegerConfigValue, normalSettings},
	{"Integer Overflow Offline Threshold", emptySkipList, map[string]string{
		"offline_threshold_seconds": "offline_threshold_seconds=9223372036854775808",
	}, emptyAdditions, ErrInvalidIntegerConfigValue, normalSettings},
	{"Unparseable Posting Period", emptySkipList, map[string]string{
		"posting_period_seconds": "posting_period_seconds=60.0",
	}, emptyAdditions, ErrInvalidIntegerConfigValue, normalSettings},
	{"Integer Overflow Posting Period", emptySkipList, map[string]string{
		"posting_period_seconds": "posting_period_seconds=-9223372036854775809",
	}, emptyAdditions, ErrInvalidIntegerConfigValue, normalSettings},

	// Period Overflow with valid integer
	{"Period Overflow Offline Threshold", emptySkipList, map[string]string{
		"offline_threshold_seconds": fmt.Sprintf("offline_threshold_seconds=%d", math.MaxInt),
	}, emptyAdditions, domain.ErrPeriodOverflow, normalSettings},
	{"Max Posting Period", emptySkipList, map[string]string{
		"posting_period_seconds": fmt.Sprintf("posting_period_seconds=%d", math.MaxInt),
	}, emptyAdditions, nil, normalSettings.withPostingPeriod(math.MaxInt)},

	// Station Identifier tests
	{"Spaces in station identifier", emptySkipList, map[string]string{
		"station_identifier": "station_identifier=station identifier",
	}, emptyAdditions, domain.ErrInvalidStationIdentifier, normalSettings},
	{"Punctuation in station identifier", emptySkipList, map[string]string{
		"station_identifier": "station_identifier=test-station!",
	}, emptyAdditions, domain.ErrInvalidStationIdentifier, normalSettings},
	{"Too long station identifier", emptySkipList, map[string]string{
		"station_identifier": fmt.Sprintf("station_identifier=%s", strings.Repeat("a", 65)),
	}, emptyAdditions, domain.ErrInvalidStationIdentifier, normalSettings},
	{"Max length station identifier", emptySkipList, map[string]string{
		"station_identifier": fmt.Sprintf("station_identifier=%s", strings.Repeat("a", 64)),
	}, emptyAdditions, nil, normalSettings.withStationID(strings.Repeat("a", 64))},

	// Unparseable truths
	{"Unparseable Log Sanitized Content", emptySkipList, map[string]string{
		"log_sanitized_content": "log_sanitized_content=not-a-bool",
	}, emptyAdditions, ErrInvalidBoolConfigValue, normalSettings},
	{"Bad: log_sanitized_content=fALSe", emptySkipList, map[string]string{
		"log_sanitized_content": "log_sanitized_content=fALSe",
	}, emptyAdditions, ErrInvalidBoolConfigValue, normalSettings},

	// Other truths
	{"log_sanitized_content=true", emptySkipList, map[string]string{
		"log_sanitized_content": "log_sanitized_content=true",
	}, emptyAdditions, nil, normalSettings.withLogContent(true)},
	{"log_sanitized_content=false", emptySkipList, map[string]string{
		"log_sanitized_content": "log_sanitized_content=false",
	}, emptyAdditions, nil, normalSettings},
}

func TestConfigParser_ConfigTestCases(t *testing.T) {
	for _, c := range configTestCases {
		t.Run(c.name, func(t *testing.T) {
			lines := extractLines(testConfig, setFromList(c.skips), c.replacements)
			for _, line := range c.additions {
				lines = append(lines, line)
			}
			scanner := newTestLineScanner(lines)
			settings, err := ParseConfig(scanner)
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("Got wrong error [%v] instead of [%v]", err, c.wantErr)
			}
			if c.wantErr == nil {
				checkSettings(t, settings,
					c.wantSettings.minimumTemperature,
					c.wantSettings.maximumTemperature,
					c.wantSettings.offlineThresholdSeconds,
					c.wantSettings.postingPeriodSeconds,
					c.wantSettings.stationIdentifier,
					c.wantSettings.logSanitizedContent)
			}
		})
	}
}
