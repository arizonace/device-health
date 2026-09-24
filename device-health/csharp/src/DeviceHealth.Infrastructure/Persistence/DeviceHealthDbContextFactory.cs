using Microsoft.EntityFrameworkCore;
using Microsoft.EntityFrameworkCore.Design;
using Microsoft.Extensions.Configuration;

namespace DeviceHealth.Infrastructure.Persistence;

public class DeviceHealthDbContextFactory : IDesignTimeDbContextFactory<DeviceHealthDbContext>
{
    public DeviceHealthDbContext CreateDbContext(string[] args)
    {
        var configuration = new ConfigurationBuilder()
            .SetBasePath(Directory.GetCurrentDirectory())
            .AddJsonFile("appsettings.json", optional: true)
            .AddJsonFile("appsettings.Development.json", optional: true)
            .AddUserSecrets("be67de55-796c-4764-8334-89dc918da28a")
            .Build();

        var connectionString = configuration.GetConnectionString("DeviceHealth")
            ?? throw new InvalidOperationException(
                "Connection string 'DeviceHealth' not found. Check appsettings.Development.Local.json.");
        System.Console.WriteLine("===DIAG=== " + connectionString);

        var optionsBuilder = new DbContextOptionsBuilder<DeviceHealthDbContext>();
        optionsBuilder.UseNpgsql(connectionString);

        return new DeviceHealthDbContext(optionsBuilder.Options);
    }
}