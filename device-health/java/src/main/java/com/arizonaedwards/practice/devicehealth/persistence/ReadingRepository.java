package com.arizonaedwards.practice.devicehealth.persistence;

import java.time.Instant;
import java.util.List;
import java.util.Optional;

import com.arizonaedwards.practice.devicehealth.domain.Reading;

public interface ReadingRepository {
  Optional<Reading> findCurrent(String deviceName);
  List<Reading> findRange(String deviceName, Instant fromInclusive, Instant toInclusive);
  Reading record(String deviceName, double temperature, Instant timestamp);
}
