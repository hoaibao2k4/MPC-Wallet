# Frontend Change Workflow

## When to use

Use for UI, component, hook, page, route, state management, form, styling, accessibility, client data fetching, or frontend performance changes.

## Inputs

- User-facing goal.
- Existing components, routes, hooks, state stores, API clients, styles, tests, and design-system patterns.
- Supported browsers/devices and accessibility expectations when known.

## Steps

1. Identify user goal, entry point, and affected workflows.
2. Inspect existing UI patterns before designing a new one.
3. Apply `rules/04-frontend.md` and relevant skills: `frontend-architecture`, `ui-component-design`, `state-management`, `form-validation`, or `performance-optimization`.
4. Define state ownership: local, URL, server state, global store, or backend.
5. Design loading, empty, error, success, disabled, and optimistic states.
6. Check accessibility: semantic HTML, keyboard path, focus, labels, screen-reader behavior, contrast, reduced motion.
7. Check responsive behavior and text overflow.
8. Check API error handling, stale data, race conditions, cache invalidation, SSR/CSR/hydration issues, and token/security handling.
9. Add or update unit, component, accessibility, visual, or e2e tests based on risk.
10. Run project-native frontend verification commands.

## Verification

- Lint/typecheck/build/test commands for the frontend package when available.
- Component/e2e tests for critical workflows.
- Manual keyboard and responsive checks when automation is absent.

## Failure handling

- If design-system primitives are missing, build the smallest accessible local component and document why it should or should not become shared.
- If SSR/hydration behavior is uncertain, isolate browser-only behavior behind framework-approved boundaries.
- If tests cannot run, document exact commands and manual checks performed.

## Output format

```markdown
User goal: [goal]
UI/state approach: [summary]
Accessibility: [checks]
Responsive: [checks]
API/state risks: [race/cache/error handling]
Verification: [commands/tests/manual checks]
```

