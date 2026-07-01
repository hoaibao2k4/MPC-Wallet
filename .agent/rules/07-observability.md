# Observability

## Purpose

Make production behavior diagnosable across client, server, database, jobs, external integrations, and deployment.

## Always apply

- Important user actions and backend operations must be traceable without leaking sensitive data.
- Failures must produce enough context to diagnose impact, scope, and next action.
- Logs, metrics, traces, and health checks should match the risk of the feature.
- Frontend errors and performance issues should be visible through appropriate telemetry where the project supports it.

## Do

- Include correlation/request IDs across frontend requests, backend handlers, jobs, and external calls when possible.
- Use structured logs with safe fields: operation, status, duration, resource type, non-sensitive IDs, retry count, and failure class.
- Add metrics for rate, errors, duration, saturation, queue depth, cache hit ratio, and user-facing latency where relevant.
- Add readiness/health checks for critical dependencies.
- Log idempotency decisions, retries, skipped stale work, and rollback paths at appropriate levels.

## Do not

- Log secrets, tokens, passwords, private keys, payment data, PII, raw cookies, or full sensitive payloads.
- Rely only on console logs for production diagnostics.
- Swallow errors in UI, jobs, effects, event handlers, or API clients.
- Create high-cardinality metrics from unbounded user input.

## Examples

```text
Good: A checkout failure logs operation=checkout.create status=failed failureClass=provider_timeout durationMs=1200 requestId=... and increments a safe error metric.
Avoid: A checkout failure logs the full request body and shows "Something went wrong" with no traceable ID.
```

