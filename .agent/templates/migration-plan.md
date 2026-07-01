# Migration Plan

## Goal

[Schema or data change goal.]

## Current State

- Schema source: [migration tool/schema file/managed storage config]
- Affected tables/collections/models/entities: [list]
- Existing constraints/indexes: [list]

## Proposed Change

```sql
-- forward migration SQL or init.sql change summary
```

## Compatibility

- Application compatibility: [old app with new DB, new app with old DB]
- Data compatibility: [existing data impact]
- API compatibility: [if any]

## Rollback Or Forward Fix

```sql
-- rollback SQL when safe, or forward-fix steps
```

## Deployment Steps

1. [backup/check]
2. [apply additive change]
3. [deploy app]
4. [backfill/constraint]
5. [verify]

## Verification

- Fresh DB init: [command or manual check]
- Application mapping: [tests]
- Query/index check: [EXPLAIN or repository test]
- Full tests:

```powershell
[project-native test or migration verification command]
```

## Risks

- [risk and mitigation]
