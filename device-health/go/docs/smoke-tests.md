# Device Health Go — Manual curl Smoke Tests

## Preconditions

These checks are for the completed basic service. They are not runnable until
the API, migrations, and runtime configuration exist.

- PostgreSQL accepts connections.
- `migrations/00001_create_go_readings.sql` has been applied to the configured
  development database via Goose.
- `DEVICE_HEALTH_DATABASE_URL` is set and points at that database.
- The live configuration file exists at
  `~/.config/azonelayer/Practice/DeviceHealth/devicehealth.conf` and contains
  valid values.
- The API is running locally.

For the purposes of these smoke tests, the live configuration contains the following example test values (adjust the tests below for different values):
| Setting | Example value |
| --- | ---: |
| `temperature_minimum` | `20.0` |
| `temperature_maximum` | `50.0` |
| `posting_period_seconds` | `60` |
| `offline_threshold_seconds` | `180` |
| `station_identifier` | `AzoneStation` |
| `log_sanitized_content` | `true` |

Set a base URL matching the eventual `net/http` listener configuration. Port
8080 is only a local convention in these examples; replace it if runtime
configuration uses a different address.

~~~zsh
export DEVICE_HEALTH_BASE_URL=http://127.0.0.1:8080
export DEVICE_HEALTH_DEVICE=smoke-device-01
~~~

## 1. Service health

~~~zsh
curl -i --fail-with-body "$DEVICE_HEALTH_BASE_URL/health"
~~~

Expect `200 OK`, `status: "UP"`, the configured `station_identifier`, a UTC `now`
value, non-negative `uptime_seconds` and `responses_answered`, and
`database: "UP"`.

## 2. Post a valid reading

~~~zsh
curl -i --fail-with-body \
  -H "Content-Type: application/json" \
  --data '{"temperature":42.5}' \
  "$DEVICE_HEALTH_BASE_URL/devices/$DEVICE_HEALTH_DEVICE/readings"
~~~

Expect `201 Created` with:

~~~json
{
  "device": "smoke-device-01",
  "reading": {
    "temperature": 42.5,
    "timestamp": "2026-09-24T00:00:00.000Z"
  }
}
~~~

`timestamp` is server-assigned, UTC, and at millisecond precision. Note it for
comparison against the following checks.

## 3. Get health

~~~zsh
curl -i --fail-with-body \
  "$DEVICE_HEALTH_BASE_URL/devices/$DEVICE_HEALTH_DEVICE/health"
~~~

Expect `200 OK`, `status: "HEALTHY"` under the example test configuration, and
`lastReadingIfKnown` matching the reading just posted.

## 4. Get current reading

~~~zsh
curl -i --fail-with-body \
  "$DEVICE_HEALTH_BASE_URL/devices/$DEVICE_HEALTH_DEVICE/reading"
~~~

Expect `200 OK` with the same `device`/`reading` shape as the POST response,
`temperature` and `timestamp` matching what was just posted.

## 5. Get an inclusive time range

Use a broad interval that safely includes the reading from step 2:

~~~zsh
curl -i --fail-with-body --get \
  --data-urlencode 'from=2026-01-01T00:00:00.000Z' \
  --data-urlencode 'to=2027-01-01T00:00:00.000Z' \
  "$DEVICE_HEALTH_BASE_URL/devices/$DEVICE_HEALTH_DEVICE/readings"
~~~

Expect `200 OK` and:

~~~json
{
  "device": "smoke-device-01",
  "readings": [
    { "temperature": 42.5, "timestamp": "2026-09-24T00:00:00.000Z" }
  ]
}
~~~

Repeat with an interval known not to include the reading (for example, a range
entirely in the past) and expect `200 OK` with an empty `readings` array.

## 6. Health for a never-posted device

~~~zsh
curl -i --fail-with-body \
  "$DEVICE_HEALTH_BASE_URL/devices/never-posted-01/health"
~~~

Expect `200 OK`, `status: "UNKNOWN"`, and no `lastReadingIfKnown` key per the settled response type). This is
indistinguishable from a well-formed device name that has simply never
posted, which is intentional per the requirements.

## 7. Current reading for a never-posted device

~~~zsh
curl -i "$DEVICE_HEALTH_BASE_URL/devices/never-posted-01/reading"
~~~

Expect `404 Not Found` with:

~~~json
{ "error": { "code": "READING_NOT_FOUND", "message": "..." } }
~~~

Confirm `error.message` contains no internal detail — no SQL, no file paths,
no exception text.

## 8. Invalid device name

~~~zsh
curl -i \
  -H "Content-Type: application/json" \
  --data '{"temperature":42.5}' \
  "$DEVICE_HEALTH_BASE_URL/devices/-invalid/readings"
~~~

Expect `400 Bad Request` with `error.code: "VALIDATION_ERROR"`. `-invalid`
fails the leading-alphanumeric requirement of
`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`.

## 9. Invalid request body or non-finite temperature representation

