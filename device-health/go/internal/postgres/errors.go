package postgres

import "errors"

var ErrNoEnv = errors.New("no environment variable found")
var ErrInvalidEnv = errors.New("invalid environment variable")
var ErrWrongDb = errors.New("wrong database")
var ErrFailedConnect = errors.New("failed to connect to postgres")
var ErrNotConnected = errors.New("not connected to postgres")
var ErrDbExec = errors.New("failed to execute database statement")
var ErrDbOperation = errors.New("database operation failed")
var ErrDbQuery = errors.New("failed to execute database query")
var ErrDataShape = errors.New("data shape error")
