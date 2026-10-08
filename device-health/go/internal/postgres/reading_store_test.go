package postgres

import (
	"errors"
	"os"
	"testing"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/app"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/testutil"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/puddle/v2"
)

func TestLogAndClassify(t *testing.T) {
	var err error
	startDebugLogString, ok := os.LookupEnv("DEBUG_LOG")
	startDebugLog := ok && startDebugLogString == "true"
	debugLog := startDebugLog

	logger := testutil.NewCaptureLogger()
	cases := []struct {
		input error
		name  string
		want  error
	}{
		{app.ErrUnclassifiedDatabaseError, "app.ErrUnclassifiedDatabaseError", app.ErrUnclassifiedDatabaseError},
		{app.ErrDatabaseUnavailable, "app.ErrDatabaseUnavailable", app.ErrDatabaseUnavailable},
		{puddle.ErrClosedPool, "puddle.ErrClosedPool", app.ErrDatabaseUnavailable},
		{puddle.ErrNotAvailable, "puddle.ErrNotAvailable", app.ErrDatabaseUnavailable},
		{ErrNoEnv, "ErrNoEnv", app.ErrDatabaseUnavailable},
		{ErrInvalidEnv, "ErrInvalidEnv", app.ErrDatabaseUnavailable},
		{pgx.ErrNoRows, "pgx.ErrNoRows", app.ErrReadingNotFound},
	}

	debugLogCases := []bool{false, true}

	for _, b := range debugLogCases {
		if debugLog != b {
			if b {
				err = os.Setenv("DEBUG_LOG", "true")
			} else {
				err = os.Unsetenv("DEBUG_LOG")
			}
			if err != nil {
				t.Fatal(err)
			}
			debugLog = b
		}

		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				logger.ClearLog()
				output := logAndClassifyError(logger, c.input, "classifying errors")
				if !errors.Is(output, c.want) {
					t.Errorf("got %s, want %s", output, c.want)
				}
				if debugLog || (errors.Is(output, app.ErrUnclassifiedDatabaseError) && !errors.Is(c.input, app.ErrUnclassifiedDatabaseError)) {
					if len(logger.Messages()) != 1 {
						t.Errorf("got %d messages, want 1", len(logger.Messages()))
					}
					if !logger.FindInLog("classifying errors") {
						t.Error("Did not find 'when' string in log")
					}
				}
			})
		}
	}

	if startDebugLog != debugLog {
		if startDebugLog {
			err = os.Setenv("DEBUG_LOG", "true")
		} else {
			err = os.Unsetenv("DEBUG_LOG")
		}
		if err != nil {
			t.Logf("Error [%v] resetting DEBUG_LOG to %v after test", err, startDebugLog)
		}
	}
}
