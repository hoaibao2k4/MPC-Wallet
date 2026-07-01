# Frontend

## Purpose

Keep UI, components, hooks, routes, pages, forms, and client state usable, accessible, secure, performant, and maintainable.

## Always apply

- Every UI change must account for loading, empty, error, and success states.
- Interactive UI must be keyboard-accessible and screen-reader understandable.
- Layout must work across supported viewport sizes and input modes.
- Client validation improves UX; server validation remains authoritative.
- Client state must have a clear owner: local state, URL state, server state cache, or global store.

## Do

- Use semantic HTML and framework-native accessibility primitives before custom ARIA.
- Preserve focus management for modals, menus, dialogs, route changes, validation errors, and async actions.
- Handle API errors with user-appropriate messaging and developer-useful diagnostics.
- Avoid race conditions in fetch/mutation flows with aborts, request ordering, stale response guards, or framework-native data APIs.
- Consider SSR/CSR/hydration behavior when using browser-only APIs, time-dependent rendering, random IDs, or user-specific data.
- Keep components aligned with the project's design system, tokens, spacing, typography, and interaction patterns.
- Test important UI with unit/component tests and end-to-end coverage for critical workflows.

## Do not

- Store tokens or secrets in unsafe client storage without an explicit security decision.
- Use global state for form fields or ephemeral UI state without a reason.
- Hide errors behind indefinite spinners.
- Add memoization, virtualization, lazy loading, or code splitting without checking whether it solves a real performance issue.
- Ship inaccessible controls that only work with a mouse.

## Examples

```text
Good: A searchable table keeps filters in the URL, remote data in server-state cache, row selection locally, and shows loading skeleton, empty state, retryable error, and pagination.
Avoid: A table stores all state globally, refetches on every keypress without cancellation, and has no keyboard path.
```

