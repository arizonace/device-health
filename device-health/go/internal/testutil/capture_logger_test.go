package testutil

import (
	"testing"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/util"
)

func TestNewCaptureLogger(t *testing.T) {
	logger := NewCaptureLogger()
	if logger == nil {
		t.Fatal("NewCaptureLogger returned nil")
	}
	if logger.messages == nil {
		t.Fatal("New CaptureLogger messages is nil")
	}
	var lenMessages int
	if lenMessages = len(logger.messages); lenMessages != 0 {
		t.Errorf("New CaptureLogger already has %d messages, want 0", lenMessages)
	}

	partialMessage := "Hello"
	message := partialMessage + " World!"
	logger.Printf("%s", message)
	if lenMessages = len(logger.messages); lenMessages != 1 {
		t.Errorf("New CaptureLogger has %d messages, want 1", lenMessages)
	}

	if !logger.FindInLog(message) {
		t.Error("New CaptureLogger did not find sent message in log")
	}
	if !logger.FindInLog(partialMessage) {
		t.Errorf("New CaptureLogger did not find partial message '%s' in log with message '%s'", partialMessage, message)
	}

	logger.Printf("Error [%v], %d, %s", nil, lenMessages, partialMessage)
	if lenMessages = len(logger.messages); lenMessages != 2 {
		t.Errorf("New CaptureLogger has %d messages instead of 2", lenMessages)
	}

	logger.ClearLog()
	if lenMessages = len(logger.messages); lenMessages != 0 {
		t.Errorf("New CaptureLogger has %d messages after ClearLog instad of 0", lenMessages)
	}
	if logger.FindInLog(partialMessage) {
		t.Error("New CaptureLogger found text in log after ClearLog")
	}
}

func TestCaptureLogger_IsServiceLogger(t *testing.T) {
	var _ util.ServiceLogger = NewCaptureLogger()
}
