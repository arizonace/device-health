package com.arizonaedwards.practice.devicehealth.api.dto;

public enum ApiErrorEnum {
  VALIDATION_ERROR(400),
  READING_NOT_FOUND(404),
  READING_TIMESTAMP_CONFLICT(409),
  INTERNAL_ERROR(500),
  DATABASE_UNAVAILABLE(503);

  ApiErrorEnum(int httpCode) {
  }
}
