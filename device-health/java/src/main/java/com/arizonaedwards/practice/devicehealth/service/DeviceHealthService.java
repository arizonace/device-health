package com.arizonaedwards.practice.devicehealth.service;

import java.time.Instant;
import java.util.Optional;

import com.arizonaedwards.practice.devicehealth.domain.DeviceHealth;
import com.arizonaedwards.practice.devicehealth.domain.DeviceReading;
import com.arizonaedwards.practice.devicehealth.domain.DeviceReadings;
import com.arizonaedwards.practice.devicehealth.domain.ServiceHealth;
import com.arizonaedwards.practice.devicehealth.exception.DatabaseUnavailableException;

public interface DeviceHealthService {

  DeviceReading recordReading(String deviceName, double temperature) throws DatabaseUnavailableException;

  DeviceHealth getDeviceHealth(String deviceName) throws DatabaseUnavailableException;

  Optional<DeviceReading> getDeviceReading(String deviceName) throws DatabaseUnavailableException;

  DeviceReadings getDeviceReadingRange(
      String deviceName,
      Instant fromInclusive,
      Instant toInclusive) throws DatabaseUnavailableException;

  ServiceHealth getServiceHealth();

}