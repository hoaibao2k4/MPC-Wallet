# Performance

## Purpose

Keep fullstack changes efficient enough for production without premature optimization.

## Always apply

- Define the user-facing or system-facing performance risk before optimizing.
- Prefer measuring or reasoning from concrete workload assumptions.
- Performance changes must preserve correctness, accessibility, security, and maintainability.

## Do

- For frontend, consider Core Web Vitals, bundle size, render cost, hydration, image/media loading, cache behavior, and interaction latency.
- For backend, consider query plans, indexes, connection pools, N+1 queries, serialization cost, external latency, concurrency, and backpressure.
- For data access, paginate or stream large results and bound expensive filters.
- Use caching only with clear keys, invalidation, TTL, consistency expectations, and observability.
- Use lazy loading, code splitting, memoization, virtualization, batching, or async jobs when they address a real bottleneck.

## Do not

- Add cache, memoization, or async behavior without invalidation, failure handling, and tests.
- Optimize by breaking accessibility, security, correctness, or consistency.
- Load large bundles, data sets, images, or dependencies on first render without a reason.
- Perform expensive work on every request/render when it can be precomputed, paginated, cached, or deferred safely.

## Examples

```text
Good: A dashboard paginates API results, indexes common filters, caches server state with invalidation after mutation, and lazy-loads heavy charts.
Avoid: A dashboard loads every record, renders all rows, and adds memoization after the UI is already blocked by network size.
```
