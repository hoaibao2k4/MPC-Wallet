# Testing

## Purpose

Make behavior provable with focused automated tests and explicit manual checks where automation is not practical.

## Always apply

- Add or update tests when behavior changes.
- Run the project's native verification command when possible.
- Cover high-risk paths: auth, permissions, data integrity, API contracts, UI workflows, migrations, concurrency, external integrations, and deployment config.
- Keep tests deterministic and independent of live third-party systems.

## Do

- Use unit tests for pure logic and boundary conditions.
- Use integration tests for persistence, API contracts, auth middleware, serialization, queues/jobs, and framework wiring.
- Use component tests for interactive UI states and accessibility behavior.
- Use end-to-end tests for critical user journeys.
- Include regression tests for production bugs.
- Prefer controllable clocks, fake timers, fixtures, test servers, and provider mocks over sleeps and live services.

## Do not

- Weaken assertions to match broken behavior.
- Mock so deeply that tests no longer exercise the risk.
- Depend on test order, wall-clock timing, live networks, or production data.
- Treat snapshots as sufficient proof for behavior, accessibility, or security.

## Examples

```text
Good: A form submission test covers success, server validation error, network error retry, keyboard submission, and duplicate-click prevention.
Avoid: A test only checks that the component renders.
```

