# Fullstack Architecture

## Purpose

Force production-grade reasoning for changes that cross or define boundaries between UI, client state, API, backend services, databases, jobs, caches, external integrations, and deployment.

## Always apply

When proposing or creating any method, class, API, component, hook, page, schema, migration, job, cache, integration, or architecture pattern, evaluate:

- What problem does it solve?
- Is it a production best practice for this project and stack?
- When should it be used and when should it not be used?
- What are the advantages, disadvantages, and trade-offs?
- How does it affect scalability, consistency, performance, reliability, security, observability, backward compatibility, rollback, test strategy, and cost/complexity?
- What are the failure cases, race conditions, concurrency risks, idempotency needs, timeout/retry behavior, transaction boundaries, and data consistency concerns?

## Do

- Define clear ownership for state and data: UI local state, URL state, server state, global client state, API contract, backend domain state, database state, cache state.
- Prefer contract-first thinking for public APIs and shared fullstack types.
- Preserve backward compatibility or provide a migration path.
- Make distributed behavior idempotent where duplicate delivery, retries, refreshes, or concurrent submissions can happen.
- Design rollback and feature-flag strategies for risky launches.
- Keep architecture decisions proportional to the risk and blast radius.

## Do not

- Add a new layer, service, queue, cache, store, or framework without stating the problem and trade-off.
- Let the frontend depend on private backend persistence shape.
- Let backend behavior depend on client-side validation, timers, role claims, or untrusted state.
- Add retries without timeout, backoff, idempotency, and user-visible failure behavior.
- Break API/schema/UI contracts without a staged rollout or compatibility note.

## Examples

```text
Good: A new bulk action uses optimistic UI with rollback, server idempotency key, paginated API contract, audit log, rate limit, component tests, and e2e coverage.
Avoid: A new button fires repeated POST requests and assumes the UI will prevent double clicks.
```

```text
Good: A schema change is additive first, backfilled, read by old and new code, then tightened in a later release.
Avoid: A migration renames a column and deploys frontend/backend changes at the same time with no rollback.
```

