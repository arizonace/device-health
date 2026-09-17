package com.arizonaedwards.practice.devicehealth.service;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;
import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.anyDouble;
import static org.mockito.ArgumentMatchers.anyString;
import static org.mockito.Mockito.doNothing;
import static org.mockito.Mockito.doThrow;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.verify;
import static org.mockito.Mockito.when;
import static org.junit.jupiter.params.provider.Arguments.arguments;

import java.time.Clock;
import java.time.Instant;
import java.time.Duration;
import java.time.ZoneOffset;
import java.util.ArrayList;
import java.util.Optional;
import java.util.stream.Stream;

import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.Arguments;
import org.junit.jupiter.params.provider.MethodSource;
import org.mockito.ArgumentCaptor;

import com.arizonaedwards.practice.devicehealth.configuration.ServiceSettings;
import com.arizonaedwards.practice.devicehealth.configuration.DeviceHealthSettingsProvider;
import com.arizonaedwards.practice.devicehealth.domain.DeviceHealth;
import com.arizonaedwards.practice.devicehealth.domain.DeviceHealthStatus;
import com.arizonaedwards.practice.devicehealth.domain.DeviceReading;
import com.arizonaedwards.practice.devicehealth.domain.DeviceReadings;
import com.arizonaedwards.practice.devicehealth.domain.Reading;
import com.arizonaedwards.practice.devicehealth.domain.ServiceHealth;
import com.arizonaedwards.practice.devicehealth.domain.SimpleStatus;
import com.arizonaedwards.practice.devicehealth.exception.DatabaseUnavailableException;
import com.arizonaedwards.practice.devicehealth.persistence.ReadingRepository;
import com.arizonaedwards.practice.devicehealth.persistence.DatabaseHealthProbe;
import com.arizonaedwards.practice.devicehealth.persistence.DatabaseOperationException;

public class DeviceHealthServiceTest {
    private static final String NOW_STRING = "2026-09-16T22:33:00Z";
    private static final Instant NOW_INSTANT = Instant.parse(NOW_STRING);
    private static final Long SERVER_UP_TIME = 5L;
    private static final Instant SERVER_STARTED =  NOW_INSTANT.minus(Duration.ofSeconds(SERVER_UP_TIME));

    private static final ServiceSettings TEST_SETTINGS = new ServiceSettings(
        /* minimumTemperature */ 20.0,
        /* maximumTemperature */ 70.0,
        /* postingPeriodSeconds */ 60,
        /* offlineThresholdSeconds */ 180,
        /* stationIdentifier */ "TestStation",
        /* logSanitizedContent */ true
    );

    private static final String DEVICE_NAME = "device-123";    
    private static final double MIN_TEMP = TEST_SETTINGS.minimumTemperature();
    private static final double MAX_TEMP = TEST_SETTINGS.maximumTemperature();
    private static final double LOW_TEMP = TEST_SETTINGS.minimumTemperature() - 1.0;
    private static final double HIGH_TEMP = TEST_SETTINGS.maximumTemperature() + 1.0;
    private static final double MID_TEMP =(TEST_SETTINGS.minimumTemperature() + TEST_SETTINGS.maximumTemperature()) / 2.0;

    private static final Instant RECENT = NOW_INSTANT.minus(Duration.ofSeconds(1L));
    private static final Instant JUST_IN_TIME = NOW_INSTANT.minus(Duration.ofSeconds(TEST_SETTINGS.offlineThresholdSeconds()));
    private static final Instant OUT_OF_TIME = JUST_IN_TIME.minus(Duration.ofSeconds(1L));
    private static final Instant IN_GOOD_TIME = JUST_IN_TIME.plus(Duration.ofSeconds(1L));
    private static final Instant FUTURE = NOW_INSTANT.plus(Duration.ofSeconds(1L));

    private DeviceHealthSettingsProvider settingsProvider;
    private ReadingRepository dbo;
    private DatabaseHealthProbe databaseProbe;
    private Clock clock;
    private DeviceHealthService service;

    @BeforeEach
    void setUp() {
        clock = Clock.fixed(
            NOW_INSTANT,
            ZoneOffset.UTC
        );
        dbo = mock(ReadingRepository.class);
        databaseProbe = mock(DatabaseHealthProbe.class);
        settingsProvider = mock( DeviceHealthSettingsProvider.class);
        // Invariant and used by the majority of tests
        when(settingsProvider.serverSettings()).thenReturn(TEST_SETTINGS); 
        when(settingsProvider.serverStartInstant()).thenReturn(SERVER_STARTED);
        service = new DeviceHealthServiceImpl(settingsProvider, dbo, databaseProbe, clock);
    }

    // === Exception Translation Block ===

    @Test 
    void getDeviceHealthTranslatesException() throws DatabaseOperationException {
      when(dbo.findCurrent(DEVICE_NAME)).thenThrow(DatabaseOperationException.class);
      assertThrows(DatabaseUnavailableException.class, () -> service.getDeviceHealth(DEVICE_NAME));
    }

