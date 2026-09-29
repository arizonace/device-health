package config

import (
	"fmt"
	"math"
	"strconv"
	"strings"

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

func parseFloat64(value string) (float64, error) {
	return strconv.ParseFloat(value, 64)
}

func parseInt(value string) (int, error) {
	return strconv.Atoi(value)
}

func parseBool(value string) (bool, error) {
	return strconv.ParseBool(value)
}

func ParseConfig(scanner LineScanner) (domain.FunctionalSettings, error) {
	minimumTemperature := math.NaN()
	maximumTemperature := math.NaN()
	offlineThreshold := 0
	postingPeriod := 0
	stationIdentifier := ""
	logSanitizedContent := false
	seenKeys := make(map[string]struct{})

	lineNumber := 0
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
			return domain.FunctionalSettings{}, fmt.Errorf(errDuplicateConfigKey, lineNumber, ErrDuplicateConfigKey)
		}
		seenKeys[key] = struct{}{}

		switch key {
		case "temperature_minimum":
			minimumTemperature, err = parseFloat64(value)
			if err != nil {
				return domain.FunctionalSettings{}, fmt.Errorf(errInvalidNumericConfigValue, err, lineNumber, ErrInvalidNumericConfigValue)
			}
			break
		case "temperature_maximum":
			maximumTemperature, err = parseFloat64(value)
			if err != nil {
				return domain.FunctionalSettings{}, fmt.Errorf(errInvalidNumericConfigValue, err, lineNumber, ErrInvalidNumericConfigValue)
			}
			break
		case "offline_threshold_seconds":
			offlineThreshold, err = parseInt(value)
			if err != nil {
				return domain.FunctionalSettings{}, fmt.Errorf(errInvalidIntegerConfigValue, err, lineNumber, ErrInvalidIntegerConfigValue)
			}
			break
		case "posting_period_seconds":
			postingPeriod, err = parseInt(value)
			if err != nil {
				return domain.FunctionalSettings{}, fmt.Errorf(errInvalidIntegerConfigValue, err, lineNumber, ErrInvalidIntegerConfigValue)
			}
			break
		case "station_identifier":
			stationIdentifier = value
			break
		case "log_sanitized_content":
			logSanitizedContent, err = parseBool(value)
			if err != nil {
				return domain.FunctionalSettings{}, fmt.Errorf(errInvalidBoolConfigValue, err, lineNumber, ErrInvalidBoolConfigValue)
			}
			break
		default:
			return domain.FunctionalSettings{}, fmt.Errorf(errUnrecognizedConfigKey, lineNumber, ErrUnrecognizedConfigKey)
		}
	}

	requiredKeys := []string{"temperature_minimum", "temperature_maximum", "offline_threshold_seconds", "posting_period_seconds", "station_identifier"}
	for _, requiredKey := range requiredKeys {
		if _, ok := seenKeys[requiredKey]; !ok {
			return domain.FunctionalSettings{}, ErrMissingConfigKey
		}
	}

	return domain.NewFunctionalSettingsFromData(minimumTemperature, maximumTemperature, offlineThreshold, postingPeriod, stationIdentifier, logSanitizedContent)
}
