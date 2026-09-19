namespace DeviceHealth.Application.Tests;

public class OperatingSettingsSnapshotTests
{
  [Fact]
  public void Constructor_Stores_ValidArguments()
  {
    OperatingSettingsSnapshot testObject = new OperatingSettingsSnapshot(
      ApplicationTestObjects.MIN_TEMP,
      ApplicationTestObjects.MAX_TEMP,
      ApplicationTestObjects.OFFLINE_THRESHOLD_SECONDS,
      ApplicationTestObjects.POSTING_PERIOD_SECONDS,
      ApplicationTestObjects.STATION_IDENTIFIER,
      ApplicationTestObjects.LOG_SANITIZED_CONTENT);

      Assert.Equal(ApplicationTestObjects.MIN_TEMP, testObject.MinimumTemperature);
      Assert.Equal(ApplicationTestObjects.MAX_TEMP, testObject.MaximumTemperature);
      Assert.Equal(ApplicationTestObjects.OFFLINE_THRESHOLD_SECONDS, testObject.OfflineThresholdSeconds);
      Assert.Equal(ApplicationTestObjects.POSTING_PERIOD_SECONDS, testObject.PostingPeriodSeconds);
      Assert.Equal(ApplicationTestObjects.STATION_IDENTIFIER, testObject.StationIdentifier);
      Assert.Equal(ApplicationTestObjects.LOG_SANITIZED_CONTENT, testObject.LogSanitizedContent);
  }

  [Theory]
  [InlineData(double.NaN)]
  [InlineData(double.NegativeInfinity)]
  [InlineData(double.PositiveInfinity)]
  public void Constructor_ThrowsArgumentException_ForInvalidTemperatures(double temperature)
  {
    Assert.Throws<ArgumentException>(() =>  new OperatingSettingsSnapshot(
      temperature,
      ApplicationTestObjects.MAX_TEMP,
      ApplicationTestObjects.OFFLINE_THRESHOLD_SECONDS,
      ApplicationTestObjects.POSTING_PERIOD_SECONDS,
      ApplicationTestObjects.STATION_IDENTIFIER,
      ApplicationTestObjects.LOG_SANITIZED_CONTENT
    ));
    Assert.Throws<ArgumentException>(() =>  new OperatingSettingsSnapshot(
      ApplicationTestObjects.MIN_TEMP,
      temperature,
      ApplicationTestObjects.OFFLINE_THRESHOLD_SECONDS,
      ApplicationTestObjects.POSTING_PERIOD_SECONDS,
      ApplicationTestObjects.STATION_IDENTIFIER,
      ApplicationTestObjects.LOG_SANITIZED_CONTENT
    ));    
  }
  
  [Theory]
  [InlineData(0)]
  [InlineData(-1)]
  public void Constructor_ThrowsArgumentException_ForNonPositiveOfflineThreshold(int threshold)
  {
    Assert.Throws<ArgumentException>(() =>  new OperatingSettingsSnapshot(
      ApplicationTestObjects.MIN_TEMP,
      ApplicationTestObjects.MAX_TEMP,
      threshold,
      ApplicationTestObjects.POSTING_PERIOD_SECONDS,
      ApplicationTestObjects.STATION_IDENTIFIER,
      ApplicationTestObjects.LOG_SANITIZED_CONTENT
    ));
  }

    [Theory]
  [InlineData(0)]
  [InlineData(-1)]
  public void Constructor_ThrowsArgumentException_ForNonPositivePostingPeriod(int period)
  {
    Assert.Throws<ArgumentException>(() =>  new OperatingSettingsSnapshot(
      ApplicationTestObjects.MIN_TEMP,
      ApplicationTestObjects.MAX_TEMP,
      ApplicationTestObjects.OFFLINE_THRESHOLD_SECONDS,
      period,
      ApplicationTestObjects.STATION_IDENTIFIER,
      ApplicationTestObjects.LOG_SANITIZED_CONTENT
    ));
  } 
 
 
  [Theory]
  [InlineData(null)]
  [InlineData("")]
  [InlineData(" ")]
  [InlineData("\n")]
  public void Constructor_ThrowsArgumentException_ForUnsetStationName(string? stationName)
  {
    Assert.Throws<ArgumentException>(() =>  new OperatingSettingsSnapshot(
      ApplicationTestObjects.MIN_TEMP,
      ApplicationTestObjects.MAX_TEMP,
      ApplicationTestObjects.OFFLINE_THRESHOLD_SECONDS,
      ApplicationTestObjects.POSTING_PERIOD_SECONDS,
      stationName!,
      ApplicationTestObjects.LOG_SANITIZED_CONTENT
    ));
  }   
}
