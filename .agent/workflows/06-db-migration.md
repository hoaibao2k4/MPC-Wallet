# Database Migration Workflow

## When to use

Use for schema, index, constraint, seed data, ORM/entity mapping, repository/query, data retention, or data repair changes.

## Inputs

- Desired schema/data change.
- Current migration/schema source.
- Application models/entities and repositories/data access modules.
- Rollback and deployment constraints.

## Steps

1. Identify whether the change is schema, data, index, constraint, or mapping-only.
2. Check existing tables, foreign keys, unique constraints, enum values, decimal precision, and indexes.
3. Answer `rules/02-fullstack-architecture.md` for schema compatibility, transaction impact, rollback, and performance.
4. Prefer additive, backward-compatible changes.
5. Use the project's existing migration tool or schema source; do not invent a new migration system unless the task is to adopt one.
6. Include rollback or remediation SQL for destructive or risky changes.
7. Update application models, repositories/data access modules, API contracts, and tests together.
8. Validate idempotency and data integrity.

## Verification

- Fresh database or test storage can initialize from the schema source.
- Application mappings match storage names and types.
- Unique constraints still protect business invariants.
- Critical queries have indexes where needed.
- Project-native test command.

## Failure handling

- Do not drop or rewrite business data without explicit approval.
- If production already has data, create a staged migration plan before changing constraints or enum values.
- If rollback is not possible, state why and provide a forward-fix plan.

## Output format

Use `templates/migration-plan.md`.
