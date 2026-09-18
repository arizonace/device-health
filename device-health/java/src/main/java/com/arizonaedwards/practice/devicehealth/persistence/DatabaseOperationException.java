package com.arizonaedwards.practice.devicehealth.persistence;

public class DatabaseOperationException extends Exception {
  public DatabaseOperationException(String message) {
    super(message);
  }
  public DatabaseOperationException(Exception inner) {
    super(inner);
  }
}
