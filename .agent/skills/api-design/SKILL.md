---
name: api-design
description: Design or change APIs across REST, GraphQL, RPC, WebSocket, webhook, and internal service contracts. Use for endpoints, schemas, DTOs, validation, pagination, auth semantics, versioning, error responses, idempotency, and backward compatibility.
triggers:
  - api design
  - endpoint
  - dto
  - validation
  - websocket topic
  - error response
  - pagination
  - contract
---

# API Design

## Purpose

Keep API contracts clear, secure, evolvable, observable, and easy for clients to consume.

## Use when

- Adding or changing an endpoint, resolver, RPC method, webhook, or realtime message.
- Adding request/response fields or shared types.
- Changing validation, pagination, filtering, or error semantics.
- Adding or changing realtime topics/events and notification payloads.

## Procedure

1. Identify the consumer and compatibility requirement.
2. Keep the existing API style unless there is a strong production reason to change it.
3. Define request schema, response schema, error schema, auth requirements, rate limits, and pagination/filtering behavior.
4. Keep persistence models and provider objects out of public contracts.
5. Define auth requirements explicitly.
6. Define idempotency for retryable writes and duplicate submissions.
7. For realtime changes, define topic/channel, payload, ordering, reconnection, replay/rehydration, and stale data behavior.
8. Apply `rules/02-fullstack-architecture.md` for compatibility, security, observability, failure behavior, and rollback.
9. Add contract tests for success, validation failure, auth failure, conflict/not-found, rate limit, and backward compatibility paths.

## Guardrails

- Do not expose entities or internal provider objects.
- Do not put sensitive fields in DTOs.
- Do not silently change field meanings or enum values.
- Do not trust client timestamps, roles, totals, or derived state without server verification.
- Do not make breaking changes without versioning, migration, or dual-read/write strategy.

## Examples

```text
POST /api/orders
Purpose: create an order-like resource.
Security: authenticated user, server-side validation, idempotency key for retries.
```

```text
Realtime event: item.updated
Payload: stable event version, resource id, changed fields, server timestamp, and rehydration path.
```

## Output contract

```markdown
Contract: [endpoint/topic]
Request: [DTO/validation]
Response: [DTO/fields]
Auth: [public/user/admin]
Errors: [400/401/403/404/409/500 behavior]
Compatibility: [additive|compatible|breaking]
Tests: [list]
```

## References/resources

- `.agent/workflows/05-api-change.md`
- `.agent/rules/02-fullstack-architecture.md`
- `.agent/rules/05-security.md`
- `.agent/templates/test-plan.md`
