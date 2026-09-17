package com.arizonaedwards.practice.devicehealth.service;

import java.time.Clock;
import java.time.Duration;
import java.time.Instant;
import java.util.List;
import java.util.Optional;

import org.springframework.stereotype.Service;

import com.arizonaedwards.practice.devicehealth.configuration.DeviceHealthSettingsProvider;
import com.arizonaedwards.practice.devicehealth.domain.DeviceHealth;
import com.arizonaedwards.practice.devicehealth.domain.DeviceHealthStatus;
import com.arizonaedwards.practice.devicehealth.domain.DeviceReading;
import com.arizonaedwards.practice.devicehealth.domain.DeviceReadings;
import com.arizonaedwards.practice.devicehealth.domain.Reading;
import com.arizonaedwards.practice.devicehealth.domain.ServiceHealth;
import com.arizonaedwards.practice.devicehealth.domain.SimpleStatus;
import com.arizonaedwards.practice.devicehealth.exception.DatabaseUnavailableException;
import com.arizonaedwards.practice.devicehealth.persistence.DatabaseHealthProbe;
import com.arizonaedwards.practice.devicehealth.persistence.DatabaseOperationException;
import com.arizonaedwards.practice.devicehealth.persistence.ReadingRepository;

@Service 
public class DeviceHealthServiceImpl implements DeviceHealthService {
  private SanitizedServiceLogger serviceLogger = null; // NOT YET IMPLEMENTED
  private DeviceHealthSettingsProvider settingsProvider;
  private ReadingRepository dbo;
  private DatabaseHealthProbe databaseProbe;
  private Clock clock;
  private Long responsesAnswered = 0L;

  public DeviceHealthServiceImpl (
    DeviceHealthSettingsProvider settingsProvider, 
    ReadingRepository dbo, 
    DatabaseHealthProbe databaseProbe, 
    Clock clock) {
    this.settingsProvider = settingsProvider;
    this.dbo = dbo;
    this.databaseProbe = databaseProbe;
    this.clock = clock;
  }

  // === Service Functions ===

  /** (non-Javadoc)
   * @see com.arizonaedwards.practice.devicehealth.service.DeviceHealthService#recordReading(java.lang.String, double)
   */
  @Override
  public DeviceReading recordReading(String deviceName, double temperature) throws DatabaseUnavailableException {
    responded();
    Instant readingTimestamp = now();
    Reading reading;
    try {
      reading = dbo.record(deviceName, temperature, readingTimestamp);
    } catch (DatabaseOperationException e) {
      logServiceException(e, "Recording device reading");
      throw new DatabaseUnavailableException();
    }
    return new DeviceReading(deviceName, reading);
  }
  
  /** (non-Javadoc)
   * @see com.arizonaedwards.practice.devicehealth.service.DeviceHealthService#getDeviceHealth(java.lang.String)
   */
  @Override
  public DeviceHealth getDeviceHealth(String deviceName) throws DatabaseUnavailableException {
    responded();
    Optional<Reading> reading;
    try {
      reading = dbo.findCurrent(deviceName);
    } catch (DatabaseOperationException e) {
      logServiceException(e, "Getting device health");
      throw new DatabaseUnavailableException();
    }
    if (reading.isPresent()) {
      return new DeviceHealth(deviceName, readingStatus(reading.get()), reading.get());
    }    
    return new DeviceHealth(deviceName, DeviceHealthStatus.UNKNOWN, null);
  }

  /** (non-Javadoc)
   * @see com.arizonaedwards.practice.devicehealth.service.DeviceHealthService#getDeviceReading(java.lang.String)
   */
  @Override
  public Optional<DeviceReading> getDeviceReading(String deviceName) throws DatabaseUnavailableException {
    responded();
    Optional<Reading> reading;
    try {
      reading = dbo.findCurrent(deviceName);
    } catch (DatabaseOperationException e) {
      logServiceException(e, "Getting device reading");
      throw new DatabaseUnavailableException();
    }
    if (reading.isPresent()) {
      return Optional.of(new DeviceReading(deviceName, reading.get()));
    }
    return Optional.empty();
  }

  /** (non-Javadoc)
   * @see com.arizonaedwards.practice.devicehealth.service.DeviceHealthService#getDeviceReadingRange(java.lang.String, java.time.Instant, java.time.Instant)
   */
  @Override
  public DeviceReadings getDeviceReadingRange(
    String deviceName, 
    Instant fromInclusive, 
    Instant toInclusive) throws DatabaseUnavailableException {
    responded();
    List<Reading> readings;
    try {
      readings = dbo.findRange(deviceName, fromInclusive, toInclusive);
    } catch (DatabaseOperationException e) {
      logServiceException(e, "Reading device range");
      throw new DatabaseUnavailableException();
    }
    return new DeviceReadings(deviceName, fromInclusive, toInclusive, readings);
  }

  /** (non-Javadoc)
   * @see com.arizonaedwards.practice.devicehealth.service.DeviceHealthService#getServiceHealth()
   */
  @Override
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
      Duration.between(settingsProvider.serverStartInstant(), now()).getSeconds(),
      databaseStatus,
      responsesAnswered
    );
  }

  private DeviceHealthStatus temperatureStatus(double temperature) {
    return temperature < settingsProvider.serverSettings().minimumTemperature() || temperature > settingsProvider.serverSettings().maximumTemperature() ?
      DeviceHealthStatus.UNHEALTHY : DeviceHealthStatus.HEALTHY;
  }

  private DeviceHealthStatus readingStatus(Reading reading) {
    Duration age = Duration.between(reading.timestamp(), now());
    Duration maxAge = Duration.ofSeconds(settingsProvider.serverSettings().offlineThresholdSeconds());
    boolean offline = age.compareTo(maxAge) > 0;
    return offline ? DeviceHealthStatus.OFFLINE : temperatureStatus(reading.temperature());
  }

  private void logServiceException(Exception e, String location) {
    if (serviceLogger != null) {
      if (settingsProvider.serverSettings().logSanitizedContent()) {
        serviceLogger.logServiceException(e, location);
      }
    }
  }
}
