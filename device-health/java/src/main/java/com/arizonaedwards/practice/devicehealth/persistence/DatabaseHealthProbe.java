package com.arizonaedwards.practice.devicehealth.persistence;

import com.arizonaedwards.practice.devicehealth.domain.DatabaseUnavailableException;

public interface DatabaseHealthProbe {
  void check() throws DatabaseUnavailableException;
}
