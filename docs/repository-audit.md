# Repository audit — 2026-12-28

Inventory of `DinYehoshua/power-ranking` at commit
`496bc6e07639f90b84651c9e2d9969e175dcf57a` (2 commits, no pull requests),
taken before PR0 so infrastructure decisions rest on measured facts.

## What exists

| Path | Count | Size | Notes |
| --- | ---: | ---: | --- |
| `flags/svg/` | 254 SVG | 3.9 MB | Source flags, ISO-style codes, incl. territories, `gb-eng`/`gb-nir`/`gb-sct`/`gb-wls`, `xk`, `ps`, `tw`, `eh` |
| `flags/png_ready/` | 254 PNG | 649 MB | Generated distressed masters, 2048px wide, 1.2–5.1 MB each |
| `grunge_texture.jpg` | 1 | 10.6 MB | 7680×4302 parchment texture used by the renderer |
| `ccc.jpg` | 1 | 0.12 MB | Alternate scratch texture, referenced by no code |
| `test_fort_knox.png`, `test_metadata.png` | 2 | 6.0 MB | Renderer test outputs (JP, IS) with embedded copyright metadata |
| `render_flag.py` | 838 lines | — | Weathering pipeline: color boost, weave, parchment, grunge multiply, spotlight, vignette, watermarks, PNG metadata |
| `batch_process.py` | 233 lines | — | Parallel batch wrapper |
| `README.md`, `requirements.txt`, `.gitignore` | — | — | README described an older renderer version |

Every SVG has exactly one matching PNG and vice versa. Sampled masters
(IL, US, UA, RU, CN, NP, CH) look consistently weathered, with a small
corner watermark. Aspect ratios vary widely (CH is square, NP is portrait),
so the UI and any web derivatives must not assume a 3:2 flag.

## Duplicates

No duplicated filenames. Three groups of byte-identical flags are
legitimate — the territories use the same flag as their parent state:

- `bv` = `no` = `sj` (Bouvet Island / Norway / Svalbard and Jan Mayen)
- `fr` = `mf` (France / Saint Martin)
- `um` = `us` (U.S. Minor Outlying Islands / United States)

These stay; the country list, not the asset folder, decides which codes the
ranking actually uses.

## Problems found

1. **Repository weight.** A full clone downloads ~650 MB, almost all of it
   generated PNG masters. Deleting them in a new commit does not shrink a
   clone, because the blobs remain in history. Fixing this properly means
   either a history rewrite / fresh root commit (cheap now: 2 commits, no
   PRs; expensive later) or Git LFS. **Decision required before PR0.**
2. **Masters are not web assets.** At 2048px and ~2.5 MB each they cannot be
   served to browsers. Measured on samples: an 800px WebP derivative is
   29–57 KB and a 480px one is 11–19 KB, so both sizes for all 254 flags
   total roughly 14 MB.
3. **Reproducibility is unverified.** The sampled `png_ready` files carry no
   PNG metadata, while the current renderer embeds copyright/software
   metadata (as the two test outputs show). The masters were therefore
   produced by an earlier renderer version or post-processed. Regenerating
   with the current script may change the artwork; verify on a few flags
   before treating the masters as disposable.
4. **Hardcoded local paths.** `batch_process.py` pointed at one machine's
   absolute paths and a fixed venv interpreter, and required `tqdm`, which
   was missing from `requirements.txt`. Fixed in the infrastructure PR:
   relative defaults, CLI options, standard-library progress output.
5. **Stale documentation.** The README described blend modes and defaults
   the current renderer no longer has, claimed an MIT license with no
   `LICENSE` file, and omitted SciPy/CairoSVG. Rewritten in the
   infrastructure PR. Asset sources and rights are still unrecorded.
6. **No tests, no CI, no verification process.** Added in the
   infrastructure PR (unit tests, asset audit, spec template). The CI
   workflow file is prepared separately because pushing workflow files
   needs an extra GitHub permission.

## Proposed target structure

```text
cmd/server/            Go entry point            (PR1)
internal/              app, domain, store        (PR1+)
web/templates/         server-rendered templates (PR2+)
web/static/            CSS, JS, flag derivatives (PR2+)
assets/flags/svg/      source flags (kept in git, 3.9 MB)
assets/textures/       renderer textures
tools/flags/           renderer + batch + audit scripts
docs/                  product, design, verification, decisions
qa/                    Playwright harness and specs
tests/                 pipeline unit tests
```

Generated PNG masters do not belong in ordinary git history under this
structure; they live in a release artifact or object storage, and the build
produces the WebP derivatives the site serves. Moving files into this
structure involves deletions/renames of binaries, which the current push
tooling cannot do — that step is either a local git operation by the owner
or part of the history-rewrite decision in problem 1.

## Open decisions

- Asset storage: fresh history without masters (recommended), Git LFS, or
  keep as is. Includes where the master archive is backed up.
- Whether `ccc.jpg` and the two test outputs are kept as examples or removed.
- Flag SVG and texture sources/licenses, and the repository license.
- Product decisions for PR0 (cadence, exact-rank count, user list size,
  audience/language, name/domain) — proposed, not yet approved.
