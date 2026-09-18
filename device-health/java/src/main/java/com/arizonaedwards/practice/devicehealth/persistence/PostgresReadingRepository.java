package com.arizonaedwards.practice.devicehealth.persistence;

import java.time.Instant;
import java.util.List;
import java.util.Optional;

import org.springframework.stereotype.Repository;

import com.arizonaedwards.practice.devicehealth.domain.Reading;
import com.arizonaedwards.practice.devicehealth.persistence.jpa.SpringDataReadingRepository;

@Repository 
public class PostgresReadingRepository implements ReadingRepository {

  private SpringDataReadingRepository sdr;

  public PostgresReadingRepository(SpringDataReadingRepository springDataRepository) {
    this.sdr = springDataRepository;
  }

  @Override
  public Optional<Reading> findCurrent(String deviceName) throws DatabaseOperationException {
    try {
      Optional<ReadingEntity> entityOptional = sdr.findFirstByDeviceNameOrderByReadingIdDesc(deviceName);
      if (entityOptional.isEmpty()) {
        return Optional.empty();
      }
      ReadingEntity entity = entityOptional.get();
      return Optional.of(new Reading(entity.getValue(), entity.getTimestamp()));
    } catch (Exception e) {
      throw new DatabaseOperationException(e);
    }
  }

  @Override
  public List<Reading> findRange(String deviceName, Instant fromInclusive, Instant toInclusive)
      throws DatabaseOperationException {
    try {
      List<ReadingEntity> readingList = sdr.findByDeviceNameAndTimestampBetweenOrderByTimestampAsc(deviceName, fromInclusive, toInclusive);
      return readingList.stream().map(r -> new Reading(r.getValue(), r.getTimestamp())).toList();

    } catch (Exception e) {
      throw new DatabaseOperationException(e);
    }
  }
   
  @Override
  public Reading record(String deviceName, double temperature, Instant timestamp) throws DatabaseOperationException {
    try {
      ReadingEntity entity = sdr.save(new ReadingEntity(deviceName, timestamp, temperature));
      return new Reading(entity.getValue(), entity.getTimestamp());

    } catch (Exception e) {
      throw new DatabaseOperationException(e);
    }
  }
}
