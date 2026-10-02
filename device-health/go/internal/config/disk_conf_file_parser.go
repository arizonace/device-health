package config

import (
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
		return time.Time{}, err
	}
	return info.ModTime(), nil
}

func (p *DiskConfFileParser) Parse(confPath string) (domain.FunctionalSettings, error) {
	file, err := os.Open(confPath)
	if err != nil {
		return domain.FunctionalSettings{}, err
	}

	defer file.Close()
	return ParseConfig(file)
}
