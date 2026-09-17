package com.arizonaedwards.practice.devicehealth.domain;

import java.time.Instant;

public record Reading(
    double temperature,
    Instant timestamp
) { }