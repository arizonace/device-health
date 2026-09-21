using DeviceHealth.Domain;
using DeviceHealth.Infrastructure.Persistence.Entities;

namespace DeviceHealth.Infrastructure.Persistence;

public class PostgreSqlReadingRepository
{
  public static ReadingEntity ToEntity(ReadingSubmission input)
  {
    return new ReadingEntity{
      DeviceName = input.DeviceName.Value,
      Value = input.Temperature
    };
  }

  public static ReadingEntity ToEntity(Reading input)
  {
    return new ReadingEntity{
      DeviceName = input.DeviceName.Value,
      Timestamp = input.Timestamp,
      Value = input.Temperature,      
    };
  }

  public static Reading FromEntity(ReadingEntity entity)
  {
    return new Reading(
      entity.ReadingId,
      new DeviceName(entity.DeviceName),
      entity.Value,
      entity.Timestamp
    );
  }
}