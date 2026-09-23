using DeviceHealth.Infrastructure.Persistence.Entities;
using DeviceHealth.Infrastructure.Tests;
using Microsoft.EntityFrameworkCore;
using Microsoft.EntityFrameworkCore.Storage;

namespace DeviceHealth.Infrastructure.Persistence;

[Collection("ReadingsDatabase")]
public class ReadingsBehaviorTests : IAsyncLifetime
{
    private readonly ReadingsDatabaseFixture _fixture;
    private DeviceHealthDbContext _context = null!;
    private IDbContextTransaction _transaction = null!;

    private DateTimeOffset _transactionStart;

    public ReadingsBehaviorTests(ReadingsDatabaseFixture fixture)
    {
        _fixture = fixture;
    }

    public async Task InitializeAsync()
    {
        var optionsBuilder = new DbContextOptionsBuilder<DeviceHealthDbContext>();
        optionsBuilder.UseNpgsql(_fixture.ConnectionString);

        _context = new DeviceHealthDbContext(optionsBuilder.Options);
        _transactionStart = DateTimeOffset.UtcNow;
        _transaction = await _context.Database.BeginTransactionAsync();
    }

    public async Task DisposeAsync()
    {
        await _transaction.RollbackAsync();
        await _context.DisposeAsync();
    }

    [Theory]
    [InlineData("has spaces!")]
    [InlineData("-bad-start")]
    [InlineData("_bad_start")]  
    [InlineData("^nice")]  
    [InlineData("nice$")]  
    [InlineData("long-name-that-is-sixty-five-characters-which-is-too-much-xxxxxxx")]
    [InlineData("way-too-long-name-that-exceeds-the-sixty-four-character-limit-xxxxxxxxxxxxxxxxxxxx")]
    [InlineData("trailingnewline\n")]
    public async Task InvalidDeviceNameFormat_ViolatesCheckConstraint(string deviceName)
    {
        _context.Readings.Add(new ReadingEntity
        {
            DeviceName = deviceName,
            Timestamp = DateTimeOffset.UtcNow,
            Value = 1.0
        });

        await Assert.ThrowsAsync<DbUpdateException>(() => _context.SaveChangesAsync());
    }

    [Theory]
    [InlineData(double.NaN)]
    [InlineData(double.NegativeInfinity)]
    [InlineData(double.PositiveInfinity)]
    public async Task InvalidValueFormat_ViolatesCheckConstraint(double value)
    {
        _context.Readings.Add(new ReadingEntity
        {
            DeviceName = "test-device",
            Timestamp = DateTimeOffset.UtcNow,
            Value = value
        });

        await Assert.ThrowsAsync<DbUpdateException>(() => _context.SaveChangesAsync());
    }

    [Fact]
    public async Task DuplicateDeviceNameAndTimestamp_ViolatesUniqueConstraint()
    {
        var timestamp = DateTimeOffset.UtcNow;

        _context.Readings.Add(new ReadingEntity { DeviceName = "sensor-1", Timestamp = timestamp, Value = 1.0 });
        await _context.SaveChangesAsync();

        _context.ChangeTracker.Clear();

        _context.Readings.Add(new ReadingEntity { DeviceName = "sensor-1", Timestamp = timestamp, Value = 2.0 });

        await Assert.ThrowsAsync<DbUpdateException>(() => _context.SaveChangesAsync());
    }

    [Fact]
    public async Task InsertMinimalReading_GeneratesIdAndTimestamp()
    {
        var beforeInsert = InfrastructureTestStatics.TruncateToMilliseconds(_transactionStart);

        var reading = new ReadingEntity
        {
            DeviceName = "sensor-1",
            Value = 42.0
            // Timestamp and ReadingId intentionally omitted — DB-generated
        };

        _context.Readings.Add(reading);
        await _context.SaveChangesAsync();

        var afterInsert = InfrastructureTestStatics.TruncateToMilliseconds(DateTimeOffset.UtcNow).AddMilliseconds(1);

        // Force a round-trip to the database rather than trusting EF's in-memory
        // materialization of the values it just wrote
        _context.ChangeTracker.Clear();

        var reloaded = await _context.Readings.SingleAsync(r => r.ReadingId == reading.ReadingId);

        Assert.True(reloaded.ReadingId >= 1_000_000);
        Assert.InRange(reloaded.Timestamp, beforeInsert, afterInsert);
    }

    [Fact]
    public async Task InsertWithTimestamp_KeepsTimestamp()
    {
        DateTimeOffset readingTimestamp = InfrastructureTestStatics.TruncateToMilliseconds(DateTimeOffset.UtcNow.AddMinutes(-1));

        var reading = new ReadingEntity
        {
            DeviceName = "sensor-1",
            Value = 42.0,
            Timestamp = readingTimestamp
        };

        _context.Readings.Add(reading);
        await _context.SaveChangesAsync();

        // Force a round-trip to the database rather than trusting EF's in-memory
        // materialization of the values it just wrote
        _context.ChangeTracker.Clear();

        var reloaded = await _context.Readings.SingleAsync(r => r.ReadingId == reading.ReadingId);
        Assert.Equal(reloaded.Timestamp, readingTimestamp);
    }   
}