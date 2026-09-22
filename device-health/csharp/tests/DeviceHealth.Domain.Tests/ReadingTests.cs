namespace DeviceHealth.Domain.Tests;

public class ReadingTests
{
  private const long TEST_ID = 0L; 
  private const double TEST_TEMPERATURE = 40.0;
  private static readonly DeviceName TEST_DEVICE_NAME = new DeviceName("TestDevice");

  [Theory]
  [InlineData(double.NaN)]
  [InlineData(double.NegativeInfinity)]
  [InlineData(double.PositiveInfinity)]
  public void Constructor_NonFiniteTemperature_ThrowsArgumentException(double temperature)
  {
    Assert.Throws<ArgumentException>(() => new Reading(TEST_ID, TEST_DEVICE_NAME, temperature, DateTimeOffset.Now));     
  }

  [Fact]
  public void Constructor_NullDeviceName_ThrowsNullArgumentException()
  {
    Assert.Throws<ArgumentNullException>(() => new Reading(TEST_ID, null!, TEST_TEMPERATURE, DateTimeOffset.Now));         
  }

  [Fact]
  public void Constructor_AcceptsValidArgs()
  {
    DateTimeOffset timestamp = DateTimeOffset.Now;
    Reading actual = new Reading(TEST_ID, TEST_DEVICE_NAME, TEST_TEMPERATURE, timestamp);
    Assert.Equal(TEST_DEVICE_NAME, actual.DeviceName);
    Assert.Equal(TEST_TEMPERATURE, actual.Temperature);
    Assert.Equal(timestamp, actual.Timestamp);
  }

 [Fact]
  public void Reading_Value_Equality()
  {
    DateTimeOffset timestamp = DateTimeOffset.Now;
    Reading a = new(TEST_ID, TEST_DEVICE_NAME, TEST_TEMPERATURE, timestamp);
    Reading b = new(TEST_ID, TEST_DEVICE_NAME, TEST_TEMPERATURE, timestamp);   
    Assert.Equal(a, b);
  }   
}