package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/arizonace/software-engineering-practice/device-health/go/internal/config"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/domain"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/testutil"
	"github.com/arizonace/software-engineering-practice/device-health/go/internal/util"
)

func TestService_RecordReading(t *testing.T) {
	settingsProvider := testutil.NewAppTestSettingsProvider().WithNormalSettings()
	store := testutil.NewAppTestStore()
	service, err := NewService(store, settingsProvider, testutil.BaseClock)
	if err != nil {
		t.Fatal(err)
	}
	device, _ := domain.NewDeviceName("red-device")

	cases := []struct {
		name        string
		temperature float64
	}{
		{"Below", testutil.NormalSettings.MinimumTemperature().Value() - 1},
		{"Minimum", testutil.NormalSettings.MinimumTemperature().Value()},
		{"Middling", (testutil.NormalSettings.MinimumTemperature().Value() + testutil.NormalSettings.MaximumTemperature().Value()) / 2.0},
		{"Maximum", testutil.NormalSettings.MaximumTemperature().Value()},
		{"Above", testutil.NormalSettings.MaximumTemperature().Value() + 1},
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
	settingsProvider := testutil.NewAppTestSettingsProvider().WithError(ErrConfigurationUnavailable)
	store := testutil.NewAppTestStore()
	service, err := NewService(store, settingsProvider, testutil.BaseClock)
	if err != nil {
		t.Fatal(err)
	}
	device, _ := domain.NewDeviceName("red-device")

	preCallCount := store.CallsToInsertReading
	temperature, _ := domain.NewTemperature(42.5)
	submission, _ := domain.NewReadingSubmission(device, temperature)
	_, err = service.RecordReading(context.Background(), submission)
	if !errors.Is(err, ErrConfigurationUnavailable) {
		t.Errorf("Expected ErrConfigurationUnavailable instead of [%v]", err)
	}
	if preCallCount != store.CallsToInsertReading {
		t.Errorf("Unexpected change in store.callsToInsertReading from %v to %v with no config.", preCallCount, store.CallsToInsertReading)
		preCallCount = store.CallsToInsertReading
	}

	settingsProvider = settingsProvider.WithNormalSettings()
	reading, err := service.RecordReading(context.Background(), domain.ReadingSubmission{})
	if err == nil {
		t.Errorf("Did not get expected error when storing default submission but got reading [%v]", reading)
	}
	if preCallCount != store.CallsToInsertReading {
		t.Errorf("Unexpected change in store.callsToInsertReading from %v to %v with bad submission.", preCallCount, store.CallsToInsertReading)
	}
}

func TestService_RecordReading_ReturnsConflictForSameTimestamp(t *testing.T) {
	testutil.SetAppErrors(ErrConfigurationUnavailable, ErrReadingNotFound, ErrReadingTimestampConflict, ErrDatabaseUnavailable, ErrUnclassifiedDatabaseError, ErrServiceInternalError)
	settingsProvider := testutil.NewAppTestSettingsProvider().WithNormalSettings()
	store := testutil.NewAppTestStore()
	store.InsertInterval = 0 // don't advance the test clock on insert.
	service, err := NewService(store, settingsProvider, testutil.BaseClock)
	if err != nil {
		t.Fatal(err)
	}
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
		t.Errorf("Unexpected error [%v] when expecting ErrReadingTimestampConflict.", err)
	}
}

