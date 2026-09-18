using Xunit;
using DeviceHealth.Domain;

namespace DeviceHealth.Domain.Tests;

public class DeviceNameTests
{
  [Fact]
  public void Constructor_SetsName()
  {
    var obj = new DeviceName("hello");
    Assert.Equal("hello", obj.Name);
  }

   [Theory]
  [InlineData("")]
  [InlineData("has spaces")]
  [InlineData("-bad-start")]
  [InlineData("_bad_start")]  
  [InlineData("has!bang")]
  [InlineData("has\nnewline")]
  [InlineData("way-too-long-name-that-exceeds-the-sixty-four-character-limit-xxxxxxxxxxxxxxxxxxxx")]
  public void Constructor_InvalidName_ThrowsArgumentException(string invalidName)
  {
    Assert.Throws<ArgumentException>(() => new DeviceName(invalidName));
  }  
}
