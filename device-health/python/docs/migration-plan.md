# Device Health Python — PostgreSQL and Alembic Migration Plan

## Boundary and ownership

The Python implementation owns `public.python_readings` and Alembic's
`public.alembic_version`. It does not read, write, alter, or track tables and
migration history owned by the Java, C#, or Go implementations.

## Initial migration

Create one reviewed Alembic revision that creates `python_readings` with a
`BIGINT` generated-always identity beginning at `1000000`, `VARCHAR(64)`
device name, database-generated `TIMESTAMPTZ(3)` timestamp, and finite
`DOUBLE PRECISION` temperature. Include the device-name and finite-value
checks, `(device_name, timestamp)` uniqueness constraint, and descending
`(device_name, reading_id DESC)` current-reading index described in
`requirements.md`.

Name Python-owned database objects with a `python_` prefix where practical.
Review the generated migration and its downgrade before applying it. The
downgrade may remove only Python-owned objects.

## Planned workflow

These commands become runnable only after the project and Alembic environment
exist. Applying or rolling back a migration changes a database and should be a
deliberate later step.

```zsh
cd /Users/arizonaedwards/Source/web/SoftwareEngineeringPractice/repos/software-engineering-practice/device-health/python

# Inspect revision state against the development database.
uv run alembic current
uv run alembic history

# After reviewing an initial revision, apply it to development.
uv run alembic upgrade head

# During local development only, reverse the most recent revision.
uv run alembic downgrade -1
```

The Alembic configuration reads the database URL from an environment variable;
do not commit credentials. Integration-test commands must explicitly use
`DEVICE_HEALTH_TEST_DATABASE_URL`, which points only to disposable
`practice_test`.

## Change discipline

Once a revision has been applied to a shared environment, treat it as
immutable. Make a new revision for every subsequent schema change and test the
upgrade path from both an empty database and the preceding revision.
