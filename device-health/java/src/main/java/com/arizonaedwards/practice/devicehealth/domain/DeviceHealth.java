package com.arizonaedwards.practice.devicehealth.domain;

public record DeviceHealth(
    String deviceName,
    DeviceHealthStatus status,
    Reading lastReadingIfKnown        // May be null if status is UNKNOWN
) { }