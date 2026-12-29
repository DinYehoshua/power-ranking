# Decisions

Settled decisions, newest first. Proposals that are not yet approved do not
belong here; they live in the PR or conversation that proposed them.

## 2026-12-29 — Home section names and flag treatment

- **Rock Bottom.** The exact bottom five are named Rock Bottom (subtitle:
  "the five failing states of the week"), superseding Red Zone. The
  section breaks editorially with a large serif title and rules on the
  same paper background; no tinted fill. Numerals are true ranks from
  the end (of 170 ranked entities, the worst shows 170).
- **The Chasing Pack.** The chips section below the five close
  contenders covers roughly ranks 16-24 — a respectable top section,
  not the true middle — so it is named The Chasing Pack, at most three
  rows of flag-and-name chips.
- **Transparent flags (treatment F).** Flags are presented with a
  transparent background and a uniform subtle shadow that follows the
  flag's shape; the shadow is the frame. This supersedes frame
  treatment C below, whose blurred backdrop looked unpleasant in a real
  grid. Production derivatives clip the weathering to the flag shape
  via an alpha mask from the source SVG; the corner watermark is
  dropped.

## 2026-12-28 — Flag frames and asset storage

- **Frame treatment C.** Every flag is presented in a fixed 3:2 frame: a
  blurred, darkened cover-crop of the flag fills the frame and the whole
  flag sits centered and uncropped on top. Cover-cropping the flag itself
  was rejected because it cuts flags such as Switzerland's and Nepal's;
  plain contain on a dark background was rejected for the empty sides.
  PR0 mockups still validate the treatment in real list/card layouts.
- **Web derivatives in git.** Framed WebP derivatives (480px and 960px
  wide) are generated ahead of time by `tools/make_web_derivatives.py`,
  committed under `web/static/flags/`, and served as static files with
  long-lived caching. Images are never generated per visitor request.
  The only on-demand generation in the product vision is share/OG images,
  generated once when an edition is published and then cached.
- **Masters in a private archive.** The 2048px PNG masters
  (`flags/png_ready`, 649 MB) leave git history and live in a private
  archive outside the public repository. Source SVGs, the texture and the
  render script stay in git as the recipe that can regenerate masters.
- **Test outputs and unreferenced experiments are removed** (`test_*.png`,
  `ccc.jpg`); the render script and pipeline tests are kept.
