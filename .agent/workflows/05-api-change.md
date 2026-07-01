# API Change Workflow

## When to use

Use for REST, GraphQL, RPC, realtime, webhook, internal service API, DTO/schema, request validation, authentication behavior, pagination, filtering, or error response changes.

## Inputs

- API endpoint/topic/resolver/method.
- Current controller, DTO, mapper, service, and tests.
- Backward compatibility expectations.

## Steps

1. Identify consumers and current contract.
2. Decide whether the change is additive, compatible, or breaking.
3. Answer `rules/02-fullstack-architecture.md` for the API contract and any new method/class supporting it.
4. Update request/response DTOs, validation annotations, mapper, service logic, and exceptions together.
5. Keep entities internal.
6. Preserve error response shape unless changing it intentionally.
7. Update tests for success, validation failure, auth failure, and not-found/conflict paths.
8. Document WebSocket topic or REST contract changes.

## Verification

- Contract/controller/resolver/service tests for new behavior.
- Security checks for protected endpoints.
- Serialization checks for DTO fields and null inclusion.
- Project-native test command.

## Failure handling

- If breaking compatibility is unavoidable, document migration path and fallback.
- If validation rejects existing clients, provide a staged rollout plan.
- If auth scope is unclear, default to least privilege and ask for product decision only when necessary.

## Output format

Use `templates/test-plan.md` for validation planning and this summary:

```markdown
API changed: [endpoint/topic]
Compatibility: [additive|compatible|breaking]
Security: [auth/validation impact]
Verification: [commands]
```
