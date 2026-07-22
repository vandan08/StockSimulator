# ADR-001: A Go worker for ingest and settlement, with a Next.js web app

- **Status:** accepted
- **Date:** 2026-07-21
- **Deciders:** Vandan Sheth

## Context

TickerXI has two workloads with opposite shapes:

1. **Web / API** — read-heavy, request/response, leaderboards and team building.
   Serverless-friendly, and best served by the same TypeScript stack already used
   elsewhere in the portfolio.
2. **Ingest and settlement** — a long-lived process holding WebSocket connections
   to the union of ~175 universe symbols (fan-in, so provider load is O(universe)
   not O(users)), running scheduled snapshot and settlement jobs, and requiring
   exactly-once execution via Postgres advisory locks.

Workload 2 does not fit a serverless request model: it needs a durable process, a
persistent connection pool, and a scheduler. Forcing it into serverless would mean
per-user provider connections (an instant rate-limit ban) or a fragile cron-of-
lambdas with no clean way to hold a lock for the duration of settlement.

## Decision

Split the system: a **Go 1.26 worker (`tickerd`)** owns ingest, snapshotting,
scoring, and settlement; a **Next.js app** owns the web and API surface. They
share Postgres and Redis but never call each other directly.

## Alternatives considered

- **All-TypeScript, worker as a Node process on Railway.** Fewer languages, faster
  to ship, genuinely fine. Rejected because the ingest fan-in and concurrent
  settlement are the technically interesting part of the project, and Go's
  concurrency model and single static binary make that component both better and
  more demonstrable. This is a portfolio project; the worker is the showcase.
- **A managed market-data pipeline (vendor-hosted).** Removes the interesting work
  and adds cost and lock-in. Rejected for the same reason.

## Consequences

- **Positive:** the worker is a single static binary, trivial to deploy on Fly.io;
  Go's goroutines fit the WebSocket fan-in exactly; advisory locks give
  exactly-once settlement with no extra infrastructure.
- **Negative / cost:** two languages, two deploy targets, and a shared database
  contract that both sides must respect. Type definitions are duplicated across the
  Go/TS boundary and must be kept in sync by hand (or codegen later).
- **Follow-ups:** the database schema becomes the integration contract, so it needs
  to be specified before either side depends on it (M1). `internal/scoring` must
  stay a pure package so it can be tested and backtested without the web app.
