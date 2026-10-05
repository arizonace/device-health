package app

import (
	"errors"
	"testing"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
)

func TestService_RecordReading(t *testing.T) {
	settingsProvider := newAppTestSettingsProvider().withNormalSettings()
	store := newAppTestStore()
	service := NewService(baseClock, settingsProvider, store)
	device, _ := domain.NewDeviceName("red-device")

	cases := []struct {
		name        string
		temperature float64
	}{
		{"Below", normalSettings.MinimumTemperature().Value() - 1},
		{"Minimum", normalSettings.MinimumTemperature().Value()},
		{"Middling", (normalSettings.MinimumTemperature().Value() + normalSettings.MaximumTemperature().Value()) / 2.0},
		{"Maximum", normalSettings.MaximumTemperature().Value()},
		{"Above", normalSettings.MaximumTemperature().Value() + 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			temperature, _ := domain.NewTemperature(c.temperature)
			submission, _ := domain.NewReadingSubmission(device, temperature)
			reading, err := service.RecordReading(submission)
			if err != nil {
				t.Fatalf("Unexpected error [%v] recording reading", err)
			} else {
				if reading.Device().String() != device.String() {
					t.Error("Expected returned device to equal device")
				}
			}

			checkReading, err := store.FindCurrentReading(device)
			if err != nil {
				t.Fatalf("Store cannot find reading we just stored. [%v]", err)
			}
			if checkReading.Device().String() != device.String() {
				t.Error("Expected store device to equal device")
			}
			if checkReading.Temperature() != temperature {
				t.Errorf("Expected store reading temperature %v to equal recorded temperature %v", checkReading.Temperature(), temperature)
			}
		})
	}
}

func TestService_RecordReading_DoesNothingForNoConfigurationOrInvalidArgument(t *testing.T) {
	settingsProvider := newAppTestSettingsProvider().withResponse(nil, ErrConfigurationUnavailable)
	store := newAppTestStore()
	service := NewService(baseClock, settingsProvider, store)
	device, _ := domain.NewDeviceName("red-device")

	preCallCount := store.callsToInsertReading
	temperature, _ := domain.NewTemperature(42.5)
	submission, _ := domain.NewReadingSubmission(device, temperature)
	_, err := service.RecordReading(submission)
	if !errors.Is(err, ErrConfigurationUnavailable) {
		t.Errorf("Expected ErrConfigurationUnavailable instead of [%v]", err)
	}
	if preCallCount != store.callsToInsertReading {
		t.Errorf("Unexpected change in store.callsToInsertReading from %v to %v with no config.", preCallCount, store.callsToInsertReading)
		preCallCount = store.callsToInsertReading
	}

	settingsProvider = settingsProvider.withNormalSettings()
	reading, err := service.RecordReading(domain.ReadingSubmission{})
	if err == nil {
		t.Errorf("Did not get expected error when storing default submission but got reading [%v]", reading)
	}
	if preCallCount != store.callsToInsertReading {
		t.Errorf("Unexpected change in store.callsToInsertReading from %v to %v with bad submission.", preCallCount, store.callsToInsertReading)
	}
}

func TestService_RecordReading_ReturnsConflictForSameTimestamp(t *testing.T) {
	settingsProvider := newAppTestSettingsProvider().withNormalSettings()
	store := newAppTestStore()
	store.insertInterval = 0 // don't advance the test clock on insert.
	service := NewService(baseClock, settingsProvider, store)
	device, _ := domain.NewDeviceName("red-device")

	temperature, _ := domain.NewTemperature(42.5)
	submission, _ := domain.NewReadingSubmission(device, temperature)
	reading, err := service.RecordReading(submission)
	if err != nil {
		t.Fatalf("Unexpected error [%v] recording reading", err)
	}
	if reading.Device() != device || reading.Temperature() != temperature {
		t.Error("Expected stored reading to equal submission")
	}

	// insert a new temperature at the same timestamp
	temperature, _ = domain.NewTemperature(temperature.Value() + 1)
	submission, _ = domain.NewReadingSubmission(device, temperature)
	_, err = service.RecordReading(submission)
	if !errors.Is(err, ErrReadingTimestampConflict) {
		t.Errorf("Expected ErrReadingTimestampConflict instead of [%v]", err)
	}
}

func TestService_RecordReading_PreservesPersistenceErrorCategory(t *testing.T) {
	settingsProvider := newAppTestSettingsProvider().withNormalSettings()
	store := newAppTestStore()
	store.insertInterval = 0 // don't advance the test clock on insert.
	service := NewService(baseClock, settingsProvider, store)
	device, _ := domain.NewDeviceName("red-device")
	temperature, _ := domain.NewTemperature(42.5)
	submission, _ := domain.NewReadingSubmission(device, temperature)

	cases := []struct {
		name    string
		err     error
		wantErr error
	}{
		{"Timestamp Conflict", ErrReadingTimestampConflict, ErrReadingTimestampConflict},
		{"Database Unavailable", ErrDatabaseUnavailable, ErrDatabaseUnavailable},
		{"Unclassified database error", errors.New("unexpected database error"), ErrUnclassifiedDatabaseError},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			store.testErr = c.err
			_, err := service.RecordReading(submission)
			if !errors.Is(err, c.wantErr) {
				t.Errorf("Unexpected error [%v] when expecting [%v]", err, c.wantErr)
			}
		})
	}
}

