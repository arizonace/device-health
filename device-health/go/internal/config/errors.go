package config

import "errors"

const errConfigLine = "on config line %d %w"
const errParseConfigValue = "parse error [%T] on config line %d %w"
const errGettingConfig = "error [%T] %w "

var ErrInvalidConfigLine = errors.New("invalid config line")
var ErrMissingConfigKey = errors.New("missing config key")
var ErrEmptyConfigKey = errors.New("empty config key")
var ErrEmptyConfigValue = errors.New("empty config value")
var ErrDuplicateConfigKey = errors.New("duplicate config key")
var ErrParseFloatConfigValue = errors.New("error parsing float")
var ErrParseIntegerConfigValue = errors.New("error parsing integer")
var ErrParseBoolConfigValue = errors.New("error parsing bool")
var ErrUnrecognizedConfigKey = errors.New("unrecognized config key")
var ErrNoConfig = errors.New("no config loaded")
var ErrReadConfig = errors.New("IO error reading config file")
var ErrCheckConfig = errors.New("IO error checking config file")
var ErrOpenConfig = errors.New("IO error opening config file")
var ErrMissingConfig = errors.New("missing config file")
