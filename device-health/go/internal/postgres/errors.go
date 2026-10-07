package postgres

import "errors"

var ErrNoEnv = errors.New("no environment variable found")
var ErrInvalidEnv = errors.New("invalid environment variable")
