---
name: form-validation
description: Design and review form validation across client and server. Use for forms, field schemas, error messages, submit flows, async validation, accessibility, CSRF, duplicate submissions, API errors, and validation contract consistency.
triggers:
  - form validation
  - form
  - client validation
  - server validation
  - field error
  - submit
---

# Form Validation

## Purpose

Make forms clear, accessible, secure, and consistent between client UX and server authority.

## Use when

- Adding or changing forms, field validation, submit behavior, error messages, or server validation schemas.
- Handling duplicate submissions, async validation, file uploads, multi-step forms, or API error mapping.

## Procedure

1. Define the server-authoritative validation rules.
2. Mirror safe client-side validation for fast feedback without diverging from server behavior.
3. Define field-level, form-level, and global API error display.
4. Preserve accessibility: labels, descriptions, `aria-invalid`, error association, focus first invalid field, keyboard submission.
5. Handle loading, disabled, retry, cancel, success, and unsaved-change states.
6. Prevent duplicate submissions with UI guard plus server idempotency for sensitive actions.
7. Protect security: CSRF for cookie auth, upload restrictions, XSS-safe error rendering, sensitive data handling.
8. Test valid submit, invalid client input, server validation error, network error, duplicate submit, and keyboard flow.

## Guardrails

- Do not rely only on client-side validation.
- Do not show raw server stack traces or provider errors in the UI.
- Do not disable controls without preserving accessible status and recovery.
- Do not store sensitive form data longer than needed.

## Examples

```text
Input: "Add password reset form."
Output: Client validates email shape, server normalizes and rate limits, response avoids account enumeration, errors are accessible, and tests cover invalid and successful submissions.
```

## Output contract

```markdown
Form: [name]
Server rules: [summary]
Client rules: [summary]
Error mapping: [field/form/global]
Accessibility: [labels/focus/error association]
Security: [CSRF/XSS/rate limit/sensitive data]
Tests: [list]
```

## References/resources

- `.agent/rules/04-frontend.md`
- `.agent/rules/05-security.md`
- `.agent/skills/api-design/SKILL.md`

