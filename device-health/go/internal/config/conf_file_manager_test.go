package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testTildeConfPath = "~/.config/azonelayer/Practice/DeviceHealth/go-test.conf"

var testConfPath, _ = expandTilde(testTildeConfPath)

func TestFilepathJoin_AssertExpectations(t *testing.T) {
	cases := []struct {
		name string
		a    string
		b    string
		want string
	}{
		{"no slashes", "a", "b", "a/b"},
		{"left slash", "a/", "b", "a/b"},
		{"right slash", "a", "/b", "a/b"},
		{"both slashes", "a/", "/b", "a/b"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			actual := filepath.Join(c.a, c.b)
			if c.want != actual {
				t.Errorf("want %s, got %s", c.want, actual)
			}
		})
	}
}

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

func TestConfFileManager_WatchSettings(t *testing.T) {
	const tildeBase = "~/.config/azonelayer/Practice/DeviceHealth/go-test"
	nameBase, err := expandTilde(tildeBase)
	if err != nil {
		t.Fatalf("Error expanding tilde: %v", err)
	}
	for i, c := range parseConfigTestCases {
		filename := fmt.Sprintf("%s%04d.conf", nameBase, i)
		t.Run(c.name, func(t *testing.T) {
			manager := NewConfFileManagerForPath(filename)

			// Save the test config
			lines := buildConfig(c.skips, c.filters, c.replacements, c.additions)
			testConfigText := strings.Join(lines, "\n")
			err := os.WriteFile(filename, []byte(testConfigText), 0644)
			if err != nil {
				t.Fatalf("Error [%v] writing config file: '%s'", err, filename)
			}

			// Load the test config
			settings, err := manager.Settings()
			if c.wantErr != nil && !errors.Is(err, ErrNoConfig) {
				t.Fatalf("Unexpected error [%v] instead of [%v] on initial load.", err, ErrNoConfig)
			}
			if c.wantErr == nil {
				checkSettingsValues(t, settings, c.wantSettings)
			}

			// Save and load the good settings
			goodLines := buildConfig(emptySkipList, emptyFilterList, emptyReplacements, emptyAdditions)
			err = os.WriteFile(filename, []byte(strings.Join(goodLines, "\n")), 0644)
			if err != nil {
				t.Fatalf("Error [%v] writing good config file: '%s'", err, filename)
			}
			settings, err = manager.Settings()
			if err != nil {
				t.Fatalf("Error [%v] loading good config", err)
			}
			checkSettingsValues(t, settings, normalSettings)

			// Resave and re-load the test settings
			err = os.WriteFile(filename, []byte(testConfigText), 0644)
			if err != nil {
				t.Fatalf("Error [%v] re-writing the test config file: '%s'", err, filename)
			}
			settings, err = manager.Settings()
			if err != nil {
				t.Fatalf("Unexpected error [%v] getting settings.", err)
			}
			if c.wantErr == nil {
				checkSettingsValues(t, settings, c.wantSettings)
			} else {
				checkSettingsValues(t, settings, normalSettings) // should not have changed.
			}
		})

		err := os.Remove(filename)
		if err != nil {
			t.Logf("Error [%v] removing config file: '%s'", err, filename)
		}
	}
}
