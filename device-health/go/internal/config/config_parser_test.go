package config

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func AllConfigKeys() []string {
	return []string{"temperature_minimum", "temperature_maximum", "offline_threshold_seconds", "posting_period_seconds", "station_identifier", "log_sanitized_content"}
}

// This test avoids needing multiple cases for different in-line whitespace combinations in the tests below.
// Combinatorially tests an inclusive combination of spaces and tabs in all allowable whitespace positions including
// leading, trailing, and before and after comment markers.
// A single space in the tests below is equivalent to any in-line whitespace string.
func TestTrimLineComment_CommentWhitespaceEquivalence(t *testing.T) {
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
	t.Logf("TestTrimLineComment_CommentWhitespaceEquivalence ran %d tests\n", tests) // 19208 on 2026-09-28
}

// This test avoids needing multiple cases for different comment starters in the tests below.
// In the event of multiple comment markers, whether the same or different markers,
// uncommented text stops at the first marker.
func TestTrimLineComment_CommentMarkerEquivalence(t *testing.T) {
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
	t.Logf("TestTrimLineComment_CommentMarkerEquivalence ran %d tests\n", tests)
}

// This test includes an exhaustive combination of leading space, whole line comment marker, key, equal sign, value, line end comment, and trailing space
func TestLineKeyValue_KeyValueSeparation(t *testing.T) {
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
											// If we sent an empty key we should get ErrEmptyConfigKey regardless of whether we sent a value
											if !errors.Is(err, ErrEmptyConfigKey) {
												t.Errorf("UnExpected error %v instead of %v for line '%s'", err, ErrEmptyConfigKey, line)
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
	t.Logf("TestLineKeyValue_KeyValueSeparation ran %d tests.\n", tests)
}

type lineKeyValueCase struct {
	name        string
	line        string
	uncommented string
	key         string
	value       string
	wantErr     error
}

var lineKeyValueCases = []lineKeyValueCase{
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
	{"eq", "=", "=", "", "", ErrEmptyConfigKey},
	{"eq-hash", "=#", "=", "", "", ErrEmptyConfigKey},
	{"hash-eq", "#=", "", "", "", nil},
	{"key-eq", "key=", "key=", "", "", ErrEmptyConfigValue},
	{"eq-value", "=value", "=value", "", "", ErrEmptyConfigKey},
	{"key eq", "key =", "key =", "", "", ErrEmptyConfigValue},
	{"eq value", "= value", "= value", "", "", ErrEmptyConfigKey},
	{"key eq semi", "key = ;", "key =", "", "", ErrEmptyConfigValue},
	{"eq value semi", "= value ;", "= value", "", "", ErrEmptyConfigKey},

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

func TestLineKeyValue_LineKeyValueCases(t *testing.T) {
	tests := 0
	for i, c := range lineKeyValueCases {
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

func TestParseConfig_ParseConfigTestCases(t *testing.T) {
	for _, c := range parseConfigTestCases {
		t.Run(c.name, func(t *testing.T) {
			configText := buildConfigCase(c)
			settings, err := ParseConfig(strings.NewReader(configText))
			if !errors.Is(err, c.wantErr) {
				t.Fatalf("Got wrong error [%v] instead of [%v]", err, c.wantErr)
			}
			if c.wantErr == nil {
				checkSettingsValues(t, settings, c.wantSettings)
			}
		})
	}
}

func TestParseConfig_ContentMustNotAppearInError(t *testing.T) {
	forbidden := "Must-Not-Appear-In-Error!" // a value that is invalid for all keys including station_identifier
	for _, c := range AllConfigKeys() {
		t.Run(c, func(t *testing.T) {
			replacements := map[string]string{c: fmt.Sprintf("%s=%s", c, forbidden)}
			configText := buildConfig(emptySkipList, emptyFilterList, replacements, emptyAdditions)
			_, err := ParseConfig(strings.NewReader(configText))
			if err == nil {
				t.Fatalf("Did not get expected error when parsing config")
			}
			if strings.Contains(err.Error(), forbidden) {
				t.Errorf("Error [%v] contains forbidden string", err)
			}
		})
	}
}
