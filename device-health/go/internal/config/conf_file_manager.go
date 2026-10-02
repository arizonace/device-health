package config

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
)

// ErrorLogger is an injectable narrow interface used by ConfigFileManager for logging
type ErrorLogger interface {
	Printf(format string, args ...any)
}

// ConfFileManager serves a FunctionalSettings object from a configuration file on disk.
// ConfFileManager implements SettingsManager.
// ConfFileManager will only load a configuration file that is completely valid and returns ErrNoConfig
// until it has successfully loaded a config.
// Any changes to the file on disk resulting in an invalid file will not be loaded and will not replace
// a valid config. Unsuccessful attempts to parse the conf file are logged to the current logger.
// Valid changes to the on disk settings are loaded and used by the next served request.
type ConfFileManager struct {
	confPath         string
	lastCheckModTime time.Time
	settings         *domain.FunctionalSettings
	confPathParser   ConfPathParser
	settingsModTime  time.Time
	lastCheckErr     error
	lastErrFromCheck error
	logger           ErrorLogger
	settingsMutex    sync.Mutex
}

// newConfFileManagerForPath creates a ConfFileManager using a configuration file at a specific path.
func newConfFileManagerForPath(confPath string, confPathParser ConfPathParser, logger ErrorLogger) *ConfFileManager {
	if logger == nil {
		logger = log.New(os.Stderr, "", log.LstdFlags)
	}
	return &ConfFileManager{
		confPath:         confPath,
		lastCheckModTime: time.Time{},
		settings:         nil,
		confPathParser:   confPathParser,
		settingsModTime:  time.Time{},
		lastCheckErr:     nil,
		lastErrFromCheck: nil,
		logger:           logger,
	}
}

// NewConfFileManager creates a ConfFileManager using the default configuration file path.
func NewConfFileManager() *ConfFileManager {
	return newConfFileManagerForPath(defaultConfPath(), NewDiskConfFileParser(), nil)
}

// Settings returns the last successfully loaded settings.
// Returns ErrNoConfig if no valid settings have ever been loaded.
func (c *ConfFileManager) Settings() (domain.FunctionalSettings, error) {
	c.settingsMutex.Lock()
	defer c.settingsMutex.Unlock()

	c.checkRefreshSettings()
	if c.settings == nil {
		return domain.FunctionalSettings{}, ErrNoConfig
	} else {
		return *c.settings, nil
	}
}

func expandTilde(path string) (string, error) {
	if !strings.HasPrefix(path, "~/") {
		return path, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, path[2:]), nil
}

func defaultConfPath() string {
	const tildeConfPath = "~/.config/azonelayer/Practice/DeviceHealth/devicehealth.conf"
	const configFolderRelativeConfPath = "azonelayer/Practice/DeviceHealth/devicehealth.conf"

	dir, err := expandTilde(tildeConfPath)
	if err == nil {
		return dir
	}

	dir, err = os.UserConfigDir()
	if err != nil {
		panic(err)
	}
	return filepath.Join(dir, configFolderRelativeConfPath)
}

func (c *ConfFileManager) checkRefreshSettings() {
	prevCheckModTime := c.settingsModTime
	prevCheckErr := c.lastCheckErr
	c.lastCheckErr = c.checkRefreshSettingsWithError()
	if c.lastCheckErr != nil {
		// If it's the same error from the same file (or non-file) as last check, then skip logging it again.
		if !errors.Is(prevCheckErr, c.lastCheckErr) || prevCheckModTime != c.lastCheckModTime {
			// All errors returned from Parse and ModTime are safe to print. They include the line number and the error type.
			c.logger.Printf("Error loading new settings: [%v]", c.lastCheckErr)
		}
		c.lastErrFromCheck = c.lastCheckErr
	}
}

func (c *ConfFileManager) checkRefreshSettingsWithError() error {
	modTime, err := c.confPathParser.ModTime(c.confPath)
	if err != nil {
		return err
	}

	if modTime.After(c.lastCheckModTime) {
		c.lastCheckModTime = modTime // don't check the file again unless the mod time changes
		newSettings, err := c.confPathParser.Parse(c.confPath)
		if err != nil {
			return err
		}
		c.settings = &newSettings
		c.settingsModTime = modTime
	}
	return nil
}
