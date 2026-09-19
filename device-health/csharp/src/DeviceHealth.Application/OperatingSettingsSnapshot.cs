using DeviceHealth.Domain;

namespace DeviceHealth.Application;

// This is the immutable settings snapshot that components will receive and use internally from the settings provider. 
// Every member is guaranteed to be set and valid. Data from live sources as well as defaults will be coalesced into 
// this final authority on settings.
public sealed record OperatingSettingsSnapshot : IHealthThresholds
{
  public double MinimumTemperature {get;}
  public double MaximumTemperature {get;}
  public int OfflineThresholdSeconds {get;}  
  public TimeSpan OfflineThreshold {get;}
  public int PostingPeriodSeconds {get;}
  public string StationIdentifier {get;}
  public bool LogSanitizedContent {get;}

  public OperatingSettingsSnapshot(
    double minimumTemperature, 
    double maximumTemperature, 
    int offlineThresholdSeconds,
    int postingPeriodSeconds,
    string stationIdentifier, 
    bool logSanitizedContent)
  {
    List<string> problems = new List<string>();
    if (!double.IsFinite(minimumTemperature)) { problems.Add("MinimumTemperature must be a valid number."); }
    if (!double.IsFinite(maximumTemperature)) { problems.Add("MaximumTemperature must be a valid number."); }
    if (double.IsFinite(minimumTemperature) && double.IsFinite(maximumTemperature) && minimumTemperature > maximumTemperature)
    {
      problems.Add("MinimumTemperature must not be greather than MaximumTemperature.");
    }
    if (offlineThresholdSeconds <= 0) { problems.Add("OfflineThresholdSeconds must be positive."); }
    if (postingPeriodSeconds <= 0) { problems.Add("PostingPeriodSeconds must be positive."); }
    if (string.IsNullOrWhiteSpace(stationIdentifier)) { problems.Add("StationIdentifier must have content."); }
    if (problems.Count > 0)
    {
      throw new ArgumentException(string.Join(" ", problems));
    }
    MinimumTemperature = minimumTemperature;
    MaximumTemperature = maximumTemperature;
    OfflineThresholdSeconds = offlineThresholdSeconds;
    OfflineThreshold = TimeSpan.FromSeconds(offlineThresholdSeconds);
    PostingPeriodSeconds = postingPeriodSeconds;
    StationIdentifier = stationIdentifier;
    LogSanitizedContent = logSanitizedContent;
  }
}