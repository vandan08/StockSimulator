# TickerXI — Build Plan

> **One line:** Fantasy cricket, but your XI is a portfolio. Pick five real assets, name a Captain and Vice-Captain, and get scored every week on real market data — no real money, no simulated trading, just selection skill.

**Status:** Specification. No code written yet.
**Document owner:** Vandan Sheth
**Created:** 2026-07-21
**Working name:** TickerXI (alternates: Alphaball, DraftAlpha, BullPen, Portfolio XI)
**License:** MIT (code) — market data is licensed separately, see §14

---

## Table of contents

1. [Why this exists](#1-why-this-exists)
2. [The one-paragraph pitch](#2-the-one-paragraph-pitch)
3. [Goals and non-goals](#3-goals-and-non-goals)
4. [Prior art and why TickerXI is different](#4-prior-art-and-why-tickerxi-is-different)
5. [Core concepts and vocabulary](#5-core-concepts-and-vocabulary)
6. [Game design: the contest loop](#6-game-design-the-contest-loop)
7. [Game design: the credit economy](#7-game-design-the-credit-economy)
8. [The scoring engine](#8-the-scoring-engine)
9. [Bonus and penalty events](#9-bonus-and-penalty-events)
10. [Leagues, badges, and progression](#10-leagues-badges-and-progression)
11. [The asset universe](#11-the-asset-universe)
12. [Real data architecture](#12-real-data-architecture)
13. [Data providers: concrete choices](#13-data-providers-concrete-choices)
14. [Market data licensing — read before launch](#14-market-data-licensing--read-before-launch)
15. [Regulatory posture](#15-regulatory-posture)
16. [System architecture](#16-system-architecture)
17. [Data model](#17-data-model)
18. [The settlement job](#18-the-settlement-job)
19. [API surface](#19-api-surface)
20. [Frontend](#20-frontend)
21. [Testing strategy](#21-testing-strategy)
22. [Roadmap and milestones](#22-roadmap-and-milestones)
23. [Risks and open questions](#23-risks-and-open-questions)
24. [Success metrics](#24-success-metrics)
25. [ADRs to write](#25-adrs-to-write)
26. [Appendix A — A worked contest, end to end](#appendix-a--a-worked-contest-end-to-end)
27. [Appendix B — Glossary](#appendix-b--glossary)

---

## 1. Why this exists

### The problem

Investing education fails because the feedback loop is wrong. A beginner reads about P/E ratios, opens a brokerage account, buys something, and then waits *years* to find out whether they were right — by which point they cannot tell skill from luck, and they have real money on the line while they learn.

Paper-trading simulators tried to fix this and mostly failed. Investopedia's simulator and its clones give you a fake ₹10,00,000 and let you place fake orders. Two problems:

1. **They simulate the wrong thing.** They simulate *execution* — order types, spreads, margin — which is the least interesting and least skill-bearing part of investing for a beginner. Nobody's returns are determined by whether they used a limit order.
2. **There is no game.** No stakes, no deadline, no opponent, no narrative. Users open it twice and abandon it. There is no reason to come back on Tuesday.

Meanwhile, fantasy cricket solved engagement completely. Dream11 has ~200 million users doing genuinely sophisticated analysis — pitch reports, matchup history, form curves, ownership percentages — every single week. Voluntarily. For fun.

The mechanics that make it work are well understood:

- A **constrained selection problem** (credit budget + composition rules) instead of a free-for-all.
- **Amplifiers** (Captain ×2, Vice-Captain ×1.5) that turn one call into the whole contest.
- A **hard deadline** that creates urgency.
- A **short, repeating cycle** so you always get another shot next week.
- **Public ownership percentages** that create meta-game: being right *and different* is what wins.

None of this has been applied properly to investing.

### The insight

Fantasy cricket does not ask you to bat. It asks you to *predict who will bat well*. That is exactly the skill investing actually requires, and it is exactly the skill simulators fail to isolate.

So: strip out execution, strip out money, keep selection. Five picks, one week, real prices.

### Why now

- Retail market participation in India has roughly tripled since 2020; demat accounts are now measured in the hundreds of millions. The audience exists and is young.
- Free-tier market data APIs are genuinely good now — real-time WebSocket streaming for US equities is available on free plans (see §13), which was not true five years ago.
- Fantasy sports habits are fully formed in this exact demographic. The interaction model needs no teaching.
- SEBI's scrutiny of *real-money* fantasy trading platforms (see §15) has left a clean gap for a non-monetary, education-first product.

---

## 2. The one-paragraph pitch

TickerXI is a weekly fantasy league where your team is five real financial assets — stocks, ETFs, and crypto — chosen inside a credit budget with composition rules. You name a Captain (2× points) and a Vice-Captain (1.5×). Teams lock at Monday's market open and settle at Friday's close using official adjusted closing prices. You are not scored on raw return; you are scored on how much your picks **beat their own benchmarks**, normalised for how volatile their asset class is — so a well-chosen bank stock can out-score a lucky memecoin. Weekly rankings, private leagues, badges, and a Friday recap that tells you *why* you won or lost. No entry fees, no prize money, no simulated trading.

---

## 3. Goals and non-goals

### Goals

| # | Goal |
|---|---|
| G1 | Every number a user sees traces back to a real, timestamped, attributable market price. No mock data anywhere in the running product. |
| G2 | Scoring is deterministic, replayable, and auditable — the same inputs always produce the same leaderboard, and we can prove it. |
| G3 | The game rewards *selection skill*, not *risk appetite*. Picking the highest-volatility asset must not be a winning strategy on its own. |
| G4 | A user understands their score without reading documentation. The Friday recap explains it in sentences. |
| G5 | Weekly cycle with enough mid-week signal that users open the app on Wednesday, not just Monday. |
| G6 | Teaches something real: benchmark-relative thinking, diversification, position sizing, the difference between return and risk-adjusted return. |

### Non-goals

| # | Non-goal | Why |
|---|---|---|
| N1 | Real money, entry fees, or cash prizes | Turns the product into a regulated derivative/gambling instrument (§15). Non-negotiable. |
| N2 | Order execution, spreads, margin, shorting | The part simulators over-model and users under-care about. Maybe a "short slot" much later. |
| N3 | Portfolio tracking for real holdings | Different product, different regulatory surface (investment advice). |
| N4 | Buy/sell recommendations, price targets, "AI stock picks" | Investment advice. Hard line. |
| N5 | Tick-level accuracy or sub-second latency | Weekly contests do not need it. Live prices are cosmetic (§12). |
| N6 | Full-market coverage (every listed ticker) | A curated universe is a feature, not a limitation (§11). |

---

## 4. Prior art and why TickerXI is different

| Product | What it is | Why it does not cover this |
|---|---|---|
| Investopedia Simulator | Paper trading, fake cash, order tickets | Simulates execution; no contest loop, no deadline, no opponent. UI largely unchanged in a decade. |
| Wall Street Survivor | Paper trading + courses | Course-first, game-second. Same execution-simulation trap. |
| StockBattle.io | 15-minute fantasy stock/crypto duels, **real prize money** | Closest mechanically, but the short window makes it near-pure variance, and real prizes put it squarely in the regulatory crosshairs. |
| Stock market simulator mobile apps | Leaderboards on paper-trading P&L | Ranked on raw return, so the winner is whoever took the most risk. No skill isolation. |
| Fantasy Premier League | The gold standard for the mechanics | Not finance, but the price-rise/ownership economy is the thing to copy most carefully. |

**The gap:** nobody scores on *benchmark-relative, volatility-normalised* performance. Every existing product ranks on raw return, which means every existing product's leaderboard is a volatility contest. That single scoring decision (§8) is the product.

---

## 5. Core concepts and vocabulary

| Term | Meaning |
|---|---|
| **Asset** | A tradeable instrument in the universe: a stock, an ETF, or a cryptocurrency. |
| **Universe** | The curated set of assets selectable in a given contest. Frozen at contest creation. |
| **Contest** | One weekly cycle: entry window → lock → live → settle → recap. |
| **Entry** | One user's team for one contest: a roster split across three sections, with one MVP per section and one of those MVPs named Captain. |
| **Section** | One of three role buckets — **Anchors**, **Strikers**, **Wildcards** — assigned to each asset by class and volatility tier, frozen per contest. |
| **Formation** | How the roster is split across sections, e.g. `2-3-2` (7 picks) or `4-4-3` (11). Chosen by the user within the contest's allowed set. |
| **MVP** | The highest-multiplier pick within a section (1.5×). Exactly one per section. |
| **Captain** | One of the three MVPs, elevated to 2.5×. The single focal decision of the week. |
| **Credits** | The budget currency: 20 × roster size (140 for a 7-man team). Each asset has a credit cost for that contest. |
| **Multiplier** | Applied to *signed* points, so a bad Captain costs 2.5× too. |
| **Benchmark** | The comparison asset for a given pick — its sector ETF, SPY, or BTC. |
| **Alpha** | Asset return minus its benchmark's return over the contest window. |
| **Class normaliser (σ_c)** | The typical weekly volatility of an asset's class, used to make crypto and ETF points comparable. |
| **Ownership %** | Share of all entries in a contest that picked a given asset. Drives credit cost and the contrarian bonus. |
| **Settlement** | The one-time, authoritative computation of final scores from official closing prices. |
| **Settlement plane / live plane** | Two separate price pipelines (§12). Settlement is authoritative; live is cosmetic. |

---

## 6. Game design: the contest loop

### The weekly clock (all times US Eastern; the equity market is the master clock)

| Phase | When | What happens |
|---|---|---|
| **Recap** | Fri 16:00 → Fri ~17:30 | Settlement runs. Final leaderboard, badges, and the written recap publish. |
| **Entry open** | Fri ~17:30 → Mon 09:29 | Next contest's universe and credit costs publish. Users build and edit teams freely. |
| **Lock** | Mon 09:30 | Entries freeze server-side. Opening prices captured. Ownership % goes public. |
| **Live** | Mon 09:30 → Fri 16:00 | Indicative leaderboard updates from the live price plane. Mid-week events fire. |
| **Settle** | Fri 16:00 | Official closes captured. Loop repeats. |

**Why lock at Monday's open and not Friday's close:** users get the whole weekend to research, which is when they actually have time, and it lets the weekend's news flow into their decision. Ownership percentages stay hidden until lock so nobody can copy the consensus at the last minute.

**Crypto and the weekend.** Crypto trades 24/7; equities do not. Crypto is priced at exactly the same two timestamps as everything else (Mon 09:30 and Fri 16:00), so its return window includes overnight and intra-week movement that equities do not have. This is *not* corrected for by clipping the window — it is corrected for by the volatility normaliser, which is computed over the same calendar window and therefore already reflects crypto's 24/7 variance. See §8.

**Market holidays are not optional to handle.** Hardcoding "Monday 09:30 / Friday 16:00" breaks on:
- Good Friday, Memorial Day, Juneteenth, Independence Day, Labor Day, Thanksgiving, Christmas (market closed)
- Half-days: July 3, the Friday after Thanksgiving, Christmas Eve — close at 13:00
- Any Monday holiday, which shifts lock to Tuesday's open

A `trading_calendar` table with NYSE sessions is a **milestone-1 requirement**, not a polish item. Contest windows are derived from it: lock = first session open of the contest week, settle = last session close of the contest week.

### Sections

The roster is split into three sections, borrowed directly from how a cricket XI is built out of specialist roles. The sections are **not** asset classes — a split by class (crypto / stocks / ETFs) gives you three buckets that differ only in ticker type. A split by *role* gives each bucket a distinct strategic question.

| Section | Cricket analogue | Contents | Scoring character |
|---|---|---|---|
| **Anchors** | Batsmen — build the innings | Broad ETFs, mega-caps, low-vol blue chips | Small σ_c divisor → modest, reliable points. Consistency bonuses concentrate here. |
| **Strikers** | Bowlers — take wickets | High-beta stocks, sector ETFs, large crypto | Wide α swings. Earnings and 52-week events concentrate here. |
| **Wildcards** | All-rounders | Mid/small caps, thematic ETFs, alt crypto | Highest ceiling *and* floor. Contrarian bonus is **doubled** in this section. |

**Section assignment is computed, not curated.** Each asset's section is derived from its class and its trailing-volatility tercile within that class, then published with the credit costs and **frozen for the contest**. Same treatment as cost: deterministic, auditable, and not open to argument about why a given name is a Striker.

### Formation

The roster split is a **contest parameter**, not a constant. A contest publishes an allowed formation set and the user picks one:

| | Anchors | Strikers | Wildcards | Roster | Budget |
|---|---|---|---|---|---|
| Defensive | 3 | 2 | 2 | 7 | 140 |
| **Balanced (launch default)** | **2** | **3** | **2** | **7** | **140** |
| Aggressive | 1 | 3 | 3 | 7 | 140 |
| *Target, post-universe-expansion* | *4* | *4* | *3* | *11* | *220* |

Budget is always **20 × roster size**, so the constraint binds identically at every roster size and the cost scale (8–30) never has to be re-derived.

Formation choice is a full strategic layer in itself — trading an Anchor slot for a Wildcard slot is a real risk decision, it is instantly legible to anyone who has played fantasy football, and "going 1-3-3 this week" is a naturally shareable statement. It costs almost nothing to build once sections exist.

**Launch at 7, not 11.** Roster size is a config parameter precisely so this can be decided with data rather than taste — see §11 and Q3 for why 11 needs a much larger universe first.

### Team composition rules

An entry is valid only if **all** of the following hold:

| Rule | Value | Purpose |
|---|---|---|
| Roster exactly fills the chosen formation | — | e.g. exactly 2 Anchors, 3 Strikers, 2 Wildcards |
| Exactly 1 MVP per section | 1.5× | Three sectional decisions |
| Exactly 1 Captain, chosen from the 3 MVPs | 2.5× | The single focal decision |
| Total credit cost ≤ 20 × roster size | — | The core constraint |
| Max 2 crypto assets | — | Stops the whole game becoming a crypto vol contest |
| Min 1 ETF | — | Guarantees a low-variance anchor; teaches diversification implicitly |
| Max 2 assets from the same GICS sector | — | The "max 7 from one team" rule; stops all-semiconductor teams |
| No duplicates | — | Obvious |

All rules are enforced **server-side at submission and re-validated at lock**. The client validates too, for UX, but the client is never trusted.

### Why one Captain on top of three MVPs

Three co-equal 2× MVPs is a coherent design and is simpler to explain. It is rejected for one reason: it has **no focal decision**. In fantasy cricket, "who's your captain?" *is* the entire social conversation — it is one question, with one answer, that every player can argue about. Three co-equal MVPs give you three quieter questions and no argument.

Elevating one MVP to Captain keeps the sectional strategy *and* restores the single decision the group chat is organised around. The cost is one extra rule to teach. Worth it.

Multiplier weight at the launch formation: 4 regular (1.0) + 2 MVPs (1.5) + 1 Captain (2.5) = 9.5 units, so the Captain carries ~26% of the team's scoring weight. At an 11-man roster that falls to ~19%, which is the point at which the Captain multiplier should rise to 3.0× to keep the decision meaningful. Tune in M2.

### Transfers

No transfers within a locked contest. Each contest is a clean slate. This is deliberately unlike FPL: weekly reset means a bad week never compounds into a dead season, and a new user joining in week 30 is not permanently behind. Season-long standings are the sum of weekly ranks, so late joiners can still climb.

**Open question (§23):** an FPL-style "keep your team, 2 free transfers per week" mode as a separate season-long league type. More strategic depth, more retention, but much higher new-user friction.

---

## 7. Game design: the credit economy

Every asset gets a credit cost for every contest, published when the entry window opens and **immutable once published**.

```
cost_i = clamp( base(class_i) + 6 × popularity_i + 3 × vol_z_i , 8, 30 )
```

rounded to the nearest 0.5, where:

| Term | Definition |
|---|---|
| `base(class)` | Large-cap stock 18, mid-cap stock 15, sector ETF 12, broad ETF 10, large crypto 20, alt crypto 16 |
| `popularity_i` | Ownership % of asset *i* in the previous contest, divided by the max ownership % that contest. Range 0–1. |
| `vol_z_i` | Z-score of asset *i*'s trailing 90-day volatility **within its class**, clipped to [−2, +2] |

**Cold start (contest 1):** no ownership data exists, so `popularity_i = 0` for all assets and cost is driven purely by class base and volatility z-score.

**Budget scales with roster size: `budget = 20 × roster`.** This matters more than it looks. Holding the budget at 100 while growing the roster to 11 would put the average affordable pick at 9 credits — below the cost floor — so the budget would stop binding entirely and the credit economy, which is the game's main self-balancing mechanic, would quietly die. Scaling the budget keeps the 8–30 cost scale intact and keeps the barbell trade-off (§ below) identical at every roster size.

Note also that `vol_z` is computed **within class**, not within section, even though sections are themselves derived from volatility tiers. Computing it within section would collapse the variance spread inside each bucket and flatten exactly the trade-off the cost model exists to create.

### Why cost buys something — the design note that matters most

There is a trap here, and it is worth writing down because it kills naive versions of this game.

If credit cost is driven only by *popularity*, then cost buys you literally nothing — popular assets have no scoring advantage, so the optimal strategy is "always draft the five cheapest assets" and the credit budget becomes decoration.

The fix is that cost tracks **volatility within class**, and volatility genuinely buys something: a **wider alpha distribution**. The scoring normaliser (§8) divides by a *class-level* σ, not a per-asset σ. That is the crucial detail. Within the large-cap stock class, TSLA and KO are divided by the same number — so TSLA, being three times as volatile, has three times the point ceiling *and* three times the point floor.

In a large field, mid-table is worthless. To finish top 1% you need variance. So the real decision is:

- **Cheap, low-vol team:** reliably finishes 40th–60th percentile. Great for season-long consistency scoring, useless for winning a weekly contest.
- **Expensive, high-vol team:** finishes 1st or 4,000th. Necessary to win a week.
- **Barbell:** two premium high-variance picks funded by three cheap anchors. This is the interesting strategy and it should be the one good players converge on.

The popularity term then acts as a **tax on consensus**. When everyone captains NVDA, NVDA gets expensive next week, which prices some people out, which lowers ownership, which lowers the price. That feedback loop is what makes the game replayable rather than solvable, and it is copied directly from FPL's price-change mechanic.

**This is a hypothesis, not a fact.** §22 M2 exists specifically to falsify it against 12 weeks of real historical data before any UI gets built.

---

## 8. The scoring engine

### Why raw return is the wrong metric

Every competitor ranks on portfolio % return. That produces three failures:

1. **Volatility wins, not skill.** Crypto's weekly σ is ~3–4× a large-cap stock's. Rank on raw return and the leaderboard is sorted by "who held the most crypto," every week, forever.
2. **Beta wins in bull weeks.** If SPY is +3%, everyone holding anything is green. Ranking becomes "who picked the highest-beta names," which is a single decision made once, not a weekly skill.
3. **Nothing is learned.** "My portfolio went up 4%" teaches you nothing if the market went up 5%. You lost.

### The formula

For each asset *i* in a contest:

```
r_i   = (P₁_i / P₀_i) − 1                      total return, split- and dividend-adjusted
b_i   = (Pb₁_i / Pb₀_i) − 1                    same window, asset i's benchmark
α_i   = r_i − b_i                              alpha
BP_i  = 100 × α_i / σ_c(i)                     base points
TP_i  = clamp( BP_i + E_i , −250, +250 )       plus events (§9), clamped
```

And for an entry:

```
Score = Σ over the roster of ( m_p × TP_i )     where m = 2.5 captain, 1.5 section MVP, 1.0 otherwise
```

Multipliers apply to *signed* totals, so a Captain who posts negative alpha costs 2.5× as much as a regular pick. The amplifier cuts both ways — that is the entire tension of the mechanic.

### The three components explained

**1. `α` — benchmark-relative return.** Every asset is mapped to a benchmark in the `assets` table:

| Asset class | Benchmark | Rationale |
|---|---|---|
| US large-cap stock | Its GICS sector ETF (XLK, XLF, XLE, XLV, …) | Rewards *stock picking*, not sector timing. Beating XLK when you own NVDA is a real call. |
| US mid/small-cap stock | IWM | Size factor differs enough that SPY is the wrong yardstick. |
| Sector ETF | SPY | A sector bet is a bet against the broad market. |
| Broad-market ETF | SPY | Scores ≈ 0 by construction. Intentional — see below. |
| Large crypto (BTC, ETH) | Cap-weighted crypto index | The only fair comparison for a market-moving asset. |
| Alt crypto | BTC | How the crypto market actually thinks: alts are measured against BTC. |

Note the deliberate consequence: **a broad-market ETF scores approximately zero**. VOO benchmarked against SPY produces α ≈ 0. That is correct, not a bug — the mandatory ETF slot is a *cheap, zero-variance anchor* that frees credits for your high-conviction picks. A player who fills it with a sector ETF instead is taking a real position and accepting real variance for it. That is a genuine decision.

**2. `σ_c` — the class normaliser.** This is what makes crypto and equities comparable.

`σ_c(i)` is the **median trailing-52-week weekly return standard deviation across all active assets in class c**, computed once when the contest is created and stored immutably in `class_vol_snapshots`.

Illustrative magnitudes:

| Class | Typical σ_c (weekly) |
|---|---|
| US large-cap stock | ~0.025 |
| US mid/small-cap stock | ~0.038 |
| Sector ETF | ~0.020 |
| Broad ETF | ~0.017 |
| Large crypto | ~0.070 |
| Alt crypto | ~0.110 |

Worked comparison:

- A bank stock beats XLF by **3%** → `100 × 0.03 / 0.025` = **120 points**
- An alt beats BTC by **10%** → `100 × 0.10 / 0.110` = **91 points**

The bank stock wins. A 3% sector-relative move in a large-cap is a *harder call* than a 10% move in an alt, and the scoring now says so. That single line is the entire fairness argument of the product.

**Critically: `σ_c` is class-level, never per-asset.** Dividing by each asset's own volatility would neutralise the risk/reward trade-off entirely and would amplify noise in low-volatility names. See §7.

**3. The clamp.** Per-asset totals are clamped to ±250 before multipliers. Without it, one asset going +400% in a week (which does happen in alt crypto) decides the entire contest and every other decision the user made becomes irrelevant. The clamp bounds variance without eliminating it. A captained asset can still swing ±500.

### Total return, not price return — the #1 correctness trap

**Use adjusted closes.** If you use raw closing prices:

- A 10:1 stock split shows as a **−90% return**. Every user holding it is wiped out by a non-event.
- An ex-dividend date shows as a price drop, so you systematically penalise dividend payers — the exact opposite of the truth.

The settlement pipeline stores `close` and `adj_close` separately, and **scoring reads `adj_close` only**. When a corporate action is applied retroactively by the provider (which happens, sometimes a day late), the settlement re-validation step (§18) detects the changed historical series and flags the contest rather than silently rescoring it.

There is a matching trap for crypto: **exchange-specific pricing**. BTC/USD on one venue differs from another, and a thin alt can differ by a full percent. Every crypto asset has a designated `primary_venue` in the `assets` table, and settlement uses that venue's price only, consistently, for both `P₀` and `P₁`.

### Deterministic and replayable

Scoring is a **pure function of stored snapshots**. It never calls a provider. The sequence is:

1. Capture prices → write immutable rows to `price_snapshots`
2. Compute `input_hash` = hash of (all snapshot rows + universe + credit costs + all locked entries)
3. Run scoring as pure computation over that frozen input
4. Store `input_hash` on the `scoring_run`

Re-running scoring with the same `input_hash` must produce a byte-identical leaderboard. If a leaderboard ever needs correcting, a **new** scoring run is created with a new hash and the reason recorded — the old one is never mutated. Users see "Leaderboard v2 — revised because Bloomberg restated ABC's close." Trust survives a mistake; it does not survive a silent change.

---

## 9. Bonus and penalty events

Base points are continuous and mathematical. Events are discrete and narrative — they are the "wickets and catches" of the game, and they are what the Friday recap is written from. Events are added to `BP_i` before the clamp and before the Captain/VC multiplier, so captaining a stock through an earnings beat is genuinely explosive.

| Event | Points | Data source |
|---|---|---|
| Earnings beat during window | +25 × min(surprise% / 10, 1) | Earnings calendar + actual/estimate EPS |
| Earnings miss during window | −25 × min(\|surprise%\| / 10, 1) | Same |
| Closed at a new 52-week high | +15 | Daily bars |
| Closed at a new 52-week low | −15 | Daily bars |
| Analyst upgrade / downgrade during window | ±10 | Recommendation trends |
| **Contrarian**: ownership < threshold **and** α > 0 | +30, **doubled to +60 in the Wildcard section** | Internal (ownership) |
| **Consensus trap**: ownership > 40% **and** α < 0 | −15 | Internal |
| **Consistency**: positive daily α on 4 of 5 sessions | +20 | Daily bars |
| **Drawdown**: peak-to-trough intra-window fall > 15% | −20 | Daily bars |
| Volume spike: ≥ 3× 30-day average on any session | +10 | Daily bars |

The contrarian bonus is the most important one. It is what makes the game a *meta-game*: being right is worth points, being right when nobody else was is worth more. It directly discourages everyone from converging on the same handful of mega-caps, which is the failure mode that kills these products. Doubling it inside the Wildcard section gives that section a reason to exist beyond "riskier tickers" — Wildcards are where differentiation is explicitly paid for.

**The contrarian threshold must scale with roster size.** It is not a constant 5%. Average ownership per asset is mechanically `roster / |universe|`, so a fixed threshold silently changes meaning every time the formation changes:

| Roster | Universe | Mean ownership | Threshold (0.6 × mean) |
|---|---|---|---|
| 7 | 175 | 4.0% | 2.4% |
| 11 | 175 | 6.3% | 3.8% |
| 11 | 400 | 2.8% | 1.7% |

Threshold is therefore defined as a **fraction of mean ownership**, computed per contest and published with the rules. At an 11-man roster on the launch universe, a fixed 5% threshold would fire on roughly half the field and the bonus would stop meaning anything. This is the same arithmetic that drives the universe-scaling requirement in §11.

Every event fired is stored as a row with its inputs, so the recap can render literal sentences: *"NVDA beat earnings by 8% (+20), closed at a 52-week high (+15), and only 3% of teams owned it (+30). You captained it. That's 250 points from one pick."*

---

## 10. Leagues, badges, and progression

### League types

| Type | Description |
|---|---|
| **Global** | Everyone, every week, automatic. Solves the cold-start problem — you always have opponents. |
| **Private** | Invite code. 2–100 members. This is the actual growth mechanic; fantasy games spread through friend groups, not ads. |
| **Head-to-head** | One-week duel against one person. Highest score wins. Shareable challenge links. |
| **Season** | Rolling 13-week block. Ranked by sum of weekly percentile ranks, so consistency beats one lucky week — a deliberately different skill from the weekly game. |

### Badges

Badges are the only reward. They must be *earned through a specific identifiable act*, not participation.

| Badge | Condition |
|---|---|
| 🎯 Sniper | Captained the single highest-scoring asset of the week |
| 🕵️ Contrarian | Won a weekly contest with average team ownership < 10% |
| 💎 Diamond Hands | Held a position that drew down > 15% mid-week and still finished with positive α |
| 📈 Sector Specialist | Positive α on 4 consecutive weeks from the same GICS sector |
| ⚖️ Balanced | Top-10% finish with all five picks in positive α |
| 🔥 Streak | Beat the global median 5 weeks running |
| 🧊 Ice Cold | Finished bottom 5% — earned, displayable, self-deprecating. Ship it. |
| 🌍 Globetrotter | Held a stock, an ETF, and crypto that all posted positive α in one week |

### The Friday recap

The single highest-leverage retention feature. A generated page, pushed as a notification, containing:

- Final rank + score, and rank delta vs last week
- Per-pick breakdown: α, benchmark, points, events fired — in sentences, not a table alone
- **"Your best call"** and **"Your worst call"** named explicitly
- **"What if"** — score if you had captained your best pick instead
- The week's most-owned and least-owned assets, and how each did
- One concrete lesson tied to your actual picks ("your three tech picks moved together — that's correlation, not diversification")

Recaps are *the product's teaching surface*. This is where the education non-goal about not giving advice is respected: it explains what happened, it never says what to buy.

---

## 11. The asset universe

**A curated universe of ~175 assets, not the whole market.** This is a design decision, not a limitation.

| Segment | Count | Selection rule |
|---|---|---|
| US large-cap stocks | ~100 | S&P 100 constituents |
| US mid-cap stocks | ~20 | High-recognition names outside the S&P 100 |
| Sector / thematic ETFs | ~20 | The 11 GICS sector SPDRs + SOXX, ARKK, GLD, TLT, etc. |
| Broad-market ETFs | ~10 | SPY, VOO, QQQ, IWM, VTI, EFA, EEM, … |
| Crypto | ~25 | Top 25 by market cap, minimum 90 days of history |

Why curate:

1. **Rate limits are real.** Finnhub's free WebSocket tier caps at 50 concurrent symbols. Even paid tiers make 8,000 symbols expensive. 175 is affordable at every tier (§13).
2. **Game balance.** Microcaps and low-float names can move 300% on a press release. That is not skill, and the clamp alone does not fully contain it.
3. **Integrity.** A thin ticker is manipulable by a coordinated group of users. A liquid mega-cap is not.
4. **Fewer edge cases.** No delistings mid-contest, no trading halts, no ticker changes, no bankruptcy filings to special-case in week one.
5. **It reads as a feature.** "This week's pool" is exactly the fantasy-cricket mental model of a squad list for a fixture.

### Universe size is coupled to roster size

Non-obvious, and it constrains the roadmap: **you cannot grow the roster without growing the universe.**

Mean ownership per asset is `roster / |universe|`. Differentiation between two random teams — the thing a leaderboard is actually measuring — falls as that ratio rises, because teams increasingly overlap. Going from a 7-man roster to an 11-man roster on a fixed 175-asset universe raises mean ownership from 4.0% to 6.3%, which:

- compresses the spread of team scores (more picks ⇒ each team converges toward the universe mean ⇒ toward an index fund, and index funds have α ≈ 0 *by construction*)
- pushes the ownership Gini out of its healthy 0.35–0.55 band (§24)
- makes the contrarian bonus fire on a large fraction of the field, so it stops signalling anything

To preserve the differentiation of a 7-man roster on 175 assets, an 11-man roster needs roughly **350–400 assets**. That is a real cost, not just a bigger seed list:

| | 7-man roster | 11-man roster |
|---|---|---|
| Universe | ~175 | ~400 |
| Finnhub free WS (50-symbol cap) | Already exceeded — paid tier or REST polling for the live plane | Exceeded by 8× |
| Settlement calls per contest (2 legs × 2 providers) | ~700 | ~1,600 |
| Twelve Data free tier (~800/day) | Fits | **Does not fit** — needs a paid tier |
| Sector/benchmark mappings to curate | 175 | 400 |

So the roster expansion to 11 is gated on a paid data tier, and that dependency belongs in the roadmap rather than being discovered later. Launch at 7 on ~175 assets; revisit 11 at M6 when settlement is already on a paid provider (§22).

The multiplier structure partially offsets score compression — three MVPs plus a Captain concentrate ~42% of scoring weight into 3 of 11 picks — but it does not eliminate it. M2 measures the residual.

### Freezing

The universe is **frozen per contest**. Adding an asset mid-week would change credit costs and invalidate published ownership percentages. New assets enter at the next contest boundary.

**Rotation policy:** review quarterly. An asset is removed if it delists, falls out of the top 40 crypto by market cap for 60 consecutive days, or has median daily volume below a liquidity floor. Removals take effect at a contest boundary and are announced in the prior week's recap.

---

## 12. Real data architecture

This is the section the whole project lives or dies on. The requirement is **real market data everywhere, no mock data**. Meeting that requirement honestly is harder than it sounds, and the naive version — "call the API and show the number" — produces a product whose leaderboard silently changes overnight and whose users leave.

### The two-plane rule

There are **two completely separate price pipelines**, and they must never be confused.

| | **Settlement plane** | **Live plane** |
|---|---|---|
| Purpose | Official scoring | The mid-week leaderboard, charts, tickers |
| Source | Official EOD adjusted closes, cross-checked across two providers | Streaming quotes / trades |
| Latency | Minutes after close — irrelevant | Seconds |
| Storage | Immutable rows, `price_snapshots` | Redis, TTL'd, disposable |
| Corrections | New scoring run, versioned, announced | Overwritten silently, nobody cares |
| Used for scoring? | **Yes, exclusively** | **Never** |
| Labelled in UI | "Official close" | "Indicative — not final" |

**Why this separation is non-negotiable.** Free and even paid feeds emit bad prints. A single erroneous tick that reorders the standings, even for 30 seconds, is unrecoverable damage to a competition's credibility. And providers *restate*: a split gets applied a day late, an adjusted close gets revised. If the leaderboard is computed live off ticks, it will change while users sleep, with no explanation. Separating the planes means the live view can be wrong and cheap, while the official result is slow, cross-checked, and permanent.

Every live-plane number in the UI carries a visible "indicative" marker and a last-updated timestamp. This is not legal boilerplate — it manages the expectation that makes the two-plane design acceptable to users.

### Fan-in, never fan-out

The failure mode that kills free-tier projects: each connected user's browser opening its own provider connection, or the API server calling the provider once per page load. At 200 users that is thousands of calls a minute and an instant ban.

Correct topology:

```
                 ┌──────────────────────────────┐
Provider WS ────►│                              │
Provider WS ────►│   ingest service (Go, 1×)    │──► Redis  (latest tick, hot)
Provider REST ──►│   subscribes to the union    │──► Postgres (daily bars, snapshots)
                 │   of universe symbols (~175) │
                 └──────────────────────────────┘
                                │
                          ┌─────▼─────┐
                          │  API/SSE  │──► N browsers (one stream from *us*)
                          └───────────┘
```

- **Exactly one** process holds provider connections. It is a singleton — enforced with a Postgres advisory lock so a rolling deploy cannot briefly run two and double the subscription count.
- It subscribes once to the union of universe symbols, regardless of how many users are online. Provider load is **O(universe)**, not O(users).
- Browsers connect to *our* SSE endpoint. Scaling to 10,000 users costs us bandwidth, not provider quota.
- Redis holds last-tick per symbol. The API never calls a provider on a request path — ever.

### Ingestion responsibilities

| Job | Cadence | Notes |
|---|---|---|
| Live quote stream | Continuous during market hours | WS for equities; venue WS for crypto (24/7) |
| Daily bars backfill | Nightly, after close | OHLCV + `adj_close`, 2y history per asset. Feeds σ, 52-week highs, vol z-scores |
| Contest open snapshot | At lock, T₀ | Cross-checked, written to `price_snapshots` |
| Contest close snapshot | At settle, T₁ | Cross-checked, written to `price_snapshots` |
| Corporate actions | Daily | Splits, dividends; triggers re-validation of stored history |
| Earnings calendar | Daily | Drives the earnings-beat event |
| Analyst recommendations | Weekly | Drives the upgrade/downgrade event |
| Crypto market caps | Daily | Drives class assignment and the crypto index benchmark |

### Cross-checking, concretely

At T₀ and T₁, for every asset in the universe:

1. Fetch the price from **provider A** (primary) and **provider B** (secondary).
2. If `|a − b| / a ≤ 25 bps` → accept A's value, store both, mark `agreement=true`.
3. If they disagree by more than 25 bps → store both, mark the asset `disputed`, and **hold settlement for the entire contest**. Page a human. Do not guess.
4. If provider B is unavailable → accept A, mark `unverified`, log it, proceed. One-provider settlement is acceptable; wrong settlement is not.

25 bps is tight enough to catch real errors (bad prints, stale ticks, unapplied splits) and loose enough to tolerate legitimate venue and rounding differences. Tune against real data in M1.

### Failure modes and their handling

| Failure | Handling |
|---|---|
| Provider down at settle time | Retry with exponential backoff for 30 min, then fall back to secondary, then hold settlement and notify users. **Never** substitute an estimated price. |
| Missing bar for one asset | Hold that asset's score, settle the rest, publish a partial leaderboard marked provisional. |
| WS disconnect mid-week | Auto-reconnect with backoff; on reconnect, REST-poll to fill the gap. Live plane only, so no correctness impact. |
| Rate limit hit | Token-bucket limiter *in front of* the provider client, sized below the documented ceiling. Never rely on retry-after alone. |
| Bad tick (e.g. price 100× off) | Live-plane sanity filter: reject any tick more than 20% from the last accepted price unless confirmed by a second tick. |
| Split applied late by provider | Nightly re-validation compares stored `adj_close` history against a fresh fetch; any change to a settled window raises an alert and a versioned re-score. |

### The one place "not real data" is allowed

Tests must not hit the network — they would be slow, flaky, and non-deterministic. But test data must still be **real, recorded** market data, never invented numbers.

The rule: **captured fixtures, not fabricated ones.** A `scripts/record-fixtures` command hits the live providers once and writes the raw responses to `testdata/fixtures/` with provider, URL, and capture timestamp. Tests replay those files. So the numbers in the test suite are genuine historical prices — just frozen. Any fixture that cannot be traced to a recorded real response does not go in the repo.

---

## 13. Data providers: concrete choices

Verified July 2026. **Terms and free-tier limits change frequently — re-check every provider's current pricing and ToS before committing, and again before public launch.**

### Recommendation

| Layer | Provider | Why |
|---|---|---|
| **Equity/ETF live (dev)** | **Finnhub** free tier — 60 calls/min, WebSocket trades capped at **50 symbols** | Genuinely free real-time US equity WS, which most competitors charge for. The 50-symbol cap is the binding constraint and is why the universe is curated. |
| **Equity/ETF cross-check** | **Twelve Data** free tier — ~800 requests/day | 800/day is ample for a twice-weekly, 175-symbol settlement snapshot. Independent of Finnhub, which is the whole point of a cross-check. |
| **Equity/ETF production settlement** | **Polygon.io** or **EODHD** (both paid; Polygon has no free tier) | When settlement correctness starts mattering, pay for it. Proper corporate-action-adjusted history is what you are buying. |
| **Crypto live** | **Binance** and/or **Coinbase** public WebSocket — free, keyless, real-time | Exchange-native, so it *is* the primary source rather than an aggregation of one. Matches the `primary_venue` rule in §8. |
| **Crypto reference / market cap** | **CoinGecko** | Broadest coverage for metadata and market-cap ranking. **See warning below.** |
| **Fundamentals, earnings calendar, recommendations** | **Finnhub** | Covered on the free tier; drives the §9 events. |

### Warnings — each of these will bite

- **CoinGecko's free Demo tier does not permit commercial use** and requires attribution; public rate limits are as low as 5–15 calls/min. Commercial rights start at the paid Basic tier (~$29/mo). Use CoinGecko for daily metadata only, keep it off the hot path, and budget for the paid tier before any public launch.
- **Do not scrape unofficial Yahoo Finance endpoints.** It is the default suggestion in every tutorial. It violates their ToS, has no availability guarantee, and breaks without notice. It is disqualifying for anything with users.
- **Finnhub's free-tier commercial terms are not clearly documented publicly.** Read the current ToS directly before any commercial use; assume you need a paid tier for a public product.
- **Free-tier availability is not an SLA.** Neither the settlement job nor the credibility of the leaderboard should depend on a free tier once real users exist.

### Provider abstraction

Every provider sits behind one interface, so swapping providers is a config change and not a rewrite:

```go
type MarketDataProvider interface {
    Name() string
    Quote(ctx context.Context, sym Symbol) (Quote, error)
    DailyBars(ctx context.Context, sym Symbol, from, to time.Time) ([]Bar, error)
    CorporateActions(ctx context.Context, sym Symbol, from, to time.Time) ([]Action, error)
    StreamTrades(ctx context.Context, syms []Symbol, out chan<- Trade) error
    Capabilities() Capabilities  // which of the above this provider actually supports
}
```

Every stored price row carries `source` and `fetched_at`. Provenance is never lost — when two providers disagree six months from now, you need to know exactly which one produced the number in the database.

---

## 14. Market data licensing — read before launch

Non-obvious and genuinely capable of blocking a launch, so it is called out separately.

**Redistributing exchange data to end users is a licensed activity.** Consuming data yourself under a non-professional attestation is one thing; *displaying it to your users* is redistribution, and that is what TickerXI does by definition.

What the research surfaced:

- Exchanges generally require a licence for intraday data — **including 15-minute delayed data**, though delayed data is materially cheaper.
- Delayed-display licensing is often structured as a flat fee (one commonly cited example: a UTP intraday base fee around $250/month plus an annual administrative fee) with **no per-user charges and no professional/non-professional classification** to administer. That flat-fee structure is far friendlier to a consumer app than per-user real-time licensing.
- Exchange agreements can take **months** to execute. Start 3–6 months before you need them.
- Some vendors sublicense display rights, which is usually the fastest path for a small product — the vendor holds the exchange relationship and you inherit display rights through their terms.

**Practical staging for this project:**

| Stage | Posture |
|---|---|
| M0–M3, solo dev / private testing | Free tiers, no public users. Personal non-professional use. Fine. |
| M4–M5, private beta with invited users | Vendor terms permitting redistribution, or delayed data with a visible delay notice. Read every ToS. |
| Public launch | Either (a) delayed data + visible disclosure — cheapest and probably sufficient for a *weekly* game, or (b) a vendor who sublicenses real-time display rights. |

**Design consequence:** TickerXI is a weekly contest settled on official closes. Its scoring **does not need real-time data at all** — closes are freely and cheaply available. Real-time only powers the cosmetic live leaderboard. So if licensing becomes a wall, the fallback is *degrade the live plane to 15-minute delayed*, label it, and lose nothing that matters. The two-plane architecture (§12) is what makes that fallback a config change instead of a rewrite. That is the strongest practical argument for the whole design.

---

## 15. Regulatory posture

Not legal advice. This is a portfolio project; before it takes a single rupee or dollar from a user, get an actual lawyer.

**The core risk.** Fantasy trading platforms sit in a genuinely contested space. The argument regulators make is that a contract whose value derives from real security prices is a **derivative**, and offering derivatives outside a recognised exchange is unlawful. SEBI has scrutinised real-money fantasy trading platforms in India on exactly this reasoning, and the same analysis surfaces in commentary on the sector generally. In the US the equivalent exposure is CFTC event-contract rules plus state-level gambling law.

**What makes the risk small here.** Three elements, all structural:

1. **No consideration.** No entry fee, no subscription to enter, no purchasable advantage. Users pay nothing to compete.
2. **No prize of value.** Badges, XP, ranks. No cash, no vouchers, no crypto, no goods.
3. **No contract on price.** Users are not taking positions against the house or each other. Nobody's payout is a function of a security's price, because there is no payout.

With all three held, the product is a scoreboard over public information — closer to a quiz than a derivative.

**The bright lines. Crossing any of these changes the legal character of the product:**

- ❌ Entry fees, even nominal
- ❌ Cash, voucher, crypto, or goods prizes
- ❌ Paying for extra entries, better assets, or a scoring advantage
- ❌ Any per-user payout that varies with a security's price
- ❌ Buy/sell recommendations or price targets (investment advice, separate regime)

Monetisation, if it ever happens, must be **orthogonal to the contest**: cosmetics, analytics/history for the user's own past entries, private-league admin tools. Never anything that makes paying users more likely to win.

**Also required at launch:** clear disclaimers that this is a game and not investment advice, that past performance means nothing, and that no real trading occurs; plus age-gating at 18+ and a privacy policy. Standard, but they need to exist on day one, not day ninety.

---

## 16. System architecture

### Stack

| Layer | Choice | Rationale |
|---|---|---|
| Web app + API | **Next.js 15 (App Router), TypeScript** | Server components suit a read-heavy leaderboard app. Matches the existing quoinly stack. |
| UI | Tailwind + shadcn/ui + Recharts | Fast, consistent, already familiar. |
| **Ingest + scoring worker** | **Go 1.26** | Long-lived WebSocket fan-in and scheduled settlement do not belong in a serverless request model. Go's concurrency is the right tool, and it matches the Vigil stack. |
| Database | Postgres 16 (Supabase or Neon) | Relational, transactional settlement, `jsonb` where useful. |
| Cache / live plane | Redis (Upstash) | Last-tick storage, rate-limiter buckets, SSE fan-out coordination. |
| Auth | Supabase Auth or Clerk | Email + Google. Not worth building. |
| Jobs | Go worker's internal scheduler + Postgres advisory locks | No extra infra; locks give exactly-once settlement. |
| Hosting | Vercel (web) + Fly.io or Railway (Go worker) | The worker needs a long-lived process; Vercel cannot give it one. |
| Observability | Structured logs + Sentry + a `/health` endpoint per service | Settlement failures must page, not pass silently. |

**Alternative considered:** all-TypeScript, with the worker as a Node process on Railway. Fewer languages, faster to ship, and honestly fine. Go is chosen because the ingestion service is the technically interesting part of the project and Go makes it both better and more demonstrable. Recorded as ADR-001.

### Service topology

```
┌─────────────────────────────────────────────────────────────┐
│                        Browser                              │
│   team builder · live leaderboard · recap · leagues         │
└────────────┬──────────────────────────────┬─────────────────┘
             │ HTTPS                        │ SSE (live prices)
┌────────────▼──────────────────────────────▼─────────────────┐
│                 Next.js  (Vercel)                           │
│   RSC pages · REST/tRPC · auth · entry validation           │
└────────┬──────────────────────────────┬─────────────────────┘
         │                              │
    ┌────▼─────┐                   ┌────▼────┐
    │ Postgres │◄──────────────────┤  Redis  │
    └────▲─────┘                   └────▲────┘
         │                              │
┌────────┴──────────────────────────────┴─────────────────────┐
│              tickerd  (Go, Fly.io, singleton)               │
│  ingest · normalise · cross-check · snapshot · score · badge│
└────────┬────────────────────────────────────────────────────┘
         │
   Finnhub WS/REST · Twelve Data REST · Binance WS · CoinGecko REST
```

### Repository layout

```
tickerxi/
├── PLAN.md
├── README.md
├── docs/
│   ├── adr/                      ADR-001-go-worker.md, ADR-002-scoring-formula.md, …
│   ├── scoring.md                the formula, for users
│   └── data-sources.md           provider matrix, licensing status, contacts
├── web/                          Next.js app
│   ├── app/
│   │   ├── (marketing)/
│   │   ├── contest/[id]/         team builder, live board
│   │   ├── recap/[id]/
│   │   ├── leagues/
│   │   └── api/
│   ├── components/
│   └── lib/
├── tickerd/                      Go worker
│   ├── cmd/tickerd/
│   ├── internal/
│   │   ├── provider/             finnhub/ twelvedata/ binance/ coingecko/ + iface.go
│   │   ├── ingest/               stream fan-in, backfill, sanity filters
│   │   ├── calendar/             NYSE trading sessions, holidays, half-days
│   │   ├── snapshot/             T₀/T₁ capture + cross-check
│   │   ├── scoring/              pure functions — no I/O, no clock, no network
│   │   ├── events/               the §9 event detectors
│   │   ├── credits/              cost model
│   │   ├── badges/
│   │   └── store/                Postgres + Redis
│   └── testdata/fixtures/        recorded real provider responses
├── db/migrations/
└── scripts/
    ├── record-fixtures           capture real provider responses for tests
    └── backtest                  run scoring over N historical weeks
```

**The single most important structural rule:** `internal/scoring` is pure. No network, no database, no `time.Now()`. It takes a fully-populated `ScoringInput` struct and returns a `ScoringResult`. Everything about correctness, testability, replayability, and the M2 backtest depends on that boundary holding.

---

## 17. Data model

Abbreviated DDL; types and indexes elided for readability.

```sql
-- Reference ---------------------------------------------------------------
users              (id, email, handle, created_at, tz)
assets             (id, symbol, name, class, exchange, gics_sector,
                    benchmark_symbol, primary_venue, is_active, delisted_at)
trading_calendar   (exchange, session_date, open_ts, close_ts, is_half_day)

-- Market data -------------------------------------------------------------
daily_bars         (asset_id, session_date, open, high, low, close, adj_close,
                    volume, source, ingested_at,
                    PRIMARY KEY (asset_id, session_date, source))
corporate_actions  (asset_id, ex_date, type, ratio, amount, source, ingested_at)

-- Contest ------------------------------------------------------------------
contests           (id, season, week_no, universe_id, opens_at, locks_at,
                    settles_at, status)      -- draft|open|locked|live|settling|settled|disputed
universes          (id, created_at, note)
universe_assets    (universe_id, asset_id)
asset_credits      (contest_id, asset_id, credits, popularity, vol_z, published_at)
class_vol_snapshot (contest_id, class, sigma_c, computed_at)

-- The authoritative prices --------------------------------------------------
price_snapshots    (contest_id, asset_id, leg, price_primary, source_primary,
                    price_secondary, source_secondary, agreement, captured_at,
                    PRIMARY KEY (contest_id, asset_id, leg))   -- leg: 'open'|'close'

-- Entries -------------------------------------------------------------------
entries            (id, user_id, contest_id, submitted_at, locked_at,
                    locked_payload jsonb, payload_hash)
entry_picks        (entry_id, asset_id, role)                  -- player|captain|vice

-- Scoring -------------------------------------------------------------------
scoring_runs       (id, contest_id, run_no, input_hash, status,
                    started_at, finished_at, reason)
asset_scores       (run_id, asset_id, r, benchmark_r, alpha, sigma_c,
                    base_points, event_points, total_points)
score_events       (run_id, asset_id, event_type, points, evidence jsonb)
entry_scores       (run_id, entry_id, points, global_rank, percentile)

-- Social ---------------------------------------------------------------------
leagues            (id, name, type, owner_id, invite_code, created_at)
league_members     (league_id, user_id, joined_at)
league_standings   (league_id, contest_id, entry_id, rank)
badges             (id, code, name, description, icon)
user_badges        (user_id, badge_id, contest_id, awarded_at)
```

### Invariants worth enforcing in the schema

| Invariant | Mechanism |
|---|---|
| A locked entry never changes | `locked_payload` + `payload_hash` written at lock; app never updates a row with `locked_at IS NOT NULL` |
| Exactly one captain and one vice per entry | Partial unique indexes on `entry_picks (entry_id) WHERE role='captain'` / `'vice'` |
| Credit costs are immutable once published | No UPDATE path; `published_at NOT NULL` and revoke UPDATE on the table |
| A contest cannot settle twice concurrently | Postgres advisory lock on `contest_id` for the duration of settlement |
| Price snapshots are append-only | Revoke UPDATE/DELETE; corrections create a new `scoring_run`, never a mutated snapshot |
| Same-source daily bars are deduped | Composite PK includes `source`, so two providers coexist without collision |

---

## 18. The settlement job

The highest-stakes code path in the product. It runs once per contest and its output is permanent.

```
1.  ACQUIRE advisory lock on contest_id            ── else: another run is live, exit
2.  ASSERT contest.status == 'live' AND now() >= settles_at
3.  Resolve settles_at against trading_calendar    ── half-day? holiday? use the real close
4.  For each asset in universe:
        fetch close from provider A and provider B
        cross-check to 25 bps
        write price_snapshots(leg='close')         ── append-only
5.  IF any asset disputed → status='disputed', page a human, EXIT     ── do not guess
6.  Fetch daily_bars for the full window (for event detection)
7.  Build ScoringInput { snapshots, bars, sigma_c, credits, entries, ownership }
8.  input_hash = sha256(canonical_json(ScoringInput))
9.  IF a settled run with this input_hash exists → EXIT (idempotent no-op)
10. Run scoring.Compute(input) — pure, no I/O
11. BEGIN TRANSACTION
        INSERT scoring_run
        INSERT asset_scores, score_events, entry_scores
        UPDATE contest.status = 'settled'
    COMMIT                                          ── all or nothing
12. Award badges       (separate transaction — non-critical, retryable)
13. Generate recaps    (separate, async, retryable)
14. Send notifications (separate, async, retryable)
15. Create the next contest, compute credit costs from this week's ownership
16. RELEASE lock
```

### Properties that must hold

| Property | How |
|---|---|
| **Idempotent** | Step 9's `input_hash` check makes re-running a no-op. Safe to retry blindly. |
| **Atomic** | Step 11 is one transaction. A crash mid-write leaves the contest unsettled, never half-settled. |
| **Exactly-once** | Advisory lock. Two workers cannot settle the same contest, even mid-deploy. |
| **Auditable** | Every score row traces to a snapshot row with a `source` and a `captured_at`. |
| **Fails loudly** | A disputed price halts settlement and pages. It never falls back to an estimate. |
| **Degrades honestly** | Steps 12–14 are non-critical: if recap generation fails, the leaderboard is still correct and published. |

### Corrections

If a provider restates a close after settlement:

1. The nightly re-validation job detects the changed historical value.
2. It does **not** auto-rescore.
3. It raises an alert with the old and new values and the affected contest.
4. A human decides. If a re-score is warranted, a **new** `scoring_run` is created with `run_no = 2` and a `reason`.
5. Users see both versions, and the recap explains the change in plain language.

Silently changing a leaderboard destroys a competition. Publicly versioning one does not.

---

## 19. API surface

REST-ish, or tRPC given the TS-on-both-ends web layer. Shown as REST for clarity.

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/api/contests/current` | Active contest: phase, timestamps, countdown |
| `GET` | `/api/contests/:id/universe` | Assets + credit costs + last week's ownership |
| `GET` | `/api/contests/:id/assets/:sym` | Detail: benchmark, σ_c, chart data, upcoming earnings |
| `POST` | `/api/contests/:id/entry` | Create/replace entry. Full server-side rule validation. |
| `GET` | `/api/contests/:id/entry` | My entry |
| `DELETE` | `/api/contests/:id/entry` | Withdraw, pre-lock only |
| `GET` | `/api/contests/:id/leaderboard?league=&cursor=` | Paginated; indicative pre-settlement |
| `GET` | `/api/contests/:id/ownership` | Ownership %. **403 before lock.** |
| `GET` | `/api/contests/:id/recap` | My recap |
| `GET` | `/api/stream/prices` | SSE — live plane, universe symbols |
| `POST` | `/api/leagues` / `POST /api/leagues/join` | Create / join by invite code |
| `GET` | `/api/leagues/:id/standings` | League table |
| `GET` | `/api/me/history` | Past entries, scores, ranks, badges |
| `GET` | `/api/scoring/explain/:runId/:assetId` | Full derivation of one asset's points — the transparency endpoint |

### Rules the API layer must enforce

- **The server clock is the only clock.** Lock enforcement compares `now()` on the server to `contests.locks_at`. A client-side countdown is decoration.
- **Ownership is embargoed until lock.** Leaking it early lets users copy the consensus and destroys the contrarian mechanic.
- Entry submission is rate-limited per user (a few per minute) to prevent enumeration of the validator.
- Every rule violation returns a specific, human-readable code (`MAX_CRYPTO_EXCEEDED`, `OVER_BUDGET`, `SECTOR_LIMIT`), not a generic 400.
- `/api/scoring/explain` exists on purpose: any user can audit any score. Transparency is cheaper than arguing.

---

## 20. Frontend

### Screens

| Screen | Content |
|---|---|
| **Team builder** | The core screen. Asset grid with filters (class, sector, cost); a live credit meter; C/VC selectors; inline rule violations; a "similar to last week" shortcut. |
| **Asset detail** | Sparkline vs its benchmark (not vs zero — teaches the α concept visually), σ_c, cost breakdown, last-week ownership, next earnings date. |
| **Live leaderboard** | Global/league toggle, my rank pinned, per-pick live α, prominent "indicative" badge + last-updated time. |
| **Recap** | The §10 narrative page. Designed to be screenshotted and shared — that is the growth loop. |
| **Leagues** | Create/join, standings, invite link. |
| **Profile** | Badge case, rank history chart, all-time stats. |

### Design principles

1. **The credit meter is always visible.** It is the constraint that makes the game a game.
2. **Show α, never raw return, on scoring surfaces.** Users must internalise "beat the benchmark," and the UI is the teacher. Raw return can appear as secondary detail.
3. **Live numbers always carry the indicative marker.** Every time. Consistency is what makes the two-plane model trustworthy.
4. **Recaps are the shareable artifact.** Rank, best call, badge — designed for a 9:16 screenshot.
5. **Mobile first.** Team-building on a phone during a commute is the actual usage pattern.

---

## 21. Testing strategy

| Layer | Approach |
|---|---|
| **Scoring unit tests** | `internal/scoring` is pure, so these are table-driven and instant. Every branch: negative α, clamps, C/VC multipliers, every event type, zero-σ guard, missing-asset. |
| **Golden-file backtests** | The centrepiece. Recorded real prices for 12 historical weeks → run scoring → assert byte-identical output against committed golden files. Any change to the formula shows up as an exact diff on real data. |
| **Provider contract tests** | Replay recorded fixtures through each provider adapter. Assert the adapter normalises correctly and fails cleanly on malformed input. |
| **Rule-engine property tests** | Generate random 5-asset teams; assert the validator accepts exactly the teams satisfying §6's rules. Catches the off-by-one nobody writes a case for. |
| **Settlement integration tests** | Real Postgres in a container. Assert: idempotent re-run, atomic rollback on injected failure, advisory lock blocks a concurrent run, disputed price halts settlement. |
| **Calendar tests** | Every US market holiday and half-day for 2024–2027. Assert correct lock/settle timestamps, including holiday-Monday shifts. |
| **Corporate action tests** | A real historical split (e.g. NVDA's 10:1) and a real dividend. Assert the return is correct with `adj_close` and demonstrably *wrong* with raw `close` — the wrong-case assertion is what stops a future refactor from silently reverting to `close`. |
| **Load** | 5,000 concurrent SSE clients against one ingest process. Verify provider call volume stays O(universe), not O(users). |

**Fixture doctrine (restating §12):** every fixture is a recorded real provider response, with source URL and capture timestamp in a sidecar file. No hand-written numbers. `scripts/record-fixtures` regenerates them.

---

## 22. Roadmap and milestones

Ordered so that the riskiest assumption is tested first and the most expensive work happens last.

### M0 — Spec (this document) ✅

### M1 — The data spine (no UI, no game)

Prove that real data can be ingested, stored, and trusted.

- [ ] Provider interface + Finnhub, Twelve Data, Binance, CoinGecko adapters
- [ ] Postgres schema + migrations
- [ ] NYSE trading calendar loaded and tested through 2027
- [ ] Universe seeded (~175 assets) with benchmark and sector mappings
- [ ] 2-year daily bar backfill with `adj_close` for every asset
- [ ] Nightly incremental ingest + corporate-action detection
- [ ] Cross-check logic with a real disagreement report
- [ ] `scripts/record-fixtures`

**Exit criterion:** two years of clean, cross-checked, corporate-action-adjusted history for the full universe, and a report showing where the two providers disagreed and by how much. **If they disagree constantly, the whole design assumption is wrong and it must be discovered here — not in production.**

### M2 — The scoring engine, proven offline ⭐ **the critical milestone**

No UI. Just the formula, run against real history.

- [ ] Pure `scoring` package: α, σ_c, base points, clamps, multipliers
- [ ] All §9 event detectors
- [ ] Credit cost model
- [ ] `scripts/backtest` — simulate N contests over real historical weeks with synthetic entries drawn from plausible strategies
- [ ] Golden files committed

**Exit criteria — every one must pass before a single UI component is written:**

| Check | Target |
|---|---|
| Winning team differs across weeks | No single strategy wins > 30% of weeks |
| Max-volatility strategy is not dominant | "Always pick the 5 highest-σ assets" finishes below median in ≥ 40% of weeks |
| Cheapest-team strategy is not dominant | "Always pick the 5 cheapest" wins < 10% of weeks |
| Score distribution has spread | Std dev of entry scores > 25% of the mean absolute score |
| Skill is detectable but not deterministic | Spearman ρ between consecutive-week ranks of a fixed strategy ∈ [0.05, 0.40] |
| **Roster size sweep** | Run 5 / 7 / 9 / 11 on the same weeks. Pick the largest roster that still clears the spread and ρ targets on the available universe (Q3) |
| **No dominant formation** | No formation in the allowed set wins > 45% of weeks (Q3c) |
| **Captain is decisive but not the whole game** | Captain contributes 20–35% of team score variance. Above that, cut the multiplier; below, raise it |

**If these fail, the formula changes here — before any UI exists.** This is the entire reason M2 precedes M3. Discovering that max-volatility always wins after building the app is a rewrite; discovering it here is an afternoon of tuning.

### M3 — Playable

- [ ] Auth; Next.js app shell
- [ ] Team builder with client + server rule validation
- [ ] Contest lifecycle (open → lock → live → settle) driven by the calendar
- [ ] Settlement job with advisory lock, idempotency, atomic transaction
- [ ] Static (non-live) leaderboard
- [ ] Run **one real contest with 5–10 friends**

**Exit criterion:** a full real week runs end to end without manual intervention.

### M4 — Live and social

- [ ] Live plane: ingest fan-in → Redis → SSE → browser
- [ ] Live leaderboard with indicative labelling
- [ ] Private leagues, invite codes, H2H
- [ ] Recap generation + email/push
- [ ] Badges

**Exit criterion:** 50 users complete 4 consecutive weeks; week-4 retention ≥ 40%.

### M5 — Polish and depth

- [ ] Asset detail pages with benchmark-relative charts
- [ ] Season-long standings
- [ ] Profile, badge case, rank history
- [ ] `/api/scoring/explain` transparency UI
- [ ] Mobile PWA
- [ ] Onboarding that teaches α in under 60 seconds

### M6 — Public

- [ ] Resolve data licensing (§14) — decide real-time-licensed vs delayed-with-disclosure
- [ ] Move settlement to a paid provider tier
- [ ] Terms, privacy policy, disclaimers, 18+ gate
- [ ] Rate limiting, abuse and multi-account detection
- [ ] Status page, on-call for settlement failures

### Beyond M6 — modes worth building, ranked

Deliberately parked. Each is a **mode on the existing engine**, not a new product — they reuse the universe, the price planes, the scoring package, and the settlement job. That reuse is the reason to prefer them over anything greenfield.

**1. Impact Sub** — *highest value per unit of work.* One substitution allowed in a Wednesday window, costing a fixed points penalty (say −25), with the substituted asset scored only for the remaining days. Borrowed from the IPL impact-player rule. This exists to solve **R6** — the dead Tuesday-to-Thursday stretch — by giving users a reason to open the app mid-week that is a *decision*, not a notification. Needs partial-window scoring, which the daily-bar pipeline already supports. Small build, direct retention effect.

**2. Snake-draft private leagues** — *biggest depth-per-effort.* Within a private league, each asset can be owned by **only one member**. Members snake-draft before lock. This is the format that makes fantasy football genuinely sticky, and scarcity changes the game completely: the contrarian bonus becomes irrelevant, and the skill becomes valuing what is left on the board. Reuses scoring untouched; needs a real-time draft room, which is the only meaningful new build.

**3. Bot XIs** — *solves cold start, generates content.* Algorithmic teams entered in every contest and labelled honestly as bots: **Momentum XI** (top trailing 4-week α), **Consensus XI** (highest analyst ratings), **Equal-Weight XI** (the whole universe, equally weighted — the "index fund" baseline), **Contrarian XI** (lowest ownership last week). Directly mitigates **R5**: a leaderboard with six humans on it is not a leaderboard, but a leaderboard with six humans and four bots is. Also produces recurring content — "you have beaten the Momentum bot five weeks running" is a better retention message than any streak counter.

**4. Differential alerts** — a mid-week push when a *low-ownership* pick of yours is outperforming. Cheap, and it reinforces the contrarian mechanic at exactly the moment it feels good.

**5. Published ownership data** — the aggregate weekly picks of tens of thousands of retail players is a dataset **nobody currently has**. Published as a free weekly page ("what retail fantasy players bought this week"), it is a genuine content and SEO asset, and it costs nothing but a query. Aggregate only, never per-user, and never framed as a signal to act on (§15).

Explicitly **not** on this list: a real-money version, a brokerage integration, and a trading simulator. The first two are §15 bright lines; the third is N2.

---

## 23. Risks and open questions

### Risks

| # | Risk | Severity | Mitigation |
|---|---|---|---|
| R1 | **A single strategy dominates**, killing replayability | **Critical** | M2 exists solely to test this against real history before any UI is built |
| R2 | Free-tier limits (Finnhub's 50-symbol WS) block the universe | High | Universe curated to fit; fan-in makes cost O(universe); paid tier is a known, budgeted upgrade |
| R3 | Providers disagree often enough that settlement stalls weekly | High | Measured in M1's exit criterion. If it happens: widen tolerance, or buy one authoritative provider and drop the cross-check |
| R4 | Data licensing blocks public launch | High | Two-plane design makes "degrade live to 15-min delayed" a config change (§14) |
| R5 | Cold start — a fantasy game with 6 players is not a game | High | Global league by default so you always have opponents; private leagues as the growth loop; seed benchmark "ghost" entries (index-following, analyst-consensus) so early leaderboards are populated and honestly labelled as bots |
| R6 | Weekly cadence = dead engagement Tue–Thu | Medium | Live leaderboard, mid-week event notifications ("your captain just beat earnings"), and a possible daily micro-contest mode |
| R7 | Corporate action handled wrong → mass incorrect scores | Medium | `adj_close` only; explicit tests that assert raw `close` produces the *wrong* answer; nightly re-validation |
| R8 | Provider outage at settle time | Medium | Retry → secondary → hold and notify. Never estimate. |
| R9 | Multi-accounting to farm leaderboards | Low | No prizes = low incentive. Email verification + basic fingerprinting if it appears. |
| R10 | Users read it as investment advice | Low | Disclaimers, "no recommendations" as a hard non-goal, recaps that explain the past and never suggest the future |
| R11 | Scope creep into a trading simulator | Medium | N2 is written down. Execution mechanics are permanently out of scope. |

### Open questions

| # | Question | Leaning |
|---|---|---|
| Q1 | Should there be a season-long "keep your team + 2 transfers" mode? | Yes, but as a **second** league type after M5. More depth, much higher new-user friction. |
| Q2 | Sector ETF or SPY as the stock benchmark? | Sector — it isolates stock picking. But it needs reliable GICS mappings, and sector ETFs are imperfect proxies. Revisit with M2 data. |
| Q3 | Is a 7-man roster right, and when does 11 become viable? | Launch at 7 (2-3-2). 11 is the thematically correct end state — a literal XI — but it needs a ~400-asset universe and therefore a paid data tier (§11). M2 sweeps roster sizes 5/7/9/11 against real history and decides on two numbers: score spread (target > 25% of mean absolute score) and rank autocorrelation (target 0.10–0.35). Prior: 11 compresses too much on 175 assets and is fine on 400. |
| Q3b | Three co-equal 2× MVPs, or 1.5× MVPs plus one 2.5× Captain? | Captain variant, for the focal-decision reason in §6. Revisit if M2 shows the Captain dominating team score variance by more than ~35%. |
| Q3c | Should users pick their formation, or is it fixed per contest? | User-picked from an allowed set. It is a cheap, high-value strategic layer once sections exist. Fix it only if M2 shows one formation strictly dominating. |
| Q4 | Include Indian equities (NSE/BSE)? | Strong appeal for the target audience, but a separate data provider, a separate trading calendar, and separate licensing. Post-M6 at the earliest. |
| Q5 | Should the clamp be ±250? | Tune in M2 by measuring how often it binds. Target: binds on < 5% of assets per week. |
| Q6 | Daily micro-contests alongside the weekly? | Solves R6 but a 1-day α window is mostly noise. Would need a different σ normaliser. Prototype after M4. |
| Q7 | Publish ownership live during the contest, or only at lock? | Only at lock. Live ownership creates herding and undermines the contrarian bonus. |
| Q8 | How are new users onboarded mid-season? | Weekly reset already solves it. Season standings use percentile ranks so a late joiner is not mathematically eliminated. |

---

## 24. Success metrics

### Product health

| Metric | Target | Why |
|---|---|---|
| Week-over-week entry retention | > 50% by M5 | The only metric that matters. If you do not come back Monday, nothing else counts. |
| D7 retention | > 35% | Standard consumer benchmark |
| Entries per active user per month | > 3 of 4 contests | Habit formation |
| Private league creation rate | > 15% of users create or join one | The growth loop; users in leagues retain far better |
| Recap open rate | > 60% | The teaching surface. Low opens = the recap is not compelling. |
| Median team-build time | 3–8 min | Under 3 = no thought (bad game). Over 8 = too much friction. |

### Game-design health — the unusual ones, and the ones that actually matter

| Metric | Target | Why |
|---|---|---|
| **Ownership Gini coefficient** | 0.35–0.55 | Measures pick concentration. Near 0 = choices are meaningless. Near 1 = one obvious answer and the game is solved. The band is where real strategy lives. |
| **Rank autocorrelation** (Spearman ρ, user's rank week N vs N+1) | 0.10–0.35 | The skill-vs-luck dial. 0 = pure gambling, users learn nothing. 0.8 = the good players always win and nobody else returns. A little stickier than random is exactly right. |
| Distinct winners per 10 weeks | > 6 | Nobody plays a game with a permanent champion |
| % of contests where the top team included a < 5% ownership pick | > 50% | Proves the contrarian mechanic is live and differentiation is rewarded |
| Clamp bind rate | < 5% of assets/week | If it binds often, the normaliser is mis-scaled |

### Technical health

| Metric | Target |
|---|---|
| Settlement completes within 30 min of close | 100% of contests |
| Contests requiring manual intervention | < 1 in 20 |
| Cross-check disagreement rate | < 2% of asset-legs |
| Scoring runs needing a v2 correction | < 1 in 50 contests |
| Live plane p95 tick-to-browser latency | < 3s |
| Provider calls per minute | O(universe), flat in user count |

---

## 25. ADRs to write

| ADR | Decision |
|---|---|
| ADR-001 | Go worker + Next.js web, vs all-TypeScript |
| ADR-002 | Alpha-over-benchmark, volatility-normalised scoring, vs raw return |
| ADR-003 | Class-level σ normaliser, vs per-asset σ (and why per-asset breaks the credit economy) |
| ADR-004 | Two-plane price architecture (settlement vs live) |
| ADR-005 | Curated ~175-asset universe, vs full market |
| ADR-006 | Weekly reset, vs FPL-style season-long squad with transfers |
| ADR-007 | Two-provider cross-check at 25 bps, vs single source of truth |
| ADR-008 | No prizes of value, ever — and the regulatory reasoning behind it |
| ADR-009 | Sector ETF benchmarks for single stocks, vs SPY for everything |
| ADR-010 | Ownership embargoed until lock |

---

## Appendix A — A worked contest, end to end

**Contest:** Season 1, Week 7. Formation **2-3-2** (7 picks, 140 credits). Lock Mon 09:30 ET, settle Fri 16:00 ET. Illustrative numbers.

### Rahul's team

| Section | Asset | Role | Cost | Benchmark |
|---|---|---|---|---|
| **Anchors** | VOO | — | 10.0 | SPY |
| | MSFT | **MVP** ×1.5 | 22.0 | XLK |
| **Strikers** | NVDA | **CAPTAIN** ×2.5 | 28.0 | XLK |
| | JPM | — | 21.5 | XLF |
| | XLE | — | 13.5 | SPY |
| **Wildcards** | SOL | **MVP** ×1.5 | 19.0 | BTC |
| | ARKK | — | 16.5 | SPY |
| | | **Total** | **130.5** | 9.5 credits unspent |

### Settlement: prices at T₀ and T₁ (adjusted closes, cross-checked)

| Asset | P₀ | P₁ | r | Benchmark r | α |
|---|---|---|---|---|---|
| VOO | 601.20 | 608.40 | +1.20% | SPY +1.20% | **0.00%** |
| MSFT | 512.30 | 519.80 | +1.46% | XLK +1.80% | **−0.34%** |
| NVDA | 174.20 | 183.60 | +5.40% | XLK +1.80% | **+3.60%** |
| JPM | 291.40 | 288.10 | −1.13% | XLF +0.40% | **−1.53%** |
| XLE | 92.60 | 95.30 | +2.92% | SPY +1.20% | **+1.72%** |
| SOL | 198.30 | 221.40 | +11.65% | BTC +2.10% | **+9.55%** |
| ARKK | 68.40 | 70.90 | +3.65% | SPY +1.20% | **+2.45%** |

### Base points

| Asset | α | σ_c | `100 × α / σ_c` |
|---|---|---|---|
| VOO | 0.0000 | 0.017 | **0.0** |
| MSFT | −0.0034 | 0.025 | **−13.6** |
| NVDA | +0.0360 | 0.025 | **+144.0** |
| JPM | −0.0153 | 0.025 | **−61.2** |
| XLE | +0.0172 | 0.020 | **+86.0** |
| SOL | +0.0955 | 0.110 | **+86.8** |
| ARKK | +0.0245 | 0.020 | **+122.5** |

Note SOL: an **11.65% gain** produced *fewer* base points than NVDA's 5.40%. It only beat BTC by 9.55%, and alt crypto is divided by 0.110. The normaliser is doing exactly its job.

Note VOO: exactly zero. The broad-ETF Anchor is a 10-credit stabiliser, not a scoring position. That is the intended trade.

Note ARKK: **+122.5 base points, more than SOL** — and Rahul made SOL his Wildcard MVP. That is the sectional decision going wrong, and it is the interesting part of the week (see the recap).

### Events

| Asset | Event | Points |
|---|---|---|
| NVDA | Earnings beat, +6.2% surprise | +15.5 |
| NVDA | New 52-week high | +15.0 |
| JPM | Consensus trap (52% ownership, negative α) | −15.0 |
| SOL | Contrarian, Wildcard section (4% ownership, positive α) | +30.0 |
| XLE | Volume spike ≥ 3× 30-day average | +10.0 |

### Totals

| Asset | Section | Base | Events | Total (clamped ±250) | Multiplier | Contribution |
|---|---|---|---|---|---|---|
| VOO | Anchor | 0.0 | 0.0 | 0.0 | ×1.0 | 0.0 |
| MSFT | Anchor | −13.6 | 0.0 | −13.6 | **×1.5 (MVP)** | **−20.4** |
| NVDA | Striker | +144.0 | +30.5 | +174.5 | **×2.5 (C)** | **+436.3** |
| JPM | Striker | −61.2 | −15.0 | −76.2 | ×1.0 | −76.2 |
| XLE | Striker | +86.0 | +10.0 | +96.0 | ×1.0 | +96.0 |
| SOL | Wildcard | +86.8 | +30.0 | +116.8 | **×1.5 (MVP)** | **+175.2** |
| ARKK | Wildcard | +122.5 | 0.0 | +122.5 | ×1.0 | +122.5 |
| | | | | | **Total** | **733.4** |

### Rahul's recap

> **Rank 143 of 4,206 — top 3.4%. Up 891 places from last week. 🎯 Sniper unlocked.**
>
> **Your best call: NVDA (Captain) — 436 points, 59% of your score.** It gained 5.4% while the tech sector managed 1.8%, so you captured 3.6% of genuine alpha. It also beat earnings by 6.2% and closed at a 52-week high. The captaincy multiplied all of it by 2.5.
>
> **Your worst call: MSFT (Anchor MVP) — −20 points.** It rose 1.5%, which felt fine, but tech rose 1.8%, so it *lost* to its own sector. Naming it your Anchor MVP multiplied a small negative by 1.5. VOO, your other Anchor, scored exactly zero — so this section cost you points it did not need to.
>
> **The one to learn from:** ARKK quietly out-scored SOL on base points, 122.5 to 86.8. You made SOL your Wildcard MVP because it gained 11.7% and ARKK only gained 3.7% — but SOL is measured against Bitcoin, and alt crypto is divided by a much bigger volatility number. **The bigger move was the smaller call.** Swapping the Wildcard MVP would have earned you another 18 points.
>
> **Nice one:** only 4% of teams held SOL. The contrarian bonus is doubled in the Wildcard section, so being early there paid.
>
> **What if:** had you captained SOL instead of NVDA, you would have scored 553 — meaningfully worse. The captaincy was right even though the headline return was not.
>
> **One thing to notice:** you ran 2-3-2 (Balanced). With 1-3-3 you would have swapped VOO for another Wildcard — on this week's numbers that was worth roughly +120, but it is also the formation that would have cost you most in a down week.

---

## Appendix B — Glossary

| Term | Definition |
|---|---|
| **Adjusted close** | Closing price restated for splits and dividends. The only price scoring is allowed to read. |
| **Alpha (α)** | Return in excess of a benchmark. The unit of skill in this game. |
| **Basis point (bp)** | 0.01%. The cross-check tolerance is 25 bps. |
| **Beta** | Sensitivity to the broad market. Ranking on raw return is really ranking on beta, which is why we do not. |
| **GICS sector** | Global Industry Classification Standard — the 11 sectors used for benchmark mapping and the composition rule. |
| **Fan-in** | One process holding provider connections on behalf of all users. Provider load is O(universe), not O(users). |
| **Gini coefficient** | Inequality measure, applied here to pick ownership as a game-balance signal. |
| **Information ratio** | Alpha divided by tracking error. The base-points formula is a simplified cousin. |
| **Ownership %** | Share of entries holding an asset. Drives credit cost and the contrarian bonus. |
| **Settlement** | The one authoritative scoring computation for a contest. |
| **Spearman ρ** | Rank correlation. Used to measure how much skill persists week to week. |
| **UTP / CTA** | US consolidated market data feeds for Nasdaq- and NYSE-listed securities. What you licence when you display US prices. |
| **σ_c (class normaliser)** | Median trailing weekly volatility of an asset class. What makes crypto and equity points comparable. |

---

*End of plan. Next action: M1 — the data spine. Nothing else gets built until real prices are landing in Postgres, cross-checked, and correct across a split.*
