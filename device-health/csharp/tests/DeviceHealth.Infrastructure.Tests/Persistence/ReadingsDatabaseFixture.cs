using Microsoft.EntityFrameworkCore;
using Microsoft.Extensions.Configuration;

namespace DeviceHealth.Infrastructure.Persistence;

public class ReadingsDatabaseFixture : IAsyncLifetime
{
    public DeviceHealthDbContext Context { get; private set; } = null!;
    public string ConnectionString { get; private set; } = null!;

    public async Task InitializeAsync()
    {
        var configuration = new ConfigurationBuilder()
            .AddEnvironmentVariables()
            .Build();

        var connectionString = configuration.GetConnectionString("DeviceHealthTest")
            ?? throw new InvalidOperationException(
                "Set ConnectionStrings__DeviceHealthTest before running these tests.");

        var optionsBuilder = new DbContextOptionsBuilder<DeviceHealthDbContext>();
        optionsBuilder.UseNpgsql(connectionString);

        Context = new DeviceHealthDbContext(optionsBuilder.Options);

        await Context.Database.EnsureDeletedAsync();
        await Context.Database.MigrateAsync();
    }

    public async Task DisposeAsync()
    {
        await Context.DisposeAsync();
    }
}

[CollectionDefinition("ReadingsDatabase")]
public class ReadingsDatabaseCollection : ICollectionFixture<ReadingsDatabaseFixture>
{
}