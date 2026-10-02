package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func TestExpandTilde(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatalf("Error [%v] getting home directory for TestExpandTilde", err)
	}
	if strings.HasSuffix(home, "/") {
		t.Fatalf("home not expected to end in /")
	}

	cases := []struct {
		path string
		want string
	}{
		{"", ""},
		{"~", "~"},
		{"~~", "~~"},
		{"~/", home},
		{"~~/", "~~/"},
		{".~/", ".~/"},
		{"dir.~/", "dir.~/"},
		{"dir.~/name", "dir.~/name"},
		{"..~/", "..~/"},
		{"../~/", "../~/"},
		{"../~/config/file", "../~/config/file"},
		{"~./", "~./"},
		{"/", "/"},
		{"/~", "/~"},
		{"/~/", "/~/"},
		{"/config/file", "/config/file"},
		{"/config/file/~/home/dir", "/config/file/~/home/dir"},
		{"~/config/file", home + "/config/file"},
		{"~/.config/file", home + "/.config/file"},
		{".~/config/file", ".~/config/file"},
		{"~./config/file", "~./config/file"},
	}
	for _, c := range cases {
		t.Run(c.path, func(t *testing.T) {
			actual, err := expandTilde(c.path)
			if err != nil {
				t.Fatalf("Error expanding tilde: %v", err)
			}
			if c.want != actual {
				t.Errorf("want %s, got %s", c.want, actual)
			}
		})
	}
}

func writeConfigAtTime(t *testing.T, confPath string, content string, writeTime time.Time) {
	writeErr := os.WriteFile(confPath, []byte(content), 0777)
	if writeErr != nil {
		t.Fatalf("Error [%v] writing config file: '%s'", writeErr, confPath)
	}
	writeErr = os.Chtimes(confPath, writeTime, writeTime)
	if writeErr != nil {
		t.Fatalf("Error [%v] setting config file time on '%s' to %v", writeErr, confPath, writeTime)
	}
}

func TestConfFileManager_PollConfFileOnSettingsRequest(t *testing.T) {
	for i, c := range parseConfigTestCases {
		t.Run(c.name, func(t *testing.T) {
			writeTime := time.Now().Add(-6 * time.Second).Truncate(time.Second) // start 6 seconds ago.

			// Setup the test case with the test config
			testConfigText := buildConfigCase(c)
			wrapper := NewDiskConfFileParserWrapper()
			s := setupConfFileTestWithParser(t, fmt.Sprintf("go-test-%04d.conf", i), wrapper)
			defer s.Teardown()
			if s.setupErr != nil {
				t.Fatal(s.setupErr)
			}

			writeConfigAtTime(t, s.confPath, testConfigText, writeTime)
			writeTime = writeTime.Add(2 * time.Second)

			// Load the test config
			settings, err := s.manager.Settings()
			if c.wantErr != nil && !errors.Is(err, ErrNoConfig) {
				t.Fatalf("Unexpected error [%v] instead of [%v] on initial load.", err, ErrNoConfig)
			}
			if c.wantErr == nil {
				checkSettingsValues(t, settings, c.wantSettings)
			}

			lastParseCall := wrapper.lastParseCall
			lastModTimeCall := wrapper.lastModTimeCall

			settings, _ = s.manager.Settings()
			if lastParseCall != wrapper.lastParseCall {
				t.Errorf("lastParseCall changed from %v to %v with no write to conf file.", lastParseCall, wrapper.lastParseCall)
			}
			if !wrapper.lastModTimeCall.After(lastModTimeCall) {
				t.Errorf("lastModTimeCall did not change from %v for settings request.", lastModTimeCall)
			}

			// Save and load the good settings
			goodConfigText := buildTestConfig()
			writeConfigAtTime(t, s.confPath, goodConfigText, writeTime)
			writeTime = writeTime.Add(2 * time.Second)
			settings, err = s.manager.Settings()
			if err != nil {
				t.Fatalf("Error [%v] loading good config '%s'. LastCheckErr: [%v], LastErrFromCheck: [%v]", err, s.confPath, s.manager.lastCheckErr, s.manager.lastErrFromCheck)
			}
			if !wrapper.lastParseCall.After(lastParseCall) {
				t.Errorf("lastParseCall did not change from %v for settings request after good write.", lastParseCall)
			}
			checkSettingsValues(t, settings, normalSettings)

			// Resave and re-load the test settings
			writeConfigAtTime(t, s.confPath, testConfigText, writeTime)
			settings, err = s.manager.Settings()
			if err != nil {
				t.Fatalf("Unexpected error [%v] getting settings.", err)
			}
			if c.wantErr == nil {
				checkSettingsValues(t, settings, c.wantSettings)
			} else {
				checkSettingsValues(t, settings, normalSettings) // should not have changed.
			}
		})
	}
}

