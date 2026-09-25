# Device Health Go — Test Plan

## 1. Purpose and test levels

This plan turns the Go requirements in `docs/requirements.md` into automated
checks. `curl` smoke checks confirm a running local deployment, but they do not
substitute for automated tests. 

The suite is organized by the boundary it exercises. Fast tests should make up
the majority of the suite.

| Level | Location | Dependencies | Purpose |
| --- | --- | --- | --- |
| Domain unit | `internal/domain` | Go standard library | Validate value objects and pure health rules. |
| Application unit | `internal/app` | Handwritten fakes for ports, settings, and clock | Test use-case orchestration and error classification. |
| Configuration unit | `internal/config` | Temporary configuration files and a controllable file-change observation boundary | Test parsing and last-known-good reload behavior. |
| HTTP API | `internal/httpapi` | `net/http/httptest`, fakes, and a capture logger | Test routes, JSON, status codes, error envelopes, and middleware without opening a TCP port. |
| PostgreSQL integration | `internal/postgres` | `practice_test`, Goose, and PostgreSQL | Test the real migration, constraints, queries, pool, and health probe. |
| Manual smoke | `docs/smoke-tests.md` | Running API, PostgreSQL, and `curl` | Confirm the assembled local service works end to end. |

The planned module is `github.com/arizonace/software-engineering-practice/device-health/go`.
Until the module and packages exist, the commands and paths below are planned,
not runnable.

## 2. Go test conventions

- Test files end in `_test.go`; test functions begin with `Test` and receive
  `*testing.T`.
- Use Arrange–Act–Assert. Test names describe observable behavior, for example
  `TestEvaluateReturnsOfflineAfterThreshold`.
- Prefer table-driven tests for validation and boundary cases. Each row is run
  as a named subtest with `t.Run`.
- Use `t.Helper()` in shared assertion and fixture helpers so a failure points
  at the calling test.
- Use a fixed `func() time.Time` in every time-sensitive unit or handler test.
  Tests must not depend on wall-clock timing or sleep to cross a boundary.
- All expected timestamps are UTC and truncated to milliseconds. Tests compare
  millisecond-normalized values, not finer precision.
- Use small handwritten fakes rather than a mocking framework. A fake records
  received arguments and returns deterministic configured results.
- Do not make tests depend on execution order. Do not call `t.Parallel()` in
  tests that share the live configuration file, response counter, or
  `practice_test` database.
- Test public behavior. Where an unexported helper has meaningful independent
  behavior, cover it through the exported domain, application, or HTTP path
  rather than by coupling tests to implementation details.
- Error-response tests assert both the expected public code and the absence of
  SQL, database URLs, credentials, filesystem paths, stack traces, raw driver
  errors, and echoed invalid values.
- 400 Errors include real diagnostic value depending on the cause.
  - "Timestamps must be in UTC format."
  - "Invalid device name format"
  - "Time range inverted"
  - "Temperature must be a finite number."
  - "Unrecognized parameter."
  - "Missing required parameter <parameter_name>".
    Note known parameter names are not offending data and are safe to report.
    In contrast, an unrecognized parameter name is offending data and
    will not be echoed. Values are never echoed.

  
## 3. Domain unit tests

Domain tests are pure and need no database, filesystem, HTTP server, or
configuration provider.

### 3.1 DeviceName

Table-driven tests cover the regex `^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`.

| Scenario | Expected result |
| --- | --- |
| One alphanumeric character | Accepted. |
| Valid internal `-` and `_` characters | Accepted. |
| Valid 64-character name | Accepted. |
| Empty string or a name longer than 64 characters | `ErrInvalidDeviceName`. |
| Leading `-` or `_` | `ErrInvalidDeviceName`. |
| Whitespace, slash, dot, non-ASCII punctuation, or control characters | `ErrInvalidDeviceName`. |
| `Device-01` and `device-01` | Both accepted and remain distinct; case is preserved. |

The same constructor/validation rule is tested for a configured `station_identifier`.

### 3.2 Reading values and timestamps

- A finite temperature, including values outside the configured healthy range,
  creates a valid reading value.
- `math.NaN()`, positive infinity, and negative infinity are rejected with the
  domain finite-temperature error.
