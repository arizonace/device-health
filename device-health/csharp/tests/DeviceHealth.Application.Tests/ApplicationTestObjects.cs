namespace DeviceHealth.Application.Tests;

public class ApplicationTestObjects
{
  public const double MIN_TEMP = 0.0;
  public const double MAX_TEMP = 100.0;
  public const double GOOD_TEMP = (MIN_TEMP + MAX_TEMP) / 2.0;
  public const double LOW_TEMP = MIN_TEMP - 1.0;
  public const double HIGH_TEMP = MAX_TEMP + 1.0;
  public const int OFFLINE_THRESHOLD_SECONDS = 300;
  public const int POSTING_PERIOD_SECONDS = 60; 
  public const string STATION_IDENTIFIER = "test-station";
  public const bool LOG_SANITIZED_CONTENT = false;  
}