    @Test 
    void getDeviceReadingTranslatesException() throws DatabaseOperationException {
      when(dbo.findCurrent(DEVICE_NAME)).thenThrow(DatabaseOperationException.class);
      assertThrows(DatabaseUnavailableException.class, () -> service.getDeviceReading(DEVICE_NAME));
    }

    @Test 
    void getDeviceReadingRangeTranslatesException() throws DatabaseOperationException {
      when(dbo.findRange(DEVICE_NAME, SERVER_STARTED, FUTURE)).thenThrow(DatabaseOperationException.class);
      assertThrows(DatabaseUnavailableException.class, () -> service.getDeviceReadingRange(DEVICE_NAME, SERVER_STARTED, FUTURE));
    }

    @Test 
    void recordDeviceReadingTranslatesException() throws DatabaseOperationException {
      when(dbo.record(DEVICE_NAME, HIGH_TEMP, NOW_INSTANT)).thenThrow(DatabaseOperationException.class);
      assertThrows(DatabaseUnavailableException.class, () -> service.recordReading(DEVICE_NAME, HIGH_TEMP));
    }

    // === End of Exception Translation Block ===    

    @Test
    void returnsReadingWhenFound() throws DatabaseOperationException, DatabaseUnavailableException {
        Reading reading = new Reading(MID_TEMP, NOW_INSTANT);
        when(dbo.findCurrent(DEVICE_NAME)).thenReturn(Optional.of(reading));
        Optional<DeviceReading> actual = service.getDeviceReading(DEVICE_NAME);
        DeviceReading expected = new DeviceReading(DEVICE_NAME, reading);
        assertEquals(expected, actual.get());
    } 

    @Test
    void returnsEmptyWhenReadingNotFound() throws DatabaseOperationException, DatabaseUnavailableException {
        when(dbo.findCurrent(DEVICE_NAME)).thenReturn(Optional.empty());
        Optional<DeviceReading> actual = service.getDeviceReading(DEVICE_NAME);
        assertTrue(actual.isEmpty());
    } 
    
    @Test
    void returnsReadingListWhenFound() throws DatabaseOperationException, DatabaseUnavailableException {
        ArrayList<Reading> readings = new ArrayList<>();
        readings.add(new Reading(MID_TEMP, NOW_INSTANT.minus(Duration.ofSeconds(300))));
        readings.add(new Reading(MID_TEMP, NOW_INSTANT.minus(Duration.ofSeconds(240))));
        readings.add(new Reading(MID_TEMP, NOW_INSTANT.minus(Duration.ofSeconds(180))));
        readings.add(new Reading(MID_TEMP, NOW_INSTANT.minus(Duration.ofSeconds(120))));
        readings.add(new Reading(MID_TEMP, NOW_INSTANT.minus(Duration.ofSeconds(60))));
        readings.add(new Reading(MID_TEMP, NOW_INSTANT));

        when(dbo.findRange(DEVICE_NAME, SERVER_STARTED, FUTURE)).thenReturn(readings);
        DeviceReadings actual = service.getDeviceReadingRange(DEVICE_NAME, SERVER_STARTED, FUTURE);
        DeviceReadings expected = new DeviceReadings(DEVICE_NAME, SERVER_STARTED, FUTURE, readings);
        assertEquals(expected, actual);
    } 
    
@Test
    void returnsEmptyListWhenReadingsNotFound() throws DatabaseOperationException, DatabaseUnavailableException {
        when(dbo.findRange(DEVICE_NAME, SERVER_STARTED, FUTURE)).thenReturn(new ArrayList<>());
        DeviceReadings actual = service.getDeviceReadingRange(DEVICE_NAME, SERVER_STARTED, FUTURE);
        DeviceReadings expected = new DeviceReadings(DEVICE_NAME, SERVER_STARTED, FUTURE, new ArrayList<Reading>());
        assertEquals(expected, actual);
    }     

    @Test
    void returnsUnknownWhenReadingNotFound() throws DatabaseOperationException, DatabaseUnavailableException {
        when(dbo.findCurrent(DEVICE_NAME)).thenReturn(Optional.empty());
        DeviceHealth actual = service.getDeviceHealth(DEVICE_NAME);
        assertEquals(DeviceHealthStatus.UNKNOWN, actual.status());
    } 
    
    @ParameterizedTest(name = "[{index}] {2}")
    @MethodSource("readingTimeCases")
    void reportsExpectedHealthForReadingTime(
            Instant readingTimestamp,
            DeviceHealthStatus expectedStatus,
            String description) throws DatabaseOperationException, DatabaseUnavailableException {

        Reading reading = new Reading(MID_TEMP, readingTimestamp);
        when(dbo.findCurrent(DEVICE_NAME)).thenReturn(Optional.of(reading));

        DeviceHealth actual = service.getDeviceHealth(DEVICE_NAME);
        DeviceHealth expected = new DeviceHealth(DEVICE_NAME, expectedStatus, reading);
        assertEquals(expected, actual, description);
    }

