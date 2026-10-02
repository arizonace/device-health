package config

import (
	"fmt"
	"os"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
)

type DiskConfFileParser struct {
}

func NewDiskConfFileParser() *DiskConfFileParser {
	return &DiskConfFileParser{}
}

func (p *DiskConfFileParser) ModTime(confPath string) (time.Time, error) {
	info, err := os.Stat(confPath)
	if err != nil {
		if os.IsNotExist(err) {
			return time.Time{}, ErrMissingConfig
		}
		return time.Time{}, fmt.Errorf(errGettingConfig, err, ErrCheckConfig)
	}
	return info.ModTime(), nil
}

func (p *DiskConfFileParser) Parse(confPath string) (domain.FunctionalSettings, error) {
	file, err := os.Open(confPath)
	if err != nil {
		if os.IsNotExist(err) {
			return domain.FunctionalSettings{}, ErrMissingConfig
		}
		return domain.FunctionalSettings{}, fmt.Errorf(errGettingConfig, err, ErrOpenConfig)
	}

	defer file.Close()
	return ParseConfig(file)
}
