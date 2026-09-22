using DeviceHealth.Domain;
using DeviceHealth.Infrastructure.Persistence.Entities;
using Microsoft.EntityFrameworkCore;
using Microsoft.EntityFrameworkCore.Storage;

namespace DeviceHealth.Infrastructure.Persistence;

[Collection("ReadingsDatabase")]
public class PostgreSqlReadingRepositoryTests(ReadingsDatabaseFixture fixture) : IAsyncLifetime
{
  private readonly ReadingsDatabaseFixture _fixture = fixture;
  private DeviceHealthDbContext _context = null!;
  private IDbContextTransaction _transaction = null!;

  private readonly DeviceName deviceName = new("test-object");

  public async Task InitializeAsync()
  {
      var optionsBuilder = new DbContextOptionsBuilder<DeviceHealthDbContext>();
      optionsBuilder.UseNpgsql(_fixture.ConnectionString);
      _context = new DeviceHealthDbContext(optionsBuilder.Options);
      _transaction = await _context.Database.BeginTransactionAsync();
  }

  public async Task DisposeAsync()
  {
      await _transaction.RollbackAsync();
      await _context.DisposeAsync();
  }

  [Fact]
  public async Task RecordAsync_SavesAReading()
  {
     ReadingSubmission testInput = new(deviceName, 42.0);
     PostgreSqlReadingRepository repository = new(_context);
     Reading saved = await repository.RecordAsync(testInput); 
     _context.ChangeTracker.Clear();
     Reading? retrieved = await repository.GetCurrentAsync(deviceName);
     Assert.NotNull(retrieved);
     Assert.Equal(saved, retrieved);
  }

  [Fact]
  public async Task GetCurrent_ReturnsLastSaved()
  {
    List<Reading> added = [];

    PostgreSqlReadingRepository repository = new(_context);
    List<ReadingSubmission> submissions = [
      new(deviceName, 41.0), 
      new(deviceName, 42.0), 
      new (deviceName, 43.0)];
    await SaveReadingList(repository, submissions, added);     
    Reading? retrieved = await repository.GetCurrentAsync(deviceName);
    Assert.NotNull(retrieved);
    Assert.Equal(43.0, retrieved.Temperature);

     // Cleanup
    foreach (Reading submission in added)
    {
      _context.Remove(new ReadingEntity{
        ReadingId = submission.ReadingId,
        DeviceName = submission.DeviceName.Value,
        Value = submission.Temperature,
        Timestamp = submission.Timestamp} );
    }
  }

  private async Task SaveReadingList(PostgreSqlReadingRepository repository, List<ReadingSubmission> submissions, List<Reading> added)
  {
    foreach (ReadingSubmission submission in submissions)
    {
      added.Add(await repository.RecordAsync(submission));
      _context.ChangeTracker.Clear();
      await _transaction.CommitAsync();
      _transaction = await _context.Database.BeginTransactionAsync();
      await Task.Delay(2); // 2 milliseconds. Database truncates to milliseconds and rejects duplicates.
    }    
  }

  sealed record TimeAndTemperature
  {
    public DateTimeOffset Timestamp {get;}
    public double Temperature {get;}
    public TimeAndTemperature(DateTimeOffset timestamp, double temperature)
    {
      Timestamp = timestamp;
      Temperature = temperature;    
    }

    public static List<TimeAndTemperature> MakeSequence(
      DateTimeOffset baseTimestamp, 
      double baseTemperature, 
      TimeSpan timeIncrement, 
      double temperatureIncrement,
      int count)
    {
      List<TimeAndTemperature> sequence = [];
      DateTimeOffset timestamp = baseTimestamp;
      double temperature = baseTemperature;
      while (count-- > 0)
      {
        sequence.Add(new TimeAndTemperature(timestamp, temperature));
        timestamp += timeIncrement;
        temperature += temperatureIncrement;
      }
      return sequence;
    }
  }

  private async Task SaveReadingSequence(PostgreSqlReadingRepository repository, DeviceName deviceName, List<TimeAndTemperature> values)
  {
    foreach (TimeAndTemperature value in values)
    {
      await repository.RecordAsync(new TimedReadingSubmission(deviceName, value.Temperature, value.Timestamp));
      _context.ChangeTracker.Clear();
    }    
  }

  [Fact]
  public async Task GetRange_ReturnsInclusiveRange()
  {
     PostgreSqlReadingRepository repository = new(_context);
     DateTimeOffset baseTimestamp = TimedReadingSubmission.TruncateToMilliseconds(DateTimeOffset.UtcNow.AddMinutes(-10)); // start 10 minutes ago
     List<TimeAndTemperature> sequence = TimeAndTemperature.MakeSequence(baseTimestamp, 40.0, TimeSpan.FromMinutes(1), 1.0, 9);
     DateTimeOffset fromInclusive = baseTimestamp.AddMinutes(3);
     DateTimeOffset toInclusive = baseTimestamp.AddMinutes(7);
     await SaveReadingSequence(repository, deviceName, sequence);

     IReadOnlyList<Reading> readings = await repository.GetRangeAsync(deviceName, fromInclusive, toInclusive);
     Assert.Equal(5, readings.Count);
     Assert.Equal(43.0, readings[0].Temperature);
     Assert.Equal(47.0, readings[4].Temperature);
     // Assert that sequence goes from less than to more than readings and that readings is a proper subset.
     Assert.True(sequence[0].Temperature < readings[0].Temperature);
     Assert.True(sequence[^1].Temperature > readings[^1].Temperature);
     Assert.True(sequence.Count > readings.Count);
  }  
}
