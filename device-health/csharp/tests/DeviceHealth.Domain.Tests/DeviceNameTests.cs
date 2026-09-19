using Xunit;
using DeviceHealth.Domain;

namespace DeviceHealth.Domain.Tests;

public class DeviceNameTests
{
  [Fact]
  public void Constructor_SetsName()
  {
    var obj = new DeviceName("hello");
    Assert.Equal("hello", obj.Value);
  }

  [Fact]
  public void Constructor_ThrowsArgumentNullException()
  {
    Assert.Throws<ArgumentNullException>(() => new DeviceName(null!));
  }

  [Theory]
  [InlineData("long-name-that-is-sixty-three-characters-which-is-okay-xxxxxxxx")]
  [InlineData("long-name-that-is-exactly-the-sixty-four-character-limit-xxxxxxx")]
  public void Constructor_Accepts_ValidNames_(string validName)
  {
    DeviceName testObject = new DeviceName(validName);
    Assert.Equal(validName, testObject.Value);
  }

  [Theory]
  [InlineData("")]
  [InlineData(" ")]
  [InlineData("has space")]
  [InlineData("trailing-space ")]
  [InlineData(" leading-space")]
  [InlineData(" leading-and-trailing-space ")]
  [InlineData("-bad-start")]
  [InlineData("_bad_start")]  
  [InlineData("^nice")]  
  [InlineData("nice$")]  
  [InlineData("^nice$")]  
  [InlineData("has!bang")]
  [InlineData("has\nnewline")]
  [InlineData("trailing-newline\n")]
  [InlineData("long-name-that-is-sixty-five-characters-which-is-too-much-xxxxxxx")]
  [InlineData("way-too-long-name-that-exceeds-the-sixty-four-character-limit-xxxxxxxxxxxxxxxxxxxx")]
  public void Constructor_InvalidName_ThrowsArgumentException(string invalidName)
  {
    Assert.Throws<ArgumentException>(() => new DeviceName(invalidName));
  }

  [Fact]
  public void DeviceNames_With_EqualContent_AreEqual()
  {
    string literal = "hello";
    DeviceName a = new DeviceName(literal);
    DeviceName b = new DeviceName(literal);
    Assert.True(a == b);
  }
}
