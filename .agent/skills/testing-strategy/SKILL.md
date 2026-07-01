---
name: testing-strategy
description: Design focused fullstack test strategies for backend, frontend, APIs, database, UI workflows, accessibility, security, performance, regressions, concurrency, integrations, deployment, and release confidence.
triggers:
  - test plan
  - testing strategy
  - unit test
  - integration test
  - regression test
  - concurrency test
  - e2e test
  - component test
---

# Testing Strategy

## Purpose

Prove behavior with the smallest useful test set while covering production risk.

## Use when

- Changing service/domain behavior.
- Changing UI components, hooks, pages, routes, state flow, forms, or API clients.
- Fixing a bug or adding a regression test.
- Adding API, database, cache, webhook, realtime, job, or deployment behavior.
- Deciding whether to use unit tests, integration tests, or Testcontainers.

## Procedure

1. Identify the behavior under test and the risk it protects.
2. Use unit tests for pure functions, reducers, validators, hooks, and domain logic.
3. Use component tests for UI states, keyboard behavior, accessibility, and interaction.
4. Use integration tests for persistence, transactions, API contracts, auth middleware, serialization, queues, caches, and framework wiring.
5. Use e2e tests for critical user journeys across UI and API.
6. Mock external providers at boundaries; do not call live third-party production systems in automated tests.
7. Include edge cases:
   - validation errors and malicious input
   - unauthorized and forbidden access
   - duplicate submissions and idempotency
   - stale fetch responses and cancelled requests
   - loading, empty, error, and retry UI states
   - concurrency and transaction conflicts
   - migration compatibility and rollback
8. Run the project-native test command or document why it could not run.

## Guardrails

- Do not test implementation details that make safe refactors painful.
- Do not weaken tests to pass.
- Do not use sleeps for timing if a controllable clock, fake timer, abort signal, or direct state setup is possible.
- Do not rely on snapshots alone for accessibility, behavior, or security.

## Examples

```text
Test: duplicate form submission is idempotent.
Setup: user double-clicks submit and network retries once.
Expected: UI disables/guards duplicate action, server dedupes by idempotency key, and one resource is created.
```

## Output contract

Use `.agent/templates/test-plan.md`.

## References/resources

- `.agent/rules/06-testing.md`
- `.agent/templates/test-plan.md`
