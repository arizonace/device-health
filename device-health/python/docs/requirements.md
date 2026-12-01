# Device Health Service — Initial Requirements (Python/FastAPI)

## Purpose and scope

Device Health is a single-instance, PostgreSQL-backed REST API. External
pollers submit temperature readings and the service derives a device's status
from its latest accepted reading. It does not contact devices, accept a
caller-supplied status, provide authentication, paginate results, or implement
idempotency or high availability in this first version.

The implementation targets Python 3.13 and FastAPI. Keep domain and
application logic independent of FastAPI, SQLAlchemy, and PostgreSQL types.

## Domain rules

- A device exists once it has a stored reading; there is no `devices` table.
- `device_name` matches `^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$` and is
  case-sensitive.
- A reading is current when it has the greatest `reading_id` for its device;
  timestamp order does not decide currentness.
- The database assigns each reading timestamp. Timestamps are UTC and exposed
  at millisecond precision (`YYYY-MM-DDTHH:MM:SS.mmmZ`).
- Temperatures and configured bounds must be finite numbers. A temperature
  outside the healthy range is valid data and is still stored.
- A range is inclusive at both ends, and `from` must not be later than `to`.

Using one UTC evaluation time per request, determine health in this order:

| Condition | Status |
| --- | --- |
| No reading | `UNKNOWN` |
| Reading age is strictly greater than `offline_threshold_seconds` | `OFFLINE` |
| Current value is below `temperature_minimum` or above `temperature_maximum` | `UNHEALTHY` |
| Otherwise | `HEALTHY` |

Both temperature boundaries are healthy. A reading exactly at the offline
threshold is not offline; `OFFLINE` takes precedence over temperature status.
`posting_period_seconds` is validated and retained but does not alter status
in this version.

## Configuration

Functional settings live outside source control at the default path
`~/.config/azonelayer/Practice/DeviceHealth/devicehealth.conf`:

```ini
temperature_minimum=20.0
temperature_maximum=50.0
posting_period_seconds=60
offline_threshold_seconds=180
station_identifier=AzoneStation
log_sanitized_content=false
```

The first five values are required. `log_sanitized_content` is optional and
defaults to `false`. The parser accepts blank lines, `#` or `;` comments,
whitespace around `=`, and inline comments. It rejects unknown, duplicated,
malformed, or missing required keys; non-finite/inverted bounds; non-positive
or non-integral periods; and an invalid station identifier.

The service checks the file on every request (or an equivalent safe
request-boundary observation). A valid revision atomically replaces the active
immutable settings snapshot. An invalid revision logs one safe operator error
and retains the last known-good snapshot until the file changes again. Before
the first valid load, device endpoints return `503 CONFIGURATION_UNAVAILABLE`;
`GET /health` returns `503`, `status: "DOWN"`, and
`station_identifier: null`.

Deployment settings are separate: `DEVICE_HEALTH_DATABASE_URL` holds the
PostgreSQL connection URL; bind host, port, and framework logging are runtime
configuration. Do not store credentials in `devicehealth.conf`.

## Persistence and ownership

The Python service owns only `public.python_readings` and Alembic's
`public.alembic_version` in the `practice` database. It must never alter or
depend on Java's `readings`/`flyway_schema_history`, C#'s
`csharp_readings`/`__EFMigrationsHistory`, or Go's `go_readings`/Goose
metadata.

The initial Alembic migration is the schema source of truth. It creates:

```text
python_readings
  reading_id  BIGINT GENERATED ALWAYS AS IDENTITY (START WITH 1000000)
  device_name VARCHAR(64) NOT NULL
  timestamp   TIMESTAMPTZ(3) NOT NULL DEFAULT CURRENT_TIMESTAMP
  value       DOUBLE PRECISION NOT NULL

  PRIMARY KEY (reading_id)
  UNIQUE (device_name, timestamp)
  CHECK device name matches ^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$
  CHECK value is finite
  INDEX (device_name, reading_id DESC)
```

Use parameterized queries through SQLAlchemy and Psycopg 3. A timestamp
uniqueness collision maps to a conflict; it is not silently treated as a
success. Integration tests use the disposable `practice_test` database via
`DEVICE_HEALTH_TEST_DATABASE_URL`, never the interactive development database.

## HTTP contract

All responses use `application/json`; field names match these examples.
Reject unknown JSON members and query parameters. Caller-supplied timestamps
in a POST are not part of the contract and are rejected.

### `POST /devices/{deviceName}/readings`

Request:

```json
{ "temperature": 20.1 }
```

Returns `201 Created`:

```json
{
  "device": "front_door",
  "reading": { "temperature": 20.1, "timestamp": "2026-11-12T15:15:16.123Z" }
}
```

### `GET /devices/{deviceName}/health`

Known reading returns `200`:

```json
{
  "device": "front_door",
  "status": "HEALTHY",
  "lastReadingIfKnown": { "temperature": 20.1, "timestamp": "2026-11-12T15:15:16.123Z" }
}
```

No reading returns `200` with `{ "device": "front_door", "status": "UNKNOWN" }`;
omit `lastReadingIfKnown` rather than returning `null`.

### Reading retrieval

- `GET /devices/{deviceName}/reading` returns the same `device`/`reading`
  shape as POST, or `404 READING_NOT_FOUND`.
- `GET /devices/{deviceName}/readings?from={utcTimestamp}&to={utcTimestamp}`
  returns `200`, ascending timestamp order, and an empty array when there are
  no matches:

```json
{ "device": "front_door", "readings": [] }
```

Range inputs must be Z-suffixed UTC ISO-8601 timestamps and are normalized by
truncating to milliseconds.

### `GET /health`

It probes database connectivity and includes the current request in the
process-local 64-bit `responses_answered` counter. Database availability and
valid configuration return `200`:

```json
{
  "status": "UP",
  "station_identifier": "AzoneStation",
  "now": "2026-11-12T15:15:16.123Z",
  "uptime_seconds": 3600,
  "database": "UP",
  "responses_answered": 42
}
```

Database failure returns the same shape with `503`, `status: "DOWN"`, and
`database: "DOWN"`. It must not expose database details.

## Errors and observability

Endpoint failures use this non-empty envelope:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "The request could not be accepted."
  }
}
```

| Status | Code | Condition |
| ---: | --- | --- |
| 400 | `VALIDATION_ERROR` | Invalid route value, body, timestamp, range, or temperature. |
| 404 | `READING_NOT_FOUND` | No current reading. |
| 409 | `READING_TIMESTAMP_CONFLICT` | Unique timestamp collision. |
| 500 | `INTERNAL_ERROR` | Unexpected fault. |
| 503 | `DATABASE_UNAVAILABLE` | Required database operation fails. |
| 503 | `CONFIGURATION_UNAVAILABLE` | No known-good settings have loaded. |

Every completed response is logged with a correlation ID, method, route,
status, and duration. Sanitized request content is logged only when enabled.
Never log credentials, database URLs, SQL, raw driver/framework errors, stack
traces, or unsanitized content by default.

## Later distributed-system work

This initial service records database receipt time. Poller observation time,
queueing, idempotency, clock policies, multi-instance ordering, and
availability-zone/database-failure resilience are deliberate future stages.