func TestService_FindCurrentReading(t *testing.T) {
	settingsProvider := newAppTestSettingsProvider().withNormalSettings()
	store := newAppTestStore()
	service := NewService(baseClock, settingsProvider, store)

	device, _ := domain.NewDeviceName("red-device")
	temperature, _ := domain.NewTemperature(42.5)
	submission, _ := domain.NewReadingSubmission(device, temperature)

	// Check before we add a reading
	_, err := service.FindCurrentReading(device)
	if !errors.Is(err, ErrReadingNotFound) {
		t.Errorf("Unexpected error [%v] when expecting ErrReadingNotFound.", err)
	}

	insertedReading, err := store.InsertReading(submission)
	if err != nil {
		t.Fatalf("Unexpected error [%v] inserting test reading.", err)
	}

	reading, err := service.FindCurrentReading(device)
	if err != nil {
		t.Fatalf("Unexpected error [%v] getting current reading.", err)
	}

	if insertedReading != *reading {
		t.Errorf("Got unexpected reading [%v] instead of [%v].", reading, insertedReading)
	}
}

func TestService_FindCurrentReading_PreservesPersistenceErrorCategory(t *testing.T) {
	settingsProvider := newAppTestSettingsProvider().withNormalSettings()
	store := newAppTestStore()
	store.insertInterval = 0 // don't advance the test clock on insert.
	service := NewService(baseClock, settingsProvider, store)
	device, _ := domain.NewDeviceName("red-device")

	cases := []struct {
		name    string
		err     error
		wantErr error
	}{
		{"Reading Not Found", ErrReadingNotFound, ErrReadingNotFound},
		{"Database Unavailable", ErrDatabaseUnavailable, ErrDatabaseUnavailable},
		{"Unclassified database error", errors.New("unexpected database error"), ErrUnclassifiedDatabaseError},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			store.testErr = c.err
			_, err := service.FindCurrentReading(device)
			if !errors.Is(err, c.wantErr) {
				t.Errorf("Unexpected error [%v] when expecting [%v]", err, c.wantErr)
			}
		})
	}
}

func TestNewService_GetReadingRange(t *testing.T) {
	settingsProvider := newAppTestSettingsProvider().withNormalSettings()
	store := newAppTestStore()
	service := NewService(baseClock, settingsProvider, store)
	device, _ := domain.NewDeviceName("red-device")

	timeRange10Minutes, _ := domain.NewTimeRangeFromTimes(baseTime.Add(30*time.Minute), baseTime.Add(40*time.Minute))
	timeRangeInstant, _ := domain.NewTimeRangeFromTimes(baseTime.Add(30*time.Minute), baseTime.Add(30*time.Minute))
	timeRange10MinutesShifted30s, _ := domain.NewTimeRangeFromTimes(baseTime.Add(30*time.Minute).Add(30*time.Second), baseTime.Add(40*time.Minute).Add(30*time.Second))
	timeRangeInstantShifted30s, _ := domain.NewTimeRangeFromTimes(baseTime.Add(30*time.Minute).Add(30*time.Second), baseTime.Add(30*time.Minute).Add(30*time.Second))

	// Check before we add any readings
	readings, err := service.GetReadingRange(device, timeRange10Minutes)
	if err != nil {
		t.Fatalf("Unexpected error [%v] getting empty reading range.", err)
	}

	// generate 40 readings, 1 per minute, starting from 20 minutes after baseTime to 60 minutes after baseTime.
	err = store.generateReadingsFromConstantTemperature(device, baseTime.Add(20*time.Minute), time.Minute, 42.5, 40)
	//temps := []float64{30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60}
	//err = store.generateReadingsFromTemperatureSequence(device, baseTime.Add(20*time.Minute), time.Minute, temps)

	cases := []struct {
		name      string
		timeRange domain.TimeRange
		wantCount int
	}{
		{"10 minutes", timeRange10Minutes, 11}, // inclusive of the endpoints
		{"10 minutes shifted", timeRange10MinutesShifted30s, 10},
		{"Instant on the minute", timeRangeInstant, 1}, // inclusive of the sole endpoint
		{"Instant between minutes", timeRangeInstantShifted30s, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			readings, err = service.GetReadingRange(device, c.timeRange)
			if err != nil {
				t.Fatalf("Unexpected error [%v] getting reading range.", err)
			}
			if len(readings) != c.wantCount {
				t.Errorf("Got %v readings, expected %v", len(readings), c.wantCount)
			}
		})
	}
}
