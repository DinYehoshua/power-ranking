# Power Ranking

A momentum-driven global power ranking for geopolitics and geography fans.
Countries are ranked by prominence, impact and momentum in the current news
cycle — not by static size or wealth — in a weekly edition with exact ranks
at the top, grouped tiers in the middle, and a bottom "Hot Zone".

Planned MVP tabs:

1. **Official Power Ranking** — the weekly editorial ranking, with movement,
   status, a headline and a short explanation per featured country.
2. **Conflicts** — active conflicts with community stance voting.
3. **Users' Power Ranking** — a community ranking aggregated from submitted
   top lists.

## Status

Pre-MVP. The repository currently contains the flag asset pipeline and its
generated assets. Product and design definition (PR0) comes before the Go
application skeleton; see `docs/repository-audit.md` for the current state of
the repository and the infrastructure decisions still open.

## Repository map (current)

```text
render_flag.py        distressed-flag renderer (SVG/PNG -> weathered PNG)
batch_process.py      parallel batch wrapper around render_flag.py
assets/flags/svg/            source flags, one SVG per country/territory code
flags/png_ready/      generated 2048px distressed PNG masters (see audit)
grunge_texture.jpg    parchment/grunge texture used by the renderer
docs/                 audit, verification and (from PR0) product/design docs
tools/                repository maintenance scripts
tests/                unit tests for the pipeline scripts
```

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

Render every flag in parallel (paths default to this repository):

```bash
python3 tools/flags/batch_process.py
python3 tools/flags/batch_process.py --input-dir assets/flags/svg --output-dir output/flags --workers 4
```

Generate the framed WebP derivatives the site serves (fixed 3:2 frame,
blurred flag backdrop, whole flag centered — see `docs/decisions.md`).
Derivatives are generated ahead of time and committed; the site never
generates flag images per visitor request:

```bash
python3 tools/make_web_derivatives.py
```

Audit the asset set (counts, sizes, missing pairs, identical files):

```bash
python3 tools/audit_assets.py
```

Run the tests:

```bash
python3 -m unittest discover -s tests -v
```

## Working method

Changes land as small, reviewable pull requests. Each PR carries a spec with
measurable acceptance criteria and verification evidence (see
`docs/verification.md`). Nothing merges to `main` without the owner's review.

## License

No license has been chosen yet. The flag SVGs, textures and generated assets
must not be assumed reusable until their sources and rights are recorded.
