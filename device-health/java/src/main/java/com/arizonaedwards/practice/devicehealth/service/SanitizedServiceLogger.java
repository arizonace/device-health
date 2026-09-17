package com.arizonaedwards.practice.devicehealth.service;

public interface SanitizedServiceLogger {
  void logServiceException(Exception e, String context);
}
