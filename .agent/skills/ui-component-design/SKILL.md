---
name: ui-component-design
description: Design and review reusable UI components with accessibility, responsive behavior, variants, design-system alignment, composition, states, theming, and tests. Use when adding or changing buttons, forms, tables, dialogs, menus, cards, navigation, layouts, or shared UI primitives.
triggers:
  - UI component
  - design system
  - accessibility
  - responsive
  - component API
  - dialog
  - table
  - form component
---

# UI Component Design

## Purpose

Create UI components that are accessible, predictable, reusable, and easy to maintain.

## Use when

- Adding or changing shared components, page-specific UI, component APIs, variants, layout primitives, or design-system patterns.
- Reviewing accessibility, keyboard behavior, focus management, visual states, or responsive layout.

## Procedure

1. Define the component's job and non-goals.
2. Choose semantic HTML/native controls first.
3. Define props/API: controlled vs uncontrolled, variants, sizes, disabled/loading/error states, slots/composition.
4. Map states: default, hover, focus-visible, active, disabled, loading, selected, invalid, empty, error.
5. Check accessibility: role/name/value, labels, keyboard interaction, focus order, focus trap/restore, ARIA only when needed, contrast.
6. Check responsive behavior and text overflow.
7. Align with design tokens and existing component patterns.
8. Add tests for rendering, interaction, keyboard, accessibility, and critical responsive behavior where tooling supports it.

## Guardrails

- Do not invent custom widgets when a native element or existing design-system component exists.
- Do not use ARIA to paper over incorrect semantics.
- Do not make component APIs expose implementation details.
- Do not create one-off variants that belong in composition or page-level layout.

## Examples

```text
Input: "Create a reusable modal."
Output: Use dialog semantics or approved primitive, trap focus, restore focus on close, close on Escape, label title, prevent background interaction, test keyboard behavior.
```

## Output contract

```markdown
Component: [name]
Purpose: [job]
API/props: [summary]
States: [list]
Accessibility: [keyboard/focus/screen reader/contrast]
Responsive behavior: [summary]
Tests: [component/a11y/e2e]
```

## References/resources

- `.agent/rules/04-frontend.md`
- `.agent/workflows/07-frontend-change.md`

