# Device Health C# — PostgreSQL and EF Core Migration Plan

## Boundary and ownership

The existing Java schema in database practice contains readings,
readings_reading_id_seq, and Flyway metadata. It remains untouched.

The C# service owns public.csharp_readings and EF Core's
public.__EFMigrationsHistory. EF Core migrations are tracked as C# source in
the Infrastructure project and committed with the application. The C# service
must not write to flyway_schema_history or reuse the Java table.

This preserves the one-readings-table model within the C# service while keeping
the learning exercise isolated.

## Initial migration goal

The first EF Core migration, tentatively InitialCreate, creates:

~~~text
public.csharp_readings
  reading_id  BIGINT GENERATED ALWAYS AS IDENTITY (START WITH 1000000)
  device_name VARCHAR(64) NOT NULL
  timestamp   TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP
  value       DOUBLE PRECISION NOT NULL

  PRIMARY KEY (reading_id)
  UNIQUE (device_name, timestamp)
  CHECK device name matches ^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$
  CHECK value is not NaN, +Infinity, or -Infinity
  INDEX (device_name, reading_id DESC)
~~~

Table, constraint, and index identifiers should start with csharp_ where
practical, avoiding collisions with the Java schema. Examples are
pk_csharp_readings, uq_csharp_readings_device_name_timestamp, and
idx_csharp_readings_device_name_reading_id_desc.

## EF Core mapping requirements

- Use EF Core with the Npgsql PostgreSQL provider.
- Map the persistence entity explicitly to csharp_readings in public.
- Map reading_id to a long identity column generated on add, starting at
  1000000.
- Map timestamp to timestamp(3) with time zone, generated on add, with the
  PostgreSQL default CURRENT_TIMESTAMP.
- Map value to PostgreSQL double precision and validate finite values in both
  application input validation and the database constraint.
- Keep EF and Npgsql configuration in Infrastructure; Domain and Application
  do not reference EF Core provider types.

CURRENT_TIMESTAMP is PostgreSQL's transaction timestamp. Each normal insert is
expected to be its own short transaction, satisfying the current
server-assigned timestamp requirement.

## Planned workflow

The implementation will create the solution, then add a migration after entity
configuration review. The expected developer workflow is:

~~~zsh
# Create a reviewed migration from the C# solution directory.
dotnet ef migrations add InitialCreate --project src/DeviceHealth.Infrastructure --startup-project src/DeviceHealth.Api

# Inspect the generated migration before applying it.
dotnet ef migrations script --idempotent --project src/DeviceHealth.Infrastructure --startup-project src/DeviceHealth.Api

# Apply tracked migrations to the configured development database.
dotnet ef database update --project src/DeviceHealth.Infrastructure --startup-project src/DeviceHealth.Api
~~~

These are documentation only until the projects and EF tooling are created.
Applying a migration changes the database and needs explicit future approval.

## Review checklist before applying

- The migration creates csharp_readings, not readings.
- Identity start is exactly 1000000.
- timestamp is timestamp(3) with time zone and defaults to CURRENT_TIMESTAMP.
- The device-name regex is PostgreSQL-compatible and anchored.
- The finite-value check handles PostgreSQL special double values.
- The unique constraint and descending current-reading index are present.
- The Down migration removes only C# objects and never Java/Flyway objects.

After applying, use psql schema inspection and infrastructure integration tests
to verify the actual database instead of relying only on generated C#.

## Connection configuration

The connection string is infrastructure configuration, not part of the live
devicehealth.conf file. Use an uncommitted local mechanism such as a user-secret
or the environment variable ConnectionStrings__DeviceHealth. Do not commit
passwords or local database credentials.

The development database is practice; the test suite uses a separate,
explicitly configured database such as practice_csharp_test. The same migration
chain applies to both.

## Change discipline

After InitialCreate has been applied to any shared environment, do not edit it
to change the schema. Add a named migration for each schema change, review its
SQL, and test the complete chain against both an empty and already-migrated
database. A future SQL Server implementation gets its own persistence
implementation and migration strategy; it does not alter this PostgreSQL
migration history in place.
