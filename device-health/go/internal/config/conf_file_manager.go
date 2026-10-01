package config

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
)

const tildeConfPath = "~/.config/azonelayer/Practice/DeviceHealth/devicehealth.conf"

// ConfFileManager serves a FunctionalSettings object from a configuration file on disk.
// ConfFileManager implements SettingsManager.
// ConfFileManager will only load a configuration file that is completely valid and returns ErrNoConfig
// until it has successfully loaded a config.
// Any changes to the file on disk resulting in an invalid file will not be loaded and will not replace
// a loaded valid config.
// Valid changes to the on disk settings are loaded and used by the next served request.
type ConfFileManager struct {
	confPath      string
	lastCheckTime time.Time
	settings      *domain.FunctionalSettings
}

// NewConfFileManagerForPath creates a ConfFileManager using a configuration file at a specific path.
func NewConfFileManagerForPath(confPath string) *ConfFileManager {
	return &ConfFileManager{confPath: confPath, lastCheckTime: time.Time{}, settings: nil}
}

// NewConfFileManager creates a ConfFileManager using the default configuration file path.
func NewConfFileManager() *ConfFileManager {
	return NewConfFileManagerForPath("")
}

// Settings returns the last successfully loaded settings.
// Returns ErrNoConfig if no valid settings have ever been loaded.
func (c *ConfFileManager) Settings() (domain.FunctionalSettings, error) {
	_ = c.checkRefreshSettings()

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

func (c *ConfFileManager) checkRefreshSettings() error {
	var err error
	if c.confPath == "" {
		c.confPath, err = expandTilde(tildeConfPath)
		if err != nil {
			return err
		}
	}

	var info os.FileInfo
	info, err = os.Stat(c.confPath)
	if err != nil {
		return err
	}
	if info.ModTime().After(c.lastCheckTime) {
		c.lastCheckTime = info.ModTime() // don't check again unless the file changes
		file, err := os.Open(c.confPath)
		if err != nil {
			return err
		}

		defer file.Close()
		var newSettings domain.FunctionalSettings
		newSettings, err = ParseConfig(file)
		if err != nil {
			return err
		}
		c.settings = &newSettings
	}
	return nil
}
