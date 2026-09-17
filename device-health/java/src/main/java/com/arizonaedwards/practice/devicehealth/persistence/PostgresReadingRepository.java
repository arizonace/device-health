package com.arizonaedwards.practice.devicehealth.persistence;

import java.time.Instant;
import java.util.List;
import java.util.Optional;

import org.springframework.stereotype.Repository;

import com.arizonaedwards.practice.devicehealth.domain.Reading;

@Repository 
public class PostgresReadingRepository implements ReadingRepository {

  @Override
  public Optional<Reading> findCurrent(String deviceName) throws DatabaseOperationException {
    // TODO Auto-generated method stub
    throw new UnsupportedOperationException("Unimplemented method 'findCurrent'");
  }

  @Override
  public List<Reading> findRange(String deviceName, Instant fromInclusive, Instant toInclusive)
      throws DatabaseOperationException {
    // TODO Auto-generated method stub
    throw new UnsupportedOperationException("Unimplemented method 'findRange'");
  }

  @Override
  public Reading record(String deviceName, double temperature, Instant timestamp) throws DatabaseOperationException {
    // TODO Auto-generated method stub
    throw new UnsupportedOperationException("Unimplemented method 'record'");
  }

}
