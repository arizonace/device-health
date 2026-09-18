package com.arizonaedwards.practice.devicehealth.persistence.jpa;

import java.time.Instant;
import java.util.List;
import java.util.Optional;

import org.springframework.data.jpa.repository.JpaRepository;

import com.arizonaedwards.practice.devicehealth.persistence.ReadingEntity;

public interface SpringDataReadingRepository extends JpaRepository<ReadingEntity, Long> {
  Optional<ReadingEntity> findFirstByDeviceNameOrderByReadingIdDesc(String deviceName);
  List<ReadingEntity> findByDeviceNameAndTimestampBetweenOrderByTimestampAsc(String deviceName, Instant fromInclusive, Instant toInclusive);
}
