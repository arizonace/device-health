using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.Configuration;
using Npgsql;

namespace DeviceHealth.Infrastructure.Persistence;

public class ReadingsDatabaseFixture : IAsyncLifetime
{
   public string ConnectionString { get; private set; } = null!;

    public async Task InitializeAsync()
    {
        var configuration = new ConfigurationBuilder()
            .AddEnvironmentVariables()
            .Build();

        ConnectionString = configuration.GetConnectionString("DeviceHealthTest")
            ?? throw new InvalidOperationException(
                "Set ConnectionStrings__DeviceHealthTest before running these tests.");

        var builder = new NpgsqlConnectionStringBuilder(ConnectionString);
        var databaseName = builder.Database ?? string.Empty;

        if (databaseName != "practice_test")
        {
            throw new InvalidOperationException(
                $"Refusing to run destructive test setup against database '{databaseName}' — " +
                "only run this test against 'practice_test'.");
        }

        var optionsBuilder = new DbContextOptionsBuilder<DeviceHealthDbContext>();
        optionsBuilder.UseNpgsql(ConnectionString);

        await using var context = new DeviceHealthDbContext(optionsBuilder.Options);

        await context.Database.EnsureDeletedAsync();
        await context.Database.MigrateAsync();
    }

    public Task DisposeAsync() => Task.CompletedTask;
}

[CollectionDefinition("ReadingsDatabase")]
public class ReadingsDatabaseCollection : ICollectionFixture<ReadingsDatabaseFixture>
{
}