~~~zsh
curl -i \
  -H "Content-Type: application/json" \
  --data '{"temperature":"not-a-number"}' \
  "$DEVICE_HEALTH_BASE_URL/devices/$DEVICE_HEALTH_DEVICE/readings"

curl -i \
  -H "Content-Type: application/json" \
  --data '{"temperature":NaN}' \
  "$DEVICE_HEALTH_BASE_URL/devices/$DEVICE_HEALTH_DEVICE/readings"

curl -i \
  -H "Content-Type: application/json" \
  --data '{}' \
  "$DEVICE_HEALTH_BASE_URL/devices/$DEVICE_HEALTH_DEVICE/readings"
~~~

Expect each to return `400 Bad Request` with `error.code: "VALIDATION_ERROR"`.
The second request depends on the JSON decoder rejecting a bare `NaN` token
(standard JSON has no `NaN` literal) rather than reaching the domain's
finite-value check at all; either rejection point is acceptable as long as the
response is `400` with a safe body. Confirm none of the three responses leak
decoder or framework error text.

## 10. Invalid/inverted range

~~~zsh
curl -i --get \
  --data-urlencode 'from=2026-12-31T00:00:00.000Z' \
  --data-urlencode 'to=2026-01-01T00:00:00.000Z' \
  "$DEVICE_HEALTH_BASE_URL/devices/$DEVICE_HEALTH_DEVICE/readings"

curl -i --get \
  --data-urlencode 'from=not-a-timestamp' \
  --data-urlencode 'to=2027-01-01T00:00:00.000Z' \
  "$DEVICE_HEALTH_BASE_URL/devices/$DEVICE_HEALTH_DEVICE/readings"
~~~

Expect both to return `400 Bad Request` with `error.code: "VALIDATION_ERROR"`.
The first exercises the `TimeRange` domain type's inversion check (`from`
later than `to`); the second exercises malformed-timestamp parsing. Confirm
neither response echoes the invalid input verbatim in a way that could be
mistaken for reflecting attacker-supplied content back unsafely — a bare
restatement of the field name and a generic message is fine.

## 11. Reload a valid configuration change, then verify the changed threshold

This check temporarily changes a user-managed configuration file. First make
a backup outside the repository, edit only a value you will restore, then
issue a health request for the device with the reading from step 2. For
example, temporarily raise `temperature_minimum` above `42.5`.

~~~zsh
cp ~/.config/azonelayer/Practice/DeviceHealth/devicehealth.conf \
  /tmp/devicehealth.conf.smoke-backup

# Edit the live file manually (e.g. temperature_minimum=50.0), then request:
curl -i --fail-with-body \
  "$DEVICE_HEALTH_BASE_URL/devices/$DEVICE_HEALTH_DEVICE/health"

# Restore the exact previous file when finished:
cp /tmp/devicehealth.conf.smoke-backup \
  ~/.config/azonelayer/Practice/DeviceHealth/devicehealth.conf
~~~

Expect the request made after the valid edit to reflect the new threshold —
`status: "UNHEALTHY"` in this example, since 42.5 is now below the raised
minimum — without restarting the API. After restoration, make one more
request and confirm `status: "HEALTHY"` returns.

## 12. Write an invalid configuration change, verify previous valid settings remain active

~~~zsh
cp ~/.config/azonelayer/Practice/DeviceHealth/devicehealth.conf \
  /tmp/devicehealth.conf.smoke-backup

# Introduce an invalid revision, e.g. temperature_minimum > temperature_maximum,
# a malformed value, or a duplicate/unknown key, then request:
curl -i --fail-with-body \
  "$DEVICE_HEALTH_BASE_URL/devices/$DEVICE_HEALTH_DEVICE/health"

# Restore the exact previous file when finished:
cp /tmp/devicehealth.conf.smoke-backup \
  ~/.config/azonelayer/Practice/DeviceHealth/devicehealth.conf
~~~

Expect the request made after the invalid edit to continue reflecting the
last known-good configuration, unaffected by the invalid revision. Do not
leave an intentionally invalid configuration revision in place. After
restoration, make one more request and confirm original behavior returns.

## Optional failure-path checks

Run only when deliberately testing failure handling and with a plan to
restore the local environment.

- Stop PostgreSQL, request `/health`, and expect `503`, `database: "DOWN"`,
  `status: "DOWN"`, and a safe payload with no connection detail. Restore
  PostgreSQL afterwards.
- On a freshly started API process, before any live configuration has ever
  loaded successfully (for example, point it at a config path that does not
  exist), request a device endpoint and expect `503` with
  `error.code: "CONFIGURATION_UNAVAILABLE"`. Request `/health` under the same
  condition and expect `503`, `status: "DOWN"`, and `station_identifier: null`.
- Replace the live file with an invalid revision on an otherwise-healthy,
  already-configured process, request a device endpoint, and verify the last
  known-good settings continue to be used, matching step 12. Restore the
  original file after the check.

Database uniqueness conflict (`READING_TIMESTAMP_CONFLICT`) is best verified
by the PostgreSQL integration suite against `practice_test`, since producing
two server timestamps for one device in the same millisecond is intentionally
not a reliable manual test.
