package com.arizonaedwards.practice.devicehealth.configuration;

import java.time.Instant;

public record ServiceSettings(
  double minimumTemperature,
  double maximumTemperature,
  int postingPeriodSeconds,
  int offlineThresholdSeconds,
  String stationIdentifier,
  int serverPort,
  String logLocation,
  boolean logSanitizedContent,
  Instant serverStartInstant
) { }
