package com.arizonaedwards.practice.devicehealth.service;

import java.time.Clock;
import java.time.Duration;
import java.time.Instant;
import java.util.List;
import java.util.Optional;

import com.arizonaedwards.practice.devicehealth.configuration.DeviceHealthSettingsProvider;
import com.arizonaedwards.practice.devicehealth.domain.DeviceHealth;
import com.arizonaedwards.practice.devicehealth.domain.DeviceHealthStatus;
import com.arizonaedwards.practice.devicehealth.domain.DeviceReading;
import com.arizonaedwards.practice.devicehealth.domain.DeviceReadings;
import com.arizonaedwards.practice.devicehealth.domain.Reading;
import com.arizonaedwards.practice.devicehealth.persistence.ReadingRepository;

public class DeviceHealthService {
  private Clock clock;
  private ReadingRepository dbo;
  private DeviceHealthSettingsProvider settingsProvider;

  public DeviceHealthService (ReadingRepository dbo, DeviceHealthSettingsProvider settingsProvider, Clock clock) {
    this.dbo = dbo;
    this.settingsProvider = settingsProvider;
    this.clock = clock;
  }

public DeviceHealthService (ReadingRepository dbo, DeviceHealthSettingsProvider settingsProvider) {
    this.dbo = dbo;
    this.settingsProvider = settingsProvider;
    this.clock = Clock.systemUTC();
  }


  public Instant now() {
    return clock == null ? Instant.now() : Instant.now(clock);
  }

  public DeviceReading recordReading(String deviceName, double temperature) {
    Instant readingTimestamp = now();
    dbo.record(deviceName, temperature, readingTimestamp);
    return new DeviceReading(deviceName, new Reading(temperature, readingTimestamp));
  }
  
  public DeviceHealth getDeviceHealth(String deviceName) {
    Optional<Reading> reading = dbo.findCurrent(deviceName);
    if (reading.isPresent()) {
      return new DeviceHealth(deviceName, readingStatus(reading.get()), reading.get());
    }
    return new DeviceHealth(deviceName, DeviceHealthStatus.UNKNOWN, null);
  }

  public DeviceReading getDeviceReading(String deviceName) {
    Optional<Reading> reading = dbo.findCurrent(deviceName);
    if (reading.isPresent()) {
      return new DeviceReading(deviceName, reading.get());
    }
    return new DeviceReading(deviceName, null);
  }

  public DeviceReadings getDeviceReadingRange(String deviceName, Instant fromInclusive, Instant toInclusive) {
    List<Reading> readings = dbo.findRange(deviceName, fromInclusive, toInclusive);
    return new DeviceReadings(deviceName, fromInclusive, toInclusive, readings);
  }

  public DeviceHealthStatus temperatureStatus(double temperature) {
    return temperature < settingsProvider.serverSettings().minimumTemperature() || temperature > settingsProvider.serverSettings().maximumTemperature() ?
      DeviceHealthStatus.UNHEALTHY : DeviceHealthStatus.HEALTHY;
  }

  public DeviceHealthStatus readingStatus(Reading reading) {
    Long age = Duration.between(reading.timestamp(), now()).toSeconds();
    return age > settingsProvider.serverSettings().offlineThresholdSeconds() ? DeviceHealthStatus.OFFLINE : temperatureStatus(reading.temperature());
  }
}
