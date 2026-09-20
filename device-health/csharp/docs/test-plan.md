# Device Health C# — Test Plan

## Purpose and test levels

Tests are organized by the boundary they exercise. Fast tests should make up
the majority of the suite; PostgreSQL tests prove the real schema and SQL
behavior match the abstraction.

| Level | Planned project | Dependencies | Purpose |
| --- | --- | --- | --- |
| Domain unit | tests/DeviceHealth.Domain.Tests | xUnit only | Value objects and pure health rules. |
| Application unit | tests/DeviceHealth.Application.Tests | Fakes for repository, settings, clock, and health probe | Use-case orchestration and failures. |
| API/controller | tests/DeviceHealth.Api.Tests | ASP.NET Core in-memory test host with fakes | Routing, JSON, status, error envelope, and middleware. |
| Infrastructure integration | tests/DeviceHealth.Infrastructure.Tests | Dedicated PostgreSQL test database | EF mappings, migrations, constraints, indexes, and queries. |

All test projects use xUnit. A Fact describes one fixed behavior and a Theory
runs the same behavior against multiple input cases. dotnet test builds the
solution, discovers xUnit tests, and runs them. Tests must not rely on execution
order.

## Domain unit coverage

### Device names

- Accept valid alphanumeric first characters and internal - or _.
- Accept a valid 64-character name.
- Reject empty names, spaces, unsupported punctuation, leading - or _, and
  names longer than 64 characters.
- Preserve case; Device-01 and device-01 remain distinct names.

### Temperatures and health

- Return UNKNOWN when no reading exists.
- Return HEALTHY exactly at minimum and maximum.
- Return UNHEALTHY immediately below minimum and above maximum.
- Return OFFLINE only when age is strictly greater than the threshold.
- Confirm an age exactly equal to the threshold is not offline.
- Confirm offline wins over an out-of-range temperature.
- Use a fixed TimeProvider or clock in every time-sensitive test.

### Reading selection

- Select the greatest reading_id as current.
- Do not select by timestamp when a test intentionally supplies a newer ID
  with an older timestamp.

## Application unit coverage

- Recording a valid reading sends a validated device name and finite value to
  the repository and returns the generated reading.
- Invalid names and non-finite values fail before a repository call.
- Current-reading lookup reports a not-found application result without leaking
  persistence details.
- Health lookup returns UNKNOWN without a reading and otherwise uses the
  settings snapshot and captured evaluation time.
- Range lookup passes both inclusive bounds and returns the repository result.
- Reversed range bounds are rejected before querying.
- A missing initial settings snapshot produces configuration unavailable.
- Settings parsing accepts positive whole-second posting and offline values and
  rejects fractional, zero, negative, non-numeric, and overflow values.
- Repository connectivity failures translate to database unavailable.
- Unexpected failures are retained as internal failures for the central API
  exception handler to map safely.

## API and controller coverage

Run these through ASP.NET Core's in-memory test host, not by calling controller
methods directly. Replace external dependencies with deterministic fakes.

- POST returns 201, camel-case JSON, generated reading fields, and no
  caller-controlled timestamp.
- Invalid device names, missing value, malformed JSON, and non-finite values
  return a safe 400 envelope.
- Health for an unseen device returns 200, UNKNOWN, and
  lastReadingIfKnown: null.
- Current reading for an unseen device returns the safe 404 envelope.
- Range lookup requires fromInclusive and toInclusive, accepts offsets, rejects
  malformed or reversed bounds, and returns an empty readings array for no
  matches.
- Database unavailable produces 503; duplicate timestamp produces 409.
- An unhandled exception produces the fixed safe 500 envelope without exception
  text or local paths.
- /health returns 200 or 503 according to the probe and reports DEGRADED when
  no valid configuration exists.
- Response count increases for successful and failed completed responses.
- A valid changed settings revision is used on the following request; an
  invalid revision keeps the preceding known-good snapshot; unchanged invalid
  content is not repeatedly parsed.

## PostgreSQL integration coverage

Integration tests use a dedicated disposable database, such as
practice_csharp_test, never the developer's practice database. The test role
needs permission to create/drop that database or setup must use a pre-created
isolated database. Connection strings are supplied only by test environment
configuration and are never committed.

Before each isolated run, apply C# EF Core migrations. Afterwards remove test
data or recreate the database. Tests must not target the Java readings table or
Flyway metadata.

- Apply the empty-to-current migration chain.
- Verify csharp_readings is the only created application table.
- Verify generated identity starts at 1000000 and increases.
- Verify PostgreSQL assigns a TIMESTAMPTZ(3) timestamp when one is not supplied.
- Verify the name-format and finite-value check constraints.
- Verify duplicate (device_name, timestamp) is rejected.
- Verify current-reading query selects greatest reading_id.
- Verify range queries include both endpoints and order by timestamp ascending.
- Verify the current-reading index exists.
- Verify a failed insert or migration is classified without requiring provider
  exception messages in higher layers.

## Execution guidance

From the C# solution directory, normal execution will be:

~~~zsh
dotnet test
~~~

During development, a project or named test can be targeted:

~~~zsh
dotnet test tests/DeviceHealth.Domain.Tests
dotnet test --filter FullyQualifiedName~Health
~~~

The solution and test projects do not yet exist, so these commands are planned
rather than runnable.

## Completion criteria

The basic service is ready for manual smoke testing only when unit, API, and
PostgreSQL integration suites pass; migrations apply cleanly to an empty
dedicated C# database; and the scenarios in smoke-tests.md pass against a local
running API.
