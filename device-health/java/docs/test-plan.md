# Device Health Service — Test Plan

## 1. Purpose

This plan turns the requirements in `docs/requirements.md` into automated checks. The initial suite is written in JUnit 5. `curl` is useful for manual smoke tests after the service starts, but it is not part of the automated unit-test suite.

Tests are organized by responsibility:

| Test type | Spring/technology style | Purpose |
| --- | --- | --- |
| Unit test | JUnit 5 + Mockito; no Spring context and no database | Test a component's business decisions and collaborators. |
| Web/controller test | `@WebMvcTest` + `MockMvc`; no TCP listener and no database | Test HTTP routing, validation, response status, and JSON. |
| Persistence integration test | JUnit + PostgreSQL test database | Test Flyway migrations and actual PostgreSQL query behavior. |
| Manual smoke test | Running application + `curl` | Confirm a packaged/running deployment works end to end. |

## 2. Test design conventions

- Use Arrange–Act–Assert structure.
- Give tests behavior-oriented names, for example `returnsOfflineWhenCurrentReadingIsOlderThanThreshold`.
- Inject a fixed `Clock` into services that calculate time. Tests must not depend on wall-clock timing.
- Use exact boundary values: `20.0`, `50.0`, `180` seconds, and `181` seconds.
- A mocked repository verifies method calls and arguments; it does not prove SQL syntax or PostgreSQL behavior.
- A service test expects a domain result or domain exception. A controller test verifies HTTP status and error JSON.
- Error tests assert that response bodies do not contain database URLs, SQL, exception class names, stack traces, credentials, or invalid input values.

## 3. Service unit tests

The initial logical service tests will use mocked persistence and a fixed clock. Exact class names are decided with the production component layout, but the intended tests are below.

### 3.1 Recording a reading

| Scenario | Expected result |
| --- | --- |
| Valid device and finite temperature | Service asks persistence to insert the device name, temperature, and server timestamp; returns the persisted reading. |
| Temperature below/above healthy bounds | Reading is still recorded; threshold is not input validation. |
| Persistence insert fails because the database is unavailable | Service raises `DatabaseUnavailable`; it does not return a false success. |
| Persistence signals timestamp uniqueness collision | Service raises a conflict-specific result/exception. |

### 3.2 Device health calculation

| Latest-reading result | Expected health result |
| --- | --- |
| No reading | `UNKNOWN`, with no `lastReadingIfKnown`. |
| Age 0–180 seconds; temperature `20.0` or `50.0` | `HEALTHY`. |
| Age 0–180 seconds; temperature below `20.0` | `UNHEALTHY`. |
| Age 0–180 seconds; temperature above `50.0` | `UNHEALTHY`. |
| Age exactly 180 seconds | Health is decided by temperature; not `OFFLINE`. |
| Age greater than 180 seconds | `OFFLINE`, retaining the latest reading regardless of temperature. |
| Persistence lookup fails | Service raises `DatabaseUnavailable`; it does not report `UNKNOWN` or another health state. |

### 3.3 Current reading and range retrieval

| Scenario | Expected result |
| --- | --- |
| Current reading exists | Service returns the reading retrieved for the valid device name. |
| No current reading | Service returns a not-found domain result. |
| Current-reading lookup fails | Service raises `DatabaseUnavailable`. |
| Inclusive range | Service asks persistence for the device and exact inclusive `from`/`to` bounds. |
| Readings at range start/end | Both are included. |
| Reading just before/after range | Both are excluded. |
| Empty matching range | Service returns an empty collection. |
| Range lookup fails | Service raises `DatabaseUnavailable`. |

### 3.4 Service health

| Scenario | Expected result |
| --- | --- |
| Database probe succeeds | Health result reports `UP`, `database: UP`, station identifier, fixed current time, uptime, and response count. |
| Database probe fails | Health result reports `DOWN`, `database: DOWN`, without database internals. |
| Response counter | Counter is an in-process 64-bit value and includes successful and failed completed responses. |

## 4. Web/controller tests

Controller tests use `MockMvc` and mocked service dependencies. They do not start an HTTP port.

### 4.1 Success responses

- `POST /devices/{deviceName}/readings` returns `201` and the server-assigned reading representation.
- `GET /devices/{deviceName}/health` returns `200` for `HEALTHY`, `UNHEALTHY`, `OFFLINE`, and `UNKNOWN` domain results with the required JSON shape.
- `GET /devices/{deviceName}/reading` returns `200` when a current reading exists.
- `GET /devices/{deviceName}/readings` returns ordered response JSON and permits an empty `readings` array.
- `GET /health` returns the service-health document and uses `200` for `UP` and `503` for `DOWN`.

### 4.2 Validation and error responses

- Invalid device names, including malformed SQL-like text, result in `400 VALIDATION_ERROR`.
- Missing body, malformed JSON, missing temperature, and non-finite numeric representations result in `400 VALIDATION_ERROR`.
- Missing or malformed range parameters, `from` later than `to`, and invalid timestamps result in `400 VALIDATION_ERROR`.
- A current-reading not-found result maps to `404 READING_NOT_FOUND`.
- A persistence conflict maps to `409 READING_TIMESTAMP_CONFLICT`.
- Database failures map to `503 DATABASE_UNAVAILABLE`.
- Unexpected failures map to `500 INTERNAL_ERROR`.
- Every error has an `error` object, status-appropriate code, and safe message. No error response repeats invalid input or internal detail.

## 5. Persistence integration tests

These tests run later against an isolated PostgreSQL database, never the development database that the application uses interactively.

- Flyway applies `V1__initial_schema.sql` to an empty database.
- The identity sequence begins at `1000000` and increases for each insert.
- Device-name, finite-value, and `(device_name, timestamp)` constraints behave as intended.
- The latest-reading query returns the greatest `reading_id` for a device.
- Range queries include both endpoints, exclude adjacent values, and return results in timestamp-ascending order.
- Queries for one device do not return another device's readings.
- The required indexes exist and support the intended access paths.

## 6. Configuration and logging tests

These tests follow the core API tests because they depend on the selected configuration component.

- Valid initial configuration loads all required threshold, station, and logging values.
- Invalid initial configuration prevents startup with a clear, safe operator-facing message.
- A valid dynamic update to `log_sanitized_content` takes effect without service restart.
- An invalid dynamic configuration update preserves the last known valid setting.
- Request/response logs include correlation ID, method, route, status, and duration.
- Default logs do not contain unsanitized request content or database details.

## 7. Completion criteria for the simple version

- Every API contract scenario above has an automated JUnit test at the appropriate layer.
- Boundary conditions and database-failure paths are covered.
- The test suite passes with `./mvnw clean test`.
- The application starts with `./mvnw spring-boot:run` against a configured development database.
- At least one manual smoke pass confirms the running server's main flows without substituting for automated tests.
