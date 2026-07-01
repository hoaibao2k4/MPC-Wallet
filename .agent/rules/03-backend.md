# Backend

## Purpose

Keep backend services, APIs, jobs, persistence, integrations, and domain logic safe, testable, and production-ready regardless of language or framework.

## Always apply

- Put authorization, validation, and business invariants on the server.
- Keep route/controller/handler layers thin.
- Define transaction boundaries for writes and consistency-sensitive reads.
- Use typed or schema-validated inputs and outputs where the stack supports them.
- Protect public contracts from internal persistence model changes.

## Do

- Make external calls explicit about timeout, retry, backoff, circuit breaking, and error mapping.
- Use idempotency keys or durable uniqueness for retryable commands, webhooks, background jobs, and sensitive operations.
- Use database constraints for invariants that must survive concurrency.
- Keep cache data rebuildable or invalidated by a clear policy.
- Add pagination, filtering limits, and rate limiting for collection endpoints.
- Log safe identifiers and state transitions around important writes and jobs.

## Do not

- Trust client-side validation, client timestamps, client roles, or client-calculated totals.
- Return sensitive fields or internal records by accident.
- Hold long transactions around network calls.
- Use process memory as the only source of durable business state.
- Swallow background job failures without retry, dead-letter, alert, or visible status.

## Examples

```text
Good: POST /orders accepts a validated command, checks authorization, writes in one transaction, records an idempotency key, and returns a stable response DTO.
Avoid: POST /orders trusts the client total and creates duplicate orders on retry.
```
