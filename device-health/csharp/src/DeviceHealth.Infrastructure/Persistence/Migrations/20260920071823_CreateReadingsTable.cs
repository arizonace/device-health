using System;
using Microsoft.EntityFrameworkCore.Migrations;
using Npgsql.EntityFrameworkCore.PostgreSQL.Metadata;

#nullable disable

namespace DeviceHealth.Infrastructure.Persistence.Migrations
{
    /// <inheritdoc />
    public partial class CreateReadingsTable : Migration
    {
        /// <inheritdoc />
        protected override void Up(MigrationBuilder migrationBuilder)
        {
            migrationBuilder.CreateTable(
                name: "csharp_readings",
                columns: table => new
                {
                    reading_id = table.Column<long>(type: "bigint", nullable: false)
                        .Annotation("Npgsql:IdentitySequenceOptions", "'1000000', '1', '', '', 'False', '1'")
                        .Annotation("Npgsql:ValueGenerationStrategy", NpgsqlValueGenerationStrategy.IdentityAlwaysColumn),
                    device_name = table.Column<string>(type: "character varying(64)", maxLength: 64, nullable: false),
                    timestamp = table.Column<DateTimeOffset>(type: "timestamp(3) with time zone", precision: 3, nullable: false, defaultValueSql: "CURRENT_TIMESTAMP"),
                    value = table.Column<double>(type: "double precision", nullable: false)
                },
                constraints: table =>
                {
                    table.PrimaryKey("PK_csharp_readings", x => x.reading_id);
                    table.CheckConstraint("ck_csharp_readings_device_name_format", "device_name ~ '^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$'");
                    table.CheckConstraint("ck_csharp_readings_value_is_finite", "value <> 'NaN'::DOUBLE PRECISION AND value <> 'Infinity'::DOUBLE PRECISION AND value <> '-Infinity'::DOUBLE PRECISION");
                });

            migrationBuilder.CreateIndex(
                name: "idx_csharp_readings_device_name_reading_id_desc",
                table: "csharp_readings",
                columns: new[] { "device_name", "reading_id" },
                descending: new[] { false, true });

            migrationBuilder.CreateIndex(
                name: "uq_csharp_readings_device_name_timestamp",
                table: "csharp_readings",
                columns: new[] { "device_name", "timestamp" },
                unique: true);
        }

        /// <inheritdoc />
        protected override void Down(MigrationBuilder migrationBuilder)
        {
            migrationBuilder.DropTable(
                name: "csharp_readings");
        }
    }
}
