//go:build integration

package postgres

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/app"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

const testEnvDbUrlVar = "DEVICE_HEALTH_TEST_DATABASE_URL"

var ErrWrongTestDb = errors.New("wrong database for integration tests")

var baseTime = time.Date(2026, time.September, 25, 12, 23, 34, 456_000_000, time.UTC)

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
		return nil, ErrWrongTestDb
	}
	return poolConfig, nil
}

func TestMain(m *testing.M) {
	config, err := getPracticeTestDbConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, "integration test database configuration is invalid")
		os.Exit(1)
	}

	ctx := context.Background()
	db := stdlib.OpenDB(*config.ConnConfig)

	if err := db.PingContext(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "cannot connect to integration test database")
		_ = db.Close()
		os.Exit(1)
	}

	for _, statement := range []string{
		"DROP TABLE IF EXISTS public.go_readings",
		"DROP TABLE IF EXISTS public.goose_db_version",
	} {
		if _, err := db.ExecContext(ctx, statement); err != nil {
			fmt.Fprintln(os.Stderr, "could not reset Go migration state")
			_ = db.Close()
			os.Exit(1)
		}
	}

	if err := goose.SetDialect("postgres"); err != nil {
		fmt.Fprintln(os.Stderr, "could not configure Goose")
		_ = db.Close()
		os.Exit(1)
	}

	migrationDirectory := filepath.Join("..", "..", "migrations")
	if err := goose.UpContext(ctx, db, migrationDirectory); err != nil {
		fmt.Fprintln(os.Stderr, "could not apply Go migrations")
		_ = db.Close()
		os.Exit(1)
	}

	exitCode := m.Run()
	_ = db.Close()
	os.Exit(exitCode)
}

func getPracticeTestReadingStore(t *testing.T) *ReadingStore {
	t.Helper()

	poolConfig, err := getPracticeTestDbConfig()
	if err != nil {
		t.Fatal(err)
	}
	store, err := NewReadingStore(poolConfig, context.Background(), log.New(os.Stderr, "", log.LstdFlags))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		store.Close()
	})

	deleteAllFromGoReadings(t, store)
	return store
}

func deleteAllFromGoReadings(t *testing.T, store *ReadingStore) error {
	t.Helper()
	sql := "DELETE FROM go_readings"
	_, err := store.pool.Exec(context.Background(), sql)
	if err != nil {
		t.Fatal(err)
		return err
	}
	return nil
}

func insertTimestampedReading(
	t *testing.T,
	store *ReadingStore,
	deviceName domain.DeviceName,
	timestamp time.Time,
	temperature float64) error {

	t.Helper()
	deviceNameString := deviceName.String()
	sql := "INSERT INTO go_readings (device_name, value, timestamp) VALUES ($1, $2, $3)"
	_, err := store.pool.Exec(context.Background(), sql, deviceNameString, temperature, timestamp)
	if err != nil {
		t.Fatal(err)
		return err
	}
	return nil
}

func insertTimestampedReadingsFromConstantTemperature(
	t *testing.T,
	store *ReadingStore,
	deviceName domain.DeviceName,
	startTime time.Time,
	interval time.Duration,
	temperature float64,
	count int) error {
	t.Helper()
	deviceNameString := deviceName.String()
	startTime = startTime.UTC()
	var err error

	sql := "INSERT INTO go_readings (device_name, value, timestamp) VALUES ($1, $2, $3)"
	for i := range count {
		_, err = store.pool.Exec(context.Background(), sql, deviceNameString, temperature, startTime.Add(time.Duration(i)*interval))
		if err != nil {
			t.Fatal(err)
			return err
		}
	}
	return nil
}

func TestReadingStore_InsertReading(t *testing.T) {
	store := getPracticeTestReadingStore(t)

	device, _ := domain.NewDeviceName("red-device")
	temperature, _ := domain.NewTemperature(42.5)
	submission, _ := domain.NewReadingSubmission(device, temperature)

	reading, err := store.InsertReading(context.Background(), submission)
	if err != nil {
		t.Fatal(err)
	}
	if reading.ID() < 1_000_000 {
		t.Errorf("Reading ID %v is too low", reading.ID())
	}
	if reading.Timestamp().Value().Truncate(time.Millisecond) != reading.Timestamp().Value() {
		t.Errorf("Reading timestamp %s not truncated to milliseconds", reading.Timestamp().String())
	}
	if reading.Timestamp().Value().Location() != time.UTC {
		t.Errorf("Reading timestamp location %s not UTC", reading.Timestamp().Value().Location())
	}
	if reading.Device() != device {
		t.Errorf("store.InsertReading() deviceName = %v, want %v", reading.Device(), device)
	}
	if reading.Temperature() != temperature {
		t.Errorf("store.InsertReading() temperature = %v, want %v", reading.Temperature(), temperature)
	}
	t.Logf("store.InsertReading() reading = %v at time %v", reading, reading.Timestamp().Value().Format(time.RFC3339))
}

