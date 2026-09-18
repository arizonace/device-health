namespace DeviceHealth.Domain.Tests;

public class HealthEvaluatorTests
{

  [Fact]
  public void Constructor_must_throw_for_null_clock()
  {
    Assert.Throws<ArgumentNullException>(() => new HealthEvaluator(null!));
  }

  [Fact]
  public void GetHealthStatus_ThrowsNullArgumentExceptionForNullThreshold()
  {
    HealthEvaluator testObject = new HealthEvaluator(DomainTestObjects.TIME_PROVIDER);
    Assert.Throws<ArgumentNullException>(() => testObject.GetHealthStatus(DomainTestObjects.GOOD_READING, null!));
  }

  [Fact]
  public void GetHealthStatus_ReturnsUnknown_ForNullReadingWithNullThreshold()
  {
    HealthEvaluator testObject = new HealthEvaluator(DomainTestObjects.TIME_PROVIDER);
    HealthStatus actual = testObject.GetHealthStatus(null, null!);
    Assert.Equal(HealthStatus.UNKNOWN, actual);
  }

  [Fact]
  public void GetHealthStatus_ReturnsUnknown_ForNullReading()
  {
    HealthEvaluator testObject = new HealthEvaluator(DomainTestObjects.TIME_PROVIDER);
    HealthStatus actual = testObject.GetHealthStatus(null, DomainTestObjects.HEALTH_THRESHOLDS);
    Assert.Equal(HealthStatus.UNKNOWN, actual);    
  }

  [Theory]
  [InlineData(DomainTestObjects.LOW_TEMP)]
  [InlineData(DomainTestObjects.MIN_TEMP)]
  [InlineData(DomainTestObjects.MID_TEMP)]
  [InlineData(DomainTestObjects.MAX_TEMP)]
  [InlineData(DomainTestObjects.HIGH_TEMP)]
  public void GetHealthStatus_ReturnsOffline_ForOutOfDateReadingRegardlessOfTemp(double temperature)
  {
    HealthEvaluator testObject = new HealthEvaluator(DomainTestObjects.TIME_PROVIDER);
    Reading outOfDateReading = new Reading(0, DomainTestObjects.DEVICE_NAME, temperature, DomainTestObjects.OUT_OF_TIME);
    HealthStatus actual = testObject.GetHealthStatus(outOfDateReading, DomainTestObjects.HEALTH_THRESHOLDS);
    Assert.Equal(HealthStatus.OFFLINE, actual);    
  }

  [Theory]
  [MemberData(nameof(TimestampHealthyCases))]
  public void GetHealthStatus_ReturnsOffline_ForOutOfDatHealthyReadings(DateTimeOffset timestamp, bool inTime)
  {
    HealthEvaluator testObject = new HealthEvaluator(DomainTestObjects.TIME_PROVIDER);
    Reading testReading = new Reading(0, DomainTestObjects.DEVICE_NAME, DomainTestObjects.MID_TEMP, timestamp);
    HealthStatus actual = testObject.GetHealthStatus(testReading, DomainTestObjects.HEALTH_THRESHOLDS);
    Assert.Equal(inTime ? HealthStatus.HEALTHY : HealthStatus.OFFLINE, actual);
  }

  public static IEnumerable<object[]> TimestampHealthyCases()
  {
     yield return new object[] { DomainTestObjects.OUT_OF_TIME, false };
     yield return new object[] { DomainTestObjects.JUST_IN_TIME, true };
     yield return new object[] { DomainTestObjects.IN_GOOD_TIME, true };
     yield return new object[] { DomainTestObjects.JUST_NOW, true };
     yield return new object[] { DomainTestObjects.NOW, true };
     yield return new object[] { DomainTestObjects.IN_A_SECOND, true };
  }
  
}
