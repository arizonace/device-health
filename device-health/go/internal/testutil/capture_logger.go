package testutil

import (
	"fmt"
	"strings"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/util"
)

// CaptureLogger implements ServiceLogger by capturing logged messages.
type CaptureLogger struct {
	messages []string
	fatal    bool
}

// Ensure assignability to ServiceLogger
var _ util.ServiceLogger = (*CaptureLogger)(nil)

// NewCaptureLogger creates a CaptureLogger
func NewCaptureLogger() *CaptureLogger {
	return &CaptureLogger{[]string{}, false}
}

// Printf formats the message using fmt.Sprintf and stores it.
func (l *CaptureLogger) Printf(format string, args ...any) {
	l.messages = append(l.messages, fmt.Sprintf(format, args...))
}

func (l *CaptureLogger) Fatal(args ...any) {
	format := strings.Repeat("%v ", len(args))
	message := fmt.Sprintf(format, args...)
	l.messages = append(l.messages, strings.TrimSuffix(message, " "))
	l.messages = append(l.messages, "Fatal")
	l.fatal = true
}

func (l *CaptureLogger) Messages() []string { return l.messages }

func (l *CaptureLogger) IsFatal() bool { return l.fatal }

// FindInLog searches for the text within the captured messages. It returns true if any message contains the text.
func (l *CaptureLogger) FindInLog(search string) bool {
	for _, msg := range l.messages {
		if strings.Contains(msg, search) {
			return true
		}
	}
	return false
}

// ClearLog deletes alls stored messages.
func (l *CaptureLogger) ClearLog() {
	l.messages = []string{}
	l.fatal = false
}
