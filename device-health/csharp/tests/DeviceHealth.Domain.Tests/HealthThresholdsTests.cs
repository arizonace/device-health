namespace DeviceHealth.Domain.Tests;

public class HealthThresholdTests
{
  [Fact]
  public void Constructor_SetsValidArgs()
  {
    HealthThresholds testObject = new HealthThresholds(0.0, 1.0, 3600);
    Assert.Equal(0.0, testObject.MinimumTemperature);
    Assert.Equal(1.0, testObject.MaximumTemperature);
    Assert.Equal(3600, testObject.OfflineThresholdSeconds);
  }  

  [Theory]
  [InlineData(0.0, 1.0, 3600)]    // valid: Ascending temperature, positive time threshold.
  [InlineData(0.0, 0.0, 1)]       // valid: Borderline. Temperatures equal, minimum time threshold.
  [InlineData(-1.0, -1.0, 1)]     // valid: Borderline. Negative temperatures equal, minimum time threshold.
  public void Constructor_AcceptsValidParameters(
        double minimumTemperature,
        double maximumTemperature,
        int offlineThresholdSeconds)
  {
      var ex = Record.Exception(() => new HealthThresholds(
          minimumTemperature, maximumTemperature, offlineThresholdSeconds));
      Assert.Null(ex);         
  }

  [Theory]
  [InlineData(double.NaN)]
  [InlineData(double.NegativeInfinity)]
  [InlineData(double.PositiveInfinity)]
  public void Constructor_ThrowsArgumentException_ForInvalidTemperatures(double temperature)
  {
    var ex = Assert.Throws<ArgumentException>(() =>  new HealthThresholds(
      temperature,
      DomainTestObjects.MAX_TEMP,
      DomainTestObjects.OFFLINE_THRESHOLD_SECONDS
    ));
    Assert.Contains("MinimumTemperature", ex.Message);

    ex = Assert.Throws<ArgumentException>(() =>  new HealthThresholds(
      DomainTestObjects.MIN_TEMP,
      temperature,
      DomainTestObjects.OFFLINE_THRESHOLD_SECONDS
    ));    
    Assert.Contains("MaximumTemperature", ex.Message);
  }
  
  [Theory]
  [InlineData(0)]
  [InlineData(-1)]
  public void Constructor_ThrowsArgumentException_ForNonPositiveOfflineThreshold(int threshold)
  {
    var ex = Assert.Throws<ArgumentException>(() =>  new HealthThresholds(
      DomainTestObjects.MIN_TEMP,
      DomainTestObjects.MAX_TEMP,
      threshold
    ));
    Assert.Contains("OfflineThresholdSeconds", ex.Message);
  }
}
