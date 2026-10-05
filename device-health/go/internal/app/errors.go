package app

import "errors"

var ErrConfigurationUnavailable = errors.New("configuration is unavailable")
var ErrInvalidArgument = errors.New("invalid argument")
var ErrReadingNotFound = errors.New("reading not found")
var ErrReadingTimestampConflict = errors.New("reading timestamp conflict")
var ErrDatabaseUnavailable = errors.New("database is unavailable")
var ErrUnclassifiedDatabaseError = errors.New("unclassified database error")
var ErrServiceInternalError = errors.New("service internal error")