func TestService_RecordReading_PreservesPersistenceErrorCategory(t *testing.T) {
	settingsProvider := testutil.NewAppTestSettingsProvider().WithNormalSettings()
	store := testutil.NewAppTestStore()
	service, err := NewService(store, settingsProvider, testutil.BaseClock)
	if err != nil {
		t.Fatal(err)
	}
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
			store.TestErr = c.err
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
	testutil.SetAppErrors(ErrConfigurationUnavailable, ErrReadingNotFound, ErrReadingTimestampConflict, ErrDatabaseUnavailable, ErrUnclassifiedDatabaseError, ErrServiceInternalError)
	settingsProvider := testutil.NewAppTestSettingsProvider().WithNormalSettings()
	store := testutil.NewAppTestStore()
	service, err := NewService(store, settingsProvider, testutil.BaseClock)
	if err != nil {
		t.Fatal(err)
	}

	device, _ := domain.NewDeviceName("red-device")
	temperature, _ := domain.NewTemperature(42.5)
	submission, _ := domain.NewReadingSubmission(device, temperature)

	// Check before we add a reading
	_, err = service.FindCurrentReading(context.Background(), device)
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
	settingsProvider := testutil.NewAppTestSettingsProvider().WithNormalSettings()
	store := testutil.NewAppTestStore()
	service, err := NewService(store, settingsProvider, testutil.BaseClock)
	if err != nil {
		t.Fatal(err)
	}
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
			store.TestErr = c.err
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
	settingsProvider := testutil.NewAppTestSettingsProvider().WithNormalSettings()
	store := testutil.NewAppTestStore()
	service, err := NewService(store, settingsProvider, testutil.BaseClock)
	if err != nil {
		t.Fatal(err)
	}
	device, _ := domain.NewDeviceName("red-device")

	timeRange10Minutes, _ := domain.NewTimeRangeFromTimes(testutil.BaseTime.Add(30*time.Minute), testutil.BaseTime.Add(40*time.Minute))
	timeRangeInstant, _ := domain.NewTimeRangeFromTimes(testutil.BaseTime.Add(30*time.Minute), testutil.BaseTime.Add(30*time.Minute))
	timeRange10MinutesShifted30s, _ := domain.NewTimeRangeFromTimes(testutil.BaseTime.Add(30*time.Minute).Add(30*time.Second), testutil.BaseTime.Add(40*time.Minute).Add(30*time.Second))
	timeRangeInstantShifted30s, _ := domain.NewTimeRangeFromTimes(testutil.BaseTime.Add(30*time.Minute).Add(30*time.Second), testutil.BaseTime.Add(30*time.Minute).Add(30*time.Second))
	timeRangeZeroValued := domain.TimeRange{}
	timeRangeBeginningOfTimeTo10MinEnd, _ := domain.NewTimeRangeFromTimes(time.Time{}, testutil.BaseTime.Add(40*time.Minute))

	// Check before we add any readings
	readings, err := service.GetReadingRange(context.Background(), device, timeRange10Minutes)
	if err != nil {
		t.Fatalf("Unexpected error [%v] getting empty reading range.", err)
	}

	// generate 40 readings, 1 per minute, starting from 20 minutes after testutil.BaseTime to 60 minutes after testutil.BaseTime.
	err = store.GenerateReadingsFromConstantTemperature(device, testutil.BaseTime.Add(20*time.Minute), time.Minute, 42.5, 40)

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
	settingsProvider := testutil.NewAppTestSettingsProvider().WithNormalSettings()
	store := testutil.NewAppTestStore()
	service, err := NewService(store, settingsProvider, testutil.BaseClock)
	if err != nil {
		t.Fatal(err)
	}
	device, _ := domain.NewDeviceName("red-device")
	timeRange10Minutes, _ := domain.NewTimeRangeFromTimes(testutil.BaseTime.Add(30*time.Minute), testutil.BaseTime.Add(40*time.Minute))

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
			store.TestErr = c.err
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
	settingsProvider := testutil.NewAppTestSettingsProvider().WithNormalSettings()
	store := testutil.NewAppTestStore()
	clock := testutil.NewSettableClock()
	service, err := NewService(store, settingsProvider, clock.Now)
	if err != nil {
		t.Fatal(err)
	}
	device, _ := domain.NewDeviceName("red-device")
	narrowSettings := testutil.NormalSettingsValues.WithTemperatures(0, 0).AsSettings()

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
		{"No Config", nil, config.ErrNoConfig, ErrDatabaseUnavailable, 0, 0, ErrConfigurationUnavailable, domain.UNKNOWN},
		{"Invalid Config Line", nil, config.ErrInvalidConfigLine, ErrDatabaseUnavailable, 0, 0, ErrConfigurationUnavailable, domain.UNKNOWN},
		{"Database Unavailable from Config", nil, ErrDatabaseUnavailable, ErrDatabaseUnavailable, 0, 0, ErrConfigurationUnavailable, domain.UNKNOWN},
		{"Configuration Unavailable", nil, ErrConfigurationUnavailable, ErrDatabaseUnavailable, 0, 0, ErrConfigurationUnavailable, domain.UNKNOWN},
		{"Database Unavailable", &testutil.NormalSettings, nil, ErrDatabaseUnavailable, 0, 0, ErrDatabaseUnavailable, domain.UNKNOWN},
		{"Unknown Device", &testutil.NormalSettings, nil, ErrReadingNotFound, 0, 0, nil, domain.UNKNOWN},
		{"Healthy Device", &testutil.NormalSettings, nil, nil, 42.5, 1, nil, domain.HEALTHY},
		{"Borderline Low", &testutil.NormalSettings, nil, nil, 0, 1, nil, domain.HEALTHY},
		{"Borderline High", &testutil.NormalSettings, nil, nil, 100, 1, nil, domain.HEALTHY},
		{"Temperature Too Low", &testutil.NormalSettings, nil, nil, -1, 1, nil, domain.UNHEALTHY},
		{"Temperature Too High", &testutil.NormalSettings, nil, nil, 101, 1, nil, domain.UNHEALTHY},
		{"Old Healthy Device", &testutil.NormalSettings, nil, nil, 42.5, 301, nil, domain.OFFLINE},
		{"Old Borderline Low", &testutil.NormalSettings, nil, nil, 0, 301, nil, domain.OFFLINE},
		{"Old Borderline High", &testutil.NormalSettings, nil, nil, 100, 301, nil, domain.OFFLINE},
		{"Old Temperature Too Low", &testutil.NormalSettings, nil, nil, -1, 301, nil, domain.OFFLINE},
		{"Old Temperature Too High", &testutil.NormalSettings, nil, nil, 101, 301, nil, domain.OFFLINE},
		{"Borderline Old Healthy Device", &testutil.NormalSettings, nil, nil, 42.5, 300, nil, domain.HEALTHY},
		{"Borderline Old Borderline Low", &testutil.NormalSettings, nil, nil, 0, 300, nil, domain.HEALTHY},
		{"Borderline Old Borderline High", &testutil.NormalSettings, nil, nil, 100, 300, nil, domain.HEALTHY},
		{"Borderline Old Temperature Too Low", &testutil.NormalSettings, nil, nil, -1, 300, nil, domain.UNHEALTHY},
		{"Borderline Old Temperature Too High", &testutil.NormalSettings, nil, nil, 101, 300, nil, domain.UNHEALTHY},
		{"Narrow Settings Healthy Device", &narrowSettings, nil, nil, 0, 1, nil, domain.HEALTHY},
		{"Narrow Settings Low Temp", &narrowSettings, nil, nil, -0.1, 1, nil, domain.UNHEALTHY},
		{"Narrow Settings High Temp", &narrowSettings, nil, nil, 0.1, 1, nil, domain.UNHEALTHY},
	}

	var reading domain.Reading
	var insertError error
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.settingsError != nil {
				settingsProvider.WithError(c.settingsError).ResetCallCounters()
			} else {
				settingsProvider.WithSettings(*c.settings).ResetCallCounters()
			}
			if c.storeError != nil {
				store.TestErr = c.storeError
			} else {
				store.TestErr = nil
				temperature, _ := domain.NewTemperature(c.temperature)
				submission, _ := domain.NewReadingSubmission(device, temperature)
				store.Set_Private_NextTime(testutil.BaseTime.Add(time.Duration(-c.ageSeconds) * time.Second))
				store.Clear()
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
			if settingsProvider.CallsToSettings != 1 {
				t.Errorf("Expected 1 call to settings but got %v", settingsProvider.CallsToSettings)
			}
		})
	}
}

