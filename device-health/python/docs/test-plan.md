# Device Health Python — Test Plan

## Test levels

| Level | Suggested tools | Purpose |
| --- | --- | --- |
| Domain unit | `pytest` | Value objects, time ranges, and health rules without framework or database. |
| Application unit | `pytest` + fakes | Use-case orchestration and error classification. |
| Configuration unit | `pytest` + temporary files | Parsing and last-known-good reload behavior. |
| HTTP API | `pytest`, `httpx.AsyncClient`, ASGI transport | Routing, JSON, validation, errors, and middleware without a TCP listener. |
| PostgreSQL integration | `pytest`, Alembic, `practice_test` | Migration, constraints, queries, and connectivity. |
| Smoke | Running API + `curl` | End-to-end confirmation after automated tests pass. |

Use Arrange–Act–Assert, behavior-oriented test names, a fixed injected UTC
clock, and millisecond-normalized timestamps. Do not use wall-clock sleeps for
boundary tests. HTTP error tests must assert the safe public code and absence
of SQL, database URLs, credentials, filesystem paths, stack traces, raw driver
messages, and echoed invalid data.

## Coverage

### Domain and application

- Device-name acceptance/rejection, including 64-character and invalid
  leading-character boundaries.
- Finite temperature and finite configured-bounds validation.
- UTC-only, millisecond-truncated timestamps; inclusive valid and inverted
  time ranges.
- `UNKNOWN`, healthy boundary values, out-of-range `UNHEALTHY`, exact offline
  threshold, one millisecond beyond it, and offline dominance.
- Valid recording; out-of-range-but-storable reading; no-reading health versus
  missing current reading; empty range; persistence failure; timestamp
  conflict; initial configuration unavailability.

### Configuration and HTTP

- Valid full configuration; optional log setting; whitespace/comment handling.
- Missing, duplicate, unknown, malformed, non-finite, inverted, and invalid
  configuration values.
- Valid reload applies to the next request; invalid reload preserves the
  previous snapshot; a later valid revision recovers.
- Every success shape, exact property name, JSON content type, UTC
  millisecond timestamp, and empty array/omitted optional-property rule.
- Malformed JSON, unknown JSON member/query parameter, missing temperature or
  range endpoint, non-finite input, invalid device name, non-UTC/inverted
  range, not-found, conflict, database failure, unexpected failure, and
  configuration-unavailable mappings.
- Request correlation data and exactly-once response counting; `/health`
  includes its own completed response in the returned count.

### PostgreSQL integration

- Alembic upgrades an empty `practice_test` database to the expected schema.
- Identity starts at `1000000`; check constraints, uniqueness, and index exist.
- Current-reading query selects greatest `reading_id`; ranges are inclusive,
  ordered ascending by timestamp, and isolated by device.
- PostgreSQL connectivity probe and classification of uniqueness/database
  failures are exercised against the real driver.

## Completion criteria

- The full test suite passes with `uv run pytest`.
- The API runs locally through FastAPI's development server against a
  configured development database.
- A manual smoke pass covers health, create, retrieve, range, unknown device,
  validation, and a safe database/configuration failure path.
