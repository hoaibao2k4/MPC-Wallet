# Refactor Workflow

## When to use

Use when improving structure without intentionally changing behavior across frontend, backend, shared libraries, tests, or infrastructure.

## Inputs

- Refactor goal.
- Files/modules in scope.
- Existing tests.
- Behavior that must remain unchanged.

## Steps

1. Define the behavior-preservation boundary.
2. Run or inspect existing tests before editing when practical.
3. Refactor in small mechanical steps.
4. Keep public API, UI behavior, accessibility, database schema, events, and deployment behavior unchanged unless explicitly included.
5. Avoid mixing refactor with new features.
6. Add characterization tests if current behavior is important and untested.
7. Run tests and review diff for accidental behavior changes.

## Verification

- Existing relevant tests pass.
- No API contract, UI behavior, accessibility, schema, or deployment change unless documented.
- No unrelated formatting churn.

## Failure handling

- If tests are weak, stop expanding scope and add targeted characterization tests.
- If refactor exposes a bug, either fix it as a separate explicit bugfix or document the behavior change.

## Output format

```markdown
Refactor scope: [files/modules]
Behavior changes: [none or list]
Tests: [commands]
Notes: [follow-up cleanup not done]
```
