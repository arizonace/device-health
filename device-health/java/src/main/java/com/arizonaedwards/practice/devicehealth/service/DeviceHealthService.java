package com.arizonaedwards.practice.devicehealth.service;

import java.time.Clock;
import java.time.Duration;
import java.time.Instant;
import java.util.List;
import java.util.Optional;

import com.arizonaedwards.practice.devicehealth.configuration.DeviceHealthSettingsProvider;
import com.arizonaedwards.practice.devicehealth.domain.DatabaseUnavailableException;
import com.arizonaedwards.practice.devicehealth.domain.DeviceHealth;
import com.arizonaedwards.practice.devicehealth.domain.DeviceHealthStatus;
import com.arizonaedwards.practice.devicehealth.domain.DeviceReading;
import com.arizonaedwards.practice.devicehealth.domain.DeviceReadings;
import com.arizonaedwards.practice.devicehealth.domain.Reading;
import com.arizonaedwards.practice.devicehealth.domain.ServiceHealth;
import com.arizonaedwards.practice.devicehealth.domain.SimpleStatus;
import com.arizonaedwards.practice.devicehealth.persistence.DatabaseHealthProbe;
import com.arizonaedwards.practice.devicehealth.persistence.DatabaseOperationException;
import com.arizonaedwards.practice.devicehealth.persistence.ReadingRepository;

public class DeviceHealthService {
  private DeviceHealthSettingsProvider settingsProvider;
  private ReadingRepository dbo;
  private DatabaseHealthProbe databaseProbe;
  private Clock clock;
  private Long responsesAnswered = 0L;

  public DeviceHealthService (DeviceHealthSettingsProvider settingsProvider, ReadingRepository dbo, DatabaseHealthProbe databaseProbe, Clock clock) {
    this.settingsProvider = settingsProvider;
    this.dbo = dbo;
    this.databaseProbe = databaseProbe;
    this.clock = clock;
  }

  // === Service Functions ===
  
  public DeviceReading recordReading(String deviceName, double temperature) throws DatabaseUnavailableException {
    responded();
    Instant readingTimestamp = now();
    Reading reading;
    try {
      reading = dbo.record(deviceName, temperature, readingTimestamp);
    } catch (DatabaseOperationException e) {
      e.printStackTrace();
      throw new DatabaseUnavailableException();
    }
    return new DeviceReading(deviceName, reading);
  }
  
  public DeviceHealth getDeviceHealth(String deviceName) throws DatabaseUnavailableException {
    responded();
    Optional<Reading> reading;
    try {
      reading = dbo.findCurrent(deviceName);
    } catch (DatabaseOperationException e) {
      e.printStackTrace();
      throw new DatabaseUnavailableException();
    }
    if (reading.isPresent()) {
      return new DeviceHealth(deviceName, readingStatus(reading.get()), reading.get());
    }    
    return new DeviceHealth(deviceName, DeviceHealthStatus.UNKNOWN, null);
  }

  public Optional<DeviceReading> getDeviceReading(String deviceName) throws DatabaseUnavailableException {
    responded();
    Optional<Reading> reading;
    try {
      reading = dbo.findCurrent(deviceName);
    } catch (DatabaseOperationException e) {
      e.printStackTrace();
      throw new DatabaseUnavailableException();
    }
    if (reading.isPresent()) {
      return Optional.of(new DeviceReading(deviceName, reading.get()));
    }
    return Optional.empty();
  }

  public DeviceReadings getDeviceReadingRange(
    String deviceName, 
    Instant fromInclusive, 
    Instant toInclusive) throws DatabaseUnavailableException {
    responded();
    List<Reading> readings;
    try {
      readings = dbo.findRange(deviceName, fromInclusive, toInclusive);
    } catch (DatabaseOperationException e) {
      e.printStackTrace();
      throw new DatabaseUnavailableException();
    }
    return new DeviceReadings(deviceName, fromInclusive, toInclusive, readings);
  }

  public ServiceHealth getServiceHealth() {
    responded();
    try {
      databaseProbe.check();
      return prepareServiceHealth(SimpleStatus.UP);
    } catch (DatabaseUnavailableException ex) {
      return prepareServiceHealth(SimpleStatus.DOWN);
    }
  }  

  // === Internal Functions ===

  private void responded() {
    responsesAnswered += 1L;
  }

  private Instant now() {
    return clock == null ? Instant.now() : Instant.now(clock);
  }

  private ServiceHealth prepareServiceHealth(SimpleStatus databaseStatus) {
    return new ServiceHealth(
      databaseStatus,
      settingsProvider.serverSettings().stationIdentifier(),
      now(),
      Duration.between(settingsProvider.serverSettings().serverStartInstant(), now()).getSeconds(),
      databaseStatus,
      responsesAnswered
    );
  }

  private DeviceHealthStatus temperatureStatus(double temperature) {
    return temperature < settingsProvider.serverSettings().minimumTemperature() || temperature > settingsProvider.serverSettings().maximumTemperature() ?
      DeviceHealthStatus.UNHEALTHY : DeviceHealthStatus.HEALTHY;
  }

  private DeviceHealthStatus readingStatus(Reading reading) {
    Long age = Duration.between(reading.timestamp(), now()).toSeconds();
    return age > settingsProvider.serverSettings().offlineThresholdSeconds() ? DeviceHealthStatus.OFFLINE : temperatureStatus(reading.temperature());
  }
}
