namespace DeviceHealth.Domain.Tests;

public class HealthEvaluatorTests
{
  public static IEnumerable<object[]> NullAndNonNullReadings()
  {
     yield return new object[] { null! };
     yield return new object[] { DomainTestObjects.GOOD_READING };
  }

  [Theory]
  [MemberData(nameof(NullAndNonNullReadings))]
  public void EvaluateHealthStatus_ThrowsNullArgumentExceptionForNullThresholds(Reading reading)
  {
    HealthEvaluator testObject = new HealthEvaluator();
    Assert.Throws<ArgumentNullException>(() => testObject.EvaluateHealthStatus(reading, null!, DomainTestObjects.NOW));
  }

  [Fact]
  public void EvaluateHealthStatus_ReturnsUnknown_ForNullReading()
  {
    HealthEvaluator testObject = new HealthEvaluator();
    HealthStatus actual = testObject.EvaluateHealthStatus(null, DomainTestObjects.HEALTH_THRESHOLDS, DomainTestObjects.NOW);
    Assert.Equal(HealthStatus.Unknown, actual);    
  }

  [Theory]
  [InlineData(DomainTestObjects.LOW_TEMP)]
  [InlineData(DomainTestObjects.MIN_TEMP)]
  [InlineData(DomainTestObjects.GOOD_TEMP)]
  [InlineData(DomainTestObjects.MAX_TEMP)]
  [InlineData(DomainTestObjects.HIGH_TEMP)]
  public void EvaluateHealthStatus_ReturnsOffline_ForOutOfDateReadingRegardlessOfTemp(double temperature)
  {
    HealthEvaluator testObject = new HealthEvaluator();
    Reading outOfDateReading = new Reading(0, DomainTestObjects.DEVICE_NAME, temperature, DomainTestObjects.OUT_OF_TIME);
    HealthStatus actual = testObject.EvaluateHealthStatus(outOfDateReading, DomainTestObjects.HEALTH_THRESHOLDS, DomainTestObjects.NOW);
    Assert.Equal(HealthStatus.Offline, actual);    
  }

  public static IEnumerable<object[]> TimestampCases()
  {
     yield return new object[] { DomainTestObjects.OUT_OF_TIME, false };
     yield return new object[] { DomainTestObjects.JUST_IN_TIME, true };
     yield return new object[] { DomainTestObjects.IN_GOOD_TIME, true };
     yield return new object[] { DomainTestObjects.JUST_NOW, true };
     yield return new object[] { DomainTestObjects.NOW, true };
     yield return new object[] { DomainTestObjects.IN_A_SECOND, true };
  }

  [Theory]
  [MemberData(nameof(TimestampCases))]
  public void EvaluateHealthStatus_ReturnsOffline_ForOutOfDateHealthyReadings(DateTimeOffset timestamp, bool inTime)
  {
    HealthEvaluator testObject = new HealthEvaluator();
    Reading testReading = new Reading(0, DomainTestObjects.DEVICE_NAME, DomainTestObjects.GOOD_TEMP, timestamp);
    HealthStatus actual = testObject.EvaluateHealthStatus(testReading, DomainTestObjects.HEALTH_THRESHOLDS, DomainTestObjects.NOW);
    Assert.Equal(inTime ? HealthStatus.Healthy : HealthStatus.Offline, actual);
  } 

  [Theory]
  [InlineData(DomainTestObjects.LOW_TEMP,  HealthStatus.Unhealthy)]
  [InlineData(DomainTestObjects.MIN_TEMP,  HealthStatus.Healthy)]
  [InlineData(DomainTestObjects.GOOD_TEMP,  HealthStatus.Healthy)]
  [InlineData(DomainTestObjects.MAX_TEMP,  HealthStatus.Healthy)]
  [InlineData(DomainTestObjects.HIGH_TEMP, HealthStatus.Unhealthy)]
  public void EvaluateHealthStatus_ReturnsTemperatureHealth_ForRecentReadings(double temperature, HealthStatus expectedStatus)
  {
    HealthEvaluator testObject = new HealthEvaluator();
    Reading outOfDateReading = new Reading(0, DomainTestObjects.DEVICE_NAME, temperature, DomainTestObjects.NOW);
    HealthStatus actual = testObject.EvaluateHealthStatus(outOfDateReading, DomainTestObjects.HEALTH_THRESHOLDS, DomainTestObjects.NOW);
    Assert.Equal(expectedStatus, actual);    
  } 
}
