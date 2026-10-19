package main

import (
	"context"
	"strings"
	"testing"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/app"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/testutil"
)

func TestComposition(t *testing.T) {
	logger := testutil.NewCaptureLogger()
	settingsProvider := testutil.NewAppTestSettingsProvider().WithNormalSettings()
	ctx := context.Background()
	store := testutil.NewAppTestStore()
	clock := testutil.BaseClock
	service, err := app.NewService(store, settingsProvider, clock)
	if err != nil {
		t.Fatal(err)
	}
	testutil.SetAppErrors(app.ErrConfigurationUnavailable, app.ErrReadingNotFound, app.ErrReadingTimestampConflict, app.ErrDatabaseUnavailable, app.ErrUnclassifiedDatabaseError, app.ErrServiceInternalError)

	if len(store.DeviceReadings) != 0 {
		t.Fatal("expected 0 device-readings, got", len(store.DeviceReadings))
	}
	if len(logger.Messages()) != 0 {
		t.Fatal("expected 0 logger messages, got", len(logger.Messages()))
	}

	err = composition(ctx, logger, settingsProvider, store, service)
	if err != nil {
		t.Errorf("Error [%v] checking composition.", err)
	}

	if len(store.DeviceReadings) == 0 {
		t.Errorf("expected at least one device-reading, got %d", len(store.DeviceReadings))
	}
	t.Log("\n", strings.Join(logger.Messages(), "\n"))
	if len(logger.Messages()) == 0 {
		t.Errorf("expected logger messages, got %d, %v", len(logger.Messages()), logger.Messages())
	}
	if logger.FindInLog("error") || logger.FindInLog("Error") {
		t.Error("error found in log")
	}
}
