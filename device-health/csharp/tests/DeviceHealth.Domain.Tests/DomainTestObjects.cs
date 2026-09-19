using Microsoft.Extensions.Time.Testing;

namespace DeviceHealth.Domain.Tests;

public class DomainTestObjects
{
  public static readonly DateTimeOffset NOW = DateTimeOffset.Now;
  public static readonly FakeTimeProvider TIME_PROVIDER = new FakeTimeProvider(NOW);

  public const double MIN_TEMP = 0.0;
  public const double MAX_TEMP = 100.0;
  public const double GOOD_TEMP = (MIN_TEMP + MAX_TEMP) / 2.0;
  public const double LOW_TEMP = MIN_TEMP - 1.0;
  public const double HIGH_TEMP = MAX_TEMP + 1.0;
  public const int OFFLINE_THRESHOLD_SECONDS = 300;
  public static readonly HealthThresholds HEALTH_THRESHOLDS = new HealthThresholds(MIN_TEMP, MAX_TEMP, OFFLINE_THRESHOLD_SECONDS);
  public static readonly DeviceName DEVICE_NAME = new DeviceName("TestDevice");
  public static readonly DateTimeOffset JUST_IN_TIME = NOW.AddSeconds(-OFFLINE_THRESHOLD_SECONDS);
  public static readonly DateTimeOffset OUT_OF_TIME = JUST_IN_TIME.AddSeconds(-1);
  public static readonly DateTimeOffset IN_GOOD_TIME = JUST_IN_TIME.AddSeconds(1);
  public static readonly DateTimeOffset JUST_NOW = NOW.AddSeconds(-1);
  public static readonly DateTimeOffset IN_A_SECOND = NOW.AddSeconds(1);

  public static readonly Reading GOOD_READING = new Reading(0, DEVICE_NAME, GOOD_TEMP, NOW);  
}
