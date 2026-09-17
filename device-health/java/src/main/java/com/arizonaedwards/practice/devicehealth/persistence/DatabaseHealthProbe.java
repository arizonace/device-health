package com.arizonaedwards.practice.devicehealth.persistence;

import com.arizonaedwards.practice.devicehealth.exception.DatabaseUnavailableException;

public interface DatabaseHealthProbe {
  void check() throws DatabaseUnavailableException;
}
