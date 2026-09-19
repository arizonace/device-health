namespace DeviceHealth.Application;

// This class contain an incomplete collection of source values that can be merged with 
// defaults and other sources to form a complete authorative snapshot.
public class OperatingSettingsData
{
  public double? MinimumTemperature {get; set;}
  public double? MaximumTemperature {get; set;}
  public int? OfflineThresholdSeconds {get; set;}  

  public string? StationName {get; set;}

  public bool? LogSanitizedContent {get; set;}  
}
