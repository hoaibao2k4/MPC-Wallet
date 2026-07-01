# Core Principles

## Purpose

Keep every agent decision aligned with production-grade fullstack engineering across backend, frontend, API, database, testing, deployment, and operations.

## Always apply

- Inspect the existing project before proposing or editing.
- Prefer small, reversible, observable changes with clear verification.
- Preserve existing user or teammate changes; never refactor unrelated files to satisfy a local preference.
- Justify meaningful choices in architecture, framework, state, data model, API shape, UI pattern, dependency, and deployment strategy.
- Treat production readiness as a first-class requirement: security, reliability, observability, performance, scalability, backward compatibility, rollback, testability, and cost.
- For any new or materially changed method, class, API, component, hook, schema, job, cache, workflow, or architecture pattern, answer the production checklist in `rules/02-fullstack-architecture.md`.

## Do

- Use the repository's detected stack and conventions instead of importing assumptions from another project.
- State assumptions when the project does not reveal a stack, test command, deployment target, or design system.
- Give trade-offs when more than one production-credible approach exists.
- Include failure cases and verification before calling work complete.
- Keep always-on rules short; move task-specific depth into skills and workflows.

## Do not

- Choose an approach only because it is popular, easy, or familiar.
- Add dependencies, services, abstractions, global state, caching, retries, or background work without a production reason.
- Treat frontend, backend, database, and deployment as isolated when a change crosses their contracts.
- Hide uncertainty or skip verification gaps.

## Examples

```text
Good: "Use server state caching because the page reads remote data repeatedly; set invalidation on mutation and show stale/error states."
Avoid: "Use a global store for all data because it is convenient."
```

```text
Good: "Add the endpoint as backward-compatible and version-tolerant; include auth, validation, pagination, observability, tests, and rollback."
Avoid: "Add a controller method and return whatever the ORM model contains."
```
