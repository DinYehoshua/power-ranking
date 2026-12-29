# Power Ranking — Product & Technical Plan

**Version:** 0.5 · **Date:** 2026-12-28 · **Status:** Updated per Din's external-AI feedback notes 2026-12-28 (hidden scores, Red Zone, lean POC pipeline, lightweight anti-abuse, Users' Top 10 output)
**Language convention:** Work documents and code in English. Hebrew is for conversation only.

## 1. Product definition

A viral web app that ranks countries by **momentum, prominence, and impact in the current news cycle** — not by static size (GDP, population). The question the product answers: *"Which country is 'hottest' in the world right now, and why — and which is in the deepest trouble?"*

Three tabs:

1. **Official Ranking** — the weekly edition: exact Top 10, exact Bottom 5 (the **Red Zone** — the week's freefall: countries in the worst distress), and everyone else in buckets (§4). Each country carries its custom weathered flag.
2. **Conflicts** — active conflicts with stance voting, including a **Neither / De-escalation** option.
3. **Users' Power Ranking** — the crowd ranking aggregated from submitted user ballots (§8).

**Guiding principles:** lean Go monolith; Friends Football working method (spec with measurable acceptance criteria, QA harness, PRs that Din reviews and merges); monetization via ads later, not in the MVP; global audience, English only in the MVP.

## 2. Current state (2026-12-28)

- **Repo exists:** `DinYehoshua/power-ranking`; Muse has GitHub access.
- **Infra PR #1 is merged** (https://github.com/DinYehoshua/power-ranking/pull/1, merged 2026-12-28, verified on GitHub 2026-12-29). Next: Din pulls and runs the clean-history script (dry-run first, then execute). **PR0 starts only after that**; its spec is prepared (`power-ranking-pr0-spec.md`).
- **Flags:** 254 flag assets. Frame **option C**: fixed 3:2 frame, blurred darkened flag backdrop, whole flag centered and uncropped — this presents differing flag aspect ratios symmetrically.
- **Assets:** 480px and 960px WebP derivatives are committed to git (~15 MB for all 254 flags); PNG masters live in a private archive outside git. A small **160px/240px thumbnail derivative** will be generated for home-screen bucket flag grids (§11). The curated country set (§5) uses a subset of these assets; the rest stay in the repo unused for now.

## 3. Settled decisions

| Topic | Decision |
|---|---|
| Cadence | **Weekly** (publish day — not relevant yet, Din 2026-12-28) |
| Who ranks | **AI only** — no manual editing of ranks. Din sets component weights and can push/pull individual countries (§7.5) |
| Mechanism | Hidden internal numeric score per country — **never exposed to users anywhere** (not in UI, API, or share artifacts); only exact rank (country page/search), zone, movement, and blurb are displayed (§6.1, §7.1) |
| Home layout | Exact **Top 10** + exact **Bottom 5 (Red Zone, subtitle: the week's freefall)**; near-miss fives and growing buckets between (§4) |
| History | Every weekly edition is saved permanently; country pages show status + rank-over-time graph (§6) |
| Country set | Curated list: sovereign states and independence-aspiring entities; no territories, no micro island states (§5) |
| Users' Ranking | **Ordered Top 5 ballot** (5-4-3-2-1) aggregating into a **Users' Top 10** leaderboard; **vote/ballot counts are not displayed**; users also influence via Conflicts voting (§8) |
| Conflicts | Stance voting including Neither / De-escalation; **lightweight anti-abuse only in MVP** — signed cookie + rate limiting, no IP blocking or auth (§11) |
| Stack | Go `net/http` + `html/template` + HTMX; no Tailwind / Node / CDN |
| Database | PostgreSQL with `pgx`, no ORM |
| Publishing | Offline AI draft as JSON → admin preview → atomic publish. **No AI inside the app in the MVP** |
| AI provider | **Gemini** (budget estimate §7.8). Din's ₪40/mo consumer subscription likely does **not** include API usage — API is billed separately; verify at setup |
| Name / domain | Name: **power-ranking**. Domain later; temporary domain/hosting for now (Din 2026-12-28) |
| Flags | Frame C, WebP 480/960 in git, masters outside git |

## 4. Home screen layout — exact at the edges, buckets in between

The home screen is a single vertical feed. Precision is spent where the argument is — the very top and the very bottom — and deliberately withheld in between:

1. **Top 10 — exact ranks 1–10**, each with flag, movement vs. last week, and a short blurb.
2. **The Chasing Pack — the next 5** (internal ranks 11–15), shown as a bucket **without exact ranks**: these are the countries that nearly made the Top 10.
3. **Buckets that grow toward the middle** — e.g. buckets of 10, then 15, then 20 countries, with the largest bucket(s) in the undistinguished middle. The further from either edge, the less precise the presentation.
4. **Mirror image approaching the bottom:** buckets shrink again (20, 15, 10), then **5 unranked countries just above the bottom** (the mirror of the Chasing Pack — "On the Edge").
5. **Red Zone — exact Bottom 5 (subtitle: the week's freefall).** This is what "Red Zone" means: the five countries in the worst, hardest situation this week, with exact ranks (e.g. #126–#130), movement, and a blurb explaining what put them there. It is a distress ranking, not merely "least powerful" (§7.3).

Illustrative zone map for a 130-country set (exact boundaries scale with the final list size):

| Zone | Internal ranks | Size | Exact rank shown? |
|---|---|---|---|
| Top 10 | 1–10 | 10 | Yes |
| Chasing Pack | 11–15 | 5 | No |
| Contenders | 16–25 | 10 | No |
| Rising / Falling middle | 26–40 | 15 | No |
| Upper middle | 41–60 | 20 | No |
| Middle of the pack | 61–75 | 15 | No |
| Lower middle | 76–95 | 20 | No |
| Under pressure | 96–110 | 15 | No |
| Slipping | 111–120 | 10 | No |
| On the Edge | 121–125 | 5 | No |
| **Red Zone** | 126–130 | 5 | **Yes** |

Presentation rules:

- **Within a bucket, countries are listed alphabetically** (flag grid), never in score order — the bucket must not leak an implied exact rank.
- Bucket labels are editorial ("Chasing Pack", "Under Pressure", "On the Edge"), not numeric ranges.
- Movement is shown as zone movement for bucket countries ("▲ from Under Pressure") and exact rank movement for Top 10 / Red Zone.
- **Bucket-transition cues:** a country crossing a salient boundary gets a small dramatic label so big falls/rises don't silently disappear into the alphabetical grid — e.g. **"Dropped from Top 10"** (Chasing Pack), "New in Top 10", "Escaped the Red Zone", "Fell into the Red Zone". Cues derive from stored exact ranks of consecutive editions.
- Exact internal rank for every country is stored (§6) and shown on the country page (§6) — the home screen withholds it, the country page rewards the click. *(Recommendation, §6.1.)*

## 5. The country set — curated, not exhaustive

We rank countries people argue about, not every flag in the atlas.

**Included:**
- Sovereign states (UN members and observers) that clear a relevance bar (below).
- Independence-aspiring / de facto entities with real geopolitical weight — e.g. Taiwan, Palestine, Kosovo. A short, explicit add-list, each entry with a one-line rationale.

**Excluded:**
- Territories and dependencies that are part of another country (e.g. Puerto Rico, Greenland, French overseas departments) — their story belongs to the parent state.
- Microstates and tiny island nations with no plausible path into the news cycle (most Pacific and Caribbean micro-islands, European microstates).

**Proposed relevance criteria** (any one qualifies; the list is curated, not purely mechanical):
- Population ≳ 3 million, **or**
- Strategic / economic / diplomatic weight out of proportion to size (e.g. Qatar, Singapore, Israel, the Baltic states, Cyprus, Iceland, Luxembourg, Malta, Montenegro), **or**
- Active involvement in a major conflict or crisis.

**Target size: ~120–140 countries.** That keeps every bucket meaningful, keeps the weekly AI research load tractable, and keeps the Red Zone a genuine "worst five" rather than a list of obscure islands nobody has heard of. Country-list criteria will be worked on later (Din, 2026-12-28); the seed list ships in PR1 for Din's approval; additions/removals are a deliberate editorial act, reviewed at most a few times a year, and recorded with rationale. New entrants start with no history; removed countries keep their archived history.

## 6. History — every edition is permanent

- **Every weekly edition is saved immutably** once published: scores, components, exact ranks, zones, blurbs, weights, overrides, and the source draft JSON (audit trail, §7.6). Past editions are browsable (`/ranking/2026-w01`).
- **Country page** shows current status (zone, exact rank, movement, blurb) plus its history:
  - **Rank-over-time graph** across all editions (inverted axis: up = better), with Top 10 and Red Zone bands shaded;
  - best / worst rank ever, weeks in Top 10, weeks in Red Zone, biggest weekly jump and drop;
  - archive of past blurbs — the country's story week by week.
- ### 6.1 Exact rank on the country page — yes; scores never shown

Din asked whether this means the country page shows the exact position even for a mid-table bucket country, rather than just its bucket. **Yes, that is exactly the proposal:**

- **Home screen:** buckets hide exact rank (alphabetical within bucket) — precision is reserved for Top 10 / Red Zone, keeping the feed readable and the argument focused.
- **Country page:** exact current rank (e.g. #47 of 130), its bucket/zone label, movement, and the rank-over-time graph. The graph requires exact ranks anyway; hiding the number while plotting it would be incoherent.
- **Search:** searching a country reveals its exact rank in the result, linking to its page.

**Scores stay strictly hidden:** the numeric internal score (and its components) is never shown to users anywhere — home, country page, search, API, or share artifacts. A raw score means nothing to visitors; exact rank + zone + movement + blurb is what drives clicks and sharing. Scores exist only in the admin preview and audit trail.

Rationale: the bucket is a presentation device for scanning, not a secrecy rule. Users who care enough to open a country page (often their own country) get the precise answer and a reason to share it ("we're #47, up 6"); casual browsers get the clean zoned feed. Exact rank is stored for every country in every edition regardless (§10).

History is a core retention and sharing asset ("look where X was in March"), not an afterthought; the data model (§10) is edition-based from day one so nothing needs backfilling later.

## 7. Ranking method — principles (full methodology document to follow)

The ranking algorithm is the product. It gets **its own full document** (scoring rubric, worked examples, calibration cases, backtests) before PR4 builds the pipeline. This section fixes the principles that document must satisfy.

### 7.1 Score internally, display rank

| Approach | Advantage | Disadvantage |
|---|---|---|
| **Hidden internal score** (chosen) | Weights and nudges compose naturally; weekly movement is measurable and explainable; buckets derive from score order; full audit | Scale and components need calibration |
| Rank-only (ordering, no numbers) | Simple to explain | No consistent way to apply weights/nudges; every change is arbitrary; "how close was X?" is unanswerable |

**Decision: every country gets a hidden internal score; users see rank, movement, zone, and blurb — never the score.** The score is the working tool; the ranking is the product. No public endpoint, page, or share artifact may expose scores or components (acceptance criterion 6).

### 7.2 Design principles

1. **Interesting *and* defensible.** The ranking must provoke argument (big moves, surprising entries) while surviving scrutiny (every position explainable from components + sources).
2. **Rank the bottom as seriously as the top.** The Red Zone is a first-class ranking of distress, not the leftover tail of a power list.
3. **Prominence ≠ strength.** Being at the center of the news can be good (a diplomatic win) or terrible (being invaded). Attention alone must never mechanically raise a country.
4. **Quiet stability is not failure.** A country with little power and no headlines — New Zealand is the canonical case — sits in the calm middle, never near the bottom. Obscurity is neutral; only genuine distress sinks a country.
5. **Shocks move countries; decay brings them back.** A major event causes an immediate, possibly huge move, whose effect fades over subsequent weeks unless sustained by new events.

### 7.3 Components — including negative distress

Each country is scored per edition from components with explicit signs and ranges (starting proposal for the methodology document; Din's weights scale each component, §7.5):

| Component | Range | What it captures |
|---|---|---|
| **Baseline Power** | 0 … +40 | Structural weight: economy, military, diplomacy, population, geography. Moves slowly; the anchor that prevents absurd jumps. |
| **Agency / Impact** | 0 … +25 | Shaping events this week: wins, deals, deterrence, agenda-setting — acting on the world rather than being acted upon. |
| **Prominence / Momentum** | −15 … +15 | Centrality in the news cycle, **signed by valence**: celebrated attention positive, scandal/catastrophe attention negative. |
| **Trajectory** | −10 … +10 | Direction of travel: strengthening vs. weakening, crisis deepening vs. resolving. |
| **Distress / Fragility** | 0 … −30 | **The negative component.** War on home territory, state failure, economic collapse, sanctions bite, humanitarian crisis, loss of sovereignty/control. This is what fills the Red Zone. |
| **Shock / Event delta** | −20 … +20 | One-off major events (attack, coup, breakthrough, disaster), applied immediately and **decaying** with a half-life of ~2–3 weeks unless renewed. |

Total score is roughly −75 … +110. Component floors/ceilings and diminishing returns prevent any single factor from dominating. Default weights (Din-adjustable multipliers, starting at 1.0 each) are calibrated in the methodology document.

**Why the negative component matters — worked intuition:**
- *Quiet week in New Zealand:* low Baseline, near-zero Prominence and Agency, zero Distress → calm middle. Correct: unremarkable, not failing.
- *Hypothetical: the US attacks Cuba in an aggressive, rare move.* US: Agency and Prominence spike, Shock positive → jumps toward/into the top. Cuba: Prominence spikes too, but Distress plunges (attacked, sovereignty violated), Agency near zero, Shock strongly negative → can drop straight into the Red Zone, possibly last. Attention did not save it; distress sank it.
- *Cuba then answers with an impressive military response against a superpower:* Agency and Trajectory surge, Shock flips strongly positive, Distress partially offsets → a leap up the table, potentially dramatic. The algorithm rewards demonstrated capability under fire, not just victimhood or noise.

### 7.4 Movement caps and shock override

- **Normal weeks:** score change per country is capped (starting proposal: equivalent of ~±15 ranks) so the table churns without whiplash.
- **Shock override:** when an event clears a defined magnitude threshold (and the critic agent confirms sourcing), the cap is lifted for the affected countries — a country *can* crash into the Red Zone or leap into contention in one week, but only with documented cause.
- Decay (§7.3) guarantees shock-driven positions must be re-earned; nobody lives off one headline forever.

### 7.5 Multi-agent pipeline (offline, weekly) and Din's controls

The ranking is produced **offline** by an AI pipeline on a fixed weekly prompt, emitting a **draft edition as JSON** for import.

**POC shape — start much leaner (Din's external-AI feedback, 2026-12-28):** the cheapest viable setup first; scale only after validating quality and traction.

1. **Research (1–2 Flash passes with search/grounding)** — gather the week's events **only for active/notable countries** (Top 10 / Red Zone incumbents, big movers, countries in major headlines), with sources. Quiet countries carry their baseline forward; no research spend on countries where nothing happened.
2. **Score & synthesize (1 Pro pass)** — scores the §7.3 components from the research plus last edition, checks plausibility/bias/Red Zone membership inline (critic folded into the prompt), and outputs the final draft JSON: component scores, derived ranks/zones, movement, blurbs for Top 10 / Red Zone / big movers, sources, confidence.

**Scale-up path (post-validation):** split research into regional/theme researcher agents, add a separate scorer, critic/red-team, and editor synthesizer as distinct passes. The JSON draft format stays identical, so scaling the pipeline never touches the app.

**Deterministic aggregation:** once component scores exist, everything else is fixed computation in code — Din's weights, nudges, sorting, buckets, Red Zone. The AI scores and justifies; it does not freely "decide the ranking." Results are reproducible, comparable week to week, and auditable.

**Din's controls (admin):**
- **Weights:** multipliers per component; changing them recomputes the draft instantly, before publish.
- **Push / pull (nudges):** a manual score adjustment for a specific country (+/− points), stored as an override with a reason, applied **before** ranking. Applies to the current edition; can be marked persistent.
- Din never edits ranks directly — he tunes the system and intervenes surgically.

### 7.6 Publishing and audit

- **Admin preview:** full diff vs. previous edition — risers/fallers, component scores, rationales, sources, low-confidence flags, proposed Red Zone with distress justification.
- **Atomic publish:** one approval swaps the live edition in a single transaction; no partial states. Published editions are immutable (§6).
- **Audit trail:** each edition stores the source JSON, weights, overrides, and reasons — any country's position can be reconstructed exactly.

### 7.8 AI provider and budget estimate — Gemini

**Provider: Gemini** (Din, 2026-12-28). Din has a consumer Gemini subscription at ₪40/month; that subscription likely does **not** include API usage — the Gemini API is billed separately per token. **Verify at setup** before relying on either.

**POC pipeline shape (§7.5) and model tiers:**

| Stage | Passes | Model tier | Why |
|---|---|---|---|
| Research (active/notable countries only) | 1–2 with search/grounding | Flash | Cheap, fast event gathering with sources |
| Score + critic check + synthesize JSON draft | 1 | Pro | Judgment-heavy scoring, blurbs, consistency |

**Estimated POC weekly volume:** ~0.3–1M input tokens + ~0.1–0.2M output tokens per edition — an order of magnitude below a full multi-agent sweep, because quiet countries are not researched.

**Estimated POC cost at December 2026 API prices** (Flash ≈ $0.5–1.5/M input; Pro ≈ $2/M input, $12/M output): roughly **$1–4/week, i.e. ~$5–15/month**, plus any search/grounding fees. The earlier full-pipeline estimate ($20–80/month for ~2–5M input tokens/week across ~6 researchers + scorer/critic/editor) is the **scale-up ceiling**, not the starting point — unjustified for a POC with zero revenue. **All figures are estimates to verify against current Gemini API pricing at setup** — prices and grounding fees change.

**Scale on evidence:** measure quality and actual token spend over the first editions; split researchers by region/theme and add separate critic/editor passes only if quality or traction demands it. The JSON draft format (§7.6) stays identical regardless of pass count, so scaling the pipeline never touches the app.

### 7.7 Methodology document (before PR4)

A dedicated document will define: the scoring rubric per component with anchor examples; valence rules for Prominence; distress severity ladder; shock magnitude thresholds and decay constants; movement-cap calibration; and a **calibration set** of test cases the algorithm must get right (quiet-stable New Zealand in the middle; the Cuba shock scenario both ways; a failed state pinned in the Red Zone; a superpower's bad week costing places but not collapsing). Backtesting on a few historical weeks before launch.

## 8. Users' Power Ranking — ballot design

**Question:** Top 3, Top 5, or Top 10 — and how does a user actually rank?

| Ballot | Pros | Cons |
|---|---|---|
| Top 3 | Zero friction | Too shallow: weak signal, boring aggregate, nothing to share |
| Top 5 | Low friction, familiar | Limited differentiation; mid-tier countries never surface |
| **Top 10** | Rich signal, real debate, shareable "my Top 10 vs. the official" | More effort; drop-off risk |

**Decision (Din, 2026-12-28): ordered Top 5 ballot only, for now — lighter.** Users influence the product in two places: their Top 5 ballot here, and stance voting in Conflicts. A Top 10 ballot remains a possible later upgrade if completion rates and demand justify it; the data model stores `position` generically so extending to 10 needs no migration.
- UX: search-or-tap to add countries **in order** (first tap = #1); suggestion chips seeded from the official Top 10 and trending movers; drag (or tap arrows) to reorder; one-tap remove. Five picks, submit.
- Scoring: positional points with a top-heavy curve — **5-4-3-2-1** — so #1 picks matter most.
- **Output is a Users' Top 10 leaderboard** aggregated from all Top 5 ballots — a Top 5 ballot still yields a Top 10 crowd ranking.
- **Vote counts are hidden:** do not display raw votes/ballots per country or total ballot count. Early on, a single ballot visibly shifting the live Top 10 is fine and fun — it encourages engagement while the site is growing; showing tiny counts would only undersell it.
- One ballot per voter per edition (anonymous signed cookie, §11), editable until the next edition publishes; aggregate updates within seconds.
- After submitting: side-by-side card, "Your Top 5 vs. Official" — the main share artifact.

## 9. MVP scope / non-goals

**In MVP:** the three tabs; home layout per §4; country page with history graph (§6); country search; admin draft import, preview diff, weights, nudges, atomic publish; OG/share.

**Out of MVP:** user accounts; comments/forums; native mobile apps; in-app AI (ranking runs offline and is imported); ads; multi-language.

## 10. Data model (sketch)

| Table | Key fields |
|---|---|
| `countries` | `code` (ISO alpha-2 or curated code, PK), `name`, `included` (bool), `inclusion_note` |
| `ranking_editions` | `id`, `published_at`, `status` (`draft`/`live`/`archived`), `weights` (JSON), `source_json` |
| `ranking_entries` | `edition_id`, `country_code`, `score`, `components` (JSON), `rank`, `zone`, `movement`, `blurb`, `confidence` |
| `score_overrides` | `edition_id`, `country_code`, `delta`, `reason`, `persistent` |
| `conflicts` / `conflict_sides` | `id`, `title`, `status`, `summary` / `label`, `country_code` |
| `conflict_votes` | `conflict_id`, `side_id` (incl. Neither), `voter_hash`, `created_at` |
| `user_ballots` / `user_ballot_entries` | `edition_id`, `voter_hash` / `country_code`, `position` (1–5 for now; schema allows extension) |

Rules: exactly one live edition at a time; published editions immutable; scores/components never exposed via public API; exact rank stored for every country in every edition (powers §6 graphs even where §4 hides it).

## 11. Anti-abuse, architecture, flags

- **No accounts; lightweight anti-abuse only (MVP):** `voter_hash` from signed cookie; one vote per conflict, one ballot per edition (editable); rate limiting on writes; honeypot + minimum form time. **No IP blocking and no strict auth upfront** — Conflicts voting is a traffic/engagement engine, not a scientific poll; being brigaded would be an optimistic "good problem to have," and aggressive IP hashing falsely blocks legitimate mobile/NAT users. Percentages may be shown for Conflicts; Users' Ranking vote/ballot counts stay hidden (§8). Harden (sign-in, stronger checks) only if real abuse appears.
- **Go monolith:** `net/http` + `html/template` + HTMX, hand-written CSS, no Tailwind/Node/CDN. Full server-side rendering — fast and SEO-friendly. PostgreSQL + `pgx`, no ORM. Single-service deploy (Render or similar).
- **Flags:** frame C (3:2, blurred backdrop, whole flag centered); pre-generated WebP 480/960 in git (~15 MB / 254); PNG masters in private archive. **Home-screen performance:** all flags below the fold use `loading="lazy"`, and bucket flag grids use a small **160px/240px thumbnail derivative** — ~130 flags at 480px would weigh 2–4 MB if loaded eagerly. Share/OG images generated once at edition publish, never per visitor request.
- **QA:** spec criteria + Playwright harness + screenshots in every PR; Din merges.

## 12. SEO / virality and delivery sequence

- Clean URLs per country and edition (`/country/il`, `/ranking/2026-w01`), full OG tags, Top 10 share poster, "my ballot vs. official" card after submitting (§8).
- Fixed weekly cadence = a reason to return; Red Zone and big movers are the weekly argument.

| Stage | PR | Content |
|---|---|---|
| — | Infra #1 + clean-history | Infra #1 merged 2026-12-28; **next step** — Din pulls, runs clean-history script (dry-run, then execute); PR0 starts only after (§2) |
| 0 | PR0 | Go skeleton + CI + QA harness + flag WebP import |
| 1 | PR1 | Data model + curated country seed (§5) |
| 2 | PR2 | Official Ranking home (§4) + country page with history graph (§6) + search (read-only) |
| 3 | PR3 | Admin: draft JSON import, preview diff, weights, nudges, atomic publish |
| — | Methodology doc | Ranking rubric + calibration set (§7.7), before PR4 |
| 4 | PR4 | Offline AI pipeline (prompts + JSON schema + weekly run) |
| 5 | PR5 | Conflicts + voting |
| 6 | PR6 | Users' Ranking (Top 5 ballot, §8) |
| 7 | PR7 | OG + share poster + SEO polish |

## 13. Open decisions

1. ~~Exact rank on country page~~ — **settled:** exact rank + graph on country page and in search; home buckets stay unranked; numeric scores never exposed anywhere (§6.1).
2. **Component weights and ranges** — §7.3 is a starting proposal; calibrated in the methodology document (§7.7).
3. **Gemini API setup** — verify consumer subscription vs. API billing and current per-token/grounding prices; confirm weekly budget against the §7.8 estimate.
4. **Domain** — name is **power-ranking**; domain chosen later, temporary domain/hosting for now.
5. **Country-list criteria** — to be worked on later (§5); seed list reviewed in PR1.
6. **Publish day** — not relevant yet (Din, 2026-12-28); weekly cadence is settled.

## 14. Measurable acceptance criteria (MVP)

1. Ranking page < 1.5 s on simulated 4G; **initial-viewport weight (HTML/CSS/JS + above-the-fold flags) < 500 KB**; below-the-fold flags lazy-loaded (`loading="lazy"`, verified in QA), bucket grids served from 160px/240px thumbnails.
2. Every flag WebP ≤ 50 KB at card size, thumbnails ≤ 15 KB, frame C, uncropped.
3. Draft JSON import + preview + atomic publish from admin in < 10 minutes, including weights and nudges.
4. Weight/nudge changes recompute ranks deterministically — same input, same output; covered by tests.
5. Bucket membership matches §4 zone map for the seeded country count; within-bucket order is alphabetical (tested — no rank leakage).
6. No public endpoint exposes scores, components, `voter_hash`, or IPs.
7. Duplicate vote/ballot from the same voter is rejected or replaces; Users' Ranking updates < 5 s after submission.
8. Country history graph renders correctly from stored editions (seeded multi-edition fixture); past editions browsable.
9. Valid OG tags for every country/edition; QA harness green at 3 phone sizes + desktop, zero console errors.
10. Every edition fully reconstructible from its audit trail (JSON + weights + overrides).
