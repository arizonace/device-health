package com.arizonaedwards.practice.devicehealth.configuration;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.lang.reflect.Method;
import java.nio.file.Files;
import java.nio.file.Path;
import java.time.Clock;
import java.time.Instant;
import java.time.ZoneOffset;

import org.junit.jupiter.api.Test;

public class DeviceHealthSettingsProviderImplTest {

  @Test
  void updateConfReadsKeyValuePairsFromConfigFile() throws Exception {
    Path confPath = Files.createTempFile("devicehealth", ".conf");
    Files.writeString(
        confPath,
        "temperature_minimum=12.5\n"
            + "temperature_maximum=34.5\n"
            + "posting_period_seconds=45\n"
            + "offline_threshold_seconds=300\n"
            + "station_identifier=alpha-station\n"
            + "log_sanitized_content=true\n");

    DeviceHealthSettingsProviderImpl provider =
        new DeviceHealthSettingsProviderImpl(Clock.fixed(Instant.parse("2026-09-16T00:00:00Z"), ZoneOffset.UTC));

    Method updateConf = DeviceHealthSettingsProviderImpl.class.getDeclaredMethod("updateConf", Path.class);
    updateConf.setAccessible(true);
    updateConf.invoke(provider, confPath);

    ServiceSettings settings = provider.serverSettings();

    assertEquals(12.5, settings.minimumTemperature());
    assertEquals(34.5, settings.maximumTemperature());
    assertEquals(45, settings.postingPeriodSeconds());
    assertEquals(300, settings.offlineThresholdSeconds());
    assertEquals("alpha-station", settings.stationIdentifier());
    assertTrue(settings.logSanitizedContent());
  }
}
