package com.arizonaedwards.practice.devicehealth.persistence;

import java.io.Serializable;
import java.time.Instant;

import jakarta.persistence.Column;
import jakarta.persistence.Entity;
import jakarta.persistence.GeneratedValue;
import jakarta.persistence.GenerationType;
import jakarta.persistence.Id;
import jakarta.persistence.Table;

@Entity
@Table(name = "readings")
public class ReadingEntity implements Serializable {
  @Id
  @GeneratedValue(strategy = GenerationType.IDENTITY)
  @Column(name = "reading_id")
  private Long readingId;

  @Column(name = "device_name", nullable = false, length = 64)
  private String deviceName;

  @Column(name = "timestamp", nullable = false)
  private Instant timestamp;

  @Column(name = "value", nullable = false)
  private double value;

  protected ReadingEntity() {

  }

  public ReadingEntity (String deviceName, Instant timestamp, double value) {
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
