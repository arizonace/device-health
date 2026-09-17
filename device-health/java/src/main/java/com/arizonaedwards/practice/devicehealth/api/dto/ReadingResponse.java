package com.arizonaedwards.practice.devicehealth.api.dto;

import java.time.Instant;

public record ReadingResponse(
  double temperature,
  Instant timestamp
) { }
