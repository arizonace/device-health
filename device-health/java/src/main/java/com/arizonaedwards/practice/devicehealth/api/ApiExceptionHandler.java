package com.arizonaedwards.practice.devicehealth.api;

import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.ExceptionHandler;
import org.springframework.web.bind.annotation.RestControllerAdvice;

import com.arizonaedwards.practice.devicehealth.api.dto.ApiError;
import com.arizonaedwards.practice.devicehealth.api.dto.ErrorEnvelope;
import com.arizonaedwards.practice.devicehealth.exception.DatabaseUnavailableException;
import com.arizonaedwards.practice.devicehealth.exception.ReadingNotFoundException;

@RestControllerAdvice 
public class ApiExceptionHandler {

  @ExceptionHandler(DatabaseUnavailableException.class)
  public ResponseEntity<ErrorEnvelope> databaseUnavailable(
    DatabaseUnavailableException exception) {
      ApiError error = new ApiError(
        "DATABASE_UNAVAILABLE",
      "The service is temporarily unavailable.");

      return ResponseEntity.status(HttpStatus.SERVICE_UNAVAILABLE).body(new ErrorEnvelope(error));
    }

  @ExceptionHandler(ReadingNotFoundException.class)
  public ResponseEntity<ErrorEnvelope> readingNotFound(
    ReadingNotFoundException exception) {
      ApiError error = new ApiError(
        "READING_NOT_FOUND",
      "No reading was found for the device.");

      return ResponseEntity.status(HttpStatus.NOT_FOUND).body(new ErrorEnvelope(error));
    }
}
