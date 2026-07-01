# Source Audit And Migration Map

Source file audited: `agent_principal.md`.

Note: the original source file is no longer present in this workspace after the earlier split. This audit preserves the source instructions from the prior read and removes project/domain-specific material so the final pack can be reused for fullstack projects.

## Classification Table

| Original instruction | Category | Target file | Status | Reason |
|---|---|---|---|---|
| `trigger: always_on` | Deprecated/Duplicate | `README.md` usage guidance | Rewritten | Tool-specific frontmatter should not make every detail always-on. |
| Production-ready objective: security, performance, scalability, observability | Global Rule | `rules/00-core-principles.md` | Preserved | Stable fullstack mission. |
| META-01 self-reason before every decision | Global Rule | `rules/00-core-principles.md`, `rules/02-fullstack-architecture.md` | Preserved + strengthened | Applies to every production decision. |
| META-02 mandatory trade-off analysis | Global/Workflow | `rules/02-fullstack-architecture.md`, `templates/implementation-plan.md` | Preserved | Now covers method/API/component/schema/job/state decisions. |
| META-03 no implicit defaults | Global Rule | `rules/00-core-principles.md` | Preserved | Prevents framework and pattern cargo culting. |
| META-04 proactive edge-case awareness | Global Rule | `rules/02-fullstack-architecture.md` | Preserved | Expanded to frontend/backend/data/deployment edge cases. |
| Security and data protection | Rule + Skill | `rules/05-security.md`, `skills/security-review/SKILL.md` | Preserved + generalized | Covers auth, authz, XSS, CSRF, secrets, webhooks, logs, token storage. |
| Backend engineering | Rule + Skill | `rules/03-backend.md`, `skills/backend-architecture/SKILL.md` | Preserved + generalized | Removed framework-specific assumptions. |
| Frontend engineering | Rule + Skills + Workflow | `rules/04-frontend.md`, `skills/frontend-architecture`, `state-management`, `ui-component-design`, `form-validation`, `workflows/07-frontend-change.md` | Restored and expanded | Previous split dropped frontend; this pack now supports fullstack UI work. |
| Database and storage | Workflow + Skill | `workflows/06-db-migration.md`, `skills/database-design/SKILL.md` | Preserved + generalized | Works for SQL/NoSQL/ORM/migration tools. |
| Clean code | Rule | `rules/01-code-quality.md` | Preserved | Generalized across UI/backend/shared libraries. |
| Scaling and high availability | Rule + Skills | `rules/02-fullstack-architecture.md`, `rules/03-backend.md`, `skills/backend-architecture`, `performance-optimization` | Preserved | Conditional, avoids premature infrastructure. |
| Observability and reliability | Rule | `rules/07-observability.md` | Preserved + generalized | Adds client telemetry and fullstack traces. |
| Quality assurance / CI/CD | Rule + Workflow + Skill | `rules/06-testing.md`, `skills/testing-strategy/SKILL.md`, `workflows/09-release-pr.md` | Preserved + expanded | Adds frontend/component/e2e/a11y/release checks. |
| Quick reviewer checklist | Template | `templates/review-report.md` | Preserved | Output format remains reusable. |
| Mindset shift | Global Rule | `rules/00-core-principles.md` | Merged | Converted from motivational language into operational rules. |
| Previous project-specific business rules | Deprecated | Removed | Removed | Not reusable for generic fullstack projects. |

## Lost / Wrong / Over-Merged Content

- Previous version incorrectly removed frontend because the local repo looked backend-only. Fixed by adding frontend rules, skills, and workflow.
- Previous version over-specialized backend rules around one domain and stack. Fixed by making backend/database/security/observability generic.
- No source production intent was intentionally dropped; production-first, trade-offs, security, tests, observability, scaling, rollback, and compatibility are preserved.

## Final Mapping Summary

- META: `rules/00-core-principles.md`, `rules/02-fullstack-architecture.md`
- CODE: `rules/01-code-quality.md`
- BE: `rules/03-backend.md`, `skills/backend-architecture/SKILL.md`
- FE: `rules/04-frontend.md`, frontend skills, `workflows/07-frontend-change.md`
- SEC: `rules/05-security.md`, `skills/security-review/SKILL.md`
- DB: `skills/database-design/SKILL.md`, `workflows/06-db-migration.md`
- SCALE/PERF: `rules/08-performance.md`, `skills/performance-optimization/SKILL.md`
- OBS/RES: `rules/07-observability.md`
- TEST/CI/CD: `rules/06-testing.md`, `skills/testing-strategy/SKILL.md`, `workflows/09-release-pr.md`