func TestService_Ping_WithSettingsErrors(t *testing.T) {
	settingsProvider := testutil.NewAppTestSettingsProvider().WithNormalSettings()
	store := testutil.NewAppTestStore()
	service, err := NewService(store, settingsProvider, testutil.BaseClock)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name    string
		err     error
		wantErr error
	}{
		{"OK", nil, nil},
		{"ConfigurationUnavailable", ErrConfigurationUnavailable, nil},
		{"No Config", config.ErrNoConfig, nil},
		{"Invalid Config Line", config.ErrInvalidConfigLine, nil},
		{"DatabaseUnavailable from config", ErrDatabaseUnavailable, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			settingsProvider.WithError(c.err)
			err := service.Ping(context.Background())
			if !errors.Is(err, c.wantErr) {
				t.Errorf("Unexpected error [%v] when expecting [%v]", err, c.wantErr)
			}
		})
	}
}

func TestService_Ping_WithStoreErrors(t *testing.T) {
	settingsProvider := testutil.NewAppTestSettingsProvider().WithNormalSettings()
	store := testutil.NewAppTestStore()
	service, err := NewService(store, settingsProvider, testutil.BaseClock)
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name    string
		err     error
		wantErr error
	}{
		{"OK", nil, nil},
		{"DatabaseUnavailable", ErrDatabaseUnavailable, ErrDatabaseUnavailable},
		{"UnclassifiedDatabaseError", ErrUnclassifiedDatabaseError, ErrDatabaseUnavailable},
		{"ConfigurationUnavailable from Store", ErrConfigurationUnavailable, ErrDatabaseUnavailable},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			store.TestErr = c.err
			err := service.Ping(context.Background())
			if !errors.Is(err, c.wantErr) {
				t.Errorf("Unexpected error [%v] when expecting [%v]", err, c.wantErr)
			}
		})
	}
}

