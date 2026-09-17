package com.arizonaedwards.practice.devicehealth.service;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.mockito.Mockito.mock;
import static org.mockito.Mockito.when;
import static org.junit.jupiter.params.provider.Arguments.arguments;

import java.time.Clock;
import java.time.Instant;
import java.time.Duration;
import java.time.ZoneOffset;
import java.util.Optional;
import java.util.stream.Stream;

import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.params.ParameterizedTest;
import org.junit.jupiter.params.provider.Arguments;
import org.junit.jupiter.params.provider.MethodSource;

import com.arizonaedwards.practice.devicehealth.configuration.DeviceHealthServiceSettings;
import com.arizonaedwards.practice.devicehealth.configuration.DeviceHealthSettingsProvider;
import com.arizonaedwards.practice.devicehealth.domain.DeviceHealth;
import com.arizonaedwards.practice.devicehealth.domain.DeviceHealthStatus;
import com.arizonaedwards.practice.devicehealth.domain.Reading;
import com.arizonaedwards.practice.devicehealth.persistence.ReadingRepository;

public class DeviceHealthServiceTest {
    static private DeviceHealthServiceSettings TEST_SETTINGS = new DeviceHealthServiceSettings(
        /* minimumTemperature */ 20.0,
        /* maximumTemperature */ 70.0,
        /* postingPeriodSeconds */ 60,
        /* offlineThresholdSeconds */ 180,
        /* stationIdentifier */ "TestStation",
        /* serverPort */ 8080,
        /* logLocation */ "~/AzoneLayer/DeviceHealth/server.log",
        /* logSanitizedContent */ true
    );

    static private String DEVICE_NAME = "device-123";    
    static private double MIN_TEMP = TEST_SETTINGS.minimumTemperature();
    static private double MAX_TEMP = TEST_SETTINGS.maximumTemperature();
    static private double LOW_TEMP = TEST_SETTINGS.minimumTemperature() - 1.0;
    static private double HIGH_TEMP = TEST_SETTINGS.maximumTemperature() + 1.0;
    static private double MID_TEMP =(TEST_SETTINGS.minimumTemperature() + TEST_SETTINGS.maximumTemperature()) / 2.0;

    static private String NOW_STRING = "2026-09-16T22:33:00Z";
    static private Instant NOW_INSTANT = Instant.parse(NOW_STRING);
    static private Instant RECENT = NOW_INSTANT.minus(Duration.ofSeconds(1L));
    static private Instant JUST_IN_TIME = NOW_INSTANT.minus(Duration.ofSeconds(TEST_SETTINGS.offlineThresholdSeconds()));
    static private Instant OUT_OF_TIME = JUST_IN_TIME.minus(Duration.ofSeconds(1L));
    static private Instant IN_GOOD_TIME = JUST_IN_TIME.plus(Duration.ofSeconds(1L));
    static private Instant FUTURE = NOW_INSTANT.plus(Duration.ofSeconds(1L));


    private ReadingRepository dbo;
    private DeviceHealthSettingsProvider settingsProvider;
    private Clock clock;
    private DeviceHealthService service;

    @BeforeEach
    void setUp() {
        dbo = mock(ReadingRepository.class);
        settingsProvider = mock( DeviceHealthSettingsProvider.class);
        clock = Clock.fixed(
            NOW_INSTANT,
            ZoneOffset.UTC
        );

        service = new DeviceHealthService(dbo, settingsProvider, clock);
    }

    @Test
    void reportsHealthFromRecentTemperatureReading() {
        Reading reading = new Reading(MID_TEMP, RECENT);

        when(dbo.findCurrent(DEVICE_NAME))
             .thenReturn(Optional.of(reading));
        when(settingsProvider.serverSettings()).thenReturn(TEST_SETTINGS);

        DeviceHealth actual = service.getDeviceHealth(DEVICE_NAME);
        DeviceHealth expected = new DeviceHealth(DEVICE_NAME, DeviceHealthStatus.HEALTHY, reading);
        assertEquals(expected, actual);
    } 

@ParameterizedTest(name = "[{index}] {2}")
@MethodSource("readingTimeCases")
void reportsExpectedHealthForReadingTime(
        Instant readingTimestamp,
        DeviceHealthStatus expectedStatus,
        String description) {

    Reading reading = new Reading(MID_TEMP, readingTimestamp);

    when(dbo.findCurrent(DEVICE_NAME))
            .thenReturn(Optional.of(reading));

    when(settingsProvider.serverSettings())
            .thenReturn(TEST_SETTINGS);

    DeviceHealth actual = service.getDeviceHealth(DEVICE_NAME);
    DeviceHealth expected =
            new DeviceHealth(DEVICE_NAME, expectedStatus, reading);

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
        String description) {

    Reading reading = new Reading(readingTemperature, readingTimestamp);

    when(dbo.findCurrent(DEVICE_NAME))
            .thenReturn(Optional.of(reading));

    when(settingsProvider.serverSettings())
            .thenReturn(TEST_SETTINGS);

    DeviceHealth actual = service.getDeviceHealth(DEVICE_NAME);
    DeviceHealth expected =
            new DeviceHealth(DEVICE_NAME, expectedStatus, reading);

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
    
}
