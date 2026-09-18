using System.Collections;

namespace DeviceHealth.Domain;

public sealed class HealthThresholds
{
  public const double MIN_MIN_TEMPERATURE = -200.0;
  public const double MAX_MAX_TEMPERATURE = 50000.0;
  public const int MIN_OFFLINE_THRESHOLD = 10;
  public const int MAX_OFFLINE_THRESHOLD = 7200;
  public const int MIN_POSTING_INTERVAL = 10;
  public const int MAX_POSTING_INTERVAL = 3600;
  
  public double MinimumTemperature {get;}
  public double MaximumTemperature {get;}
  public int OfflineThresholdSeconds {get;}
  public int PostingIntervalSeconds {get;}
  public TimeSpan OfflineThreshold {get;}


  public HealthThresholds(double minimumTemperature, double maximumTemperature, int offlineThresholdSeconds, int postingIntervalSeconds)
  {
    List<string> problems = ValidateThresholds(minimumTemperature, maximumTemperature, offlineThresholdSeconds, postingIntervalSeconds);
    if (problems.Count > 0)
    {
      throw new ArgumentException(string.Join("; ", problems));
    }
    MinimumTemperature = minimumTemperature;
    MaximumTemperature = maximumTemperature;
    OfflineThresholdSeconds = offlineThresholdSeconds;
    PostingIntervalSeconds = postingIntervalSeconds;
    OfflineThreshold = TimeSpan.FromSeconds(offlineThresholdSeconds);
  }

  // Public Utitlity functions as this class is also the authority on allowable configured and accepted values.

  public bool isHealthyTemperature(double temperature)
  {
    return temperature >= MinimumTemperature && temperature <= MaximumTemperature;
  }

  public static List<string> ValidateThresholds(double minimumTemperature, double maximumTemperature, int offlineThresholdSeconds, int postingIntervalSeconds)
  {
    List<string> problems = [];

    if (!double.IsFinite(minimumTemperature))
    {
      problems.Add("MinimumTemperature must be finite.");
    }
    else
    {
      if (minimumTemperature < MIN_MIN_TEMPERATURE) 
      { 
        problems.Add("minimumTemperature is below minimum configurable temperature.");
      }          
    }
    if (!double.IsFinite(maximumTemperature))
    {
      problems.Add("MaximumTemperature must be finite.");
    }
    else
    {
      if (maximumTemperature > MAX_MAX_TEMPERATURE) 
      { 
        problems.Add("maximumTemperature is above maximum configurable temperature.");
      }          
    }
    if (double.IsFinite(minimumTemperature) && double.IsFinite(maximumTemperature))
    {
      if (minimumTemperature > maximumTemperature) 
      { 
        problems.Add("MinimumTemperature is greather than MaximumTemperature"); 
      }      
    }
    if (postingIntervalSeconds < MIN_POSTING_INTERVAL || postingIntervalSeconds > MAX_POSTING_INTERVAL)
    {
       problems.Add("PostingIntervalSeconds is out of range."); 
    }
    if (offlineThresholdSeconds < MIN_OFFLINE_THRESHOLD || offlineThresholdSeconds > MAX_OFFLINE_THRESHOLD) 
    { 
      problems.Add("OfflineThresholdSeconds is out of range.");
    }    
    return problems;
  }
}