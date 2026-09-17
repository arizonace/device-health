package com.arizonaedwards.practice.devicehealth.persistence;

import org.springframework.stereotype.Component;

import com.arizonaedwards.practice.devicehealth.exception.DatabaseUnavailableException;

@Component 
public class PostgresDatabaseHealthProbe implements DatabaseHealthProbe {

  @Override
  public void check() throws DatabaseUnavailableException {
    // TODO Auto-generated method stub
    throw new UnsupportedOperationException("Unimplemented method 'check'");
  }

}
