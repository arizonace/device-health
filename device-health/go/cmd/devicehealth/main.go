package devicehealth

import (
	"context"
	"log"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/app"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/config"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/postgres"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/util"
)

func composition() {
	logger := util.NewStdErrLogger()
	var settingsProvider app.SettingsProvider
	settingsProvider = config.NewConfFileManager(logger)
	ctx := context.Background()
	store, err := postgres.NewReadingStore(ctx, nil, logger)
	if err != nil {
		logger.Fatal(err)
		return
	}
	service := app.NewService(store, settingsProvider, nil)

	t1, _ := domain.NewTimestamp(app.NowUTC())
	checkComposition(ctx, service, logger)
	t2, _ := domain.NewTimestamp(app.NowUTC())
	logger.Printf("Composition started at %s and ended at %s and took %v", t1, t2, t2.Value().Sub(t1.Value()))
}

func checkComposition(ctx context.Context, service *app.Service, logger *log.Logger) {
	device, err := domain.NewDeviceName("red-device")
	if err != nil {
		logger.Fatal(err)
		return
	}
	temperature, err := domain.NewTemperature(42.5)
	if err != nil {
		logger.Fatal(err)
		return
	}
	submission, err := domain.NewReadingSubmission(device, temperature)
	if err != nil {
		logger.Fatal(err)
		return
	}
	reading, err := service.RecordReading(ctx, submission)
	if err != nil {
		logger.Fatal(err)
		return
	}
	logger.Printf("Recorded Reading %v", reading)
	health, err := service.GetDeviceHealth(ctx, device)
	if err != nil {
		logger.Fatal(err)
	}
	logger.Printf("Got device health %v", health)

	reading, err = service.RecordReading(ctx, submission)
	if err != nil {
		logger.Fatal(err)
		return
	}
	logger.Printf("Recorded Reading %v", reading)
	health, err = service.GetDeviceHealth(ctx, device)
	if err != nil {
		logger.Fatal(err)
	}
	logger.Printf("Got device health %v", health)

	blueDevice, err := domain.NewDeviceName("blue-device")
	if err != nil {
		logger.Fatal(err)
		return
	}
	health, err = service.GetDeviceHealth(ctx, blueDevice)
	if err != nil {
		logger.Fatal(err)
	}
	logger.Printf("Got device health %v", health)
}
