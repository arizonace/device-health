# Device Health C# — Manual curl Smoke Tests

## Preconditions

These checks are for the completed basic service. They are not runnable until
the API, migrations, and runtime configuration exist.

- PostgreSQL accepts connections.
- The reviewed C# migration is applied to the configured development database.
- The live configuration file exists and contains valid values.
- The API is running locally.

Set a base URL matching the eventual Kestrel configuration. Port 5080 is only a
local convention in these examples; replace it if runtime configuration uses a
different address.

~~~zsh
export DEVICE_HEALTH_BASE_URL=http://127.0.0.1:5080
export DEVICE_HEALTH_DEVICE=smoke-device-01
~~~

## Service health

~~~zsh
curl --fail-with-body "$DEVICE_HEALTH_BASE_URL/health"
~~~

Expect 200 OK, serviceStatus: "HEALTHY", the configured station identifier, UTC
current time, non-negative uptime and response count, and
databaseAvailable: true.

## Unknown device behavior

~~~zsh
curl --fail-with-body "$DEVICE_HEALTH_BASE_URL/devices/no-such-device/health"
curl -i "$DEVICE_HEALTH_BASE_URL/devices/no-such-device/reading"
~~~

Expect the health request to return 200 OK, status: "UNKNOWN", and
lastReadingIfKnown: null. Expect the current-reading request to return 404 with
error.code equal to current_reading_not_found and no internal details.

## Create and retrieve a reading

~~~zsh
curl --fail-with-body --json '{"value":42.5}' \
  "$DEVICE_HEALTH_BASE_URL/devices/$DEVICE_HEALTH_DEVICE/readings"

curl --fail-with-body \
  "$DEVICE_HEALTH_BASE_URL/devices/$DEVICE_HEALTH_DEVICE/reading"

curl --fail-with-body \
  "$DEVICE_HEALTH_BASE_URL/devices/$DEVICE_HEALTH_DEVICE/health"
~~~

Expect POST to return 201 Created and a generated readingId of at least
1000000, a server-assigned millisecond UTC timestamp, the submitted value, and
the requested device name. Expect the following GET requests to return that
current reading and HEALTHY under default configuration.

## Inclusive range lookup

Use a broad interval that safely includes the generated reading:

~~~zsh
curl --fail-with-body --get \
  --data-urlencode 'fromInclusive=2026-01-01T00:00:00Z' \
  --data-urlencode 'toInclusive=2027-01-01T00:00:00Z' \
  "$DEVICE_HEALTH_BASE_URL/devices/$DEVICE_HEALTH_DEVICE/readings"
~~~

Expect 200 OK, a readings array containing the created reading, and ascending
timestamps. Repeat with an interval known not to include the reading and expect
an empty readings array with 200 OK.

## Validation checks

~~~zsh
curl -i --json '{"value":42.5}' \
  "$DEVICE_HEALTH_BASE_URL/devices/-invalid/readings"

curl -i --json '{"value":"not-a-number"}' \
  "$DEVICE_HEALTH_BASE_URL/devices/$DEVICE_HEALTH_DEVICE/readings"

curl -i --get \
  --data-urlencode 'fromInclusive=2026-12-31T00:00:00Z' \
  --data-urlencode 'toInclusive=2026-01-01T00:00:00Z' \
  "$DEVICE_HEALTH_BASE_URL/devices/$DEVICE_HEALTH_DEVICE/readings"
~~~

Expect each to return 400 Bad Request and error.code equal to
validation_failed. Confirm that the body contains neither framework exception
text nor file/database details.

## Live configuration reload

This check temporarily changes a user-managed configuration file. First make a
backup outside the repository, edit only a value you will restore, then issue a
health request for a device with a known reading. For example, temporarily
raise temperature_minimum above that reading's value.

~~~zsh
cp ~/.config/azonelayer/Practice/DeviceHealth/devicehealth.conf \
  /tmp/devicehealth.conf.smoke-backup

# Edit the live file manually, then make the health request:
curl --fail-with-body \
  "$DEVICE_HEALTH_BASE_URL/devices/$DEVICE_HEALTH_DEVICE/health"

# Restore the exact previous file when finished:
cp /tmp/devicehealth.conf.smoke-backup \
  ~/.config/azonelayer/Practice/DeviceHealth/devicehealth.conf
~~~

Expect the next request after the valid edit to reflect the new threshold
without restarting the API. After restoration, make one more request and
confirm original behavior returns. Do not leave an intentionally invalid
configuration revision in place.

## Optional failure-path checks

Run only when deliberately testing failure handling and with a plan to restore
the local environment.

- Stop PostgreSQL, request /health, and expect 503, databaseAvailable: false,
  and a safe payload. Restore PostgreSQL afterwards.
- Replace the live file with an invalid revision, request a device endpoint,
  and verify the last known-good settings continue to be used. On a fresh API
  process with no known-good settings, verify a safe
  configuration-unavailable 503. Restore the original file after each check.

Database uniqueness conflict is best verified by the PostgreSQL integration
suite because producing two server timestamps for one device in the same
millisecond is intentionally not a reliable manual test.
