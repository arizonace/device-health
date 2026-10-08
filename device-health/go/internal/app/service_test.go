package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
)

func TestService_RecordReading(t *testing.T) {
	settingsProvider := newAppTestSettingsProvider().withNormalSettings()
	store := newAppTestStore()
	service := NewService(store, settingsProvider, baseClock)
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
			reading, err := service.RecordReading(context.Background(), submission)
			if err != nil {
				t.Fatalf("Unexpected error [%v] recording reading", err)
			} else {
				if reading.Device().String() != device.String() {
					t.Error("Expected returned device to equal device")
				}
			}

			checkReading, err := store.FindCurrentReading(context.Background(), device)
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
	settingsProvider := newAppTestSettingsProvider().withError(ErrConfigurationUnavailable)
	store := newAppTestStore()
	service := NewService(store, settingsProvider, baseClock)
	device, _ := domain.NewDeviceName("red-device")

	preCallCount := store.callsToInsertReading
	temperature, _ := domain.NewTemperature(42.5)
	submission, _ := domain.NewReadingSubmission(device, temperature)
	_, err := service.RecordReading(context.Background(), submission)
	if !errors.Is(err, ErrConfigurationUnavailable) {
		t.Errorf("Expected ErrConfigurationUnavailable instead of [%v]", err)
	}
	if preCallCount != store.callsToInsertReading {
		t.Errorf("Unexpected change in store.callsToInsertReading from %v to %v with no config.", preCallCount, store.callsToInsertReading)
		preCallCount = store.callsToInsertReading
	}

	settingsProvider = settingsProvider.withNormalSettings()
	reading, err := service.RecordReading(context.Background(), domain.ReadingSubmission{})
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
	service := NewService(store, settingsProvider, baseClock)
	device, _ := domain.NewDeviceName("red-device")

	temperature, _ := domain.NewTemperature(42.5)
	submission, _ := domain.NewReadingSubmission(device, temperature)
	reading, err := service.RecordReading(context.Background(), submission)
	if err != nil {
		t.Fatalf("Unexpected error [%v] recording reading", err)
	}
	if reading.Device() != device || reading.Temperature() != temperature {
		t.Error("Expected stored reading to equal submission")
	}

	// insert a new temperature at the same timestamp
	temperature, _ = domain.NewTemperature(temperature.Value() + 1)
	submission, _ = domain.NewReadingSubmission(device, temperature)
	_, err = service.RecordReading(context.Background(), submission)
	if !errors.Is(err, ErrReadingTimestampConflict) {
		t.Errorf("Expected ErrReadingTimestampConflict instead of [%v]", err)
	}
}

func TestService_RecordReading_PreservesPersistenceErrorCategory(t *testing.T) {
	settingsProvider := newAppTestSettingsProvider().withNormalSettings()
	store := newAppTestStore()
	service := NewService(store, settingsProvider, baseClock)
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
			reading, err := service.RecordReading(context.Background(), submission)
			if !errors.Is(err, c.wantErr) {
				t.Errorf("Unexpected error [%v] when expecting [%v]", err, c.wantErr)
			}
			if (reading != domain.Reading{}) {
				t.Errorf("Unexpected reading [%v] instead of empty.", reading)
			}
		})
	}
}

func TestService_FindCurrentReading(t *testing.T) {
	settingsProvider := newAppTestSettingsProvider().withNormalSettings()
	store := newAppTestStore()
	service := NewService(store, settingsProvider, baseClock)

	device, _ := domain.NewDeviceName("red-device")
	temperature, _ := domain.NewTemperature(42.5)
	submission, _ := domain.NewReadingSubmission(device, temperature)

	// Check before we add a reading
	_, err := service.FindCurrentReading(context.Background(), device)
	if !errors.Is(err, ErrReadingNotFound) {
		t.Errorf("Unexpected error [%v] when expecting ErrReadingNotFound.", err)
	}

	insertedReading, err := store.InsertReading(context.Background(), submission)
	if err != nil {
		t.Fatalf("Unexpected error [%v] inserting test reading.", err)
	}

	reading, err := service.FindCurrentReading(context.Background(), device)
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
	service := NewService(store, settingsProvider, baseClock)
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
			reading, err := service.FindCurrentReading(context.Background(), device)
			if !errors.Is(err, c.wantErr) {
				t.Errorf("Unexpected error [%v] when expecting [%v]", err, c.wantErr)
			}
			if reading != nil {
				t.Errorf("Unexpected reading [%v] instead of nil", reading)
			}
		})
	}
}

