---
name: performance-optimization
description: Diagnose and improve fullstack performance across frontend rendering, bundle size, Core Web Vitals, API latency, database queries, caching, concurrency, external calls, background jobs, and deployment. Use when performance, scale, slowness, memory, or cost is a concern.
triggers:
  - performance
  - optimization
  - slow
  - bundle size
  - core web vitals
  - query performance
  - caching
  - latency
---

# Performance Optimization

## Purpose

Improve performance with measurement, correctness, and maintainability rather than premature optimization.

## Use when

- UI is slow, pages load poorly, API latency is high, database queries are expensive, jobs back up, memory grows, or costs increase.
- Adding cache, memoization, lazy loading, virtualization, batching, pagination, streaming, or async work.

## Procedure

1. Define the performance goal and user/business impact.
2. Identify current bottleneck or gather evidence with available profiling, logs, traces, metrics, query plans, or bundle analysis.
3. Choose the smallest fix that addresses the bottleneck.
4. For frontend, evaluate bundle size, render cost, hydration, image/media loading, network waterfalls, and Core Web Vitals.
5. For backend, evaluate query plans, N+1, indexes, serialization, connection pools, concurrency, external calls, and backpressure.
6. For caching, define keys, TTL, invalidation, stale behavior, consistency, observability, and rollback.
7. Verify performance and correctness with tests and before/after evidence.

## Guardrails

- Do not optimize without a bottleneck hypothesis.
- Do not add caches without invalidation and stale-data handling.
- Do not trade away accessibility, security, or correctness for speed.
- Do not hide slow work behind async jobs without user-visible status and failure handling.

## Examples

```text
Input: "The dashboard is slow."
Output: Check data size, query plan, API payload, client rendering, chart bundle, cache opportunities, and define before/after metrics.
```

## Output contract

```markdown
Performance issue: [summary]
Evidence: [metrics/profiles/query plans]
Recommended fix: [change]
Trade-offs: [cost/complexity/consistency]
Verification: [before/after checks]
Rollback: [plan]
```

## References/resources

- `.agent/rules/08-performance.md`
- `.agent/rules/07-observability.md`
- `.agent/workflows/02-implementation.md`
