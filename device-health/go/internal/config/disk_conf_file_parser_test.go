package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
)

type DiskConfFileParserWrapper struct {
	impl            *DiskConfFileParser
	lastModTimeCall time.Time
	lastParseCall   time.Time
}

func NewDiskConfFileParserWrapper() *DiskConfFileParserWrapper {
	return &DiskConfFileParserWrapper{impl: &DiskConfFileParser{}}
}

func (p *DiskConfFileParserWrapper) ModTime(confPath string) (time.Time, error) {
	p.lastModTimeCall = time.Now()
	return p.impl.ModTime(confPath)
}

func (p *DiskConfFileParserWrapper) Parse(confPath string) (domain.FunctionalSettings, error) {
	p.lastParseCall = time.Now()
	return p.impl.Parse(confPath)
}

type confFileTestFixture struct {
	confPath   string
	confParser ConfPathParser
	manager    *ConfFileManager
	setupErr   error
}

func testDir(t *testing.T, useTilde bool) (string, error) {
	if useTilde {
		const testTildeConfPath = "~/.config/azonelayer/Practice/DeviceHealth/test"
		testConfDir, err := expandTilde(testTildeConfPath)
		if err != nil {
			return "", fmt.Errorf("error [%w] expanding tilde: '%s' for test", err, testTildeConfPath)
		}
		return testConfDir, nil
	} else {
		return t.TempDir(), nil
	}
}

func setupConfFileTestWithParser(t *testing.T, filename string, confParser ConfPathParser) *confFileTestFixture {
	s := confFileTestFixture{"", nil, nil, nil}

	testConfDir, err := testDir(t, true)
	if err != nil {
		s.setupErr = err
		return &s
	}

	s.confPath = filepath.Join(testConfDir, filename)
	s.confParser = confParser
	s.manager = newConfFileManagerForPath(s.confPath, s.confParser)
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
