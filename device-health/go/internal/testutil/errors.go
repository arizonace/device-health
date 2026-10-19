package testutil

import "errors"

// App Errors

var ErrConfigurationUnavailable = errors.New("configuration is unavailable")
var ErrReadingNotFound = errors.New("reading not found")
var ErrReadingTimestampConflict = errors.New("reading timestamp conflict")
var ErrDatabaseUnavailable = errors.New("database is unavailable")
var ErrUnclassifiedDatabaseError = errors.New("unclassified database error")
var ErrServiceInternalError = errors.New("service internal error")

// SetAppErrors sets the returned errors to the instances of the calling package
func SetAppErrors(configUnavailable error, readingNotFound error, readingTimestampConflict error, databaseUnavailable error, unclassifiedDatabase error, serviceInternalError error) {
	ErrConfigurationUnavailable = configUnavailable
	ErrReadingNotFound = readingNotFound
	ErrReadingTimestampConflict = readingTimestampConflict
	ErrDatabaseUnavailable = databaseUnavailable
	ErrUnclassifiedDatabaseError = unclassifiedDatabase
	ErrServiceInternalError = serviceInternalError
}