func TestReadingStore_FindCurrentReading(t *testing.T) {
	store := getPracticeTestReadingStore(t)
	device, _ := domain.NewDeviceName("blue-device")
	_, err := store.FindCurrentReading(context.Background(), device)
	if !errors.Is(err, app.ErrReadingNotFound) {
		t.Errorf("Did not get expected error ReadingNotFound but [%v]", err)
	}

	device, _ = domain.NewDeviceName("red-device")
	_ = insertTimestampedReading(t, store, device, baseTime, 42.5)

	reading, err := store.FindCurrentReading(context.Background(), device)
	if err != nil {
		t.Errorf("Unexpected error [%v]", err)
	} else if reading.Device() != device {
		t.Errorf("FindCurrentReading() Got unexpected device %v, want %v", reading.Device(), device)
	}
}

func TestReadingStore_GetReadingRange(t *testing.T) {
	store := getPracticeTestReadingStore(t)
	device, _ := domain.NewDeviceName("red-device")
	insertTimestampedReadingsFromConstantTemperature(t, store, device, baseTime.Add(20*time.Minute), time.Minute, 42.5, 40)

	timeRange10Minutes, _ := domain.NewTimeRangeFromTimes(baseTime.Add(30*time.Minute), baseTime.Add(40*time.Minute))
	timeRangeInstant, _ := domain.NewTimeRangeFromTimes(baseTime.Add(30*time.Minute), baseTime.Add(30*time.Minute))
	timeRange10MinutesShifted30s, _ := domain.NewTimeRangeFromTimes(baseTime.Add(30*time.Minute).Add(30*time.Second), baseTime.Add(40*time.Minute).Add(30*time.Second))
	timeRangeInstantShifted30s, _ := domain.NewTimeRangeFromTimes(baseTime.Add(30*time.Minute).Add(30*time.Second), baseTime.Add(30*time.Minute).Add(30*time.Second))
	timeRangeZeroValued := domain.TimeRange{}
	timeRangeBeginningOfTimeTo10MinEnd, _ := domain.NewTimeRangeFromTimes(time.Time{}, baseTime.Add(40*time.Minute))

	cases := []struct {
		name      string
		timeRange domain.TimeRange
		wantCount int
	}{
		{"10 minutes", timeRange10Minutes, 11}, // inclusive of the endpoints
		{"10 minutes shifted", timeRange10MinutesShifted30s, 10},
		{"Instant on the minute", timeRangeInstant, 1}, // inclusive of the sole endpoint
		{"Instant between minutes", timeRangeInstantShifted30s, 0},
		{"Zero valued", timeRangeZeroValued, 0},
		{"Beginning of time to 10 minute end", timeRangeBeginningOfTimeTo10MinEnd, 21},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			readings, err := store.GetReadingRange(context.Background(), device, c.timeRange)
			if err != nil {
				t.Fatalf("Unexpected error [%v] getting reading range.", err)
			}
			if len(readings) != c.wantCount {
				t.Errorf("Got %v readings, expected %v", len(readings), c.wantCount)
			}
		})
	}
}

func TestReadingStoreDatabase_UniqueConstraint(t *testing.T) {
	store := getPracticeTestReadingStore(t)

	sql := "INSERT INTO go_readings (device_name, value) VALUES ($1, $2), ($3, $4)"
	_, err := store.pool.Exec(context.Background(), sql, "red-device", 42.4, "red-device", 42.6)
	if err == nil {
		t.Error("Did not get expected error for unique constraint violation.")
	} else {
		classifiedError := store.logAndClassifyError(err, "testing")
		if !errors.Is(classifiedError, app.ErrReadingTimestampConflict) {
			t.Errorf("Unexpected error classification [%v], expected [%v]", classifiedError, app.ErrReadingTimestampConflict)

			// Verify if the error was misclassified or a different error.
			if !(strings.Contains(err.Error(), "unique constraint") && strings.Contains(err.Error(), "uq_go_readings_device_name_timestamp")) {
				t.Errorf("Unexpected error [%v] instead of unique constraint violation.", err)
			}
		}
	}
}

func TestReadingStoreDatabase_ClosedPool(t *testing.T) {
	store := getPracticeTestReadingStore(t)
	store.Close()
	device, _ := domain.NewDeviceName("red-device")
	_, err := store.FindCurrentReading(context.Background(), device)
	if !errors.Is(err, app.ErrDatabaseUnavailable) {
		t.Errorf("Unexpected error [%v] instead of app.ErrDatabaseUnavailable", err)
	}

	// Call close and find again.
	store.Close()
	_, err = store.FindCurrentReading(context.Background(), device)
	if !errors.Is(err, app.ErrDatabaseUnavailable) {
		t.Errorf("Unexpected error [%v] instead of app.ErrDatabaseUnavailable on second call", err)
	}
}

func TestReadingStoreDatabase_BadDatabase(t *testing.T) {
	poolConfig, err := getPracticeTestDbConfig()
	if err != nil {
		t.Fatal(err)
	}

	poolConfig.ConnConfig.Database = "bad-database"
	store, err := NewReadingStore(poolConfig, context.Background(), log.New(os.Stderr, "", log.LstdFlags))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		store.Close()
	})

	pingErr := store.Ping(context.Background())
	if !errors.Is(pingErr, app.ErrDatabaseUnavailable) {
		t.Errorf("Unexpected error [%v] instead of app.ErrDatabaseUnavailable", err)
	}
}