func TestService_ServiceHealth(t *testing.T) {
	settingsProvider := testutil.NewAppTestSettingsProvider().WithNormalSettings()
	store := testutil.NewAppTestStore()
	clock := testutil.NewSettableClock()
	service, err := NewService(store, settingsProvider, clock.Now)
	if err != nil {
		t.Fatal(err)
	}
	clock.Advance(time.Minute)
	cases := []struct {
		name               string
		settingsError      error
		storeError         error
		wantStatus         domain.ServiceStatus
		wantDatabaseStatus domain.ServiceStatus
	}{
		{"Golden", nil, nil, domain.Up, domain.Up},
		{"Database Unavailable", nil, ErrDatabaseUnavailable, domain.Down, domain.Down},
		{"Configuration Unavailable", ErrConfigurationUnavailable, nil, domain.Down, domain.Up},
		{"Configuration and Database Unavailable", ErrConfigurationUnavailable, ErrDatabaseUnavailable, domain.Down, domain.Down},
		{"Back to Normal", nil, nil, domain.Up, domain.Up},
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			store.TestErr = c.storeError
			if c.settingsError != nil {
				settingsProvider.WithError(c.settingsError)
			} else {
				settingsProvider.WithNormalSettings()
			}

			health := service.GetServiceHealth(context.Background())
			if health.Status() != c.wantStatus {
				t.Errorf("Unexpected health status %v instead of %v", health.Status(), c.wantStatus)
			}
			if health.DatabaseStatus() != c.wantDatabaseStatus {
				t.Errorf("Unexpected health database status %v instead of %v", health.DatabaseStatus(), c.wantDatabaseStatus)
			}
			if health.UptimeSeconds() != 60 {
				t.Errorf("Unexpected uptime %v instead of 60", health.UptimeSeconds())
			}
			if health.ResponsesAnswered() != i+1 {
				t.Errorf("Unexpected responses %v instead of %v", health.ResponsesAnswered(), i+1)
			}
			if c.settingsError == nil {
				if health.StationIdentifier() != testutil.NormalSettings.StationIdentifier() {
					t.Errorf("Unexpected station %v instead of %v", health.StationIdentifier(), testutil.NormalSettings.StationIdentifier())
				}
			} else {
				if health.StationIdentifier().String() != "" {
					t.Errorf("Unexpected station %v instead of ''", health.StationIdentifier())
				}
			}
		})
	}
}

