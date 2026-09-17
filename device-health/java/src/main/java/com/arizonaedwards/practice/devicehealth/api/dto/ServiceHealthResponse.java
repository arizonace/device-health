package com.arizonaedwards.practice.devicehealth.api.dto;

import java.time.Instant;

import com.arizonaedwards.practice.devicehealth.domain.SimpleStatus;

public record ServiceHealthResponse(
  SimpleStatus SimpleStatus,
  String stationIdentifier,
  Instant now,
  Long uptimeSeconds,
  SimpleStatus database,
  Long responsesAnswered
) 
{ }
