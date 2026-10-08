package util

import "testing"

func TestErrorLoggerAssignability(t *testing.T) {
	var _ ErrorLogger = NewNullLogger()
	var _ ErrorLogger = NewStdErrLogger()
}
