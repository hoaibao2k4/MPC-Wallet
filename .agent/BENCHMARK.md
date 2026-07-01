# Benchmark Research

Research date: 2026-05-20.

## Sources Reviewed

| Source | Pattern extracted | How it shaped this system |
|---|---|---|
| Agent Skills specification | Skills are directories with `SKILL.md`, metadata, optional resources, and progressive disclosure. | Skills are narrow, trigger-driven, and avoid loading all guidance at once. |
| Agent Skills best practices | Start from real workflows, omit generic filler, provide procedures, checklists, templates, and validation loops. | Workflows include steps, verification, failure handling, and output contracts. |
| Claude Agent Skills docs | Skills can be invoked automatically by description; supporting files should be referenced only when needed. | Skill descriptions include explicit trigger contexts; detailed formats live in templates. |
| GitHub Copilot Agent Skills docs | Custom instructions fit simple always-on standards; skills fit detailed relevant-only procedures. | Stable cross-cutting guidance is in `rules/`; specialized guidance is in `skills/`. |
| Cursor rules guidance | Rules should be focused, actionable, scoped, and split across files. | Rules are small, composable, and convertible to `.cursor/rules/*.mdc`. |
| `sickn33/antigravity-awesome-skills` | Use curated sets, workflows, risk guardrails, and selective activation to avoid context overload. | This pack stays intentionally small and workflow-oriented. |
| `addyosmani/agent-skills` | Production skills work well when aligned with define, plan, build, verify, review, and ship stages. | Workflows cover intake, research, implementation, bugfix, refactor, API, DB, frontend, review, and release. |

## Good Patterns Adopted

- Use `SKILL.md` as an activation entrypoint, not as a full knowledge dump.
- Put trigger wording in descriptions and keep skill bodies procedural.
- Split rule, workflow, skill, and template concerns.
- Require verification and failure handling in every workflow.
- Add frontend-specific production checks for accessibility, state ownership, responsive behavior, loading/error states, hydration, cache/stale data, and Core Web Vitals.
- Add fullstack production checks for scalability, consistency, performance, reliability, security, observability, rollback, tests, and cost/complexity.

## Anti-Patterns Avoided

- One giant always-on rule file.
- Domain-specific rules disguised as general guidance.
- Framework-specific rules unless a project actually uses that framework.
- Copying external skill text verbatim.
- Treating skills as enforcement. Skills guide agents; tests, CI, review, and runtime controls enforce behavior.

## Source Links

- https://agentskills.io/specification
- https://agentskills.io/skill-creation/best-practices
- https://platform.claude.com/docs/en/agents-and-tools/agent-skills/overview
- https://docs.github.com/en/copilot/concepts/agents/about-agent-skills
- https://docs.github.com/en/copilot/how-tos/copilot-on-github/customize-copilot/customize-cloud-agent/add-skills
- https://docs.cursor.com/en/context/rules
- https://github.com/sickn33/antigravity-awesome-skills
- https://github.com/addyosmani/agent-skills
- https://cursor.directory/
