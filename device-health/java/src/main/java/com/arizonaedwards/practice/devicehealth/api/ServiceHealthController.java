package com.arizonaedwards.practice.devicehealth.api;

import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestMapping;
import org.springframework.web.bind.annotation.RestController;

import com.arizonaedwards.practice.devicehealth.api.dto.ServiceHealthResponse;
import com.arizonaedwards.practice.devicehealth.domain.ServiceHealth;
import com.arizonaedwards.practice.devicehealth.domain.SimpleStatus;
import com.arizonaedwards.practice.devicehealth.service.DeviceHealthService;

@RestController
@RequestMapping(path = "/health", produces = "application/json")
public class ServiceHealthController {
  private final DeviceHealthService service;

  public ServiceHealthController(DeviceHealthService service) {
    this.service = service;
  }

    @GetMapping
    public ResponseEntity<ServiceHealthResponse> getServiceHealth() {
      ServiceHealth result = service.getServiceHealth();

    HttpStatus healthHttpCode = result.status() == SimpleStatus.UP && result.database() == SimpleStatus.UP 
      ?  HttpStatus.OK : HttpStatus.SERVICE_UNAVAILABLE;

    return ResponseEntity.status(healthHttpCode).body(new ServiceHealthResponse(
      result.status(),
      result.stationIdentifier(),
      result.now(),
      result.uptimeSeconds(),
      result.database(),
      result.responsesAnswered()));
    }
}
