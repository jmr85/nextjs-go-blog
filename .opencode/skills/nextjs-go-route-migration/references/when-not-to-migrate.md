# When Not to Migrate to Go

A route-level migration is a trade: one more language, one more toolchain, one more test surface. It pays off for a narrow set of workloads. Use this as a go/no-go gate before writing code.

## Hard stops

Do not migrate if any of these is true:

- The route depends on `runtime: 'edge'`.
- It needs WebSocket upgrades or HTTP trailers.
- It needs ISR, `generateStaticParams`, or `output: 'export'`.
- It is a Server Action or renders React.
- It relies on an auth library that only exposes a JavaScript API and you cannot validate the token separately.
- The deployment platform has no `runtime: 'go'` adapter and no self-hosting path.
- The route is mostly a thin wrapper around another JavaScript package.
- You cannot reproduce the HTTP contract with fixtures.

## Good candidates

- High-throughput webhooks with signature verification.
- CPU-heavy JSON/CSV/metadata processing.
- Streaming proxies and aggregators.
- Routes with simple, stable SQL.
- Health checks, RSS, sitemaps, non-UI responses.
- Endpoints where the Node event loop or memory footprint is the bottleneck.

## Bad candidates

- Routes whose main cost is React rendering.
- Complex Prisma/Drizzle models with many relations.
- Auth flows tightly coupled to Auth.js.
- Routes that change every week and have no contract.
- Small CRUD endpoints with low traffic and no CPU pressure.
- Anything that would require a second deployment just for Go.

## Scoring model

Score each axis 0–2. Migrate when the total is high **and** there are no hard stops.

| Axis | 0 | 1 | 2 |
| --- | --- | --- | --- |
| Volume | low/internal | moderate | high |
| CPU per request | negligible | some | dominant |
| Contract stability | changing | mostly stable | frozen |
| Data layer | complex ORM | moderate SQL | simple SQL |
| Auth | JS-only | JWT/API key possible | simple token |
| JS coupling | heavy | some | none |
| Deployment | no Go adapter | self-host possible | Go adapter ready |
| Team/tooling | no Go experience | some | comfortable |

Interpretation:

- 0–5: keep TypeScript.
- 6–10: prototype one route, measure, then decide.
- 11–16: good candidate.

## Cost model

Estimate:

1. **Route port**: params, query, body, cookies, headers, redirects, streaming.
2. **Data layer**: reimplement queries, transactions, migrations, seeding.
3. **Auth**: JWT/API key validation or proxy header injection.
4. **Tests**: unit, integration, parity, load.
5. **Ops**: Go toolchain in CI, module cache, binary size, OS/arch, standalone, DB persistence.
6. **Maintenance**: two languages, two dependency ecosystems, two debugging stories.

If the data/auth layers dominate, the migration is probably not worth it yet.

## Alternatives

Before migrating:

- Optimize the TypeScript route (streaming, caching, query tuning, avoiding N+1).
- Move CPU-heavy work to a worker or a dedicated service.
- Use a hosted database instead of reimplementing a data layer.
- Keep the route in TypeScript and extract only the hot function.
- Use a versioned URL and migrate behind a proxy/feature flag.

## Prototype rule

If the score is borderline, migrate **one** route behind a new URL:

- `/api/v2/...` in Go, `/api/v1/...` in TypeScript.
- Use `proxy.ts` to route a small percentage of traffic or an internal header.
- Measure latency, CPU, memory, error rate, and developer experience.
- Decide before deleting the TypeScript implementation.

A successful prototype is evidence. A finished rewrite is not.
