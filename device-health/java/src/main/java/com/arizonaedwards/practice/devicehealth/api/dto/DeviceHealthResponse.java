package com.arizonaedwards.practice.devicehealth.api.dto;

import com.arizonaedwards.practice.devicehealth.domain.DeviceHealthStatus;
import com.fasterxml.jackson.annotation.JsonInclude;

@JsonInclude(JsonInclude.Include.NON_NULL)
public record DeviceHealthResponse(
  String device,
  DeviceHealthStatus status,
  ReadingResponse lastReadingIfKnown 
) { }
