package config

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
)

type LineScanner interface {
	Scan() bool
	Text() string
}

func trimLineComment(line string) string {
	lineComment := strings.Index(line, "#")
	lineNextMarker := strings.Index(line, ";")
	if lineComment == -1 || (lineNextMarker != -1 && lineNextMarker < lineComment) {
		lineComment = lineNextMarker
	}
	if lineComment == -1 {
		return line
	}
	return line[0:lineComment]
}

func lineKeyValue(line string, lineNumber int) (string, string, error) {
	line = strings.TrimSpace(trimLineComment(line))
	if line == "" {
		return "", "", nil // skip empty lines
	}

	key, value, found := strings.Cut(line, "=")
	if !found {
		return "", "", fmt.Errorf(errConfigLine, lineNumber, ErrInvalidConfigLine)
	}
	key = strings.TrimSpace(key)
	if key == "" {
		return "", "", fmt.Errorf(errConfigLine, lineNumber, ErrMissingConfigKey)
	}
	value = strings.TrimSpace(trimLineComment(value))
	if value == "" {
		return "", "", fmt.Errorf(errConfigLine, lineNumber, ErrEmptyConfigValue)
	}
	return key, value, nil
}

// ParseConfig parses the contents of a config file and if it is valid, returns a FunctionalSettings object,
// otherwise it returns an error. See the documentation for the description of a properly formatted conf file.
// It ignores comments, starting with `#` or `;` to the end of the line. A comment can appear after a setting
// Whitespace around tokens is not significant.
// Returns ErrInvalidConfigLine if the uncommented part of a line is not recognized as a key=value setting.
// Returns ErrMissingConfigKey if there is no key before the equal sign
// Returns ErrEmptyConfigValue if there is no value after the equal sign
// For a correctly detected key=value setting, the following errors may occur
// Returns ErrDuplicateConfigKey if a config key appears more than once in the file.
// Returns ErrUnrecognizedConfigKey for an unrecognized key
// Returns ErrParseFloatConfigValue if it failed to parse a floating point setting, i.e. one of the temperatures.
// Returns ErrParseIntegerConfigValue if it failed to parse an integer setting, i.e. one of the periods in seconds.
// Returns ErrParseBoolConfigValue if it failed to parse a bool setting, i.e. log sanitized content.
// All the above errors include the line number of the offending text.
// The errors below may happen after the whole file has been read.
// Returns ErrMissingConfigKey if any of the required keys was not present.
// Returns any error that can be returned by domain.NewFunctionalSettingsFromData for invalid settings.
func ParseConfig(reader io.Reader) (domain.FunctionalSettings, error) {
	minimumTemperature := math.NaN()
	maximumTemperature := math.NaN()
	offlineThreshold := 0
	postingPeriod := 0
	stationIdentifier := ""
	logSanitizedContent := false
	seenKeys := make(map[string]struct{})

	lineNumber := 0
	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		lineNumber++
		key, value, err := lineKeyValue(strings.TrimSpace(scanner.Text()), lineNumber)
		if err != nil {
			return domain.FunctionalSettings{}, err
		}
		if key == "" {
			continue
		}
		if _, alreadySeen := seenKeys[key]; alreadySeen {
			return domain.FunctionalSettings{}, fmt.Errorf(errConfigLine, lineNumber, ErrDuplicateConfigKey)
		}
		seenKeys[key] = struct{}{}

		switch key {
		case "temperature_minimum":
			minimumTemperature, err = strconv.ParseFloat(value, 64)
			if err != nil {
				return domain.FunctionalSettings{}, fmt.Errorf(errParseConfigValue, err, lineNumber, ErrParseFloatConfigValue)
			}
			break
		case "temperature_maximum":
			maximumTemperature, err = strconv.ParseFloat(value, 64)
			if err != nil {
				return domain.FunctionalSettings{}, fmt.Errorf(errParseConfigValue, err, lineNumber, ErrParseFloatConfigValue)
			}
			break
		case "offline_threshold_seconds":
			offlineThreshold, err = strconv.Atoi(value)
			if err != nil {
				return domain.FunctionalSettings{}, fmt.Errorf(errParseConfigValue, err, lineNumber, ErrParseIntegerConfigValue)
			}
			break
		case "posting_period_seconds":
			postingPeriod, err = strconv.Atoi(value)
			if err != nil {
				return domain.FunctionalSettings{}, fmt.Errorf(errParseConfigValue, err, lineNumber, ErrParseIntegerConfigValue)
			}
			break
		case "station_identifier":
			stationIdentifier = value
			break
		case "log_sanitized_content":
			logSanitizedContent, err = strconv.ParseBool(value)
			if err != nil {
				return domain.FunctionalSettings{}, fmt.Errorf(errParseConfigValue, err, lineNumber, ErrParseBoolConfigValue)
			}
			break
		default:
			return domain.FunctionalSettings{}, fmt.Errorf(errConfigLine, lineNumber, ErrUnrecognizedConfigKey)
		}
	}

	if err := scanner.Err(); err != nil {
		return domain.FunctionalSettings{}, fmt.Errorf(errGettingConfig, err, ErrConfigIO)
	}

	requiredKeys := []string{"temperature_minimum", "temperature_maximum", "offline_threshold_seconds", "posting_period_seconds", "station_identifier"}
	for _, requiredKey := range requiredKeys {
		if _, ok := seenKeys[requiredKey]; !ok {
			return domain.FunctionalSettings{}, ErrMissingConfigKey
		}
	}

	return domain.NewFunctionalSettingsFromData(minimumTemperature, maximumTemperature, offlineThreshold, postingPeriod, stationIdentifier, logSanitizedContent)
}

type ConfPathParser interface {
	ModTime(confPath string) (time.Time, error)
	Parse(confPath string) (domain.FunctionalSettings, error)
}
