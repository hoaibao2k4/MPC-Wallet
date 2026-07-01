# Test Plan

## Behavior Under Test

[Specific behavior, not implementation detail.]

## Risk Covered

- [security/data integrity/concurrency/accessibility/responsive behavior/performance/backward compatibility/etc.]

## Test Cases

| Case | Setup | Action | Expected result |
|---|---|---|---|
| Happy path | [state] | [operation] | [result] |
| Validation failure | [bad input] | [operation] | [400/business error] |
| Authorization failure | [role/state] | [operation] | [401/403] |
| Accessibility/UI state | [keyboard/screen reader/loading/error] | [operation] | [expected accessible behavior] |
| Edge case | [state] | [operation] | [result] |

## Test Level

- Unit: [functions/classes/methods/hooks/reducers]
- Component: [UI components/forms/routes]
- Integration: [database/cache/security/serialization/API/framework wiring]
- E2E: [critical user journey]
- Manual: [only if automation is not feasible]

## Verification Commands

```bash
[project-native test command]
```

Targeted command:

```bash
[project-native targeted test command]
```

## Non-Goals

- [What this plan intentionally does not test.]
