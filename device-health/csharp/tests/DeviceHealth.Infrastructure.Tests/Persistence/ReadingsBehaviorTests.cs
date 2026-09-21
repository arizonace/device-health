using DeviceHealth.Infrastructure.Persistence.Entities;
using Microsoft.EntityFrameworkCore;
using Microsoft.EntityFrameworkCore.Storage;

namespace DeviceHealth.Infrastructure.Persistence;

[Collection("ReadingsDatabase")]
public class ReadingsBehaviorTests : IAsyncLifetime
{
    private readonly ReadingsDatabaseFixture _fixture;
    
    private IDbContextTransaction _transaction = null!;

    public ReadingsBehaviorTests(ReadingsDatabaseFixture fixture)
    {
        _fixture = fixture;
    }

    public async Task InitializeAsync()
    {
        _transaction = await _fixture.Context.Database.BeginTransactionAsync();
    }

    public async Task DisposeAsync()
    {
        await _transaction.RollbackAsync();
    }

    [Fact]
    public async Task InvalidDeviceNameFormat_ViolatesCheckConstraint()
    {
        _fixture.Context.Readings.Add(new ReadingEntity
        {
            DeviceName = "has spaces!",
            Timestamp = DateTimeOffset.UtcNow,
            Value = 1.0
        });

        await Assert.ThrowsAsync<DbUpdateException>(() => _fixture.Context.SaveChangesAsync());
    }

    [Fact]
    public async Task DuplicateDeviceNameAndTimestamp_ViolatesUniqueConstraint()
    {
        var timestamp = DateTimeOffset.UtcNow;

        _fixture.Context.Readings.Add(new ReadingEntity { DeviceName = "sensor-1", Timestamp = timestamp, Value = 1.0 });
        await _fixture.Context.SaveChangesAsync();

        _fixture.Context.Readings.Add(new ReadingEntity { DeviceName = "sensor-1", Timestamp = timestamp, Value = 2.0 });

        await Assert.ThrowsAsync<DbUpdateException>(() => _fixture.Context.SaveChangesAsync());
    }
}