# Security

## Purpose

Protect users, data, credentials, infrastructure, and business operations across frontend, backend, database, CI/CD, and third-party integrations.

## Always apply

- Never hardcode secrets, tokens, private keys, credentials, or production URLs with sensitive access.
- Validate and authorize on the server for every sensitive action.
- Treat all client input, URL params, headers, cookies, local storage, webhooks, and third-party payloads as untrusted.
- Return and log only data that is safe for the audience.
- Prefer least privilege for accounts, roles, API keys, OAuth scopes, database users, CI tokens, and cloud resources.

## Do

- Use environment-backed configuration and documented secret rotation.
- Use output encoding/sanitization and safe rendering to prevent XSS.
- Use CSRF protection when cookies or ambient browser credentials authenticate state-changing requests.
- Use secure token storage and refresh flows appropriate to the platform.
- Use parameterized queries or safe ORM/query-builder APIs.
- Verify webhook signatures and replay protection where provider callbacks exist.
- Add security tests for authz, validation, injection, sensitive field exposure, and role boundaries.

## Do not

- Disable CORS, CSRF, auth, validation, TLS checks, or signature verification to make development easier.
- Put sensitive data in analytics, client logs, server logs, error messages, screenshots, or test fixtures.
- Trust hidden form fields, disabled controls, frontend route guards, or client-side roles.
- Return stack traces or provider raw errors to public clients.

## Examples

```text
Good: A form validates email client-side, sends to a server endpoint with CSRF protection, revalidates server-side, rate-limits attempts, and returns a generic error.
Avoid: A form trusts client validation and displays raw database errors.
```