func TestNewService_GetReadingRange(t *testing.T) {
	settingsProvider := newAppTestSettingsProvider().withNormalSettings()
	store := newAppTestStore()
	service := NewService(store, settingsProvider, baseClock)
	device, _ := domain.NewDeviceName("red-device")

	timeRange10Minutes, _ := domain.NewTimeRangeFromTimes(baseTime.Add(30*time.Minute), baseTime.Add(40*time.Minute))
	timeRangeInstant, _ := domain.NewTimeRangeFromTimes(baseTime.Add(30*time.Minute), baseTime.Add(30*time.Minute))
	timeRange10MinutesShifted30s, _ := domain.NewTimeRangeFromTimes(baseTime.Add(30*time.Minute).Add(30*time.Second), baseTime.Add(40*time.Minute).Add(30*time.Second))
	timeRangeInstantShifted30s, _ := domain.NewTimeRangeFromTimes(baseTime.Add(30*time.Minute).Add(30*time.Second), baseTime.Add(30*time.Minute).Add(30*time.Second))
	timeRangeZeroValued := domain.TimeRange{}
	timeRangeBeginningOfTimeTo10MinEnd, _ := domain.NewTimeRangeFromTimes(time.Time{}, baseTime.Add(40*time.Minute))

	// Check before we add any readings
	readings, err := service.GetReadingRange(context.Background(), device, timeRange10Minutes)
	if err != nil {
		t.Fatalf("Unexpected error [%v] getting empty reading range.", err)
	}

	// generate 40 readings, 1 per minute, starting from 20 minutes after baseTime to 60 minutes after baseTime.
	err = store.generateReadingsFromConstantTemperature(device, baseTime.Add(20*time.Minute), time.Minute, 42.5, 40)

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
			readings, err = service.GetReadingRange(context.Background(), device, c.timeRange)
			if err != nil {
				t.Fatalf("Unexpected error [%v] getting reading range.", err)
			}
			if len(readings) != c.wantCount {
				t.Errorf("Got %v readings, expected %v", len(readings), c.wantCount)
			}
		})
	}
}

func TestService_GetReadingRange_PreservesPersistenceErrorCategory(t *testing.T) {
	settingsProvider := newAppTestSettingsProvider().withNormalSettings()
	store := newAppTestStore()
	service := NewService(store, settingsProvider, baseClock)
	device, _ := domain.NewDeviceName("red-device")
	timeRange10Minutes, _ := domain.NewTimeRangeFromTimes(baseTime.Add(30*time.Minute), baseTime.Add(40*time.Minute))

	cases := []struct {
		name    string
		err     error
		wantErr error
	}{
		{"Reading Not Found", ErrReadingNotFound, ErrUnclassifiedDatabaseError}, // ErrReadingNotFound not expected from GetReadingRange
		{"Database Unavailable", ErrDatabaseUnavailable, ErrDatabaseUnavailable},
		{"Unclassified database error", errors.New("unexpected database error"), ErrUnclassifiedDatabaseError},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			store.testErr = c.err
			readings, err := service.GetReadingRange(context.Background(), device, timeRange10Minutes)
			if !errors.Is(err, c.wantErr) {
				t.Errorf("Unexpected error [%v] when expecting [%v]", err, c.wantErr)
			}
			if readings != nil {
				t.Errorf("Unexpected readings [%v] instead of nil", readings)
			}
		})
	}
}

