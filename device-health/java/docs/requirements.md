# Device Health Service — Initial Requirements

## 1. Purpose and scope

This service records temperature readings submitted by external polling processes and reports a device's health from its most recently accepted reading. It is a single-instance, PostgreSQL-backed REST service. It does not contact devices and it does not accept a health determination from a caller.

This document defines the initial Java implementation. It intentionally excludes idempotency keys, distributed ingestion, device-reported timestamps, per-device configuration, pagination, authentication, and high-availability design.

## 2. Terms and rules

- A **reading** is one server-accepted temperature value for a named device.
- The server assigns every reading's timestamp. Clients do not provide timestamps.
- A device exists for this service once it has at least one stored reading. There is no `devices` table.
- A reading is **current** when it has the greatest `reading_id` for the device.
- A device name must match `^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`. The same rule applies at the HTTP and database boundaries.
- All timestamps in API responses are UTC ISO 8601 strings with millisecond precision and a `Z` suffix, for example `2026-09-16T15:15:16.123Z`.

The status calculation uses the current server time and the current reading:

| Condition | Status |
| --- | --- |
| No reading exists | `UNKNOWN` |
| Reading age is greater than `offline_threshold_seconds` | `OFFLINE` |
| Reading age is at most the offline threshold and temperature is less than `temperature_minimum` | `UNHEALTHY` |
| Reading age is at most the offline threshold and temperature is greater than `temperature_maximum` | `UNHEALTHY` |
| Otherwise | `HEALTHY` |

Temperatures exactly equal to either temperature boundary are healthy. A reading exactly `offline_threshold_seconds` old is not offline; it becomes offline strictly after that value.

`posting_period_seconds` is the expected interval between posts. In this initial version it does not alter the health status. It is exposed as configuration and may later support monitoring or late-reading diagnostics.

## 3. Configuration

The following values are externally configurable:

| Setting | Initial value | Meaning |
| --- | ---: | --- |
| `temperature_minimum` | `20.0` | Lowest healthy temperature in degrees Celsius. |
| `temperature_maximum` | `50.0` | Highest healthy temperature in degrees Celsius. |
| `posting_period_seconds` | `60` | Expected reading-posting interval. |
| `offline_threshold_seconds` | `180` | A reading older than this is offline. |
| `station_identifier` | deployment supplied | Identifies this service station in service-health output. |
| database connection string | deployment supplied | PostgreSQL connection information. |
| server port | deployment supplied | HTTP listening port. |
| log location | deployment supplied | Location for runtime logs. |
| `log_sanitized_content` | `false` | Whether sanitized diagnostic request content may be logged. |

Configuration must reject `temperature_minimum > temperature_maximum`, non-positive posting/offline values, and malformed values. The live configuration file is outside the JAR. A valid change to `log_sanitized_content` must take effect without restarting the service; an invalid reload retains the last known valid configuration and emits a safe configuration error log.

## 4. Persistence

The PostgreSQL schema is the Flyway migration at `src/main/resources/db/migration/V1__initial_schema.sql`. Its source of truth is the migration, not a separately maintained schema dump.

`readings` stores:

- `reading_id`: PostgreSQL-generated, monotonically increasing `BIGINT` primary key, beginning at `1000000`.
- `device_name`: validated human-readable device identifier.
- `timestamp`: server-assigned `TIMESTAMPTZ(3)` value.
- `value`: finite PostgreSQL `DOUBLE PRECISION` temperature in degrees Celsius.

There is one reading per `(device_name, timestamp)` pair. The service does not deduplicate or otherwise provide idempotency in this version. A uniqueness collision is returned as a conflict rather than silently losing a reading.

## 5. API contract

All success and error responses are JSON. Content type is `application/json`. JSON property names are defined by the response examples in this contract.

### 5.1 Post a reading

`POST /devices/{deviceName}/readings`

Request body:

```json
{ "temperature": 20.1 }
```

The service validates `deviceName` and requires a finite JSON number for `temperature`. A temperature outside the configured healthy range is valid data: it is stored and will produce `UNHEALTHY` while current.

On success, return `201 Created` with the persisted server-assigned timestamp:

```json
{
  "device": "front_door",
  "reading": {
    "temperature": 20.1,
    "timestamp": "2026-09-16T15:15:16.123Z"
  }
}
```

### 5.2 Get device health

`GET /devices/{deviceName}/health`

When a reading exists, return `200 OK`:

```json
{
  "device": "front_door",
  "status": "HEALTHY",
  "lastReadingIfKnown": {
    "temperature": 20.1,
    "timestamp": "2026-09-16T15:15:16.123Z"
  }
}
```

`lastReadingIfKnown` is included only when a reading exists. `OFFLINE` is dominant over a temperature health result.

When no reading exists, return `200 OK`:

```json
{ "device": "front_door", "status": "UNKNOWN" }
```

Because no devices table exists, the service intentionally cannot distinguish a well-formed unknown device name from a device that has never posted.

