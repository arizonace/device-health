# Device Health C# — Requirements

## Scope

Device Health is a singleton ASP.NET Core REST API. External pollers submit
temperature values; the service stores them and derives device health from the
newest stored reading. It does not contact devices or accept client-supplied
health determinations.

The project targets .NET 10 (net10.0). Domain and application code depend on
persistence abstractions, not EF Core or Npgsql types.

## Confirmed decisions

- A POST body is { "value": 42.5 }.
- The range parameters are fromInclusive and toInclusive.
- PostgreSQL assigns timestamps in this singleton version.
- Database-unavailable /health responses are 503 Service Unavailable and
  include databaseAvailable: false.
- Device endpoints return a safe 503 if no known-good live configuration has
  ever loaded.
- A process-local 64-bit counter counts every completed HTTP response.
- The C# service owns a new public.csharp_readings table in database practice.
  It never uses, alters, or manages the Java readings table or Flyway history.

## Data model

Within this service there is exactly one readings table and no devices table.
Devices exist only after a successful insert and are identified by a
case-sensitive, human-readable device name.

| Column | PostgreSQL type | Requirement |
| --- | --- | --- |
| reading_id | BIGINT | Generated always as identity, primary key, starting at 1000000. Values increase but may have gaps. |
| device_name | VARCHAR(64) | Required; matches ^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$. |
| timestamp | TIMESTAMPTZ(3) | Required; PostgreSQL default CURRENT_TIMESTAMP. |
| value | DOUBLE PRECISION | Required finite Celsius value. NaN and either infinity are rejected. |

The table has a unique constraint on (device_name, timestamp) and an index on
(device_name, reading_id DESC).

The current reading is the reading with the greatest reading_id, even if
timestamp order differs. Range results are ascending by timestamp. The unique
constraint makes timestamp order deterministic for one device.

## Live configuration

The service checks this user-editable file on every request:

~/.config/azonelayer/Practice/DeviceHealth/devicehealth.conf

~~~ini
temperature_minimum=30
temperature_maximum=50
posting_period_seconds=60
offline_threshold_seconds=180
station_identifier=AvalonHealth
log_sanitized_content=false
~~~

This is application-level live configuration. Database connections, Kestrel
addresses/ports, and framework logging are separate runtime configuration (for
example environment variables, user-secrets, and appsettings files).

The parser accepts key=value lines, blanks, and comment lines beginning with a
hash or semicolon. Required keys are the first five keys above; log_sanitized_content is
optional and defaults to false. Unknown, duplicate, malformed, or missing
required keys invalidate that file revision. Boolean values are true or false,
case-insensitively.

Minimum and maximum must be finite values and minimum must not exceed maximum.
Posting and offline values are positive whole seconds: base-10 integer values
greater than zero. Fractional, zero, negative, non-numeric, and overflow values
are invalid. The station identifier is nonblank. A valid new revision atomically
replaces the settings snapshot.
Invalid values retain the last known-good snapshot. The provider records the
invalid revision's UTC modification timestamp and retries it only after the
timestamp changes. A valid change, including log_sanitized_content, takes
effect on the next request that observes it.

If no valid snapshot has ever existed, device endpoints return
configuration_unavailable with status 503. /health reports
serviceStatus: "DEGRADED" and stationIdentifier: null.
posting_period_seconds is validated and retained but has no behavior in this
passive receipt API version.

## Health rules

Use one UTC evaluation time per request.

1. No reading: UNKNOWN.
2. Current reading older than the offline threshold: OFFLINE.
3. Otherwise, value below minimum or above maximum: UNHEALTHY.
4. Otherwise: HEALTHY.

Minimum and maximum are inclusive. Offline is strict: a reading exactly at the
threshold is not offline and becomes offline one instant later. Offline
dominates temperature health.

## JSON contract

All JSON uses camel-case names. Timestamps are UTC ISO-8601 values at
millisecond precision, such as 2026-09-18T10:30:00.123Z.

A reading is represented as:

~~~json
{
  "readingId": 1000000,
  "deviceName": "boiler-01",
  "timestamp": "2026-09-18T10:30:00.123Z",
  "value": 42.5
}
~~~

### POST /devices/{deviceName}/readings

Accepts { "value": 42.5 }. The service validates the route value and a finite
number, then returns the database-generated reading with 201 Created. No
Location header is emitted because the contract has no immutable
single-reading route.

### GET /devices/{deviceName}/health

Returns 200 OK with:

~~~json
{
  "deviceName": "boiler-01",
  "status": "HEALTHY",
  "evaluatedAt": "2026-09-18T10:31:00.000Z",
  "lastReadingIfKnown": {
    "readingId": 1000000,
    "deviceName": "boiler-01",
    "timestamp": "2026-09-18T10:30:00.123Z",
    "value": 42.5
  }
}
~~~

An unknown device returns 200 OK, status: "UNKNOWN", and
lastReadingIfKnown: null.

### GET /devices/{deviceName}/reading

Returns the current reading with 200 OK. A device with no reading returns 404
Not Found.

### GET /devices/{deviceName}/readings

Both fromInclusive and toInclusive are required ISO-8601 timestamps with Z or
an explicit offset. Both endpoints are inclusive and the former must not be
later than the latter. A successful response is:

~~~json
{ "readings": [] }
~~~

No matches, including for an unknown device, return this empty list with 200.

### GET /health

Returns 200 when database access is available and 503 when it is unavailable:

~~~json
{
  "serviceStatus": "HEALTHY",
  "stationIdentifier": "AvalonHealth",
  "currentTime": "2026-09-18T10:31:00.000Z",
  "uptimeSeconds": 241,
  "databaseAvailable": true,
  "responseCount": 57
}
~~~

serviceStatus is HEALTHY only with both database and known-good configuration
available; otherwise it is DEGRADED. The count is sampled before this response
is itself counted.

## Safe errors

Every error response has this envelope:

~~~json
{
  "error": {
    "code": "validation_failed",
    "message": "The request could not be accepted.",
    "details": [
      { "field": "deviceName", "message": "Device name has an invalid format." }
    ]
  }
}
~~~

Details are omitted when they cannot safely help the caller. Error bodies never
contain SQL, connection strings, file paths, stack traces, or raw framework
messages.

| Situation | Status | Code |
| --- | ---: | --- |
| Invalid path/body/query/range | 400 | validation_failed |
| No current reading | 404 | current_reading_not_found |
| Duplicate device/timestamp | 409 | reading_timestamp_conflict |
| Database unavailable | 503 | database_unavailable |
| No valid configuration yet | 503 | configuration_unavailable |
| Unexpected fault | 500 | internal_error |

The conflict is primarily a database-level concurrency safeguard because
timestamps are server assigned.

## Future distributed system boundary

This version records database receipt time. A future reliable distributed
version may use a poller-authored observation timestamp, queueing, idempotency,
clock policy, and explicit ordering rules. Those changes are out of scope for
this schema and API.
