using Microsoft.EntityFrameworkCore;
using Microsoft.EntityFrameworkCore.Metadata.Builders;

namespace DeviceHealth.Infrastructure.Persistence.Entities;

public class ReadingEntityConfiguration : IEntityTypeConfiguration<ReadingEntity>
{
    public void Configure(EntityTypeBuilder<ReadingEntity> builder)
    {
        builder.ToTable("csharp_readings");

        builder.HasKey(r => r.ReadingId);

        builder.Property(r => r.ReadingId)
            .HasColumnName("reading_id")
            .UseIdentityAlwaysColumn()
            .HasIdentityOptions(startValue: 1000000);

        builder.Property(r => r.DeviceName)
            .HasColumnName("device_name")
            .HasMaxLength(64)
            .IsRequired();

        builder.Property(r => r.Timestamp)
            .HasColumnName("timestamp")
            .HasPrecision(3)
            .HasDefaultValueSql("CURRENT_TIMESTAMP")
            .IsRequired();

        builder.Property(r => r.Value)
            .HasColumnName("value")
            .IsRequired();

        builder.HasIndex(r => new { r.DeviceName, r.Timestamp })
            .IsUnique()
            .HasDatabaseName("uq_csharp_readings_device_name_timestamp");

        builder.HasIndex(r => new { r.DeviceName, r.ReadingId })
            .HasDatabaseName("idx_csharp_readings_device_name_reading_id_desc")
            .IsDescending(false, true); // device_name ASC, reading_id DESC

        builder.ToTable(t => t.HasCheckConstraint(
            "ck_csharp_readings_device_name_format",
            "device_name ~ '^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$'"));

        builder.ToTable(t => t.HasCheckConstraint(
            "ck_csharp_readings_value_is_finite",
            "value <> 'NaN'::DOUBLE PRECISION AND value <> 'Infinity'::DOUBLE PRECISION AND value <> '-Infinity'::DOUBLE PRECISION"));
    }
}