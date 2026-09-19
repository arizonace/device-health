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
  [InlineData(0.0, 1.0, 0)]                        // invalid: Non-positive offline threshold
  [InlineData(0.0, 1.0, -1)]                       // invalid: Non-positive offline threshold
  [InlineData(50.0, 40.0, 3600)]                   // invalid: Minimum and maximum inverted.
  [InlineData(50.0, 40.0, -1)]                     // invalid: Minimum and maximum inverted and negative time threshold.
  [InlineData(double.NaN, 1.0, 3600)]              // invalid: Non-number minimum temperature.
  [InlineData(0.0, double.NaN, 3600)]              // invalid: Non-number maximum temperature.
  [InlineData(double.NaN, double.NaN, 3600)]       // invalid: Non-number both temperatures.
  [InlineData(double.NaN, double.NaN, 0)]          // invalid: Non-number both temperatures, and non-positive time threshold.
  [InlineData(double.PositiveInfinity, 1.0, 3600)] // invalid: Positive infinity minimum temperature.
  [InlineData(double.NegativeInfinity, 1.0, 3600)] // invalid: Negative infinity minimum temperature.
  [InlineData(0.0, double.PositiveInfinity, 3600)]   // invalid: Positive infinity maximum temperature.
  [InlineData(0.0, double.NegativeInfinity, 3600)]   // invalid: Negative infinity maximum temperature.
  [InlineData(double.NegativeInfinity, double.PositiveInfinity, 3600)]   // invalid: Ascending infinities.
  [InlineData(double.PositiveInfinity, double.NegativeInfinity, 3600)]   // invalid: Inverted infinities.
  public void Constructor_ThrowsArgumentException_forInvalidParameterCombinations(
        double minimumTemperature,
        double maximumTemperature,
        int offlineThresholdSeconds)
  {
    Assert.Throws<ArgumentException>(() => new HealthThresholds(
      minimumTemperature, maximumTemperature, offlineThresholdSeconds)); 
  }

  [Theory]
  [InlineData(double.NaN)]
  [InlineData(double.NegativeInfinity)]
  [InlineData(double.PositiveInfinity)]
  public void Constructor_ThrowsArgumentException_ForInvalidTemperatures(double temperature)
  {
    Assert.Throws<ArgumentException>(() =>  new HealthThresholds(
      temperature,
      DomainTestObjects.MAX_TEMP,
      DomainTestObjects.OFFLINE_THRESHOLD_SECONDS
    ));
    Assert.Throws<ArgumentException>(() =>  new HealthThresholds(
      DomainTestObjects.MIN_TEMP,
      temperature,
      DomainTestObjects.OFFLINE_THRESHOLD_SECONDS
    ));    
  }
  
  [Theory]
  [InlineData(0)]
  [InlineData(-1)]
  public void Constructor_ThrowsArgumentException_ForNonPositiveOfflineThreshold(int threshold)
  {
    Assert.Throws<ArgumentException>(() =>  new HealthThresholds(
      DomainTestObjects.MIN_TEMP,
      DomainTestObjects.MAX_TEMP,
      threshold
    ));
  }
}
