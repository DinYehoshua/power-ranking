# Per-feature spec template

Copy this file to `docs/specs/<feature>.md` for every PR and fill it in
before or during the build. The PR description carries the filled criteria
table with evidence; see `docs/verification.md` for the method.

## Feature

One paragraph: what changes, for whom, and what deliberately does not change.

## Screens and states touched

List every screen and every state (empty, below/at threshold, error,
loading/transient, re-entry/direct landing, final share output). A state
not listed here is a state QA will not check.

## Acceptance criteria (measurable)

| # | Criterion | How it is checked | Result |
|---|---|---|---|
| 1 | e.g. Home renders with zero console errors at 360/390/412px + desktop | `cd qa && npm run qa` | |
| 2 | e.g. No horizontal overflow; no element collides with fixed chrome | QA harness assertions + screenshots | |
| 3 | e.g. Initial-viewport weight < 500 KB; below-the-fold flags lazy | QA harness measurement | |
| 4 | e.g. No external requests | QA harness request log | |
| 5 | e.g. `go vet ./...` and `go test ./...` pass locally and in CI | Command output + CI check | |

## Out of scope

Explicit non-goals for this PR, so review can tell a deviation from a
decision.

## Evidence

- Screenshots: phone sizes + desktop, every state above.
- Command output for tests/audits, with numbers, not just "pass".
- What could not be verified (real device touch/animation, iOS share,
  safe-area) stated plainly — an unverified criterion is not a pass.
