# Spec — PR1 home screen foundation

## Feature

The Official Ranking home screen, rendered from a hand-written sample
edition (56 entries, mock data, clearly labelled). Light serif-atlas
design per the 2026-12-29 decisions: big #1 hero, ranked cards 2–7,
ranks 8–10 three across, Knocking on the Door (11–15), The Chasing Pack
chips (16–24), The Middle / Under Pressure buckets, On the Edge (5),
and Rock Bottom — the exact bottom five with true end ranks, editorial
break on the same paper, red only in title/numerals.

Deliberately not in this PR: ranking algorithm, database, final country
list, country pages, Conflicts/Users' tabs, admin/AI pipeline. The sample
edition is not the country seed; the country set is decided later.

Flag treatment: transparent natural-shape flags (treatment F) are the
settled direction, but those derivatives are not in the repo yet
(production generation from the masters archive is still pending), so
this PR renders the existing framed 3:2 derivatives. Swapping the asset
path later needs no layout change beyond dropping the frame border.

## Screens and states touched

Home only: hero, cards, trio, chips, buckets, Rock Bottom; 404 restyled
by the same CSS. No interactive states yet.

## Acceptance criteria (measurable)

| # | Criterion | How it is checked | Result |
|---|---|---|---|
| 1 | `go vet ./...` + `go test ./...` pass | command output | see PR |
| 2 | Zones exact: 1/6/3/5/9/11/11/5/5 entries; bucket+chip sections alphabetical (no rank leakage); Rock Bottom ranks 52–56 | `edition_test.go` | see PR |
| 3 | No score anywhere in the rendered home | test + QA text check | see PR |
| 4 | Zero console errors, no horizontal overflow, no external requests at 360/390/412 + desktop | `cd qa && npm run qa` | see PR |
| 5 | Below-hero flags lazy-loaded; initial transferred weight < 500 KB | QA harness | see PR |
| 6 | Section titles present in DOM (Top 10, Knocking on the Door, The Chasing Pack, Rock Bottom + subtitle) | QA harness | see PR |
| 7 | Screenshots: 3 phone sizes + desktop, full page + Rock Bottom | QA artifacts | see PR |

## Out of scope

Algorithm, country-list finalisation, transparent-flag production,
country pages/search, voting, share/OG.

## Evidence

Screenshots and QA output attached to the PR. Not verified: real-device
touch/safe-area (no fixed chrome; Din's phone check on merge).
