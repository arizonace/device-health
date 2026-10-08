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

			// Get the settings before writing the config file
			logCount := len(s.logger.Messages())
			parseCallCount := wrapper.parseCallCount
			modTimeCallCount := wrapper.modTimeCallCount
			settings, err := s.manager.Settings()
			if !errors.Is(err, ErrNoConfig) {
				t.Errorf("Unexpected Error [%v] getting config before writing config file.", err)
			}
			if wrapper.parseCallCount != parseCallCount {
				t.Error("Call to Parse before writing config file.")
			}
			if len(s.logger.Messages()) == logCount {
				t.Error("Nothing logged when no config file exists.")
			} else {
				if !s.logger.FindInLog(ErrMissingConfig.Error()) {
					t.Error("Did not find expected error text logged for missing config.")
				}
			}
			if wrapper.modTimeCallCount == modTimeCallCount {
				t.Error("No modTime check for Settings request.")
			}

			writeConfigAtTime(t, s.confPath, testConfigText, writeTime)
			writeTime = writeTime.Add(2 * time.Second)

			// Load the test config
			settings, err = s.manager.Settings()
			if c.wantErr != nil && !errors.Is(err, ErrNoConfig) {
				t.Fatalf("Unexpected error [%v] instead of [%v] on initial load.", err, ErrNoConfig)
			}
			if c.wantErr == nil {
				checkSettingsValues(t, settings, c.wantSettings)
			}

			parseCallCount = wrapper.parseCallCount
			modTimeCallCount = wrapper.modTimeCallCount
			logCount = len(s.logger.Messages())

			settings, _ = s.manager.Settings()
			if parseCallCount != wrapper.parseCallCount {
				t.Errorf("parseCallCount changed from %v to %v with no write to conf file.", parseCallCount, wrapper.parseCallCount)
			}
			if wrapper.modTimeCallCount <= modTimeCallCount {
				t.Errorf("modTimeCallCount did not change from %v for settings request.", modTimeCallCount)
			}
			if len(s.logger.Messages()) != logCount {
				t.Errorf("logCount changed from %v to %v with no write to conf file.", logCount, len(s.logger.Messages()))
			}

			// Save and load the good settings
			goodConfigText := buildTestConfig()
			writeConfigAtTime(t, s.confPath, goodConfigText, writeTime)
			writeTime = writeTime.Add(2 * time.Second)
			settings, err = s.manager.Settings()
			if err != nil {
				t.Fatalf("Error [%v] loading good config '%s'. LastCheckErr: [%v], LastErrFromCheck: [%v]", err, s.confPath, s.manager.lastCheckErr, s.manager.lastErrFromCheck)
			}
			if wrapper.parseCallCount <= parseCallCount {
				t.Errorf("parseCallCount did not change from %v for settings request after good write.", parseCallCount)
			}
			checkSettingsValues(t, settings, normalSettings)

			// Resave and re-load the test settings
			logCount = len(s.logger.Messages())
			writeConfigAtTime(t, s.confPath, testConfigText, writeTime)
			settings, err = s.manager.Settings()
			if err != nil {
				t.Fatalf("Unexpected error [%v] getting settings.", err)
			}
			if c.wantErr == nil {
				checkSettingsValues(t, settings, c.wantSettings)
				if len(s.logger.Messages()) != logCount {
					t.Errorf("logCount changed from %v to %v after good write to conf file.", logCount, len(s.logger.Messages()))
				}
			} else {
				checkSettingsValues(t, settings, normalSettings) // should not have changed.
				if len(s.logger.Messages()) == logCount {
					t.Errorf("logCount did not change from %v after bad write to conf file.", logCount)
				}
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

			wrapper := NewDiskConfFileParserWrapper()
			s := setupConfFileTestWithParser(t, fmt.Sprintf("go-reload-test-%04d.conf", i), wrapper)
			defer s.Teardown()
			if s.setupErr != nil {
				t.Fatal(s.setupErr)
			}

			writeTime := time.Now().Add(-5 * time.Second).Truncate(time.Second) // start 5 seconds ago.
			writeConfigAtTime(t, s.confPath, configTextA, writeTime)
			writeTime = writeTime.Add(2 * time.Second)
			goodConfigWritten := goodA
			logCount := len(s.logger.Messages())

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
				if len(s.logger.Messages()) != logCount {
					t.Errorf("logCount changed from %v to %v after good write to conf file.", logCount, len(s.logger.Messages()))
				}
			} else {
				if len(s.logger.Messages()) == logCount {
					t.Errorf("logCount did not change from %v after bad write to conf file.", logCount)
				}
			}

			modTimeCallCount := wrapper.modTimeCallCount
			parseCallCount := wrapper.parseCallCount
			logCount = len(s.logger.Messages())
			settings, _ = s.manager.Settings()
			if wrapper.modTimeCallCount == modTimeCallCount {
				t.Error("ModTime not checked for Settings call")
			}
			if wrapper.parseCallCount != parseCallCount {
				t.Error("Parse called with no change to conf file")
			}
			if len(s.logger.Messages()) != logCount {
				t.Error("Error logged with no change to conf file")
			}

			modTimeCallCount = wrapper.modTimeCallCount
			parseCallCount = wrapper.parseCallCount
			logCount = len(s.logger.Messages())
			lastSettingsModTime := s.manager.settingsModTime
			writeConfigAtTime(t, s.confPath, configTextB, writeTime)
			goodConfigWritten = goodConfigWritten || goodB

			settings, err = s.manager.Settings()
			if wrapper.modTimeCallCount <= modTimeCallCount {
				t.Errorf("modTimeCallCount did not change from %v for second settings request.", modTimeCallCount)
			}
			if wrapper.parseCallCount <= parseCallCount {
				t.Errorf("parseCallCount did not change from %v for second load.", parseCallCount)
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
					t.Errorf("modTimeCallCount did not change from %v for good second load.", lastSettingsModTime)
				}
				if len(s.logger.Messages()) != logCount {
					t.Error("Error logged for good second load.")
				}
			} else {
				if goodA { // A good caseA should not be replaced by a bad caseB
					checkSettingsValues(t, settings, c.caseA.wantSettings)
					if s.manager.settingsModTime.After(lastSettingsModTime) {
						t.Errorf("modTimeCallCount changed from %v to %v for bad second load.", lastSettingsModTime, s.manager.settingsModTime)
					}
				}
				if len(s.logger.Messages()) == logCount {
					t.Error("No error logged for bad second load.")
				}
			}
		})
	}
}

