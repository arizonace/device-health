namespace DeviceHealth.Domain.Tests;

public class ReadingSubmissionTests
{
  [Fact]
  public void Constructor_ThrowsArgumentNullException_forNullDeviceName()
  {
    Assert.Throws<ArgumentNullException>(() => new ReadingSubmission(null!, 0.0));    
  }

  [Theory]
  [InlineData(double.NaN)]
  [InlineData(double.NegativeInfinity)]
  [InlineData(double.PositiveInfinity)]
 public void Constructor_ThrowsArgumentException_forNonFiniteTemperature(double temperature)
  {
    Assert.Throws<ArgumentException>(() => new ReadingSubmission(DomainTestObjects.DEVICE_NAME, temperature));        
  }

  [Fact]
  public void Constructor_Assigns_ValidValues()
  {
    ReadingSubmission testObject = new ReadingSubmission(DomainTestObjects.DEVICE_NAME, DomainTestObjects.GOOD_TEMP);
    Assert.Equal(DomainTestObjects.DEVICE_NAME, testObject.DeviceName);
    Assert.Equal(DomainTestObjects.GOOD_TEMP, testObject.Temperature);
  }

  [Fact]
  public void Value_Equality()
  {
    ReadingSubmission a = new ReadingSubmission(DomainTestObjects.DEVICE_NAME, DomainTestObjects.GOOD_TEMP);
    ReadingSubmission b = new ReadingSubmission(DomainTestObjects.DEVICE_NAME, DomainTestObjects.GOOD_TEMP);
    Assert.Equal(a, b);
  }

  [Fact]
  public void Value_DeepEquality()
  {
    ReadingSubmission a = new ReadingSubmission(new DeviceName("literal"), 0.0);
    ReadingSubmission b = new ReadingSubmission(new DeviceName("literal"), 0.0);
    Assert.Equal(a, b);
  }
}

