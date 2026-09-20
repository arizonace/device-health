using DeviceHealth.Infrastructure.Persistence.Entities;
using Microsoft.EntityFrameworkCore;

namespace DeviceHealth.Infrastructure.Persistence;

public class DeviceHealthDbContext(DbContextOptions<DeviceHealthDbContext> options) : DbContext(options)
{
    public DbSet<ReadingEntity> Readings => Set<ReadingEntity>();

    protected override void OnModelCreating(ModelBuilder modelBuilder)
    {
        modelBuilder.ApplyConfigurationsFromAssembly(typeof(DeviceHealthDbContext).Assembly);
    }  
}
