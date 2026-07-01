---
name: frontend-architecture
description: Design and review frontend architecture for pages, routes, components, hooks, data loading, rendering mode, accessibility, state ownership, error boundaries, design system usage, and maintainability. Use when adding or changing UI structure or frontend application flow.
triggers:
  - frontend architecture
  - page
  - route
  - hook
  - component boundary
  - rendering
  - hydration
---

# Frontend Architecture

## Purpose

Guide frontend design so user experiences remain accessible, resilient, performant, and maintainable.

## Use when

- Adding pages, routes, layouts, hooks, data-loading flows, or UI modules.
- Deciding SSR, CSR, SSG, streaming, hydration, or client-only rendering boundaries.
- Splitting components, introducing providers, or changing application state ownership.
- Designing error boundaries, navigation flows, or reusable UI shells.

## Procedure

1. Identify the user goal and success/failure paths.
2. Define rendering and data ownership: server-rendered data, client fetch, server state cache, URL state, local state, or global store.
3. Design component boundaries: page/layout, container/data hook, presentational component, form component, shared primitive.
4. Plan loading, empty, error, retry, disabled, optimistic, and success states.
5. Check accessibility: semantic structure, keyboard path, focus management, screen-reader labels, contrast, reduced motion.
6. Check responsive behavior across supported breakpoints and input modes.
7. Check hydration and browser-only APIs.
8. Apply `rules/02-fullstack-architecture.md` and `rules/04-frontend.md`.
9. Define tests: unit/hook, component/a11y, visual if available, and e2e for critical flows.

## Guardrails

- Do not make inaccessible custom controls when native elements work.
- Do not put all application data in global state.
- Do not fetch in multiple components when one route/page boundary should own the data.
- Do not hide API errors behind permanent spinners.
- Do not add client-only rendering to avoid fixing hydration issues without understanding the trade-off.

## Examples

```text
Input: "Add an account settings page."
Output: Define route ownership, server/client data source, form boundaries, validation flow, loading/error states, keyboard/focus behavior, and tests.
```

## Output contract

```markdown
Frontend decision: [short name]
User goal: [goal]
Rendering/data ownership: [SSR/CSR/server state/local/global/url]
Component boundaries: [list]
States: [loading/empty/error/success/disabled]
Accessibility: [keyboard/screen reader/focus/contrast]
Responsive behavior: [summary]
Verification: [tests/checks]
```

## References/resources

- `.agent/rules/04-frontend.md`
- `.agent/rules/08-performance.md`
- `.agent/workflows/07-frontend-change.md`

