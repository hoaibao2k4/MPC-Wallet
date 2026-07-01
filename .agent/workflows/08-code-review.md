# Code Review Workflow

## When to use

Use when asked to review code, PRs, diffs, architecture changes, UI changes, migrations, deployment changes, or generated agent output.

## Inputs

- Diff or files under review.
- Relevant tests and commands.
- Project rules and domain/product constraints.

## Steps

1. Review correctness first: data loss, security, auth, concurrency, precision, state transitions, UI behavior, accessibility, and backward compatibility.
2. Review tests: missing regression, weak assertions, absent integration/component/e2e coverage.
3. Review maintainability: boundaries, duplication, naming, state ownership, transaction placement, component API.
4. Review observability, performance, deployment, and failure handling.
5. Provide findings first, ordered by severity.
6. Include file/line references when available.
7. Keep summary secondary and concise.

## Verification

- Findings are actionable and tied to concrete code.
- No speculative nitpicks are presented as blockers.
- Missing tests are called out even when no bug is found.

## Failure handling

- If there is not enough context, state the assumption and review what is available.
- If no issues are found, say so clearly and note residual risk.

## Output format

Use `templates/review-report.md`.

