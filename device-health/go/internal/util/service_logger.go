package util

import (
	"log"
	"os"
)

// ServiceLogger is an injectable narrow interface used for logging
type ServiceLogger interface {
	Printf(format string, args ...any)
	Fatal(args ...any)
}

// NullLogger implements ServiceLogger by ignoring log requests.
type NullLogger struct {
}

func NewNullLogger() *NullLogger { return &NullLogger{} }

// Printf does nothing when called to log.
func (n *NullLogger) Printf(format string, args ...any) {}

func (n *NullLogger) Fatal(args ...any) {}

type StdErrLogger struct {
	logger *log.Logger
}

func (s *StdErrLogger) Printf(format string, args ...any) {
	s.logger.Printf(format, args...)
}

func (s *StdErrLogger) Fatal(args ...any) {
	s.logger.Fatal(args...)
}

func NewStdErrLogger() *StdErrLogger { return &StdErrLogger{log.New(os.Stderr, "", log.LstdFlags)} }
