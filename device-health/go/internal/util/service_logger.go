package util

import (
	"log"
	"os"
)

// ServiceLogger is an injectable narrow interface used for logging
type ServiceLogger interface {
	Printf(format string, args ...any)
}

// NullLogger implements ServiceLogger by ignoring log requests.
type NullLogger struct {
}

func NewNullLogger() *NullLogger { return &NullLogger{} }

// Printf does nothing when called to log.
func (n *NullLogger) Printf(format string, args ...any) {}

func NewStdErrLogger() *log.Logger { return log.New(os.Stderr, "", log.LstdFlags) }
