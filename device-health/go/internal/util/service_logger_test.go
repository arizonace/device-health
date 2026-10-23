package util

import "testing"

func TestServiceLoggerAssignability(t *testing.T) {
	var _ ServiceLogger = NewNullLogger()
	var _ ServiceLogger = NewStdErrLogger()
}
