namespace DeviceHealth.Domain;

public class HealthEvaluator
{
  public HealthStatus EvaluateHealthStatus(Reading? reading, IHealthThresholds thresholds, DateTimeOffset evaluationTimestamp)
  {
    if (thresholds == null) { throw new ArgumentNullException(nameof(thresholds)); }    
    if (reading == null) { return HealthStatus.Unknown; }
    TimeSpan age = evaluationTimestamp - reading.Timestamp;
    if (age > thresholds.GetOfflineThreshold()) { return HealthStatus.Offline; }
    return thresholds.IsHealthyTemperature(reading.Temperature) ? HealthStatus.Healthy : HealthStatus.Unhealthy;
  }
}
