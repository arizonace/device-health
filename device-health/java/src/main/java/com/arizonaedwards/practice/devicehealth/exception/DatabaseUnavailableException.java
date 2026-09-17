package com.arizonaedwards.practice.devicehealth.exception;

public class DatabaseUnavailableException extends Exception { 
  public DatabaseUnavailableException() {
    super("Database Unreachable");
  }
}
