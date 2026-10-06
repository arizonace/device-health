package postgres

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

const testEnvDbUrlVar = "DEVICE_HEALTH_TEST_DATABASE_URL"

func getPracticeTestDbConfig() (*pgxpool.Config, error) {
	connectionString, ok := os.LookupEnv(testEnvDbUrlVar)
	if !ok || connectionString == "" {
		return nil, ErrNoEnv
	}
	poolConfig, err := pgxpool.ParseConfig(connectionString)
	if err != nil {
		return nil, ErrInvalidEnv
	}
	if poolConfig.ConnConfig.Database != "practice_test" {
		return nil, ErrWrongDb
	}
	return poolConfig, nil
}

func getPracticeTestReadingStore(t *testing.T) *ReadingStore {
	poolConfig, err := getPracticeTestDbConfig()
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewReadingStore(poolConfig, context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func TestReadingStore_InsertReading(t *testing.T) {
	store := getPracticeTestReadingStore(t)
	defer store.Close()

	device, _ := domain.NewDeviceName("red-device")
	temperature, _ := domain.NewTemperature(42.5)
	submission, _ := domain.NewReadingSubmission(device, temperature)

	reading, err := store.InsertReading(context.Background(), submission)
	if len(store.internalErrors) > 0 {
		t.Errorf("store.InsertReading() internal errors = %v", store.internalErrors)
	}
	if err != nil {
		t.Fatal(err)
	}
	if reading.Device() != device {
		t.Errorf("store.InsertReading() deviceName = %v, want %v", reading.Device(), device)
	}
	if reading.Temperature() != temperature {
		t.Errorf("store.InsertReading() temperature = %v, want %v", reading.Temperature(), temperature)
	}
	t.Logf("store.InsertReading() reading = %v at time %v", reading, reading.Timestamp().Value().Format(time.RFC3339))
}
