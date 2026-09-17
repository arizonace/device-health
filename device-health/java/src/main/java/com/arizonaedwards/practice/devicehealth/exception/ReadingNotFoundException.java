package com.arizonaedwards.practice.devicehealth.exception;

public class ReadingNotFoundException extends Exception {
  public ReadingNotFoundException() {
    super("No reading was found for the device");
  }
}
