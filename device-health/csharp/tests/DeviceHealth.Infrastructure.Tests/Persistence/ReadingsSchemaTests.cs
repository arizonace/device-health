using Microsoft.EntityFrameworkCore;
using Npgsql;

namespace DeviceHealth.Infrastructure.Persistence;

[Collection("ReadingsDatabase")]
public class ReadingsSchemaTests
{
    private readonly ReadingsDatabaseFixture _fixture;

    public ReadingsSchemaTests(ReadingsDatabaseFixture fixture)
    {
        _fixture = fixture;
    }

    [Fact]
    public async Task ReadingIdColumn_IsIdentityAlways()
    {
        await using var connection = new NpgsqlConnection(_fixture.ConnectionString);
        await connection.OpenAsync();

        await using var command = connection.CreateCommand();
        command.CommandText = @"
            SELECT is_identity, identity_generation
            FROM information_schema.columns
            WHERE table_name = 'csharp_readings' AND column_name = 'reading_id'";

        await using var reader = await command.ExecuteReaderAsync();
        Assert.True(await reader.ReadAsync());
        Assert.Equal("YES", reader.GetString(0));
        Assert.Equal("ALWAYS", reader.GetString(1));
    }

    [Fact]
    public async Task ReadingIdSequence_StartsAtOrAbove1000000()
    {
        await using var connection = new NpgsqlConnection(_fixture.ConnectionString);
        await connection.OpenAsync();

        await using var command = connection.CreateCommand();
        command.CommandText = @"
          SELECT start_value FROM pg_sequences
          WHERE schemaname || '.' || sequencename = pg_get_serial_sequence('csharp_readings', 'reading_id')";

        var startValue = (long)(await command.ExecuteScalarAsync())!;
        Assert.True(startValue >= 1_000_000);
    }

    [Fact]
    public async Task DeviceNameFormatCheckConstraint_Exists()
    {
        await using var connection = new NpgsqlConnection(_fixture.ConnectionString);
        await connection.OpenAsync();

        await using var command = connection.CreateCommand();
        command.CommandText = @"
            SELECT pg_get_constraintdef(oid) FROM pg_constraint
            WHERE conname = 'ck_csharp_readings_device_name_format'";

        var definition = (string?)await command.ExecuteScalarAsync();
        Assert.NotNull(definition);
        Assert.Contains("A-Za-z0-9", definition);
    }

    [Fact]
    public async Task UniqueConstraint_OnDeviceNameAndTimestamp_Exists()
    {
        await using var connection = new NpgsqlConnection(_fixture.ConnectionString);
        await connection.OpenAsync();

        await using var command = connection.CreateCommand();
        command.CommandText = @"
            SELECT constraint_type FROM information_schema.table_constraints
            WHERE table_name = 'csharp_readings'
              AND constraint_name = 'uq_csharp_readings_device_name_timestamp'";

        var constraintType = (string?)await command.ExecuteScalarAsync();
        Assert.Equal("UNIQUE", constraintType);
    }

    [Fact]
    public async Task DescendingIndex_OnDeviceNameAndReadingId_Exists()
    {
        await using var connection = new NpgsqlConnection(_fixture.ConnectionString);
        await connection.OpenAsync();

        await using var command = connection.CreateCommand();
        command.CommandText = @"
            SELECT indexdef FROM pg_indexes
            WHERE indexname = 'idx_csharp_readings_device_name_reading_id_desc'";

        var indexDef = (string?)await command.ExecuteScalarAsync();
        Assert.NotNull(indexDef);
        Assert.Contains("DESC", indexDef);
    }
}