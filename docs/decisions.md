# Decisions

Settled decisions, newest first. Proposals that are not yet approved do not
belong here; they live in the PR or conversation that proposed them.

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
