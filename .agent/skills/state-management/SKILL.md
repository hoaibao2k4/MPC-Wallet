---
name: state-management
description: Choose and review state ownership for frontend and fullstack flows. Use when deciding local state, URL state, server state cache, global store, context/providers, optimistic updates, invalidation, stale data, race handling, and synchronization with APIs.
triggers:
  - state management
  - global store
  - server state
  - local state
  - optimistic update
  - cache invalidation
  - stale data
---

# State Management

## Purpose

Prevent accidental complexity and stale or inconsistent UI by assigning each piece of state to the right owner.

## Use when

- Adding client state, global stores, providers, contexts, reducers, caches, or optimistic updates.
- Changing data fetching, mutation, invalidation, pagination, filters, or synchronization.
- Debugging stale UI, race conditions, hydration mismatch, or inconsistent form state.

## Procedure

1. List each state value and who owns it.
2. Choose the narrowest owner:
   - Local component state for ephemeral UI.
   - URL state for shareable navigation, filters, pagination, and tabs.
   - Server state cache for remote data and mutations.
   - Global store for cross-cutting client-only state that many distant components need.
   - Backend/database for authoritative business state.
3. Define loading, empty, error, stale, refetching, optimistic, rollback, and offline behavior.
4. Guard against races with aborts, request ordering, stale response checks, mutation serialization, or library-native controls.
5. Define invalidation and cache key strategy.
6. Add tests for state transitions and edge cases.

## Guardrails

- Do not copy server state into a global store without a reason.
- Do not store derived state when it can be computed safely.
- Do not let optimistic UI hide server rejection or authorization failure.
- Do not persist sensitive state in unsafe client storage.

## Examples

```text
Input: "Persist table filters."
Output: Put filters in URL state, remote rows in server state cache, selected row IDs locally unless selection must survive navigation.
```

## Output contract

```markdown
State inventory: [list]
Owner per state: [local/url/server/global/backend]
Cache/invalidation: [strategy]
Race handling: [strategy]
Failure states: [loading/empty/error/stale/rollback]
Tests: [unit/component/e2e]
```

## References/resources

- `.agent/rules/04-frontend.md`
- `.agent/skills/frontend-architecture/SKILL.md`

