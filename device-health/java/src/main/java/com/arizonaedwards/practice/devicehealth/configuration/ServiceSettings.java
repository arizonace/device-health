package com.arizonaedwards.practice.devicehealth.configuration;

public record ServiceSettings(
  Double minimumTemperature,
  Double maximumTemperature,
  Integer postingPeriodSeconds,
  Integer offlineThresholdSeconds,
  String stationIdentifier,
  Boolean logSanitizedContent
) { }