    private static Stream<Arguments> readingTimeCases() {
        return Stream.of(
                arguments(NOW_INSTANT, DeviceHealthStatus.HEALTHY,
                        "same instant as service clock"),
                arguments(RECENT, DeviceHealthStatus.HEALTHY,
                        "one second old"),
                arguments(JUST_IN_TIME, DeviceHealthStatus.HEALTHY,
                        "exactly at offline threshold"),
                arguments(OUT_OF_TIME, DeviceHealthStatus.OFFLINE,
                        "one second older than offline threshold"),
                arguments(IN_GOOD_TIME, DeviceHealthStatus.HEALTHY,
                        "one second inside offline threshold"),
                arguments(FUTURE, DeviceHealthStatus.HEALTHY,
                        "one second in the future")
        );
    }

    @ParameterizedTest(name = "[{index}] {2}")
    @MethodSource("readingTemperatureCases")
    void reportsExpectedHealthForOldAndNewTemperatures(
            Instant readingTimestamp,
            double readingTemperature,
            DeviceHealthStatus expectedStatus,
            String description) throws DatabaseOperationException, DatabaseUnavailableException {

        Reading reading = new Reading(readingTemperature, readingTimestamp);

        when(dbo.findCurrent(DEVICE_NAME)).thenReturn(Optional.of(reading));

        DeviceHealth actual= service.getDeviceHealth(DEVICE_NAME);
        DeviceHealth expected = new DeviceHealth(DEVICE_NAME, expectedStatus, reading);
        assertEquals(expected, actual, description);
    }

    private static Stream<Arguments> readingTemperatureCases() {
        return Stream.of(
                arguments(NOW_INSTANT, MIN_TEMP, DeviceHealthStatus.HEALTHY,
                        "current, min allowable temp"),
                arguments(NOW_INSTANT, MAX_TEMP, DeviceHealthStatus.HEALTHY,
                        "current, max allowable temp"),
                arguments(NOW_INSTANT, MID_TEMP, DeviceHealthStatus.HEALTHY,
                        "current, mid allowable temp"),
                arguments(NOW_INSTANT, LOW_TEMP, DeviceHealthStatus.UNHEALTHY,
                        "current, below allowable temp"),
                arguments(NOW_INSTANT, HIGH_TEMP, DeviceHealthStatus.UNHEALTHY,
                        "current, above allowable temp"),
                arguments(OUT_OF_TIME, MIN_TEMP, DeviceHealthStatus.OFFLINE,
                        "old, min allowable temp"),
                arguments(OUT_OF_TIME, MAX_TEMP, DeviceHealthStatus.OFFLINE,
                        "old, max allowable temp"),
                arguments(OUT_OF_TIME, MID_TEMP, DeviceHealthStatus.OFFLINE,
                        "old, mid allowable temp"),
                arguments(OUT_OF_TIME, LOW_TEMP, DeviceHealthStatus.OFFLINE,
                        "old, below allowable temp"),
                arguments(OUT_OF_TIME, HIGH_TEMP, DeviceHealthStatus.OFFLINE,
                        "old, above allowable temp")
        );
    }

    @Test
    void savesToDatabaseOnRecord() throws DatabaseOperationException, DatabaseUnavailableException {
        Reading reading = new Reading(HIGH_TEMP, NOW_INSTANT);

        when(dbo.record(anyString(), anyDouble(), any(Instant.class))).thenReturn(reading);

        DeviceReading actual = service.recordReading(DEVICE_NAME, HIGH_TEMP);

        ArgumentCaptor<String> deviceNameCaptor = ArgumentCaptor.forClass(String.class);
        ArgumentCaptor<Double> temperatureCaptor = ArgumentCaptor.forClass(Double.class);
        ArgumentCaptor<Instant> timestampCaptor = ArgumentCaptor.forClass(Instant.class);

        verify(dbo).record(deviceNameCaptor.capture(), temperatureCaptor.capture(), timestampCaptor.capture());

        assertEquals(DEVICE_NAME, deviceNameCaptor.getValue());
        assertEquals(HIGH_TEMP, temperatureCaptor.getValue());
        assertEquals(NOW_INSTANT, timestampCaptor.getValue());
        DeviceReading expected = new DeviceReading(DEVICE_NAME, reading);
        assertEquals(expected, actual);
    }     


    ServiceHealth prepareServiceHealth(SimpleStatus databaseStatus) {
      return new ServiceHealth(
        databaseStatus,
        TEST_SETTINGS.stationIdentifier(),
        NOW_INSTANT,
        SERVER_UP_TIME,
        databaseStatus,
        1L
      );
    }

    @Test
    void reportsUpWhenDatabaseIsReachable() throws DatabaseUnavailableException {
        doNothing().when(databaseProbe).check();
        ServiceHealth actual = service.getServiceHealth();
        ServiceHealth expected = prepareServiceHealth(SimpleStatus.UP);
        assertEquals(expected, actual);
    }     

    @Test
    void reportsDownWhenDatabaseIsUnreachable() throws DatabaseUnavailableException {
        doThrow(DatabaseUnavailableException.class).when(databaseProbe).check();
        ServiceHealth actual = service.getServiceHealth();
        ServiceHealth expected = prepareServiceHealth(SimpleStatus.DOWN);
        assertEquals(expected, actual);
    }     
}
