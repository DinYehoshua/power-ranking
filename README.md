# Power Ranking

A momentum-driven global power ranking for geopolitics and geography fans.
Countries are ranked by prominence, impact and momentum in the current news
cycle — not by static size or wealth — in a weekly edition with exact ranks
at the top, grouped buckets in the middle, and Rock Bottom at the bottom.

Planned MVP tabs:

1. **Official Ranking** — the weekly edition: exact Top 10, exact Bottom 5
   (Rock Bottom), buckets in between.
2. **Conflicts** — active conflicts with community stance voting.
3. **Users' Power Ranking** — the crowd ranking aggregated from submitted
   Top 5 ballots.

The full product and technical plan is `docs/plan.md`.

## Status

PR1 home foundation: a Go monolith (`net/http` + `html/template`,
embedded templates/static, hand-written CSS — no Tailwind, Node or CDN
in the app) rendering the Official Ranking home screen from a labelled
sample edition (`edition.go`, mock data): exact Top 10, Knocking on the
Door, The Chasing Pack, buckets, On the Edge and Rock Bottom. No ranking
algorithm or database yet; see `docs/specs/pr1-home.md` and the delivery
sequence in `docs/plan.md`.

## Run

Requires Go 1.23+.

```bash
go run .
# listening on :8080 (override with PORT)
```

## Repository map

```text
main.go               server: routes, templates, static flag serving
web/templates/        html/template pages (home, 404)
web/static/css/       hand-written CSS
web/static/flags/     framed WebP derivatives the site serves (480/960 + thumbnails)
assets/flags/svg/     source flags, one SVG per country/territory code
assets/textures/      grunge texture used by the renderer
tools/flags/          distressed-flag renderer (SVG -> weathered PNG master)
tools/                derivative/thumbnail generation and asset audits
qa/                   Playwright QA harness (dev-only)
docs/                 plan, verification method, audits, decisions
tests/                unit tests for the pipeline scripts
```

PNG flag masters live in a private archive outside git. Derivatives are
generated ahead of time and committed; the site never generates flag images
per visitor request.

## Flag pipeline

Requires Python 3.10+ and the packages in `requirements.txt`. CairoSVG also
needs the system Cairo library (for example `brew install cairo` on macOS).

Render one flag:

```bash
python3 tools/flags/render_flag.py \
  --input assets/flags/svg/il.svg \
  --texture assets/textures/grunge_texture.jpg \
  --output output/il.png
```

Generate the framed WebP derivatives (fixed 3:2 frame, blurred flag
backdrop, whole flag centered — see `docs/decisions.md`) and the
160px/240px thumbnails used by bucket grids:

```bash
python3 tools/make_web_derivatives.py
python3 tools/make_thumbnails.py
python3 tools/audit_derivatives.py   # dimensions + size budgets
python3 tools/audit_assets.py        # counts, sizes, missing pairs
```

## Tests and QA

```bash
go vet ./... && go test ./...
python3 -m unittest discover -s tests -v
cd qa && npm install && npm run qa   # phone/desktop screenshots + assertions
```

## Working method

Changes land as small, reviewable pull requests. Each PR carries a spec with
measurable acceptance criteria and verification evidence (see
`docs/verification.md` and `docs/qa-spec-template.md`). Nothing merges to
`main` without the owner's review.

## License

No license has been chosen yet. The flag SVGs, textures and generated assets
must not be assumed reusable until their sources and rights are recorded.
