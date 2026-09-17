package com.arizonaedwards.practice.devicehealth.configuration;

public record DeviceHealthServiceSettings(
  double minimumTemperature,
  double maximumTemperature,
  int postingPeriodSeconds,
  int offlineThresholdSeconds,
  String stationIdentifier,
  int serverPort,
  String logLocation,
  boolean logSanitizedContent
) {}


