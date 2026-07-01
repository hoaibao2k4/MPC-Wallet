# Release And PR Workflow

## When to use

Use before opening a PR, merging, deploying, or summarizing completed work.

## Inputs

- Final diff.
- Test, lint, typecheck, build, migration, accessibility, and deployment verification results.
- Known risks and rollback plan.
- User-facing, API-facing, schema-facing, or operations-facing changes.

## Steps

1. Inspect diff for unrelated changes, secrets, debug logs, generated noise, and domain/config drift.
2. Confirm project-native verification commands.
3. Identify backward compatibility impact for API, UI, database, events, and config.
4. Identify database, environment, infrastructure, dependency, or deployment changes.
5. Identify rollback path and feature flag/kill switch when relevant.
6. Write PR description with summary, tests, risks, migration steps, accessibility/performance/security impact, and observability impact.
7. For release-sensitive work, include monitoring signals and rollback trigger.

## Verification

- Project-native test/lint/type/build commands or documented reason they were not run.
- Security-sensitive paths reviewed.
- Migrations, config, and deployment changes documented.
- No active dev server or background process is left running unless requested.

## Failure handling

- If tests fail, do not present the work as release-ready.
- If rollback is unknown, call that out before release.
- If CI is absent, list manual commands required.

## Output format

Use `templates/pr-description.md`.