func TestService_ServiceHealth_AllCallsIncreaseResponseCount(t *testing.T) {
	settingsProvider := testutil.NewAppTestSettingsProvider().WithNormalSettings()
	store := testutil.NewAppTestStore()
	clock := testutil.NewSettableClock()
	service, err := NewService(store, settingsProvider, clock.Now)
	if err != nil {
		t.Fatal(err)
	}
	clock.Advance(time.Minute)

	device, _ := domain.NewDeviceName("red-device")
	temperature, _ := domain.NewTemperature(42.5)
	submission, _ := domain.NewReadingSubmission(device, temperature)

	_, err = service.FindCurrentReading(context.Background(), device)
	if !errors.Is(err, ErrReadingNotFound) {
		t.Errorf("Unexpected error [%v] when expecting ErrReadingNotFound.", err)
	}
	health := service.GetServiceHealth(context.Background())
	if health.ResponsesAnswered() != 2 {
		t.Errorf("Unexpected responses %v instead of 2", health.ResponsesAnswered())
	}

	insertedReading, err := service.RecordReading(context.Background(), submission)
	if err != nil {
		t.Fatalf("Unexpected error [%v] inserting test reading.", err)
	}
	health = service.GetServiceHealth(context.Background())
	if health.ResponsesAnswered() != 4 {
		t.Errorf("Unexpected responses %v instead of 4", health.ResponsesAnswered())
	}

	reading, err := service.FindCurrentReading(context.Background(), device)
	if err != nil {
		t.Fatalf("Unexpected error [%v] getting current reading.", err)
	}
	health = service.GetServiceHealth(context.Background())
	if health.ResponsesAnswered() != 6 {
		t.Errorf("Unexpected responses %v instead of 6", health.ResponsesAnswered())
	}
	if insertedReading != *reading {
		t.Errorf("Got unexpected reading [%v] instead of [%v].", reading, insertedReading)
	}

	timeRange, _ := domain.NewTimeRangeFromTimes(clock.Now().Add(-1*time.Minute), clock.Now().Add(time.Minute))
	readings, err := service.GetReadingRange(context.Background(), device, timeRange)
	if err != nil {
		t.Fatalf("Unexpected error [%v] getting reading range.", err)
	}
	if len(readings) != 1 {
		t.Errorf("Unexpected number of readings %v instead of 1", len(readings))
	}
	health = service.GetServiceHealth(context.Background())
	if health.ResponsesAnswered() != 8 {
		t.Errorf("Unexpected responses %v instead of 8", health.ResponsesAnswered())
	}

	_, err = service.GetDeviceHealth(context.Background(), device)
	if err != nil {
		t.Fatalf("Unexpected error [%v] getting device health.", err)
	}
	health = service.GetServiceHealth(context.Background())
	if health.ResponsesAnswered() != 10 {
		t.Errorf("Unexpected responses %v instead of 10", health.ResponsesAnswered())
	}

	err = service.Ping(context.Background())
	if err != nil {
		t.Fatalf("Unexpected error [%v] calling Ping.", err)
	}
	health = service.GetServiceHealth(context.Background())
	if health.ResponsesAnswered() != 12 {
		t.Errorf("Unexpected responses %v instead of 12", health.ResponsesAnswered())
	}
}

