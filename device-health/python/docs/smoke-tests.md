# Device Health Python — Manual curl Smoke Tests

These tests are for the completed basic service. They require PostgreSQL,
applied Python Alembic migrations, valid live configuration, and a running API.

```zsh
export DEVICE_HEALTH_BASE_URL=http://127.0.0.1:8000
export DEVICE_HEALTH_DEVICE=smoke-device-01
```

```zsh
# Service health: expect 200, UP, database UP.
curl -i --fail-with-body "$DEVICE_HEALTH_BASE_URL/health"

# Create: expect 201 and a server-assigned millisecond UTC timestamp.
curl -i --fail-with-body \
  -H 'Content-Type: application/json' \
  --data '{"temperature":42.5}' \
  "$DEVICE_HEALTH_BASE_URL/devices/$DEVICE_HEALTH_DEVICE/readings"

# Health and current reading: expect 200 and HEALTHY under the example bounds.
curl -i --fail-with-body "$DEVICE_HEALTH_BASE_URL/devices/$DEVICE_HEALTH_DEVICE/health"
curl -i --fail-with-body "$DEVICE_HEALTH_BASE_URL/devices/$DEVICE_HEALTH_DEVICE/reading"

# Inclusive range: expect the created reading, then use a range with no match.
curl -i --fail-with-body --get \
  --data-urlencode 'from=2026-01-01T00:00:00.000Z' \
  --data-urlencode 'to=2027-01-01T00:00:00.000Z' \
  "$DEVICE_HEALTH_BASE_URL/devices/$DEVICE_HEALTH_DEVICE/readings"

# Never-posted device: health is 200 UNKNOWN; current reading is 404.
curl -i --fail-with-body "$DEVICE_HEALTH_BASE_URL/devices/never-posted-01/health"
curl -i "$DEVICE_HEALTH_BASE_URL/devices/never-posted-01/reading"

# Validation: each should be 400 VALIDATION_ERROR without internal detail.
curl -i -H 'Content-Type: application/json' --data '{"temperature":42.5}' \
  "$DEVICE_HEALTH_BASE_URL/devices/-invalid/readings"
curl -i -H 'Content-Type: application/json' --data '{"temperature":"invalid"}' \
  "$DEVICE_HEALTH_BASE_URL/devices/$DEVICE_HEALTH_DEVICE/readings"
curl -i --get --data-urlencode 'from=2026-12-31T00:00:00.000Z' \
  --data-urlencode 'to=2026-01-01T00:00:00.000Z' \
  "$DEVICE_HEALTH_BASE_URL/devices/$DEVICE_HEALTH_DEVICE/readings"
```

Optionally back up, edit, and restore the live configuration file to verify a
valid threshold reload applies without restart and an invalid revision retains
the last known-good configuration. Test a database outage only with a clear
plan to restore PostgreSQL. Verify all failure payloads are safe.