### 5.3 Get the current reading

`GET /devices/{deviceName}/reading`

When a current reading exists, return `200 OK`:

```json
{
  "device": "front_door",
  "reading": {
    "temperature": 20.1,
    "timestamp": "2026-09-16T15:15:16.123Z"
  }
}
```

When no reading exists, return `404 Not Found` with `READING_NOT_FOUND`.

### 5.4 Get a reading range

`GET /devices/{deviceName}/readings?from={timestamp}&to={timestamp}`

`from` and `to` are required UTC ISO 8601 timestamps. The range is inclusive at both ends: `timestamp >= from` and `timestamp <= to`. `from` must not be later than `to`. Results are ordered by timestamp ascending and are returned without pagination in the initial version.

Return `200 OK`, including an empty collection when the device has no matching readings:

```json
{
  "device": "front_door",
  "readings": [
    { "temperature": 20.1, "timestamp": "2026-09-16T15:15:16.123Z" }
  ]
}
```

### 5.5 Get service health

`GET /health`

The endpoint checks database connectivity and reports a service-health document. The in-process `responses_answered` counter includes successful and error responses, including the current health response.

Database available: return `200 OK`.

```json
{
  "status": "UP",
  "station_identifier": "devlap",
  "now": "2026-09-16T15:15:16.123Z",
  "uptime_seconds": 3600,
  "database": "UP",
  "responses_answered": 42
}
```

Database unavailable: return `503 Service Unavailable` with the same document shape, `status: "DOWN"`, and `database: "DOWN"`. Do not include database credentials, host details, SQL text, or exception text.

### 5.6 Manual `curl` smoke checks

With the service running locally on its default port, set a base URL and a valid test device name. `-i` includes the HTTP status and response headers in the output.

```bash
export BASE_URL="http://localhost:8080"
export DEVICE_NAME="smoke-test-01"
```

Check service health. Expect `200 OK` and a service document with `status: "UP"` when PostgreSQL is available:

```bash
curl -i "$BASE_URL/health"
```

Post a reading. Expect `201 Created`; copy the returned `timestamp` if you want a narrow range query.

```bash
curl -i \
  -X POST "$BASE_URL/devices/$DEVICE_NAME/readings" \
  -H "Content-Type: application/json" \
  --data '{"temperature":42.5}'
```

Retrieve the device's resulting health and its current reading. Expect `200 OK` for each:

```bash
curl -i "$BASE_URL/devices/$DEVICE_NAME/health"
curl -i "$BASE_URL/devices/$DEVICE_NAME/reading"
```

Retrieve readings in an inclusive range. Replace the values with timestamps that enclose the posted reading. `--data-urlencode` safely encodes the ISO-8601 values as query parameters.

```bash
curl -i --get "$BASE_URL/devices/$DEVICE_NAME/readings" \
  --data-urlencode "from=2026-01-01T00:00:00.000Z" \
  --data-urlencode "to=2027-01-01T00:00:00.000Z"
```

These two checks exercise the intentional no-reading behavior: health is `200 OK` with `UNKNOWN`, while a current-reading request is `404 Not Found`.

```bash
curl -i "$BASE_URL/devices/never-posted-01/health"
curl -i "$BASE_URL/devices/never-posted-01/reading"
```

## 6. Error contract

All ordinary endpoint failures return this non-empty error envelope:

```json
{
  "error": {
    "code": "DATABASE_UNAVAILABLE",
    "message": "The service is temporarily unavailable."
  }
}
```

The HTTP status and `error.code` are required. `error.message` is required, safe for external callers, and must not echo invalid input, SQL, stack traces, database details, source paths, credentials, or library exception text.

| HTTP status | `error.code` | Condition |
| --- | --- | --- |
| 400 | `VALIDATION_ERROR` | Invalid device name, timestamp, range, body, or temperature representation. |
| 404 | `READING_NOT_FOUND` | A valid current-reading request has no stored reading. |
| 409 | `READING_TIMESTAMP_CONFLICT` | Database uniqueness collision for a posted reading. |
| 500 | `INTERNAL_ERROR` | Unexpected processing failure. |
| 503 | `DATABASE_UNAVAILABLE` | A required database operation cannot be completed. |

The service validates input and uses parameterized persistence operations. It does not classify a malformed value as an attack; it returns the same safe validation response. Request logs must be structured enough for external monitoring to detect suspicious patterns.

## 7. Observability

The service logs every REST request and completed response with a correlation/request identifier, method, route, status, and duration. Sanitized content is logged only when `log_sanitized_content` is enabled. Logging must not expose database credentials, raw database errors, or unsanitized input by default.

## 8. Formal JSON schemas

The examples above are the normative initial contract. After the controller response types are settled, this project will add JSON Schema documents under `docs/json-schema/` for each request and response. Those schemas will be checked against the examples and controller tests, rather than replacing the requirements or tests.
