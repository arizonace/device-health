package com.arizonaedwards.practice.devicehealth.configuration;

import java.io.IOException;
import java.nio.file.Files;
import java.nio.file.Path;
import java.nio.file.attribute.FileTime;
import java.time.Clock;
import java.time.Instant;


import org.springframework.stereotype.Component;

@Component 
public class DeviceHealthSettingsProviderImpl implements DeviceHealthSettingsProvider {
  private static final String DEFAULT_CONF_PATH = "~/.config/azonelayer/Practice/DeviceHealth/devicehealth.conf";
  
  private static final ServiceSettings DEFAULT_SETTINGS = new ServiceSettings(
      /* minimumTemperature */ 0.0,
      /* maximumTemperature */ 100.0,
      /* postingPeriodSeconds */ 60,
      /* offlineThresholdSeconds */ 180,
      /* stationIdentifier */ "undefined-station",
      /* logSanitizedContent */ false
  );
  private static final ServiceSettings EMPTY_SETTINGS = new ServiceSettings(
      /* minimumTemperature */ null,
      /* maximumTemperature */ null,
      /* postingPeriodSeconds */ null,
      /* offlineThresholdSeconds */ null,
      /* stationIdentifier */ null,
      /* logSanitizedContent */ null
  );

  private final Instant serverStartInstant;
  private String confPathString = DEFAULT_CONF_PATH;
  private Path confPath;
  private ServiceSettings configuredSettings = EMPTY_SETTINGS;
  private FileTime confLastLoadModifyTime = null;  
  private volatile ServiceSettings currentSettings = DEFAULT_SETTINGS;

  public DeviceHealthSettingsProviderImpl(Clock clock) {
    this.serverStartInstant = Instant.now(clock);
    confPath = parsePath(confPathString);
    updateConf(confPath);
  }

  @Override
  public ServiceSettings serverSettings() { 
    updateConf(confPath);
    return currentSettings;
  }


  @Override
  public Instant serverStartInstant() {
    return this.serverStartInstant;
  }


  // === INTERNAL FUNCTIONS ===
  private <T> T coalesceSetting(T newValue, T defaultValue) {
    return newValue != null ? newValue : defaultValue;
  }

  private ServiceSettings coalesceSettings(ServiceSettings newSettings, ServiceSettings defaultSettings) {
      return new ServiceSettings(
        coalesceSetting(newSettings.minimumTemperature(), defaultSettings.minimumTemperature()),
        coalesceSetting(newSettings.maximumTemperature(), defaultSettings.maximumTemperature()),
        coalesceSetting(newSettings.postingPeriodSeconds(), defaultSettings.postingPeriodSeconds()),
        coalesceSetting(newSettings.offlineThresholdSeconds(), defaultSettings.offlineThresholdSeconds()),
        coalesceSetting(newSettings.stationIdentifier(), defaultSettings.stationIdentifier()),
        coalesceSetting(newSettings.logSanitizedContent(), defaultSettings.logSanitizedContent()));
    }

    private Path parsePath(String pathString) {
      if (pathString.startsWith("~/")) {
        pathString =  System.getProperty("user.home") + pathString.substring(2);        
      }
      return Path.of(pathString);
    }

    private FileTime getPathModifiedTime(Path path){
      if (Files.exists(path)) {
        try {
          return Files.getLastModifiedTime(path);
        } catch (IOException e) {
          return null;
        }
      }
      return null;
    }

    private void updateConf(Path confPath) {
      FileTime confDiskModifyTime = getPathModifiedTime(confPath);
      if (confDiskModifyTime != null && (confLastLoadModifyTime == null || confDiskModifyTime.compareTo(confLastLoadModifyTime) > 0)) {
        confLastLoadModifyTime = confDiskModifyTime;

        Double minimumTemperature = null;
        Double maximumTemperature = null;
        Integer postingPeriodSeconds = null;
        Integer offlineThresholdSeconds = null;
        String stationIdentifier = null;
        Boolean logSanitizedContent = null;

        try {
          for (String rawLine : Files.readAllLines(confPath)) {
            String line = rawLine.trim();
            if (line.isEmpty() || line.startsWith("#") || line.startsWith(";")) {
              continue;
            }

            int equalsIndex = line.indexOf('=');
            if (equalsIndex < 0) {
              continue;
            }

            String key = line.substring(0, equalsIndex).trim();
            String value = line.substring(equalsIndex + 1).trim();

            try {
              switch (key) {
                case "temperature_minimum" -> minimumTemperature = Double.parseDouble(value);
                case "temperature_maximum" -> maximumTemperature = Double.parseDouble(value);
                case "posting_period_seconds" -> postingPeriodSeconds = Integer.parseInt(value);
                case "offline_threshold_seconds" -> offlineThresholdSeconds = Integer.parseInt(value);
                case "station_identifier" -> stationIdentifier = value;
                case "log_sanitized_content" -> logSanitizedContent = Boolean.parseBoolean(value);
                default -> { }
              }
            } catch (Exception e) {
              // don't let an exception on one line interrupt parsing of the other lines.
            }
          }
        } catch (IOException | NumberFormatException e) {
          minimumTemperature = null;
          maximumTemperature = null;
          postingPeriodSeconds = null;
          offlineThresholdSeconds = null;
          stationIdentifier = null;
          logSanitizedContent = null;
        }


        ServiceSettings newSettings = new ServiceSettings(
            minimumTemperature,
            maximumTemperature,
            postingPeriodSeconds,
            offlineThresholdSeconds,
            stationIdentifier,
            logSanitizedContent);
         if (validateConfiguration(newSettings)) {
           configuredSettings = newSettings;
           currentSettings = coalesceSettings(configuredSettings, DEFAULT_SETTINGS);
         }
      }
    }

    private boolean validateConfiguration(ServiceSettings newSettings) {
      ServiceSettings effectiveSettings = coalesceSettings(newSettings, DEFAULT_SETTINGS);
      if (effectiveSettings.minimumTemperature() > effectiveSettings.maximumTemperature()) { return false;}
      if (effectiveSettings.offlineThresholdSeconds() < 60 || effectiveSettings.offlineThresholdSeconds() > 3600) { return false;}
      if (effectiveSettings.postingPeriodSeconds() < 10 || effectiveSettings.postingPeriodSeconds() > 3600) { return false;}
      if (effectiveSettings.stationIdentifier().isEmpty() || effectiveSettings.stationIdentifier().isBlank()) {return false;}
      return true;
    }
}  

