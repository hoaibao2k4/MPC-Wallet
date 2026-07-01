# Task Intake Workflow

## When to use

Use at the start of any non-trivial fullstack task, especially code changes, UI changes, architecture changes, bug investigations, reviews, migrations, releases, or production-readiness work.

## Inputs

- User request.
- Current repository state and detected stack.
- Relevant files and tests.
- Any constraints about time, scope, risk, or tools.

## Steps

1. Restate the task in one sentence.
2. Identify affected areas: frontend, backend, API, database, auth, state, UI, jobs, integrations, observability, performance, deployment, or docs.
3. Inspect existing code before deciding.
4. Classify risk: low, medium, high.
5. Select relevant rules, workflows, skills, and templates.
6. Decide the smallest useful change.
7. If the task proposes or creates a method, class, API, component, hook, page, schema, job, integration flow, state flow, or architecture pattern, apply `rules/02-fullstack-architecture.md`.
8. Identify verification commands before editing.

## Verification

- Confirm the selected path matches detected project facts rather than assumed stack defaults.
- Confirm no unrelated user changes need to be reverted.

## Failure handling

- If requirements conflict with code reality, state the mismatch and choose the safest project-consistent path.
- If a required file or command is unavailable, continue with the best local evidence and document the gap.
- If scope is too broad, split into ordered slices and implement the first safe slice.

## Output format

```markdown
Task: [one sentence]
Scope: [files/modules]
Risk: [low|medium|high]
Selected workflow/skills: [list]
Fullstack production checklist needed: [yes/no and why]
Verification: [commands/checks]
Assumptions: [only meaningful assumptions]
```
