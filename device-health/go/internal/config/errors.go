package config

import "errors"

const errConfigLine = "on config line %d %w"
const errConfigParseValue = "error %w on config line %d %w"
const errInvalidConfigLine = "invalid config line %d %w"
const errMissingConfigKey = "missing config key on line %d %w"
const errEmptyConfigValue = "empty config value on line %d %w"
const errDuplicateConfigKey = "duplicate config key on line %d %w"
const errInvalidNumericConfigValue = "error %w parsing number on line %d %w"
const errInvalidIntegerConfigValue = "error %w parsing integer on line %d %w"
const errInvalidBoolConfigValue = "error %w parsing bool on line %d %w"
const errUnrecognizedConfigKey = "unrecognized config key on line %d %w"

var ErrInvalidConfigLine = errors.New("invalid config line")
var ErrMissingConfigKey = errors.New("missing config key")
var ErrEmptyConfigValue = errors.New("empty config value")
var ErrDuplicateConfigKey = errors.New("duplicate config key")
var ErrInvalidNumericConfigValue = errors.New("error parsing number")
var ErrInvalidIntegerConfigValue = errors.New("error parsing integer")
var ErrInvalidBoolConfigValue = errors.New("error parsing bool")
var ErrUnrecognizedConfigKey = errors.New("unrecognized config key")
