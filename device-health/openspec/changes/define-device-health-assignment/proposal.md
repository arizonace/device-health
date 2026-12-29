# Proposal

## Why

Device Health has been explored in Java, C#, Go, and Python, but its requirements currently live independently in each implementation. A shared, technology-neutral specification is needed so future agents can implement or assess any language version against one reviewed behavioral contract without inheriting framework or persistence decisions from another language.

## What Changes

- Establish the initial shared Device Health behavioral specifications.
- Define observable requirements for receiving readings, evaluating health, retrieving readings, live configuration, service health, and safe HTTP failures.
- Adopt a canonical wire contract based on the aligned Java, Go, and Python designs; record C#'s differing shape as an existing implementation variation.
- Require UTC `Z` timestamps, strict request/query conformance, `CONFIGURATION_UNAVAILABLE` before the first valid configuration load, and a service-response counter that includes the current completed `/health` response.
- Keep framework, migration, database-table, package, and language-specific design decisions in each implementation's own documentation.
- Do not modify the existing Java, C#, Go, or Python implementations as part of this baseline-definition change.

## Capabilities

### New Capabilities

- `device-reading-reception`: Accept and validate a device temperature reading while ensuring callers cannot supply a health determination or receipt timestamp.
- `device-health-evaluation`: Determine `UNKNOWN`, `OFFLINE`, `UNHEALTHY`, or `HEALTHY` from the current reading, validated configuration, and one UTC evaluation time.
- `device-reading-retrieval`: Return the current reading or an inclusive, ordered UTC time range with defined no-reading behavior.
- `live-configuration`: Load, validate, reload, and retain the last known-good functional configuration.
- `service-availability-reporting`: Report service and dependency availability, including the configured station identifier and response counter, without exposing infrastructure details.
- `safe-http-failures`: Provide consistent validation, not-found, conflict, availability, and unexpected-failure responses without leaking internal information.

### Modified Capabilities

- None. This is the initial shared specification baseline.

## Impact

- Adds shared OpenSpec specifications under `device-health/openspec/specs/` when this change is archived.
- Uses the existing Java, C#, Go, and Python documentation as source material only.
- Gives future implementation agents a stable behavioral reference while preserving each language implementation's independent framework and persistence design.
- Does not create or modify application code, database objects, migrations, or language-specific implementation files.

## Approved Canonical Decisions

- The canonical HTTP representation uses the Java/Go/Python shape: `temperature`, `from`/`to`, `device` with nested `reading`, and uppercase error codes. C#'s distinct shape is an existing implementation variation.
- Before a valid configuration has loaded, device endpoints return `503 CONFIGURATION_UNAVAILABLE`; service health returns `503` with `status: "DOWN"` and no station identifier.
- Unknown JSON members and query parameters are rejected.
- Caller-supplied range timestamps must use UTC `Z` form and millisecond precision.
- The service response counter includes the current completed `/health` response.
- The station identifier follows the same validation rule as a device name.
