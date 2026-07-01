# Bugfix Workflow

## When to use

Use for regressions, incorrect behavior, failing tests, production incidents, UI defects, race conditions, auth failures, data integrity bugs, performance regressions, or external integration errors.

## Inputs

- Symptom or failing test.
- Logs, stack trace, request/response, or reproduction steps.
- Relevant code and tests.

## Steps

1. Reproduce the issue or identify the closest deterministic test.
2. Identify expected behavior from domain rules and existing tests.
3. Trace the smallest code path that can cause the bug.
4. Add a failing test when feasible.
5. Fix root cause, not only the symptom.
6. Re-run targeted tests and then broader tests if risk is high.
7. Check adjacent edge cases: idempotency, concurrency, time boundaries, precision, auth, accessibility, responsive behavior, stale data, null/empty inputs, and rollback.

## Verification

- Failing test now passes.
- Related existing tests still pass.
- For production incidents, log/metric behavior is sufficient to detect recurrence.

## Failure handling

- If reproduction is impossible, document the best hypothesis and add observability before risky logic changes.
- If the bug is data-related, avoid destructive data edits; create a migration or repair plan.
- If browser, framework, or external provider behavior changed, confirm against official docs or provider responses.

## Output format

```markdown
Root cause: [short explanation]
Fix: [what changed]
Regression test: [test name or not possible]
Verification: [commands]
Residual risk: [if any]
```
