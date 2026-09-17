package com.arizonaedwards.practice.devicehealth.domain;

import java.time.Instant;
import java.util.List;

public record DeviceReadings(
  String deviceName, 
  Instant fromInclusive,
  Instant toInclusive,
  List<Reading> readings
) { }
