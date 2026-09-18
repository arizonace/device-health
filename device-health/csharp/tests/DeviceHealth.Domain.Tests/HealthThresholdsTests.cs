namespace DeviceHealth.Domain.Tests;

public class HealthThresholdTests
{
  
  [Theory]
  [InlineData(0.0, 100.0, 300, 60, true)]           // valid: Reasonable defaults.
  [InlineData(0.0, 0.0, 10, 10, true)]              // valid: Temperatures equal, minimum time thresholds
  [InlineData(-200.0, 50000.0, 10, 10, true)]       // valid: Minimum and maximum temperature, minimum time thresholds
  [InlineData(-200.0, 50000.0, 7200, 3600, true)]   // valid: Minimum and maximum temperature, maximum time thresholds
  [InlineData(-200.1, 50000.0, 7200, 3600, false)]  // invalid: Below minimum temperature
  [InlineData(-200.0, 50000.1, 7200, 3600, false)]  // invalid: Above maximum temperature
  [InlineData(-200.0, 50000.0, 7201, 3600, false)]  // invalid: Above maximum offline threshold
  [InlineData(-200.0, 50000.0, 7200, 3601, false)]  // invalid: Above maximum posting interval
  [InlineData(-200.0, 50000.0, 9, 10, false)]       // invalid: Below minimum offline threshold
  [InlineData(-200.0, 50000.0, 10, 9, false)]       // invalid: Below minimum posting interval
  [InlineData(-200.1, 50000.1, 9, 9, false)]        // invalid: All arguments invalid
  [InlineData(50.0, 40.0, 10, 10, false)]           // invalid: Minimum and maximum inverted
  [InlineData(50.0, 40.0, 9, 9, false)]             // invalid: Minimum and maximum inverted, time thresholds too low
  [InlineData(double.NaN, 100.0, 300, 60, false)]   // invalid: Non finite minimum temperature.
  [InlineData(0.0, double.NaN, 300, 60, false)]     // invalid: Non finite maximum temperature.
  [InlineData(double.NaN, double.NaN, 300, 60, false)]         // invalid: Non finite both temperatures.
  [InlineData(double.PositiveInfinity, 100.0, 300, 60, false)] // invalid: Positive infinity minimum temperature.
  [InlineData(0.0, double.NegativeInfinity, 300, 60, false)]   // invalid: Negative infinity maximum temperature.
 
  public void Constructor_ValidatesParameterCombinations(
        double minimumTemperature,
        double maximumTemperature,
        int offlineThresholdSeconds,
        int postingIntervalSeconds,
        bool expectedValid)
  {
    if (expectedValid)
    {
      var ex = Record.Exception(() => new HealthThresholds(
          minimumTemperature, maximumTemperature, offlineThresholdSeconds, postingIntervalSeconds));
      Assert.Null(ex);      
    }
    else
    {
      Assert.Throws<ArgumentException>(() => new HealthThresholds(
        minimumTemperature, maximumTemperature, offlineThresholdSeconds, postingIntervalSeconds)); 
    }    
  }
}