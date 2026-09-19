using DeviceHealth.Domain;

namespace DeviceHealth.Application;

// This is the immutable settings snapshot that components will receive and use internally from the settings provider. 
// Every member is guaranteed to be set and valid. Data from live sources as well as defaults will be coalesced into 
// this final authority on settings.
public sealed record OperatingSettingsSnapshot : IHealthThresholds
{
  private readonly HealthThresholds healthThresholds;

  public double MinimumTemperature => healthThresholds.MinimumTemperature;
  public double MaximumTemperature => healthThresholds.MaximumTemperature;
  public int OfflineThresholdSeconds => healthThresholds.OfflineThresholdSeconds;
  public TimeSpan OfflineThreshold => healthThresholds.OfflineThreshold;
  public HealthThresholds InnerHealthThresholds => healthThresholds;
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
    healthThresholds = new HealthThresholds(minimumTemperature, maximumTemperature, offlineThresholdSeconds);
    List<string> problems = new List<string>();
    if (postingPeriodSeconds <= 0) { problems.Add("PostingPeriodSeconds must be positive."); }
    if (string.IsNullOrWhiteSpace(stationIdentifier)) { problems.Add("StationIdentifier must have content."); }
    if (problems.Count > 0)
    {
      throw new ArgumentException(string.Join(" ", problems));
    }
    PostingPeriodSeconds = postingPeriodSeconds;
    StationIdentifier = stationIdentifier;
    LogSanitizedContent = logSanitizedContent;
  }
}
