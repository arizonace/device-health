package com.arizonaedwards.practice.devicehealth.domain;

import java.time.Instant;

public record ServiceHealth(
  SimpleStatus status,
  String stationIdentifier,
  Instant now,
  Long uptimeSeconds,
  SimpleStatus database,
  Long responsesAnswered
) { }
