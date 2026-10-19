package main

import (
	"context"
	"errors"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/app"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/config"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/postgres"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/util"
)

const greenDeviceName = "green-smoke-check-device"

func composition_real() {
	logger := util.NewStdErrLogger()
	settingsProvider := config.NewConfFileManager(logger)
	ctx := context.Background()
	store, err := postgres.NewReadingStore(ctx, nil, logger)
	if err != nil {
		logger.Fatal(err)
		return
	}

	device, err := domain.NewDeviceName(greenDeviceName)
	if err != nil {
		logger.Fatalf("Error [%v] creating device with name %s", err, greenDeviceName)
	}
	firstReading, err := store.FindCurrentReading(ctx, device)
	if err != nil && !errors.Is(err, app.ErrReadingNotFound) {
		logger.Fatalf("Error [%v] finding reading for %s", err, device)
	}
	if firstReading != nil {
		logger.Fatalf("Reading for device %s already exists. Run \"DELETE FROM go_readings WHERE device_name='%s';\" in practice database.", device, greenDeviceName)
	}

	service, err := app.NewService(store, settingsProvider, nil)
	if err != nil {
		logger.Fatal(err)
	}
	err = composition(ctx, logger, settingsProvider, store, service)
	if err != nil {
		logger.Printf("Error [%v] checking composition.", err)
	}

	_, err = store.FindCurrentReading(ctx, device)
	if err != nil {
		logger.Fatalf("Error [%v] finding reading for %s", err, greenDeviceName)
	}
}

func composition(ctx context.Context, logger util.ErrorLogger, settingsProvider app.SettingsProvider, store app.ReadingStore, service *app.Service) error {
	t1, _ := domain.NewTimestamp(util.NowUTC())
	checkComposition(ctx, service, logger)
	t2, _ := domain.NewTimestamp(util.NowUTC())
	logger.Printf("Composition started at %s and ended at %s and took %v", t1, t2, t2.Value().Sub(t1.Value()))
	return nil
}

func checkComposition(ctx context.Context, service *app.Service, logger util.ErrorLogger) {
	device, err := domain.NewDeviceName(greenDeviceName)
	if err != nil {
		logger.Printf("[%v]", err)
		return
	}
	_, err = service.FindCurrentReading(ctx, device)
	if errors.Is(err, app.ErrReadingNotFound) {
		logger.Printf("Got [%v] as expected for unrecorded device", err)
	} else {
		logger.Printf("Unexpected error [%v] instead of ErrReadingNotFound", err)
	}
	temperature, err := domain.NewTemperature(42.5)
	if err != nil {
		logger.Printf("[%v]", err)
		return
	}
	submission, err := domain.NewReadingSubmission(device, temperature)
	if err != nil {
		logger.Printf("[%v]", err)
		return
	}
	reading, err := service.RecordReading(ctx, submission)
	if err != nil {
		logger.Printf("[%v]", err)
		return
	}
	logger.Printf("Recorded Reading %v", reading)
	health, err := service.GetDeviceHealth(ctx, device)
	if err != nil {
		logger.Printf("[%v]", err)
	}
	logger.Printf("Got device health %v", health)

	temperature, _ = domain.NewTemperature(105)
	submission, _ = domain.NewReadingSubmission(device, temperature)
	reading, err = service.RecordReading(ctx, submission)
	if err != nil {
		logger.Printf("[%v]", err)
		return
	}
	logger.Printf("Recorded Reading %v", reading)
	health, err = service.GetDeviceHealth(ctx, device)
	if err != nil {
		logger.Printf("[%v]", err)
	} else {
		logger.Printf("Got device health %v", health)
	}

	blueDevice, err := domain.NewDeviceName("blue-device")
	if err != nil {
		logger.Printf("[%v]", err)
		return
	}
	health, err = service.GetDeviceHealth(ctx, blueDevice)
	if err != nil {
		logger.Printf("[%v] getting device health for blueDevice", err)
	} else {
		logger.Printf("Got device health %v for unrecorded blueDevice", health)
	}
}
