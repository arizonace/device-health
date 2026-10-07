package postgres

import "errors"

var ErrNoEnv = errors.New("no environment variable found")
var ErrInvalidEnv = errors.New("invalid environment variable")
var ErrWrongDb = errors.New("wrong database")
var ErrFailedConnect = errors.New("failed to connect to postgres")
var ErrDataShape = errors.New("data shape error")
