using System.Collections;

namespace DeviceHealth.Domain;

public sealed class HealthThresholds : IHealthThresholds
{
 
  public double MinimumTemperature {get;}
  public double MaximumTemperature {get;}
  public int OfflineThresholdSeconds {get;}
  public TimeSpan OfflineThreshold {get;}

  public HealthThresholds(double minimumTemperature, double maximumTemperature, int offlineThresholdSeconds)
  {
    List<string> problems = ValidateThresholds(minimumTemperature, maximumTemperature, offlineThresholdSeconds);
    if (problems.Count > 0)
    {
      throw new ArgumentException(string.Join("; ", problems));
    }
    MinimumTemperature = minimumTemperature;
    MaximumTemperature = maximumTemperature;
    OfflineThresholdSeconds = offlineThresholdSeconds;
    OfflineThreshold = TimeSpan.FromSeconds(offlineThresholdSeconds);
  }

  // Public Utitlity functions as this class is also the authority on allowable configured and accepted values.

  public bool IsHealthyTemperature(double temperature)
  {
    return temperature >= MinimumTemperature && temperature <= MaximumTemperature;
  }

  public static List<string> ValidateThresholds(double minimumTemperature, double maximumTemperature, int offlineThresholdSeconds)
  {
    List<string> problems = [];

    if (!double.IsFinite(minimumTemperature))
    {
      problems.Add("MinimumTemperature must be finite.");
    }
    if (!double.IsFinite(maximumTemperature))
    {
      problems.Add("MaximumTemperature must be finite.");
    }
    if (double.IsFinite(minimumTemperature) && double.IsFinite(maximumTemperature) && minimumTemperature > maximumTemperature)
    {
      problems.Add("MinimumTemperature is greather than MaximumTemperature"); 
    }
    if (offlineThresholdSeconds <= 0)
    {
      problems.Add("OfflineThresholdSeconds must be positive");
    }
    return problems;
  }
}