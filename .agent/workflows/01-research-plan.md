# Research Plan Workflow

## When to use

Use when the task depends on current behavior of libraries, frameworks, APIs, browser/platform features, security practices, cloud/provider docs, or tool-specific agent skill/rule formats.

## Inputs

- Research question.
- Current project stack and version when detectable.
- Relevant source files.
- Required output contract.

## Steps

1. Prefer official or primary sources: framework docs, browser/platform docs, database docs, cloud/provider docs, security standards, GitHub, Anthropic, Cursor, or Agent Skills spec.
2. Record source links and the exact project decision each source supports.
3. Separate stable principles from version-sensitive facts.
4. Compare options only when the repository could reasonably choose between them.
5. Convert findings into rules, workflow steps, skill guardrails, or template fields.

## Verification

- Check whether each source applies to the repository's detected versions.
- Check whether referenced dependencies are actually present in package/build files.
- Check whether recommendations require new infrastructure or CI changes.

## Failure handling

- If official docs are unavailable, use reputable sources and label the evidence level.
- If sources disagree, prefer the source closest to the owning project.
- If research suggests changing stack assumptions, treat it as an architecture decision, not an implicit edit.

## Output format

```markdown
## Sources
| Source | Relevant fact | Project implication |
|---|---|---|

## Decision
[recommended approach]

## Trade-offs
[production impact, complexity, cost, rollback]

## Verification
[commands or review checks]
```