func TestConfFileManager_ReloadOnGoodParse_NoReloadOnParseError(t *testing.T) {
	goodCaseName := "Good Settings"
	goodCase := findConfigFileTestCase(goodCaseName)
	if goodCase.name != goodCaseName {
		t.Fatalf("configuration test case not found: %s", goodCaseName)
	}
	badCaseName := "Empty temperature_minimum"
	badCase := findConfigFileTestCase(badCaseName)
	if badCase.name != badCaseName {
		t.Fatalf("configuration test case not found: %s", badCaseName)
	}

	cases := []struct {
		name  string
		caseA configFileTestCase
		caseB configFileTestCase
	}{
		{"bad bad", badCase, badCase},
		{"good good", goodCase, goodCase},
		{"bad good", badCase, goodCase},
		{"good bad", goodCase, badCase},
	}

	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			configTextA := buildConfigCase(c.caseA)
			configTextB := buildConfigCase(c.caseB)
			goodA := c.caseA.wantErr == nil
			goodB := c.caseB.wantErr == nil

			writeTime := time.Now().Add(-5 * time.Second).Truncate(time.Second) // start 5 seconds ago.
			wrapper := NewDiskConfFileParserWrapper()
			s := setupConfFileTestWithParser(t, fmt.Sprintf("go-reload-test-%04d.conf", i), wrapper)
			defer s.Teardown()
			if s.setupErr != nil {
				t.Fatal(s.setupErr)
			}

			writeConfigAtTime(t, s.confPath, configTextA, writeTime)
			writeTime = writeTime.Add(2 * time.Second)
			goodConfigWritten := goodA

			settings, err := s.manager.Settings()
			if err != nil {
				if goodConfigWritten {
					t.Errorf("Unexpected error [%v] on initial load.", err)
				}
			} else {
				if !goodConfigWritten {
					t.Error("Did not see expected error on initial load.")
				}
			}
			if goodA {
				checkSettingsValues(t, settings, c.caseA.wantSettings)
			}

			lastParseCall := wrapper.lastParseCall
			lastModTimeCall := wrapper.lastModTimeCall
			lastSettingsModTime := s.manager.settingsModTime
			time.Sleep(1 * time.Millisecond)
			err = os.WriteFile(s.confPath, []byte(configTextB), 0777)
			writeConfigAtTime(t, s.confPath, configTextB, writeTime)
			goodConfigWritten = goodConfigWritten || goodB

			settings, err = s.manager.Settings()
			if !wrapper.lastModTimeCall.After(lastModTimeCall) {
				t.Errorf("lastModTimeCall did not change from %v for second settings request.", lastModTimeCall)
			}
			if !wrapper.lastParseCall.After(lastParseCall) {
				t.Errorf("lastParseCall did not change from %v for second load.", lastParseCall)
			}

			if err != nil {
				if goodConfigWritten {
					t.Errorf("Unexpected error [%v] on second load.", err)
				}
			} else {
				if !goodConfigWritten {
					t.Error("Did not see expected error after second load.")
				}
			}
			if goodB {
				checkSettingsValues(t, settings, c.caseB.wantSettings)
				if !s.manager.settingsModTime.After(lastSettingsModTime) {
					t.Errorf("lastModTimeCall did not change from %v for second load.", lastSettingsModTime)
				}
			} else {
				if goodA { // A good caseA should not be replaced by a bad caseB
					checkSettingsValues(t, settings, c.caseA.wantSettings)
					if s.manager.settingsModTime.After(lastSettingsModTime) {
						t.Errorf("lastModTimeCall changed from %v to %v for bad second load.", lastSettingsModTime, s.manager.settingsModTime)
					}
				}
			}
		})
	}
}
