using DeviceHealth.Domain;
using DeviceHealth.Infrastructure.Persistence.Entities;

namespace DeviceHealth.Infrastructure.Tests;

public sealed record TimedReadingSubmission : ReadingSubmission
{
  public DateTimeOffset Timestamp {get;}
  public TimedReadingSubmission(DeviceName deviceName, double temperature, DateTimeOffset timestamp) : base(deviceName, temperature)
  {
    Timestamp = timestamp;    
  }

  public static DateTimeOffset TruncateToMilliseconds(DateTimeOffset value)
  {
      return new DateTimeOffset(
          value.Year, value.Month, value.Day,
          value.Hour, value.Minute, value.Second,
          value.Millisecond,
          value.Offset);
  }
  
  public ReadingEntity ToEntity()
  {
    return new ReadingEntity{
      DeviceName = DeviceName.Value,
      Value = Temperature,
      Timestamp = Timestamp
    };
  }
}