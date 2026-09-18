namespace DeviceHealth.Domain;

public class HealthEvaluator
{
  private TimeProvider clock;

  public HealthEvaluator(TimeProvider timeProvider)
  {
    clock = timeProvider ?? throw new ArgumentNullException(nameof(timeProvider));
  }

  public HealthStatus GetHealthStatus(Reading? reading, HealthThresholds thresholds)
  {
    if (reading == null) { return HealthStatus.UNKNOWN; }
    if (thresholds == null) { throw new ArgumentNullException(nameof(thresholds)); }
    TimeSpan age = clock.GetUtcNow() - reading.Timestamp;
    if (age > thresholds.OfflineThreshold) { return HealthStatus.OFFLINE; }
    return thresholds.isHealthyTemperature(reading.Temperature) ? HealthStatus.HEALTHY : HealthStatus.UNHEALTHY;
  }
}
