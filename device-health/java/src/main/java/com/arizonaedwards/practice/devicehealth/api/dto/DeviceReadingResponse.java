package com.arizonaedwards.practice.devicehealth.api.dto;

public record DeviceReadingResponse(
  String device,
  ReadingResponse reading
) { }
