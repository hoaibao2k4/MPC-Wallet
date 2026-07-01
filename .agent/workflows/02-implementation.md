# Implementation Workflow

## When to use

Use for feature work or code changes that touch one or more production modules across frontend, backend, database, infrastructure, or shared libraries.

## Inputs

- Task statement.
- Relevant rules and skills.
- Existing code paths.
- Acceptance criteria.
- Verification command, discovered from project package/build/CI files.

## Steps

1. Read the nearest existing code and tests.
2. Create a short implementation plan for medium/high-risk work.
3. For any new or materially changed method, class, API, component, hook, page, schema, integration flow, background job, state flow, or architecture pattern, answer `rules/02-fullstack-architecture.md`.
4. Make the smallest coherent change.
5. Keep API behavior backward compatible unless requested otherwise.
6. Add or update focused tests.
7. Run relevant tests.
8. Inspect diff for unrelated churn, secrets, unsafe logs, and missed edge cases.
9. Summarize what changed and what was verified.

## Verification

- Project-native test/lint/type/build commands.
- Targeted tests when a full run is too expensive.
- Manual review for config, DB, auth, UI accessibility, deployment, and external integration changes.

## Failure handling

- If tests fail, determine whether failure is caused by the change, environment, or existing state.
- If the change cannot be completed safely, leave the code in a coherent state and report the blocker.
- If verification cannot run, explain why and provide the exact command to run.

## Output format

Use `templates/implementation-plan.md` for plans. Name the resulting file `plan_[purpose].md` (e.g. `plan_web2_to_web3.md`) to avoid confusion. Produce a concise final summary:

```markdown
Changed: [files/modules]
Verified: [commands]
Notes: [risks or follow-up]
```
