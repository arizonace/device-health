package com.arizonaedwards.practice.devicehealth.persistence;

import java.time.Instant;

public class ReadingEntity {
  private Long readingId;
  private String deviceName;
  private Instant timestamp;
  private double value;

  public ReadingEntity (Long readingId, String deviceName, Instant timestamp, double value) {
    this.readingId = readingId;
    this.deviceName = deviceName;
    this.timestamp = timestamp;
    this.value = value;
  }

  public Long getReadingId() {
    return readingId;
  }

  public void setReadingId(Long readingId) {
    this.readingId = readingId;
  }

  public String getDeviceName() {
    return deviceName;
  }

  public void setDeviceName(String deviceName) {
    this.deviceName = deviceName;
  }

  public Instant getTimestamp() {
    return timestamp;
  }

  public void setTimestamp(Instant timestamp) {
    this.timestamp = timestamp;
  }

  public double getValue() {
    return value;
  }

  public void setValue(double value) {
    this.value = value;
  }
}