func TestService_GetDeviceHealth(t *testing.T) {
	settingsProvider := newAppTestSettingsProvider().withNormalSettings()
	store := newAppTestStore()
	clock := settableClock{baseTime}
	service := NewService(store, settingsProvider, clock.Now)
	device, _ := domain.NewDeviceName("red-device")
	narrowSettings := normalSettingsValues.withTemperatures(0, 0).asSettings()

	cases := []struct {
		name          string
		settings      *domain.FunctionalSettings
		settingsError error
		storeError    error
		temperature   float64
		ageSeconds    int
		wantErr       error
		wantStatus    domain.HealthStatus
	}{
		{"Configuration Unavailable", nil, ErrConfigurationUnavailable, ErrDatabaseUnavailable, 0, 0, ErrConfigurationUnavailable, domain.UNKNOWN},
		{"Database Unavailable", &normalSettings, nil, ErrDatabaseUnavailable, 0, 0, ErrDatabaseUnavailable, domain.UNKNOWN},
		{"Unknown Device", &normalSettings, nil, ErrReadingNotFound, 0, 0, nil, domain.UNKNOWN},
		{"Healthy Device", &normalSettings, nil, nil, 42.5, 1, nil, domain.HEALTHY},
		{"Borderline Low", &normalSettings, nil, nil, 0, 1, nil, domain.HEALTHY},
		{"Borderline High", &normalSettings, nil, nil, 100, 1, nil, domain.HEALTHY},
		{"Temperature Too Low", &normalSettings, nil, nil, -1, 1, nil, domain.UNHEALTHY},
		{"Temperature Too High", &normalSettings, nil, nil, 101, 1, nil, domain.UNHEALTHY},
		{"Old Healthy Device", &normalSettings, nil, nil, 42.5, 301, nil, domain.OFFLINE},
		{"Old Borderline Low", &normalSettings, nil, nil, 0, 301, nil, domain.OFFLINE},
		{"Old Borderline High", &normalSettings, nil, nil, 100, 301, nil, domain.OFFLINE},
		{"Old Temperature Too Low", &normalSettings, nil, nil, -1, 301, nil, domain.OFFLINE},
		{"Old Temperature Too High", &normalSettings, nil, nil, 101, 301, nil, domain.OFFLINE},
		{"Borderline Old Healthy Device", &normalSettings, nil, nil, 42.5, 300, nil, domain.HEALTHY},
		{"Borderline Old Borderline Low", &normalSettings, nil, nil, 0, 300, nil, domain.HEALTHY},
		{"Borderline Old Borderline High", &normalSettings, nil, nil, 100, 300, nil, domain.HEALTHY},
		{"Borderline Old Temperature Too Low", &normalSettings, nil, nil, -1, 300, nil, domain.UNHEALTHY},
		{"Borderline Old Temperature Too High", &normalSettings, nil, nil, 101, 300, nil, domain.UNHEALTHY},
		{"Narrow Settings Healthy Device", &narrowSettings, nil, nil, 0, 1, nil, domain.HEALTHY},
		{"Narrow Settings Low Temp", &narrowSettings, nil, nil, -0.1, 1, nil, domain.UNHEALTHY},
		{"Narrow Settings High Temp", &narrowSettings, nil, nil, 0.1, 1, nil, domain.UNHEALTHY},
	}

	var reading domain.Reading
	var insertError error
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.settingsError != nil {
				settingsProvider.withError(c.settingsError).resetCallCounters()
			} else {
				settingsProvider.withSettings(*c.settings).resetCallCounters()
			}
			if c.storeError != nil {
				store.testErr = c.storeError
			} else {
				store.testErr = nil
				temperature, _ := domain.NewTemperature(c.temperature)
				submission, _ := domain.NewReadingSubmission(device, temperature)
				store._nextTime = baseTime.Add(time.Duration(-c.ageSeconds) * time.Second)
				store.clear()
				reading, insertError = store.InsertReading(context.Background(), submission)
				if insertError != nil {
					t.Fatalf("Unexpected error [%v] inserting reading into store", insertError)
				}
			}

			health, err := service.GetDeviceHealth(context.Background(), device)
			if !errors.Is(err, c.wantErr) {
				t.Errorf("Unexpected error [%v] when expecting [%v]", err, c.wantErr)
			} else {
				if health.Status() != c.wantStatus {
					t.Errorf("Unexpected health status %v instead of %v", health.Status(), c.wantStatus)
				}
				if health.Status() != domain.UNKNOWN && health.LastReading() == nil {
					t.Errorf("Missing lastReading when status is not unknown: %v", health)
				}
				if health.LastReading() != nil {
					if *health.LastReading() != reading {
						t.Errorf("Unexpected last reading: %v instead of %v", health.LastReading(), reading)
					}
				}
			}
			if settingsProvider.callsToSettings != 1 {
				t.Errorf("Expected 1 call to settings but got %v", settingsProvider.callsToSettings)
			}
		})
	}
}

func TestService_GetDeviceHealth_PreservesPersistenceErrorCategory(t *testing.T) {
	settingsProvider := newAppTestSettingsProvider().withNormalSettings()
	store := newAppTestStore()
	service := NewService(store, settingsProvider, baseClock)
	device, _ := domain.NewDeviceName("red-device")

	cases := []struct {
		name    string
		err     error
		wantErr error
	}{
		{"Reading Not Found", ErrReadingNotFound, nil}, // ErrReadingNotFound returns UNKNOWN (with no error) (tested elsewhere)
		{"Database Unavailable", ErrDatabaseUnavailable, ErrDatabaseUnavailable},
		{"Unclassified database error", errors.New("unexpected database error"), ErrUnclassifiedDatabaseError},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			store.testErr = c.err
			health, err := service.GetDeviceHealth(context.Background(), device)
			if !errors.Is(err, c.wantErr) {
				t.Errorf("Unexpected error [%v] when expecting [%v]", err, c.wantErr)
			}
			if (health != domain.DeviceHealth{}) {
				t.Errorf("Unexpected reading [%v] instead of empty", health)
			}
		})
	}
}

