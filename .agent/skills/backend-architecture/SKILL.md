---
name: backend-architecture
description: Design and review backend architecture for services, APIs, jobs, persistence, caching, external integrations, transactions, idempotency, scalability, and reliability. Use when changing backend boundaries, data ownership, background work, or production behavior.
triggers:
  - backend architecture
  - service boundary
  - transaction boundary
  - background job
  - cache
  - external integration
  - scalability
  - production readiness
---

# Backend Architecture

## Purpose

Guide backend design decisions so server-side behavior remains secure, consistent, observable, and operable in production.

## Use when

- Designing or changing services, controllers/handlers, use cases, repositories, workers, queues, schedulers, caches, or integrations.
- Moving logic across backend layers.
- Introducing concurrency, retries, idempotency, caching, or transactional behavior.
- Evaluating backend trade-offs for reliability, scaling, performance, maintainability, or cost.

## Procedure

1. Identify the business invariant and data ownership.
2. Trace the request/job/event path across transport, validation, domain logic, persistence, cache, integrations, and response.
3. Define transaction boundaries and consistency model.
4. Design concurrency controls: unique constraints, locks, optimistic versions, idempotency keys, dedupe tables, or compare-and-swap.
5. Define timeout, retry, backoff, circuit breaker, rate limit, and fallback behavior for external calls.
6. Decide whether work is synchronous, asynchronous, queued, scheduled, or event-driven based on latency and reliability needs.
7. Apply `rules/02-fullstack-architecture.md` for production trade-offs.
8. Define verification: unit tests for invariants, integration tests for persistence/concurrency, contract tests for APIs, and project-native test commands.

## Guardrails

- Do not trust clients for authorization, pricing, totals, roles, timestamps, or state transitions.
- Do not keep critical business state only in process memory or an ephemeral cache.
- Do not bypass durable constraints for speed.
- Do not add queues, caches, read replicas, sharding, or new services without a specific bottleneck, operational owner, and rollback plan.

## Examples

```text
Input: "Move invoice generation to a background job."
Output: Identify trigger point, durable job record, idempotency key, retry/dead-letter policy, status API, metrics, and tests.
```

```text
Input: "Add a cache for product search."
Output: Define key shape, TTL, invalidation, stale behavior, consistency expectations, cache metrics, and fallback.
```

## Output contract

```markdown
Architecture decision: [short name]
Recommended approach: [decision]
Trade-offs: [performance, reliability, complexity, cost]
Domain invariants protected: [list]
Data ownership: [client/server/database/cache/external]
Verification: [tests and commands]
Rollback: [plan]
```

## References/resources

- `.agent/rules/02-fullstack-architecture.md`
- `.agent/rules/03-backend.md`
- `.agent/rules/05-security.md`
- `.agent/workflows/02-implementation.md`
- `.agent/templates/implementation-plan.md`
