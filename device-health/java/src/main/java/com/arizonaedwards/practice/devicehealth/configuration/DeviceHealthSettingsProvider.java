package com.arizonaedwards.practice.devicehealth.configuration;

import java.time.Instant;

public interface DeviceHealthSettingsProvider {
  ServiceSettings serverSettings();
  Instant serverStartInstant();
}
