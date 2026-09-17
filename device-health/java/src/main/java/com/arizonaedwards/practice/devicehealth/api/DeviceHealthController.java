package com.arizonaedwards.practice.devicehealth.api;

import java.time.Instant;
import java.util.Optional;

import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestBody;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;

import com.arizonaedwards.practice.devicehealth.api.dto.DeviceHealthResponse;
import com.arizonaedwards.practice.devicehealth.api.dto.DeviceReadingResponse;
import com.arizonaedwards.practice.devicehealth.api.dto.DeviceReadingsResponse;
import com.arizonaedwards.practice.devicehealth.api.dto.PostReadingRequest;
import com.arizonaedwards.practice.devicehealth.api.dto.ReadingResponse;
import com.arizonaedwards.practice.devicehealth.domain.DeviceHealth;
import com.arizonaedwards.practice.devicehealth.domain.DeviceHealthStatus;
import com.arizonaedwards.practice.devicehealth.domain.DeviceReading;
import com.arizonaedwards.practice.devicehealth.domain.DeviceReadings;
import com.arizonaedwards.practice.devicehealth.exception.DatabaseUnavailableException;
import com.arizonaedwards.practice.devicehealth.exception.ReadingNotFoundException;
import com.arizonaedwards.practice.devicehealth.service.DeviceHealthService;

@RestController 
@RequestMapping(path = "/devices", produces = "application/json")
public class DeviceHealthController {
  private final DeviceHealthService service;

  public DeviceHealthController(DeviceHealthService service) {
    this.service = service;
  }

  @GetMapping("/{deviceName}/reading")
  public ResponseEntity<DeviceReadingResponse> getDeviceReading(@PathVariable String deviceName) 
    throws DatabaseUnavailableException, ReadingNotFoundException {
    Optional<DeviceReading> result = service.getDeviceReading(deviceName);

    if (result.isEmpty()) {
      throw new ReadingNotFoundException();
    }

    return ResponseEntity.status(HttpStatus.OK).body(new DeviceReadingResponse(
      deviceName,
      new ReadingResponse(
        result.get().reading().temperature(),
        result.get().reading().timestamp())));
  }

  @GetMapping("/{deviceName}/health")
  public ResponseEntity<DeviceHealthResponse> getDeviceHealth(@PathVariable String deviceName) 
    throws DatabaseUnavailableException {
    DeviceHealth result = service.getDeviceHealth(deviceName);

    return ResponseEntity.status(HttpStatus.OK).body(new DeviceHealthResponse(
      deviceName,
      result.status(),
      result.status() == DeviceHealthStatus.UNKNOWN ? null :
      new ReadingResponse(
        result.lastReadingIfKnown().temperature(),
        result.lastReadingIfKnown().timestamp())));
  }

  @GetMapping("/{deviceName}/readings")
  public ResponseEntity<DeviceReadingsResponse> getDeviceReadings(
    @PathVariable String deviceName,
    @RequestParam Instant fromInclusive,
    @RequestParam Instant toInclusive) 
    throws DatabaseUnavailableException {
    DeviceReadings result = service.getDeviceReadingRange(deviceName, fromInclusive, toInclusive);

    return ResponseEntity.status(HttpStatus.OK).body(new DeviceReadingsResponse(
      deviceName,
      result.readings().stream()
      .map(r -> new ReadingResponse(r.temperature(), r.timestamp())).toList()));
  }  

  @PostMapping("/{deviceName}/readings")
  public ResponseEntity<DeviceReadingResponse> recordDeviceReading(
    @PathVariable String deviceName,
    @RequestBody PostReadingRequest reading) 
    throws DatabaseUnavailableException, ReadingNotFoundException {
    DeviceReading result = service.recordReading(deviceName, reading.temperature());

    return ResponseEntity.status(HttpStatus.CREATED).body(new DeviceReadingResponse(
      deviceName,
      new ReadingResponse(
        result.reading().temperature(),
        result.reading().timestamp())));
  }

}