func TestService_GetDeviceHealth_PreservesPersistenceErrorCategory(t *testing.T) {
	settingsProvider := testutil.NewAppTestSettingsProvider().WithNormalSettings()
	store := testutil.NewAppTestStore()
	service, err := NewService(store, settingsProvider, testutil.BaseClock)
	if err != nil {
		t.Fatal(err)
	}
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
			store.TestErr = c.err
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
	settingsProvider := testutil.NewAppTestSettingsProvider().WithNormalSettings()
	store := testutil.NewAppTestStore()
	service, err := NewService(store, settingsProvider, testutil.BaseClock)
	if err != nil {
		t.Fatal(err)
	}
	device, _ := domain.NewDeviceName("red-device")
	ctx := context.Background()

	temperature, _ := domain.NewTemperature(42.5)
	submission, _ := domain.NewReadingSubmission(device, temperature)
	_, _ = service.RecordReading(ctx, submission)
	if ctx != store.LastCtx {
		t.Error("Expected last context passed to store to be the same as passed to service.RecordReading")
	}
	if settingsProvider.CallsToSettings != 1 {
		t.Errorf("Expected service.RecordReading to call Settings 1 time but got %v", settingsProvider.CallsToSettings)
	}

	store.LastCtx = nil
	settingsProvider.ResetCallCounters()
	_, _ = service.FindCurrentReading(ctx, device)
	if ctx != store.LastCtx {
		t.Error("Expected last context passed to store to be the same as passed to service.FindCurrentReading")
	}
	if settingsProvider.CallsToSettings != 1 {
		t.Errorf("Expected service.FindCurrentReading to call Settings 1 time but got %v", settingsProvider.CallsToSettings)
	}

	timeRange, _ := domain.NewTimeRangeFromTimes(testutil.BaseTime, testutil.BaseTime)
	store.LastCtx = nil
	settingsProvider.ResetCallCounters()
	_, _ = service.GetReadingRange(ctx, device, timeRange)
	if ctx != store.LastCtx {
		t.Error("Expected last context passed to store to be the same as passed to service.GetReadingRange")
	}
	if settingsProvider.CallsToSettings != 1 {
		t.Errorf("Expected service.GetReadingRange to call Settings 1 time but got %v", settingsProvider.CallsToSettings)
	}

	store.LastCtx = nil
	settingsProvider.ResetCallCounters()
	_, _ = service.GetDeviceHealth(ctx, device)
	if ctx != store.LastCtx {
		t.Error("Expected last context passed to store to be the same as passed to service.GetDeviceHealth")
	}
	if settingsProvider.CallsToSettings != 1 {
		t.Errorf("Expected service.GetDeviceHealth to call Settings 1 time but got %v", settingsProvider.CallsToSettings)
	}
}

func TestService_NewServiceNilArguments(t *testing.T) {
	settingsProvider := testutil.NewAppTestSettingsProvider().WithNormalSettings()
	store := testutil.NewAppTestStore()
	clock := testutil.BaseClock

	cases := []struct {
		name             string
		settingsProvider SettingsProvider
		store            ReadingStore
		clock            util.Clock
		wantErr          error
	}{
		{"OK", settingsProvider, store, clock, nil},
		{"nil Clock", settingsProvider, store, nil, nil},
		{"nil Store", settingsProvider, nil, clock, ErrInvalidArgument},
		{"nil Settings Provider", nil, store, clock, ErrInvalidArgument},
		{"nil Store and Clock", settingsProvider, nil, nil, ErrInvalidArgument},
		{"nil Settings Provider and Clock", nil, store, nil, ErrInvalidArgument},
		{"nil Settings Provider and Store", nil, nil, clock, ErrInvalidArgument},
		{"nil Trifecta", nil, nil, nil, ErrInvalidArgument},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := NewService(c.store, c.settingsProvider, c.clock)
			if !errors.Is(err, c.wantErr) {
				t.Errorf("Unexpected error [%v] when expecting [%v]", err, c.wantErr)
			}
		})
	}
}

func TestService_ReturnsDatabaseUnavailable(t *testing.T) {
	settingsProvider := testutil.NewAppTestSettingsProvider().WithNormalSettings()
	store := testutil.NewAppTestStore()
	service, err := NewService(store, settingsProvider, testutil.BaseClock)
	if err != nil {
		t.Fatal(err)
	}
	device, _ := domain.NewDeviceName("red-device")
	ctx := context.Background()
	store.TestErr = ErrDatabaseUnavailable

	temperature, _ := domain.NewTemperature(42.5)
	submission, _ := domain.NewReadingSubmission(device, temperature)
	_, err = service.RecordReading(ctx, submission)
	if !errors.Is(err, ErrDatabaseUnavailable) {
		t.Errorf("Expected ErrDatabaseUnavailable when calling RecordReading, not [%v]", err)
	}

	_, err = service.FindCurrentReading(ctx, device)
	if !errors.Is(err, ErrDatabaseUnavailable) {
		t.Errorf("Expected ErrDatabaseUnavailable when calling FindCurrentReading, not [%v]", err)
	}

	timeRange, _ := domain.NewTimeRangeFromTimes(testutil.BaseTime, testutil.BaseTime)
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
	settingsProvider := testutil.NewAppTestSettingsProvider().WithNormalSettings()
	store := testutil.NewAppTestStore()
	service, err := NewService(store, settingsProvider, nil)
	if err != nil {
		t.Fatal(err)
	}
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