func TestConfFileManager_ContentMustNotAppearInLog(t *testing.T) {
	forbidden := "Must-Not-Appear-In-Log!"
	for _, c := range AllConfigKeys() {
		t.Run(c, func(t *testing.T) {
			replacements := map[string]string{c: fmt.Sprintf("%s=%s", c, forbidden)}
			configText := buildConfig(emptySkipList, emptyFilterList, replacements, emptyAdditions)
			s := setupConfFileTest(t, "go-no-log-test.conf").withContent(configText)
			defer s.Teardown()
			if s.setupErr != nil {
				t.Fatal(s.setupErr)
			}

			_, err := s.manager.Settings()
			if err == nil {
				t.Fatal("Did not get expected error.")
			}
			if len(s.logger.Messages()) == 0 {
				t.Fatal("Did not get expected log messages.")
			}
			if s.logger.FindInLog(forbidden) {
				t.Error("Log contains forbidden content")
			}
			if !s.logger.FindInLog("Error loading new settings") {
				t.Error("Did not find expected error text logged.")
			}
		})
	}
}

func TestConfFileManager_MissingConfigNotReLogged(t *testing.T) {
	s := setupConfFileTest(t, "go-no-log-test.conf")
	defer s.Teardown()
	if s.setupErr != nil {
		t.Fatal(s.setupErr)
	}

	_, err := s.manager.Settings()
	if err == nil {
		t.Fatal("Did not get expected error for missing config file.")
	}
	if !s.logger.FindInLog(ErrMissingConfig.Error()) {
		t.Fatal("Did not find expected error text logged for missing config.")
	}

	// Request the settings again. The log should not be repeated.
	s.logger.ClearLog()
	_, err = s.manager.Settings()
	if err == nil {
		t.Fatal("Did not get expected error again for missing config file.")
	}
	if len(s.logger.Messages()) != 0 {
		t.Error("Got repeated log messages for repeated request.")
	}
	if s.logger.FindInLog(ErrMissingConfig.Error()) {
		t.Fatal("error log repeated for missing config.")
	}

	// Now, write an empty file and get a different error which should be logged
	writeTime := time.Now().Add(6 * time.Second).Truncate(time.Second) // start a few seconds back.
	writeConfigAtTime(t, s.confPath, "", writeTime)
	s.logger.ClearLog()
	_, err = s.manager.Settings()
	if err == nil {
		t.Fatal("Did not get expected error for empty config file.")
	}
	if len(s.logger.Messages()) == 0 {
		t.Error("Did not get expected log messages for empty config file.")
	}
	if s.logger.FindInLog(ErrMissingConfig.Error()) {
		t.Fatal("missing config logged for empty config.")
	}

	// Request the empty file again which should not be logged
	s.logger.ClearLog()
	_, err = s.manager.Settings()
	if err == nil {
		t.Fatal("Did not get expected error for empty config file.")
	}
	if len(s.logger.Messages()) != 0 {
		t.Error("Got repeated log messages for repeated request.")
	}

	// Now, write a nonsense file and get a different error which should be logged
	writeTime = writeTime.Add(2 * time.Second).Truncate(time.Second)
	writeConfigAtTime(t, s.confPath, "bad-config", writeTime)
	s.logger.ClearLog()
	_, err = s.manager.Settings()
	if err == nil {
		t.Fatal("Did not get expected error for bad config file.")
	}
	if len(s.logger.Messages()) == 0 {
		t.Error("Did not get expected log messages for bad config file.")
	}
	if s.logger.FindInLog(ErrMissingConfig.Error()) {
		t.Fatal("missing config logged for bad config.")
	}

	// Request the nonsense file again which should not be logged
	s.logger.ClearLog()
	_, err = s.manager.Settings()
	if err == nil {
		t.Fatal("Did not get expected error for empty config file.")
	}
	if len(s.logger.Messages()) != 0 {
		t.Error("Got repeated log messages for repeated request.")
	}

	// Now, write and get the good config.
	writeTime = writeTime.Add(2 * time.Second).Truncate(time.Second)
	writeConfigAtTime(t, s.confPath, buildTestConfig(), writeTime)
	s.logger.ClearLog()
	settings, err := s.manager.Settings()
	if err != nil {
		t.Fatal("Unexpected error getting config.")
	}
	if len(s.logger.Messages()) != 0 {
		t.Error("messages logged for good config.")
	}
	checkSettingsValues(t, settings, normalSettings)
}
