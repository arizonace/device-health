package util

import (
	"log"
	"os"
)

// ErrorLogger is an injectable narrow interface used for logging
type ErrorLogger interface {
	Printf(format string, args ...any)
}

// NullLogger implements ErrorLogger by ignoring log requests.
type NullLogger struct {
}

func NewNullLogger() *NullLogger { return &NullLogger{} }

// Printf does nothing when called to log.
func (n *NullLogger) Printf(format string, args ...any) {}

func NewStdErrLogger() *log.Logger { return log.New(os.Stderr, "", log.LstdFlags) }
