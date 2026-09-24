using DeviceHealth.Domain.Exceptions;

namespace DeviceHealth.Domain.Tests;

public class TimestampRangeTests
{
  [Fact]
  public void TimestampRange_AcceptsInOrder()
  {
    DateTimeOffset timestamp = DateTimeOffset.UtcNow;
    new TimestampRange(timestamp.AddSeconds(-1), timestamp);
  }

  [Fact]
  public void TimestampRange_AcceptsEqual()
  {
    DateTimeOffset timestamp = DateTimeOffset.UtcNow;
    new TimestampRange(timestamp, timestamp);
  }

  [Fact]
  public void TimestampRange_RejectsInverted()
  {
    DateTimeOffset timestamp = DateTimeOffset.UtcNow;
    Assert.Throws<TimestampRangeInvertedException>(() => new TimestampRange(timestamp, timestamp.AddSeconds(-1)));
  }
}