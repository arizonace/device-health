using DeviceHealth.Domain;
using DeviceHealth.Infrastructure.Persistence.Entities;

namespace DeviceHealth.Infrastructure.Tests;

public class InfrastructureTestStatics
{
  public static DateTimeOffset TruncateToMilliseconds(DateTimeOffset value)
  {
      return new DateTimeOffset(
          value.Year, value.Month, value.Day,
          value.Hour, value.Minute, value.Second,
          value.Millisecond,
          value.Offset);
  }
}