package com.arizonaedwards.practice.devicehealth.domain;

public class DatabaseUnavailableException extends Exception { 
  public DatabaseUnavailableException() {
    super("Database Unreachable");
  }
}