func TestService_CallsPassthroughContextAndGetSettingsOnce(t *testing.T) {
	settingsProvider := newAppTestSettingsProvider().withNormalSettings()
	store := newAppTestStore()
	service := NewService(store, settingsProvider, baseClock)
	device, _ := domain.NewDeviceName("red-device")
	ctx := context.Background()

	temperature, _ := domain.NewTemperature(42.5)
	submission, _ := domain.NewReadingSubmission(device, temperature)
	_, _ = service.RecordReading(ctx, submission)
	if ctx != store.lastCtx {
		t.Error("Expected last context passed to store to be the same as passed to service.RecordReading")
	}
	if settingsProvider.callsToSettings != 1 {
		t.Errorf("Expected service.RecordReading to call Settings 1 time but got %v", settingsProvider.callsToSettings)
	}

	store.lastCtx = nil
	settingsProvider.resetCallCounters()
	_, _ = service.FindCurrentReading(ctx, device)
	if ctx != store.lastCtx {
		t.Error("Expected last context passed to store to be the same as passed to service.FindCurrentReading")
	}
	if settingsProvider.callsToSettings != 1 {
		t.Errorf("Expected service.FindCurrentReading to call Settings 1 time but got %v", settingsProvider.callsToSettings)
	}

	timeRange, _ := domain.NewTimeRangeFromTimes(baseTime, baseTime)
	store.lastCtx = nil
	settingsProvider.resetCallCounters()
	_, _ = service.GetReadingRange(ctx, device, timeRange)
	if ctx != store.lastCtx {
		t.Error("Expected last context passed to store to be the same as passed to service.GetReadingRange")
	}
	if settingsProvider.callsToSettings != 1 {
		t.Errorf("Expected service.GetReadingRange to call Settings 1 time but got %v", settingsProvider.callsToSettings)
	}

	store.lastCtx = nil
	settingsProvider.resetCallCounters()
	_, _ = service.GetDeviceHealth(ctx, device)
	if ctx != store.lastCtx {
		t.Error("Expected last context passed to store to be the same as passed to service.GetDeviceHealth")
	}
	if settingsProvider.callsToSettings != 1 {
		t.Errorf("Expected service.GetDeviceHealth to call Settings 1 time but got %v", settingsProvider.callsToSettings)
	}
}

func TestService_ReturnsDatabaseUnavailable(t *testing.T) {
	settingsProvider := newAppTestSettingsProvider().withNormalSettings()
	service := NewService(nil, settingsProvider, baseClock)
	device, _ := domain.NewDeviceName("red-device")
	ctx := context.Background()

	temperature, _ := domain.NewTemperature(42.5)
	submission, _ := domain.NewReadingSubmission(device, temperature)
	_, err := service.RecordReading(ctx, submission)
	if !errors.Is(err, ErrDatabaseUnavailable) {
		t.Errorf("Expected ErrDatabaseUnavailable when calling RecordReading, not [%v]", err)
	}

	_, err = service.FindCurrentReading(ctx, device)
	if !errors.Is(err, ErrDatabaseUnavailable) {
		t.Errorf("Expected ErrDatabaseUnavailable when calling FindCurrentReading, not [%v]", err)
	}

	timeRange, _ := domain.NewTimeRangeFromTimes(baseTime, baseTime)
	_, err = service.GetReadingRange(ctx, device, timeRange)
	if !errors.Is(err, ErrDatabaseUnavailable) {
		t.Errorf("Expected ErrDatabaseUnavailable when calling GetReadingRange, not [%v]", err)
	}

	_, err = service.GetDeviceHealth(ctx, device)
	if !errors.Is(err, ErrDatabaseUnavailable) {
		t.Errorf("Expected ErrDatabaseUnavailable when calling GetDeviceHealth, not [%v]", err)
	}
}

func TestService_DefaultClock(t *testing.T) {
	settingsProvider := newAppTestSettingsProvider().withNormalSettings()
	store := newAppTestStore()
	service := NewService(store, settingsProvider, nil)
	if service.clock == nil {
		t.Error("Expected clock to be initialized")
	}
	nowBefore := time.Now().UTC()
	serviceNow := service.clock()
	nowAfter := time.Now().UTC()
	if serviceNow.Before(nowBefore) || serviceNow.After(nowAfter) {
		t.Errorf("Unexpected anachronism, these should be monotonically non-decreasing, %v, %v, %v", nowBefore, serviceNow, nowAfter)
	}
}
