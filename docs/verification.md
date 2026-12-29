# Verification

How changes to Power Ranking are specified and checked, carried over from the
Friends Football working method: the builder is also the QA, criteria are
measurable, and evidence ships with the pull request instead of arriving as
screenshots and videos after merge.

## Rules

- Every PR states its spec before or with the code: what changes, what
  deliberately does not, and the acceptance criteria below.
- Criteria are measurable (counts, sizes, timings, layout measurements,
  named states), not adjectives.
- Verification runs during the work, not only at the end, and iterates until
  it passes.
- A knowingly missed criterion is reported as a deviation, never counted as
  a pass. Waiving one needs the owner's explicit approval.
- The PR reports what was verified, what was not, and what only a real
  device can settle (touch, animation, native share, safe areas).
- Only the named change is made. Additions beyond it are listed as proposals,
  not folded in silently.
- Nothing merges to `main` without the owner's review.

## Generic criteria (every PR)

| # | Criterion | Method | Result | Evidence |
| --- | --- | --- | --- | --- |
| G1 | Existing tests still pass | test command output | | |
| G2 | New behavior has a test or a measured check | named test/check | | |
| G3 | No unrelated files changed | PR diff review | | |
| G4 | Docs match the new behavior | read the touched docs | | |

## UI criteria (any PR that touches screens, from PR2 on)

- Rendered screenshots at three phone sizes and one desktop size, for every
  state the change touches: empty, loading, error, at/above thresholds,
  longest content, final share output.
- Measured layout: no horizontal scroll, tap targets, alignment edges shared
  across rows, text fit without truncation surprises.
- Contrast measured at the worst point of any gradient or image behind text.
- Every modal/sheet clears fixed navigation with its whole bounds, not only
  its close button.
- Re-entry and transient states: leave and return, reload, direct landing;
  first frame is the right destination, no flash of an intermediate screen;
  slow actions show loading feedback on the control they affect.
- Flag artwork checked against real assets at real aspect ratios, including
  square (CH) and portrait (NP) flags.

## Per-feature spec template

```markdown
## Spec — <feature>

Change:
Not changing:
Open decisions (proposals, not approved):

| # | Criterion | Method | Result | Evidence |
| --- | --- | --- | --- | --- |
| F1 | | | | |

Verified:
Not verified / needs device:
Deviations:
```
