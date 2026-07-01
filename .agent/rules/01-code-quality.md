# Code Quality

## Purpose

Keep code maintainable, readable, testable, and consistent across frontend, backend, infrastructure, and shared libraries.

## Always apply

- Prefer clear names, explicit boundaries, and direct control flow.
- Keep business rules in one place; avoid duplicating policy across UI, API, and database without a shared contract.
- Separate transport, validation, domain logic, persistence, and presentation concerns.
- Keep changes cohesive and scoped to the user's request.
- Make code easy to test before making it clever.

## Do

- Follow existing file organization, naming, formatting, linting, and typing conventions.
- Use dependency injection or explicit composition where it improves testability and decoupling.
- Keep UI components focused on rendering and interaction; keep data fetching/state orchestration in hooks, loaders, services, or framework-native boundaries.
- Keep API handlers/controllers thin; delegate business rules to services/use cases/domain modules.
- Use typed request/response contracts and DTO/view models at boundaries when the stack supports them.
- Extract an abstraction only when it removes real duplication or protects a stable boundary.

## Do not

- Mix unrelated refactor, formatting churn, and feature changes.
- Leak persistence models directly into public API or UI unless the project explicitly uses that pattern safely.
- Create broad "utils" or "common" modules for a single use case.
- Add global mutable state when local state, derived state, or server state is enough.
- Silence type, lint, or test failures without fixing the underlying issue.

## Examples

```text
Good: A page component renders layout, a hook owns data loading and mutation state, and an API client owns serialization/error mapping.
Avoid: A page component fetches data, mutates global state, formats API errors, and embeds business rules inline.
```

```text
Good: A backend service method validates a command, runs inside a clear transaction boundary, emits a domain event, and returns a DTO.
Avoid: A route handler builds SQL, mutates external services, and returns internal records directly.
```
