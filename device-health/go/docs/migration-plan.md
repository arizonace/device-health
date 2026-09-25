# Device Health Go — PostgreSQL and Goose Migration Plan

## Boundary and ownership

The existing Java schema in database `practice` contains `readings`,
`readings_reading_id_seq`, and Flyway metadata. The existing C# schema
contains `csharp_readings` and EF Core's `public.__EFMigrationsHistory`.
Neither is touched by this plan.

The Go service owns `public.go_readings` and Goose's own migration-history
table, `public.goose_db_version`. Goose migrations are tracked as plain `.sql`
files under `migrations/` and committed with the application — there is no
generated-code intermediary the way EF Core generates a C# migration class.
The Go service must not write to `flyway_schema_history`,
`__EFMigrationsHistory`, or reuse the Java or C# tables.

This preserves the one-readings-table-per-implementation model while keeping
each language's learning exercise isolated. `practice_test` is shared,
disposable ground: it may be reset or obliterated by the integration tests of
any implementation, Go included, and this plan assumes no state there
survives between test runs.

## Initial migration goal

The first Goose migration, `migrations/00001_create_go_readings.sql`, creates:

~~~text
public.go_readings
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

Table, constraint, and index identifiers should start with `go_` where
practical, avoiding collisions with the Java and C# schemas. Examples are
`pk_go_readings`, `uq_go_readings_device_name_timestamp`, and
`idx_go_readings_device_name_reading_id_desc`.

## Goose migration requirements

- Write plain SQL, guarded by Goose's `-- +goose Up` and `-- +goose Down`
  annotations, rather than a generated abstraction. There is no ORM model to
  keep in sync — the migration file itself is the only source of truth for
  the schema, and there is no separate entity-configuration class that could
  drift from it.
- The `Up` section creates `go_readings` with the columns, constraints, and
  index above, named with the `go_` prefix.
- The `Down` section for this initial migration drops only `go_readings`. It
  does not attempt to reverse anything outside this service's ownership.
- The finite-value CHECK constraint and the device-name CHECK constraint are
  written directly in SQL, since Goose has no equivalent to EF Core's Fluent
  API for expressing them in a host language.
- The application connects with `pgxpool` and issues only parameterized SQL —
  no query or migration in this project builds SQL by string concatenation.
- Application code (domain and service layers) does not import `pgxpool` or
  any PostgreSQL-specific type; those stay in the persistence package, mirror
  of the C# plan's Domain/Application boundary with EF Core provider types.

`CURRENT_TIMESTAMP` is PostgreSQL's transaction timestamp. Each normal insert
is expected to be its own short transaction (or a transaction of one
statement), satisfying the current server-assigned timestamp requirement —
the same behavior the C# plan relies on, unrelated to which client library
issues the `INSERT`.

## Planned workflow

Because Goose migrations are hand-authored SQL rather than generated from a
model, there is no "add a migration from the model" step — the file is
written directly, then applied. The expected developer workflow is:

~~~zsh
# Write the migration file directly (already planned as 00001_create_go_readings.sql).
# Review the SQL by reading the file — there is no separate generation or
# preview step the way `dotnet ef migrations script` produces one from a
# C# model; the .sql file *is* the reviewable artifact.

# Check which migrations are applied vs. pending against the configured database.
goose -dir migrations postgres "$DEVICE_HEALTH_DATABASE_URL" status

# Apply pending migrations to the configured development database.
goose -dir migrations postgres "$DEVICE_HEALTH_DATABASE_URL" up

# Roll back the most recently applied migration, if needed during development.
goose -dir migrations postgres "$DEVICE_HEALTH_DATABASE_URL" down
~~~

These are documentation only until the module and Goose tooling are set up.
Applying a migration changes the database and needs explicit future approval,
the same as the C# plan.

## Review checklist before applying

- The migration creates `go_readings`, not `readings` or `csharp_readings`.
- Identity start is exactly `1000000`.
- `timestamp` is `timestamp(3) with time zone` and defaults to
  `CURRENT_TIMESTAMP`.
- The device-name regex is PostgreSQL-compatible and anchored.
- The finite-value check handles PostgreSQL's special double values (`NaN`,
  `Infinity`, `-Infinity`), written explicitly since there is no Fluent API
  to generate this clause.
- The unique constraint and descending current-reading index are present.
- The `Down` section removes only `go_readings` and never touches Java,
  Flyway, C#, or EF Core objects.
- `-- +goose Up` and `-- +goose Down` annotations are present and correctly
  delimit each section — a missing or malformed annotation is a Goose parse
  error, not a silently-wrong migration, but is worth checking before the
  file is committed.

After applying, use `psql` schema inspection and integration tests to verify
the actual database instead of relying only on the migration file having
looked correct.

## Connection configuration

The connection string is infrastructure configuration, not part of the live
`devicehealth.conf` file (default location
`~/.config/azonelayer/Practice/DeviceHealth/devicehealth.conf`). It is
supplied only through the untracked `DEVICE_HEALTH_DATABASE_URL` environment
variable. Do not commit passwords or local database credentials, and do not
place the connection string in `devicehealth.conf` under any circumstance.

The development database is `practice`. Integration tests use only
`DEVICE_HEALTH_TEST_DATABASE_URL`, which must point at `practice_test` — a
database explicitly understood to be disposable and shared across every
implementation's integration tests, not a database this plan treats as
stable state. The same migration chain applies to both `practice` and
`practice_test`.

## Change discipline

Once a migration has been applied to any shared environment, it is immutable
— Goose has no equivalent to editing a not-yet-shared EF Core migration
in place, since there is no separate "pending" migration class to revise
before it's committed; every Goose migration file is committed as soon as
it's written. Any schema change after `00001_create_go_readings.sql` has been
applied anywhere shared gets a new, sequentially numbered migration file
(e.g. `00002_...sql`), reviewed as SQL directly, and tested against both an
empty database and an already-migrated one. A future implementation in
another language gets its own persistence implementation and migration
strategy; it does not alter this Goose migration history in place, the same
boundary this plan draws around the Java and C# histories above.