- A UTC value with sub-millisecond nanoseconds is truncated, never rounded, to
  milliseconds.
- A non-UTC `time.Time` is rejected.
- A timestamp already at millisecond precision remains unchanged.
- Reading construction preserves the server-assigned `reading_id` and does not
  attempt to infer currentness from a timestamp.

### 3.3 TimeRange

`TimeRange` is the domain boundary for inclusive range queries.

| Scenario | Expected result |
| --- | --- |
| Equal `from` and `to` | Accepted as a one-instant inclusive range. |
| `from` before `to` | Accepted. |
| `from` after `to` | Validation error; no repository query is allowed later. |
| Sub-millisecond endpoints | Both normalized to UTC milliseconds before comparison and storage. |
| Non-UTC endpoints | Rejected. |

### 3.4 Health evaluation

Use a table-driven test with a fixed `now`, valid threshold values, and a
millisecond-precision reading timestamp.

| Current-reading condition | Expected status |
| --- | --- |
| No reading | `UNKNOWN`. |
| Age less than threshold; temperature exactly minimum or maximum | `HEALTHY`. |
| Age less than or equal to threshold; temperature below minimum | `UNHEALTHY`. |
| Age less than or equal to threshold; temperature above maximum | `UNHEALTHY`. |
| Age exactly equal to `offline_threshold_seconds` | Health is decided by temperature; not `OFFLINE`. |
| Age one millisecond greater than the threshold | `OFFLINE`. |
| Offline and out-of-range temperature | `OFFLINE`; offline dominates. |

Note: Health evaluation tests rely on valid domain objects. 
Health evaluation tests on invalid domain objects is explicitly undefined.

## 4. Application unit tests

Application tests construct the service with a fake `ReadingStore`, fake
database probe as needed, a snapshot settings provider, and a fixed UTC clock.
They never connect to PostgreSQL.

### 4.1 Recording a reading

- A valid device and finite temperature call the store with the validated
  domain values and return the persisted server-assigned reading.
- A temperature below or above the healthy range is valid data and is stored.
- An invalid device name or non-finite temperature fails before any store call.
- Configuration unavailable before the first valid load returns the
  application result mapped to `CONFIGURATION_UNAVAILABLE`; it does not call
  the store.
- A storage uniqueness collision becomes the conflict-specific application
  result.
- A required storage failure becomes database unavailable rather than a false
  success.
- An unexpected fake error remains an internal application failure for the
  HTTP layer to map safely.

### 4.2 Health, current-reading, and range behavior

- A missing current reading returns `UNKNOWN` with no last reading for the
  health use case.
- A known reading is evaluated using one captured settings snapshot and the
  injected UTC clock.
- Current-reading lookup with no reading returns the application not-found
  outcome; it is not the same as health's `UNKNOWN` outcome.
- Range lookup passes the validated, inclusive `TimeRange` endpoints to the
  store and returns an empty collection without converting it to not found.
- An inverted `TimeRange` fails before a store call.
- Store failures do not become `UNKNOWN`, empty range results, or not found.

### 4.3 Service health

- A successful database probe produces `UP` / `database: UP` together with
  the supplied station name, injected current time, non-negative uptime, and
  response count supplied by the middleware boundary.
- A failed database probe produces `DOWN` / `database: DOWN` without driver or
  connection details.
- Before a first valid configuration load, service health is `503`, `DOWN`,
  has `station_identifier: null`, and still reflects the actual probe result for the
  database field.

## 5. Configuration unit tests

Configuration tests use a unique temporary directory and configuration file
for each test. They never modify the user's live `devicehealth.conf`.

### 5.1 Initial parsing and validation

- A complete valid configuration loads finite ordered temperature thresholds,
  positive whole-second posting/offline values, valid `station_identifier`, and a
  boolean `log_sanitized_content`.
- Reject missing required keys, duplicate keys, unknown keys, malformed
  numbers or booleans, non-finite thresholds, inverted thresholds, zero or
  negative periods, fractional periods, overflow, and invalid station names.
- Accept integers and trailing decimal points for floating point values.
- An invalid initial file leaves no usable snapshot. Device endpoints must
  subsequently receive the configuration-unavailable application outcome.
