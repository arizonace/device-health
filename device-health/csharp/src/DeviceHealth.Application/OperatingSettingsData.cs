namespace DeviceHealth.Application;

// This class contain an incomplete collection of source values that can be merged with 
// defaults and other sources to form a complete authorative snapshot.
public class OperatingSettingsData
{
  public double? MinimumTemperature {get; set;}
  public double? MaximumTemperature {get; set;}
  public int? OfflineThresholdSeconds {get; set;}  

  public int? PostingPeriodSeconds {get; set;}  
  public string? StationIdentifier {get; set;}

  public bool? LogSanitizedContent {get; set;}  

  public bool Quorum()
  {
    return MinimumTemperature != null 
        && MaximumTemperature != null
        && OfflineThresholdSeconds != null
        && PostingPeriodSeconds != null
        && StationIdentifier != null;    
  }
  public bool Bingo()
  {
    return LogSanitizedContent != null && Quorum();
  }

  public string GetMissingRequiredFields()
  {
    List<string> missing = new List<string>();
    if (MinimumTemperature == null) {missing.Add("minimum_temperature");}
    if (MaximumTemperature == null) {missing.Add("maximum_temperature");}
    if (OfflineThresholdSeconds == null) {missing.Add("offline_threshold_seconds");}
    if (PostingPeriodSeconds == null) {missing.Add("posting_period_seconds");}
    if (StationIdentifier == null) {missing.Add("station_identifier");}
    return string.Join(", ", missing);
  }
}
