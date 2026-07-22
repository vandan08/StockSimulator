# TickerXI

**Fantasy cricket, but your XI is a portfolio.** Pick real assets — stocks, ETFs, crypto — split them across role sections, name a Captain, and get scored every week on real market data. No real money, no simulated trading, no prizes of value. Just selection skill.

You are not scored on raw return. You are scored on how much each pick **beats its own benchmark**, normalised for how volatile its asset class is — so a well-chosen bank stock can out-score a lucky memecoin. That single scoring decision is the whole product; the full rationale is in **[PLAN.md](PLAN.md)**.

> **Status:** early M1 (the data spine). The trading calendar, domain types, and the provider interface are in place and tested. Ingest adapters, the database, and scoring come next — see the [roadmap](PLAN.md#22-roadmap-and-milestones).

---

## Two hard constraints

1. **Real market data everywhere — no mock data.** Scoring reads official adjusted closes, cross-checked across two providers; the live view is a separate, disposable plane. Even tests use *recorded real* provider responses, never invented numbers. See [PLAN.md §12](PLAN.md#12-real-data-architecture).
2. **No real money, ever.** No entry fees, no cash/goods prizes, no price-linked payouts. This keeps the product a scoreboard over public information rather than a regulated derivative. See [PLAN.md §15](PLAN.md#15-regulatory-posture).

## Repository layout

```
StockSimulator/
├── PLAN.md                 the full design document — read this first
├── tickerd/                the Go worker: ingest, snapshot, scoring, settlement
│   ├── cmd/tickerd/        entry point
│   └── internal/
│       ├── calendar/       NYSE sessions, holidays, half-days, contest windows  ✅ done + tested
│       ├── market/         core domain types (assets, bars, quotes, actions)    ✅ done
│       └── provider/       the one interface every data source sits behind      ✅ done
├── web/                    Next.js app (M3)
├── db/migrations/          Postgres schema (M1, next)
└── docs/adr/               architecture decision records
```

## The trading calendar

Hardcoding "Monday 09:30 / Friday 16:00" for contest windows is wrong on ~10 days a year — holidays shift the lock, half-days pull the settle back to 13:00. `internal/calendar` computes the real NYSE schedule (fixed and floating holidays, Good Friday via the Gregorian Easter algorithm, the weekend-observation rules, and the July-3 / Thanksgiving-Friday / Christmas-Eve early closes) and derives each contest's `lock` and `settle` from actual sessions.

Correctness is pinned by tests against the **real, published NYSE schedule for 2024–2027** — not synthetic fixtures.

## Develop

Requires Go 1.26+.

```bash
cd tickerd
go test ./...          # run the suite
go run ./cmd/tickerd   # print this week's session + contest window
```

Example output:

```
TickerXI worker — trading calendar check
Now (ET):        2026-07-21 21:37 EDT
Today:           open — full session, 09:30 → 16:00 EDT
This week:       lock Mon 2026-07-20 09:30 → settle Fri 2026-07-24 16:00 EDT
```

## License

MIT (code). Market data is licensed separately from its providers — see [PLAN.md §14](PLAN.md#14-market-data-licensing--read-before-launch).
