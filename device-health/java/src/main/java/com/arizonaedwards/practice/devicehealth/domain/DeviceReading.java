package com.arizonaedwards.practice.devicehealth.domain;

public record DeviceReading(
  String deviceName, 
  Reading reading
) { }
