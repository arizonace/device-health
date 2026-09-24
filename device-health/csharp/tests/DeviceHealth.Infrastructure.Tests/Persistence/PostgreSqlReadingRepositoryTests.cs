using DeviceHealth.Domain;
using DeviceHealth.Infrastructure.Persistence.Entities;
using DeviceHealth.Infrastructure.Tests;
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
    await SaveReadingList(repository, submissions);     
    Reading? retrieved = await repository.GetCurrentAsync(deviceName);
    Assert.NotNull(retrieved);
    Assert.Equal(43.0, retrieved.Temperature);
  }

  public static ReadingEntity CreateEntity(string deviceName, double temperature, DateTimeOffset timestamp)
  {
    return new ReadingEntity{
      DeviceName = deviceName,
      Value = temperature,
      Timestamp = timestamp
    };
  }

  public static ReadingEntity CreateTimedEntity(ReadingSubmission submission)
  {
    return CreateEntity(submission.DeviceName.Value, submission.Temperature, DateTimeOffset.UtcNow);
  }

  public static ReadingEntity CreateTimedEntity(DeviceName deviceName, TimeAndTemperature details)
  {
    return CreateEntity(deviceName.Value, details.Temperature, details.Timestamp);
  }


  private async Task SaveReadingList(PostgreSqlReadingRepository repository, List<ReadingSubmission> submissions)
  {
    foreach (ReadingSubmission submission in submissions)
    {
      _context.Readings.Add(CreateTimedEntity(submission));
      await _context.SaveChangesAsync();
      _context.ChangeTracker.Clear();
      await Task.Delay(2); // 2 milliseconds. Database truncates to milliseconds and rejects duplicates.
    }    
  }

  public sealed record TimeAndTemperature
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
      _context.Readings.Add(CreateTimedEntity(deviceName, value));
    await _context.SaveChangesAsync();
      _context.ChangeTracker.Clear();
    }
  }

  [Fact]
  public async Task GetRange_ReturnsInclusiveRange()
  {
     PostgreSqlReadingRepository repository = new(_context);
     DateTimeOffset baseTimestamp = InfrastructureTestStatics.TruncateToMilliseconds(DateTimeOffset.UtcNow.AddMinutes(-10)); // start 10 minutes ago
     List<TimeAndTemperature> sequence = TimeAndTemperature.MakeSequence(baseTimestamp, 40.0, TimeSpan.FromMinutes(1), 1.0, 9);
     await SaveReadingSequence(repository, deviceName, sequence);

     DateTimeOffset fromInclusive = baseTimestamp.AddMinutes(3);
     DateTimeOffset toInclusive = baseTimestamp.AddMinutes(7);
     IReadOnlyList<Reading> actual = await repository.GetRangeAsync(deviceName, fromInclusive, toInclusive);

     Assert.Equal(5, actual.Count);
     Assert.Equal(43.0, actual[0].Temperature);
     Assert.Equal(47.0, actual[4].Temperature);
     // Assert that sequence goes from less than to more than actual and that actual is a proper subset.
     Assert.True(sequence[0].Temperature < actual[0].Temperature);
     Assert.True(sequence[^1].Temperature > actual[^1].Temperature);
     Assert.True(sequence.Count > actual.Count);
  }  

  [Fact]
  public async Task GetRange_OrdersByTimestamp()
  {
    PostgreSqlReadingRepository repository = new(_context);
     // Create a sequence of readings in reverse timestamp order with ascending temperatures
    DateTimeOffset baseTimestamp = InfrastructureTestStatics.TruncateToMilliseconds(DateTimeOffset.UtcNow.AddMinutes(-1)); // start 1 minutes ago
    List<TimeAndTemperature> sequence = TimeAndTemperature.MakeSequence(baseTimestamp, 40.0, TimeSpan.FromMinutes(-1), 1.0, 9);
    await SaveReadingSequence(repository, deviceName, sequence);

    DateTimeOffset fromInclusive = baseTimestamp.AddMinutes(-7);
    DateTimeOffset toInclusive = baseTimestamp.AddMinutes(-3);
    IReadOnlyList<Reading> actual = await repository.GetRangeAsync(deviceName, fromInclusive, toInclusive);

    // Assert that actual is a proper subset of sequence.
    Assert.Equal(5, actual.Count);
    Assert.True(sequence.Count > actual.Count);
    Assert.True(sequence[0].Temperature < actual[^1].Temperature);
    Assert.True(sequence[^1].Temperature > actual[0].Temperature);

    // Assert that the timestamps are in ascending order with descending temperatures.
    AssertStrictlyMonotonic(actual.Select(t => t.Timestamp).ToList());
    AssertStrictlyMonotonic(actual.Select(t => t.Temperature).ToList(), SortOrder.DESCENDING);
  }

  enum SortOrder
  {
    ASCENDING,
    DESCENDING
  }

  private static void AssertStrictlyMonotonic<T>(IReadOnlyList<T> values, SortOrder direction = SortOrder.ASCENDING ) where T : IComparable<T>
  {
    for (int i = 0; i < values.Count - 1; i++)
    {
      if (direction == SortOrder.DESCENDING)
      {
        Assert.True(values[i].CompareTo(values[i + 1]) > 0,
            $"Expected descending order but found {values[i]} at index {i} not greater than {values[i + 1]} at index {i + 1}.");  
      }
      else
      {
        Assert.True(values[i].CompareTo(values[i + 1]) < 0,
            $"Expected ascending order but found {values[i]} at index {i} not less than {values[i + 1]} at index {i + 1}.");        
      }
    }
  }

  [Fact]
  public async Task GetRange_FromEqualsTo()
  {
     PostgreSqlReadingRepository repository = new(_context);
     DateTimeOffset baseTimestamp = InfrastructureTestStatics.TruncateToMilliseconds(DateTimeOffset.UtcNow.AddMinutes(-10)); // start 10 minutes ago
     List<TimeAndTemperature> sequence = TimeAndTemperature.MakeSequence(baseTimestamp, 40.0, TimeSpan.FromMinutes(1), 1.0, 3); // add 3 items
     await SaveReadingSequence(repository, deviceName, sequence);

     DateTimeOffset fromInclusive = baseTimestamp.AddMinutes(1);
     DateTimeOffset toInclusive = baseTimestamp.AddMinutes(1);
     Assert.Equal(fromInclusive, sequence[1].Timestamp); // assert that the middle item is our fromInclusive and toInclusive
     IReadOnlyList<Reading> actual = await repository.GetRangeAsync(deviceName, fromInclusive, toInclusive);

     Assert.Single(actual);
     Assert.Equal(fromInclusive, actual[0].Timestamp);
  }  

  [Fact]
  public async Task GetInvertedRange_ReturnsNothing()
  {
     PostgreSqlReadingRepository repository = new(_context);
     DateTimeOffset baseTimestamp = InfrastructureTestStatics.TruncateToMilliseconds(DateTimeOffset.UtcNow.AddMinutes(-10)); // start 10 minutes ago
     List<TimeAndTemperature> sequence = TimeAndTemperature.MakeSequence(baseTimestamp, 40.0, TimeSpan.FromMinutes(1), 1.0, 3); // add 3 items
     await SaveReadingSequence(repository, deviceName, sequence);

     DateTimeOffset fromInclusive = baseTimestamp.AddMinutes(2);
     DateTimeOffset toInclusive = baseTimestamp;     
     Assert.Equal(toInclusive, sequence[0].Timestamp); // assert that the first item is our toInclusive 
     Assert.Equal(fromInclusive, sequence[2].Timestamp); // assert that the last item is our fromInclusive 
     IReadOnlyList<Reading> actual = await repository.GetRangeAsync(deviceName, fromInclusive, toInclusive);

     Assert.Empty(actual);
  }  

}
