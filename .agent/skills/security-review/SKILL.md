---
name: security-review
description: Review fullstack security risks across frontend, backend, APIs, database, CI/CD, dependencies, secrets, auth, authorization, CORS, CSRF, XSS, injection, token storage, webhooks, idempotency, and sensitive logging.
triggers:
  - security review
  - auth
  - authorization
  - cors
  - csrf
  - xss
  - token storage
  - webhook
  - secret
  - vulnerability
---

# Security Review

## Purpose

Find concrete security issues before code reaches production across the full stack.

## Use when

- Reviewing or changing authentication, authorization, roles, sessions, tokens, CORS, CSRF, cookies, passwords, or request validation.
- Handling webhooks, OAuth, provider credentials, uploads, redirects, iframes, or privileged admin flows.
- Adding logs, errors, DTOs, UI rendering of user content, API clients, CI secrets, or deployment config.
- Investigating suspicious behavior or vulnerability reports.

## Procedure

1. Identify exposed surfaces: page, route, component, form, API endpoint, realtime channel, webhook, job, CLI, dependency, or deployment.
2. Check authentication and authorization at controller and service boundaries.
3. Verify input validation, output encoding, and business-rule validation.
4. Check frontend rendering for XSS, unsafe HTML, URL injection, open redirects, and token leakage.
5. Verify DTO/response redaction and sensitive field handling.
6. Check secrets and configuration for environment-backed values and least privilege.
7. For webhooks/provider callbacks, verify signature validation, replay protection, event idempotency, and safe acknowledgment.
8. Check logs, telemetry, errors, analytics, and tests for leakage.
9. Add or recommend security tests.

## Guardrails

- Do not recommend disabling security controls to simplify development.
- Do not print secrets, raw tokens, cookies, private keys, or sensitive payloads for debugging.
- Do not accept unsigned or duplicate provider events as new work.
- Do not assume frontend route guards or client validation are sufficient.

## Examples

```text
Finding: admin-only action is hidden in the UI but not enforced by the API.
Risk: unauthorized users can call the endpoint directly.
Fix: enforce server-side authorization and add an authorization regression test.
```

```text
Finding: component renders user content with unsafe HTML.
Risk: stored XSS.
Fix: sanitize/encode content, avoid unsafe rendering, and add a malicious-input component test.
```

## Output contract

Use `.agent/templates/review-report.md` with security-focused severity and include:

```markdown
Threat: [what can go wrong]
Impact: [data, funds, account, availability]
Fix: [specific code/design action]
Test: [how to prove fixed]
```

## References/resources

- `.agent/rules/05-security.md`
- `.agent/workflows/08-code-review.md`
