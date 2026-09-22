using DeviceHealth.Application;
using DeviceHealth.Domain;
using DeviceHealth.Infrastructure.Persistence.Entities;
using Microsoft.EntityFrameworkCore;

namespace DeviceHealth.Infrastructure.Persistence;

public class PostgreSqlReadingRepository : IReadingRepository
{ 
  private readonly DeviceHealthDbContext context;
  
  public PostgreSqlReadingRepository(DeviceHealthDbContext context)
  {
    this.context = context;    
  }

  public Task<Reading> RecordAsync(ReadingSubmission submission, CancellationToken cancellationToken = default) 
  => SaveAsync(ToEntity(submission), cancellationToken);

  public  Task<Reading> RecordAsync(TimedReadingSubmission submission, CancellationToken cancellationToken = default)
  => SaveAsync(ToEntity(submission), cancellationToken);

  private async Task<Reading> SaveAsync(ReadingEntity entity, CancellationToken cancellationToken)
  {
      context.Readings.Add(entity);
      await context.SaveChangesAsync(cancellationToken);
      return FromEntity(entity);
  }  

  public async Task<Reading?> GetCurrentAsync(DeviceName deviceName, CancellationToken cancellationToken = default)
  {
    Task<ReadingEntity?>? readingEntityTask = context.Readings
      .AsNoTracking()
      .Where(r => r.DeviceName == deviceName.Value)
      .OrderByDescending(r => r.ReadingId)
      .FirstOrDefaultAsync(cancellationToken);
    ReadingEntity? readingEntity = await readingEntityTask;
    return readingEntity is null ? null : FromEntity(readingEntity);
  }

  public async Task<IReadOnlyList<Reading>> GetRangeAsync(DeviceName deviceName, DateTimeOffset fromInclusive, DateTimeOffset toInclusive, CancellationToken cancellationToken = default)
  {
    Task<List<ReadingEntity>>? entityListTask = context.Readings
      .AsNoTracking()
      .Where(r => r.DeviceName == deviceName.Value && r.Timestamp >= fromInclusive  && r.Timestamp <= toInclusive)
      .OrderBy(r => r.ReadingId)
      .ToListAsync(cancellationToken);
      List<ReadingEntity>? entityList = await entityListTask;
      return [.. entityList.Select(FromEntity)];
  }

  public static ReadingEntity ToEntity(ReadingSubmission submission)
  {
    return new ReadingEntity{
      DeviceName = submission.DeviceName.Value,
      Value = submission.Temperature
    };
  }

  public static ReadingEntity ToEntity(TimedReadingSubmission submission)
  {
    return new ReadingEntity{
      DeviceName = submission.DeviceName.Value,
      Value = submission.Temperature,
      Timestamp = submission.Timestamp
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