- Leading/trailing whitespace around keys, values, and the = sign, and
  whitespace before a comment marker, are all accepted.
- Inline comment following a valid key=value on the same line is accepted
  and stripped correctly (*new).
- Configuration parsing never reads database credentials from the file.

### 5.2 Reload behavior

- A valid modified file replaces the snapshot used by the next request without
  restarting the service.
- A modified invalid file logs one safe operator-facing configuration error and
  preserves the preceding valid snapshot.
- Repeated reads of an unchanged invalid file do not repeatedly parse or log
  the same revision.
- A later modification, even from one invalid revision to another, is retried.
- A later valid modification replaces the prior good snapshot.
- Concurrent snapshot readers always receive a complete immutable old or new
  snapshot, never partially parsed settings. Run this package with `-race`.

## 6. HTTP API and middleware tests

Run the real, explicitly constructed `http.ServeMux` in memory through
`net/http/httptest`. Do not call individual handler methods directly and do
not open a TCP listener.

Use deterministic fakes and a fixed clock. Decode response JSON into response
DTOs for most assertions; use focused string assertions for the required
timestamp form `YYYY-MM-DDTHH:MM:SS.mmmZ`.

### 6.1 Successful endpoint responses

| Request | Expected result |
| --- | --- |
| `POST /devices/{deviceName}/readings` with a finite number | `201 Created`, JSON content type, the device, and a server-assigned UTC millisecond reading; no caller timestamp is accepted. |
| `POST /devices/{deviceName}/readings` with a finite number, with and without decimals, with and without digits after the decimal | `201 Created`, JSON content type, the device, and a server-assigned UTC millisecond reading; no caller timestamp is accepted. |
| `GET /devices/{deviceName}/health` with healthy, unhealthy, or offline state | `200 OK`, required status, and `lastReadingIfKnown`. |
| `GET /devices/{deviceName}/health` for no reading | `200 OK`, `UNKNOWN`, and no `lastReadingIfKnown` property. |
| `GET /devices/{deviceName}/reading` for a known reading | `200 OK` and the reading response shape. |
| `GET /devices/{deviceName}/readings` | `200 OK`; ordered readings or an empty `readings` array. |
| `GET /health` with available database and settings | `200 OK`, `UP`, `database: UP`, station name, UTC millisecond `now`, uptime, and response count. |
| `GET /health` with unavailable database | `503`, `DOWN`, `database: DOWN`, and no connection detail. |

### 6.2 Validation, configuration, and failure responses

- Invalid device names on every device route produce `400` and
  `VALIDATION_ERROR`.
- Missing body, malformed JSON, an unknown JSON field, missing `temperature`, a non-number, or a non-finite value produce the same safe `400` envelope.
- Missing, malformed, non-UTC, or inverted `from` / `to` parameters produce
  `400 VALIDATION_ERROR` with error detail text as specified in section 2.
- Current-reading not found maps to `404 READING_NOT_FOUND`.
- A recognized timestamp uniqueness conflict maps to `409
  READING_TIMESTAMP_CONFLICT`.
- A required database failure maps to `503 DATABASE_UNAVAILABLE`.
- An unexpected failure maps to `500 INTERNAL_ERROR`.
- Before the first valid configuration load, device endpoints map to `503
  CONFIGURATION_UNAVAILABLE`; `/health` returns its special `503 DOWN`
  document with `station_identifier: null`.
- All endpoint failures use the non-empty `error` envelope, JSON content type,
  required code, and a safe message. Assert that they do not expose internal
  error text or invalid input.

### 6.3 JSON, route, and middleware behavior

- Assert exact JSON property names from the requirements, including
  `lastReadingIfKnown`, `station_identifier`, and `responses_answered`.
- Assert response timestamps have exactly three fractional digits and `Z`.
- Assert health without a reading omits `lastReadingIfKnown`; an empty range
  uses `"readings": []`, never `null`.
- Assert wrong methods and unmatched paths produce the selected safe JSON.
- Every completed response, successful or failed, increments the in-process
  64-bit response counter exactly once. A `/health` request includes itself in
  the returned count.
