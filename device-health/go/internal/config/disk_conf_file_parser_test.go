package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
)

type DiskConfFileParserWrapper struct {
	impl             *DiskConfFileParser
	modTimeCallCount int
	parseCallCount   int
}

func NewDiskConfFileParserWrapper() *DiskConfFileParserWrapper {
	return &DiskConfFileParserWrapper{impl: &DiskConfFileParser{}}
}

func (p *DiskConfFileParserWrapper) ModTime(confPath string) (time.Time, error) {
	p.modTimeCallCount++
	return p.impl.ModTime(confPath)
}

func (p *DiskConfFileParserWrapper) Parse(confPath string) (domain.FunctionalSettings, error) {
	p.parseCallCount++
	return p.impl.Parse(confPath)
}

type captureLogger struct {
	messages []string
}

func newCaptureLogger() *captureLogger {
	return &captureLogger{[]string{}}
}

func (l *captureLogger) Printf(format string, args ...any) {
	l.messages = append(l.messages, fmt.Sprintf(format, args...))
}

func (l *captureLogger) findInLog(search string) bool {
	for _, msg := range l.messages {
		if strings.Contains(msg, search) {
			return true
		}
	}
	return false
}

func (l *captureLogger) clearLog() {
	l.messages = []string{}
}

type confFileTestFixture struct {
	confPath   string
	confParser ConfPathParser
	logger     *captureLogger
	manager    *ConfFileManager
	setupErr   error
}

func setupConfFileTestWithParser(t *testing.T, filename string, confParser ConfPathParser) *confFileTestFixture {
	s := confFileTestFixture{"", nil, nil, nil, nil}
	s.confPath = filepath.Join(t.TempDir(), filename)
	s.confParser = confParser
	s.logger = newCaptureLogger()
	s.manager = newConfFileManagerForPath(s.confPath, s.confParser, s.logger)
	return &s
}

func setupConfFileTest(t *testing.T, filename string) *confFileTestFixture {
	return setupConfFileTestWithParser(t, filename, NewDiskConfFileParser())
}

func (s *confFileTestFixture) withContent(content string) *confFileTestFixture {
	if s.setupErr == nil {
		err := os.WriteFile(s.confPath, []byte(content), 0777)
		if err != nil {
			s.setupErr = fmt.Errorf("error [%w] writing config content to: '%s'", err, s.confPath)
		}
	}
	return s
}

func (s *confFileTestFixture) Teardown() {
	_ = os.Remove(s.confPath)
}

func TestDiskConfFileParser_NoFile(t *testing.T) {
	s := setupConfFileTest(t, "go-test-no-file.conf")
	defer s.Teardown()
	if s.setupErr != nil {
		t.Fatal(s.setupErr)
		return
	}

	modTime, err := s.confParser.ModTime(s.confPath)
	if err == nil {
		t.Errorf("Did not get expected error calling ModTime but got modTime [%v]", modTime)
	}

	settings, err := s.confParser.Parse(s.confPath)
	if err == nil {
		t.Errorf("Did not get expected error calling Parse but got settings [%v]", settings)
	}
}

func TestDiskConfFileParser_BadFile(t *testing.T) {
	s := setupConfFileTest(t, "go-test-bad-file.conf").withContent("this is bad config")
	defer s.Teardown()
	if s.setupErr != nil {
		t.Fatal(s.setupErr)
		return
	}

	modTime, err := s.confParser.ModTime(s.confPath)
	if err != nil {
		t.Errorf("Got unexpected error calling ModTime [%v]", err)
	}
	info, err := os.Stat(s.confPath)
	if err != nil {
		t.Errorf("Got unexpected error calling Stat [%v]", err)
	} else {
		if !modTime.Equal(info.ModTime()) {
			t.Errorf("Got modTime [%v], expected [%v]", modTime, info.ModTime())
		}
	}

	_, err = s.confParser.Parse(s.confPath)
	if !errors.Is(err, ErrInvalidConfigLine) {
		t.Logf("Got unexpected error [%v] calling Parse", err)
	}
}

func TestDiskConfFileParser_NormalConfig(t *testing.T) {
	s := setupConfFileTest(t, "go-test-good-file.conf").withContent(buildTestConfig())
	defer s.Teardown()
	if s.setupErr != nil {
		t.Fatal(s.setupErr)
		return
	}

	modTime, err := s.confParser.ModTime(s.confPath)
	if err != nil {
		t.Errorf("Got unexpected error calling ModTime [%v]", err)
	}
	info, err := os.Stat(s.confPath)
	if err != nil {
		t.Errorf("Got unexpected error calling Stat [%v]", err)
	} else {
		if !modTime.Equal(info.ModTime()) {
			t.Errorf("Got modTime [%v], expected [%v]", modTime, info.ModTime())
		}
	}

	settings, err := s.confParser.Parse(s.confPath)
	if err != nil {
		t.Logf("Got unexpected error [%v] calling Parse", err)
	}
	checkSettingsValues(t, settings, normalSettings)
}
