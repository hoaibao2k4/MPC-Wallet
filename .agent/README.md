# Agent Operating System

This directory is a portable fullstack agent instruction system. It is designed to work as source material for Cursor, Claude Code, GitHub Copilot, Codex, Gemini CLI, and any agent that can read Markdown instructions.

## Project Context

- Scope: backend, frontend, fullstack APIs, databases, UI, testing, deployment, and operations.
- Stack: detect from the repository before acting. Do not assume a framework, language, package manager, database, or deployment platform.
- Verification: use project-native commands discovered from package/build/CI files. If unavailable, state the gap and recommend the exact command to add or run.
- Source principle: keep always-on rules small, workflows step-based, and skills trigger-driven.

## Design Decisions

- Rules are stable principles that should be active for almost every task.
- Workflows are multi-step procedures for repeated task types.
- Skills are specialized capabilities with explicit triggers and output contracts.
- Templates are reusable output formats.
- Source monolith files were removed from active `rules/` to avoid duplicate always-on context. Their content is mapped in `AUDIT.md`.
- Framework, database, runtime, deployment, and tooling recommendations are conditional. Detect the repository first and avoid importing stack assumptions.
- Domain-specific content from the previous backend-only split has been removed. This pack is intentionally domain-neutral.

## Directory Tree

```text
.agent/
  README.md
  AUDIT.md
  BENCHMARK.md
  rules/
    00-core-principles.md
    01-code-quality.md
    02-fullstack-architecture.md
    03-backend.md
    04-frontend.md
    05-security.md
    06-testing.md
    07-observability.md
    08-performance.md
  workflows/
    00-task-intake.md
    01-research-plan.md
    02-implementation.md
    03-bugfix.md
    04-refactor.md
    05-api-change.md
    06-db-migration.md
    07-frontend-change.md
    08-code-review.md
    09-release-pr.md
  skills/
    api-design/SKILL.md
    backend-architecture/SKILL.md
    database-design/SKILL.md
    form-validation/SKILL.md
    frontend-architecture/SKILL.md
    performance-optimization/SKILL.md
    security-review/SKILL.md
    state-management/SKILL.md
    testing-strategy/SKILL.md
    ui-component-design/SKILL.md
  templates/
    implementation-plan.md
    migration-plan.md
    pr-description.md
    review-report.md
    test-plan.md
```

## How To Use

Cursor:
- Convert always-on rules into `.cursor/rules/*.mdc` with `alwaysApply: true`.
- Convert conditional rules and skills into `.cursor/rules/*.mdc` with `description` and scoped `globs`.
- Keep each file focused and below roughly 500 lines.

Claude Code:
- Copy or symlink `.agent/skills/*` into `.claude/skills/`.
- Add `.agent/README.md` and `.agent/rules/*.md` to project instructions or `CLAUDE.md`.

GitHub Copilot:
- Copy skills into `.agents/skills/` or `.github/skills/`.
- Put concise always-on standards from `.agent/rules/` into `.github/copilot-instructions.md`.
- Keep detailed task guidance as skills so Copilot loads it only when relevant.

Codex and Gemini CLI:
- Use `.agent/README.md` as the session entrypoint.
- Copy skills into native skill directories when supported, or reference the `SKILL.md` files directly.
- Use workflows as task playbooks and templates as final output contracts.

## Final Quality Checklist

- Rules are stable, scoped, and not duplicated.
- Workflows include inputs, steps, verification, failure handling, and output format.
- Skills include `name`, `description`, `triggers`, purpose, procedure, guardrails, examples, output contract, and references.
- Backend, frontend, API, database, UI, testing, performance, observability, security, deployment, rollback, and backward compatibility are represented.
- New methods, classes, APIs, components, hooks, schemas, database changes, state flows, jobs, and integrations are checked against `rules/02-fullstack-architecture.md`.
- Removed or conditional source rules are documented in `AUDIT.md`.
