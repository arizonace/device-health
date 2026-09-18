package com.arizonaedwards.practice.devicehealth.persistence;

import javax.sql.DataSource;

import org.springframework.stereotype.Component;

import com.arizonaedwards.practice.devicehealth.exception.DatabaseUnavailableException;

@Component 
public class PostgresDatabaseHealthProbe implements DatabaseHealthProbe {

  private DataSource dataSource;

  public PostgresDatabaseHealthProbe(DataSource dataSource) {
    this.dataSource = dataSource;
  }

  @Override
  public void check() throws DatabaseUnavailableException {
    try {
      dataSource.getConnection().nativeSQL("select 1;");

    } catch (Exception e) {
      throw new DatabaseUnavailableException();
    }
  }
}
