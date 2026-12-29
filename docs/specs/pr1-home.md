# Spec — PR1 home screen foundation

## Feature

The Official Ranking home screen, rendered from a hand-written sample
edition (56 entries, mock data, clearly labelled). Light serif-atlas
design per the 2026-12-29 decisions: big #1 hero, ranked cards 2–7,
ranks 8–10 three across, Knocking on the Door (11–15), The Chasing Pack
chips (16–24), On the Edge (5), and Rock Bottom — the exact bottom five
with true end ranks, editorial break on the same paper, red only in
title/numerals.

Revised 2026-12-30 per Din's review of the first cut:

- Tabs are a single bar on one row (no round pills, no wrapping).
- Main title is a one-line statement — "The countries holding power
  right now." — no question, no "hottest".
- No intro paragraph up top: the #1 hero is immediate; the explanation
  ("How to read this") sits at the bottom, below Rock Bottom.
- No Middle / Under Pressure buckets: home focuses on the Top 15,
  Chasing Pack, On the Edge and Rock Bottom. Middle entries stay in the
  edition data (exact ranks, future country pages), just not rendered.
- Flag treatment F presentation (see below).
- Review screenshots are per zone, not one long full-page image,
  including a masthead+tabs shot.
- Knocking on the Door is two deliberate rows on phone: 2 over 3
  (Din 2026-12-30), not free-wrap grouping.
- Transparent-flag generation script prepared at
  `tools/flags/make_transparent_flags.py` (+ README) for Din to run
  locally from the masters archive; no generated assets claimed.

Deliberately not in this PR: ranking algorithm, database, final country
list, country pages, Conflicts/Users' tabs, admin/AI pipeline. The sample
edition is not the country seed; the country set is decided later.

Flag treatment: transparent natural-shape flags (treatment F) are the
settled direction, but those derivatives are not in the repo yet
(production generation from the masters archive is still pending — asset
need: alpha WebP, natural aspect, weathering clipped to flag shape).
Until they land, CSS approximates F on the existing framed derivatives:
no border, no background plate, no box-shadow frame, shape-following
`drop-shadow` instead. When the transparent assets arrive, only the
asset path changes; the presentation rules stay.

## Screens and states touched

Home only: header/tabs, masthead, hero, cards, trio, chips, Rock Bottom,
bottom explanation; 404 restyled by the same CSS. No interactive states
yet.

## Acceptance criteria (measurable)

| # | Criterion | How it is checked | Result |
|---|---|---|---|
| 1 | `go vet ./...` + `go test ./...` pass | command output | see PR |
| 2 | Zones exact: 1/6/3/5/9/5/5 entries; chip sections alphabetical (no rank leakage); Rock Bottom ranks 52–56; no Middle/Under Pressure rendered | `edition_test.go` | see PR |
| 3 | No score anywhere in the rendered home | test + QA text check | see PR |
| 4 | Zero console errors, no horizontal overflow, no external requests at 360/390/412 + desktop | `cd qa && npm run qa` | see PR |
| 5 | Below-hero flags lazy-loaded; initial transferred weight < 500 KB | QA harness | see PR |
| 6 | Section titles present (Top 10, Knocking on the Door, The Chasing Pack, On the Edge, Rock Bottom + subtitle); "hottest"/Middle/Under Pressure absent | test + QA harness | see PR |
| 7 | Tabs one bar, one row, no wrap at every viewport (Din 2026-12-30) | QA harness tab-top assertion | see PR |
| 8 | No intro before #1: hero starts within first 60% of viewport height; explanation below Rock Bottom | QA harness | see PR |
| 9 | Flag treatment F presentation: border 0, transparent background, no box-shadow, drop-shadow present | QA harness computed-style assertion | see PR |
| 10 | Screenshots per zone (`zone-*.png`, incl. `zone-masthead-tabs.png`) + 3 phone sizes + desktop; no long full-page shot | QA artifacts | see PR |
| 11 | Knocking on the Door rows are [2,3] at phone widths | QA harness row-count assertion | see PR |
| 12 | Main title one line at phone widths, statement not question (no "?") | QA harness h1 assertion | see PR |
| 13 | Transparent-flag script exists with README run instructions; `--help` works without cairosvg installed | `tools/flags/` | see PR |

Din's review comments become permanent generic QA checks (criteria 7–12),
so the same note never has to be given twice.

## Out of scope

Algorithm, country-list finalisation, transparent-flag production,
country pages/search, voting, share/OG.

## Evidence

Per-zone screenshots and QA output attached to the PR. Not verified:
real-device touch/safe-area (no fixed chrome; Din's phone check on
merge); transparent flag assets pending (CSS approximation documented
above).

Design line (Din 2026-12-30): colonial era / Age of Empires inspired —
aged paper, engraved double rules, brass and sepia, cartographic
ornaments, serif display — applied tastefully to masthead, tab bar and
section rules without hurting readability or the immediate hero.