- Middleware assigns or accepts the chosen correlation/request ID, makes it
  available to logs, and does not disclose it in a response unless the API
  contract explicitly adds a response header.
- Capture structured logs and assert method, matched route, status, duration,
  and correlation ID are recorded. With `log_sanitized_content=false`, raw
  request content is absent; with it enabled, only the deliberately sanitized
  representation may appear.

## 7. PostgreSQL integration tests

Integration tests require `DEVICE_HEALTH_TEST_DATABASE_URL` and must reject a
missing URL or one not targeting `practice_test`. They never use
`DEVICE_HEALTH_DATABASE_URL`.

`practice_test` is documented as disposable and shared across the language
exercises. The integration suite may reset it to establish a known state. The
fixture applies the Goose chain before exercising the repository and only
assumes data created by the fixture and its tests.

Integration tests assume sole use of the database for their duration; 
a failure caused by something else touching it during the run is treated 
as an ordinary test failure, not a condition the suite specially detects 
or guards against.

### 7.1 Migration and schema

- Goose applies `00001_create_go_readings.sql` successfully to an empty test
  database and records it in `goose_db_version`.
- The migration creates `public.go_readings`, not Java's `readings` or C#'s
  `csharp_readings`, and it does not alter Flyway or EF migration history.
- Columns, types, nullability, named constraints, the unique key, and the
  descending `(device_name, reading_id)` index match `migration-plan.md`.
- The identity sequence starts at `1000000` and increases monotonically.
- `TIMESTAMPTZ(3)` is assigned by PostgreSQL when no timestamp is supplied and
  the returned value has millisecond precision in UTC.

### 7.2 Repository behavior and constraints

- Store returns the persisted server-assigned timestamp and generated ID.
- Database checks reject invalid device names and `NaN`, positive infinity,
  and negative infinity, independently of domain validation.
- A duplicate `(device_name, timestamp)` insert is rejected and the repository
  classifies it as the conflict outcome without requiring higher layers to
  inspect raw PostgreSQL text.
- The current-reading query selects greatest `reading_id`, not greatest
  timestamp. Create a deliberate data fixture where the greater ID has an
  earlier timestamp to prove this rule.
- A range includes records exactly at both endpoints, excludes records just
  outside them, filters by device, and orders results by timestamp ascending.
- The database health probe succeeds against a live pool and reports an error
  after its test pool is closed or otherwise made unavailable.
- Query values are parameterized: values containing SQL-like text are handled
  as data and cannot alter the query structure. The device-name domain rule
  still rejects invalid names at the ordinary boundary.

## 8. Manual smoke tests

`docs/smoke-tests.md` is the executable manual checklist for a local running
API and PostgreSQL. Before declaring the simple service complete, run its
checks for service health, posting, health lookup, current reading, inclusive
range, unknown device, validation errors, configuration reload behavior, and
the optional database-failure/configuration-unavailable paths.

Manual checks confirm assembled deployment behavior. They do not replace the
domain, application, HTTP, or PostgreSQL automated suites.

## 9. Commands and completion criteria

Normal fast test execution from the Go service root will be:

~~~zsh
go test ./...
go test -race ./...
go vet ./...
~~~

Run PostgreSQL integration tests explicitly after setting the test-only
connection string:

~~~zsh
export DEVICE_HEALTH_TEST_DATABASE_URL='postgres://.../practice_test?...'
go test -count=1 -tags=integration ./...
~~~

During development, target a package, test, or subtest without changing the
test plan's coverage expectations:

~~~zsh
go test ./internal/domain
go test -run 'TestEvaluate' ./internal/domain
go test -run 'TestDeviceName/valid_64_character_name' ./internal/domain
~~~

The simple singleton service is ready for manual smoke testing only when:

- Domain, application, configuration, and HTTP tests pass with deterministic
  clocks and fakes.
- `go test -race ./...` reports no races.
- Goose applies cleanly to an empty `practice_test` database and all PostgreSQL
  integration tests pass.
- The Go migration affects only Go-owned objects in the production `practice`
  database.
- The smoke-test checklist passes against a running local API with valid live
  configuration and PostgreSQL available.
