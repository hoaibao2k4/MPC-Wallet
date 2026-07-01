---
name: database-design
description: Design and review database schemas, migrations, indexes, constraints, query patterns, transactions, seed data, data retention, rollback, and compatibility across SQL, NoSQL, and managed storage. Use when changing data models, persistence, or migrations.
triggers:
  - database design
  - schema
  - migration
  - index
  - constraint
  - query
  - transaction
---

# Database Design

## Purpose

Keep data changes compatible, performant, recoverable, and aligned with application contracts.

## Use when

- Adding or changing tables, collections, columns, documents, indexes, constraints, enum-like values, seed data, or retention policies.
- Updating ORM/entity mappings, repository queries, or data access layers.
- Planning production migration, backfill, rollback, or data repair.

## Procedure

1. Identify source of truth for schema and migrations in the repo.
2. Classify the change: schema, data, index, constraint, query, retention, or mapping-only.
3. Prefer expand-and-contract for breaking changes: add, dual-read/write, backfill, migrate consumers, then remove.
4. Define constraints for invariants that must survive concurrency.
5. Choose data types that preserve precision, timezone semantics, and expected range.
6. Review query plans and indexes for common filters, joins, ordering, and uniqueness.
7. Define rollback or forward-fix strategy.
8. Update application models, API contracts, tests, and documentation together.

## Guardrails

- Do not drop or rewrite production data without explicit backup and rollback plan.
- Do not rely on application validation alone for critical uniqueness/integrity.
- Do not add indexes blindly; consider write cost and query evidence.
- Do not deploy breaking schema and application changes as one irreversible step.

## Examples

```text
Input: "Rename user.email to primary_email."
Output: Add new column/field, dual-write, backfill, read fallback, migrate clients, verify, then remove old field later.
```

## Output contract

```markdown
Data change: [summary]
Compatibility: [backward-compatible/breaking/staged]
Constraints/indexes: [list]
Migration steps: [ordered]
Rollback/forward fix: [plan]
Verification: [tests/query checks]
```

## References/resources

- `.agent/workflows/06-db-migration.md`
- `.agent/templates/migration-plan.md`
- `.agent/rules/02-fullstack-architecture.md`

