# Flag derivatives — treatment F (transparent, natural shape)

Settled direction (Din, 2026-12-29/30): flags render on a transparent
background at their natural aspect ratio, weathering clipped to the
flag's own shape, with a subtle shape-following shadow from CSS. No
3:2 frame, no blurred backdrop (that was treatment C, superseded).

The PNG masters live in Din's private archive, outside git, so
generation is a local step Din runs; the resulting WebP derivatives
are committed under `web/static/flags/`.

## Run it

```sh
pip install Pillow cairosvg
# unzip the masters archive somewhere local first, then:
python3 tools/flags/make_transparent_flags.py \
    --masters-dir ~/power-ranking-masters/png_ready \
    --svg-dir assets/flags/svg \
    --output-dir web/static/flags
```

Options: `--only il np ch` for a few codes, `--widths 160 240 480 960`
(default), `--force` to regenerate existing files.

## How it works

For each `<code>.svg`, the SVG is rasterised and its alpha channel
becomes the flag-shape mask. The distressed PNG master supplies the
weathered colours and is clipped by that mask, so weathering exists
only inside the flag shape (Nepal stays non-rectangular, Switzerland
stays square). Output is `<code>-<width>.webp` with alpha; height
follows the natural aspect.

If a master is missing, the script falls back to flat SVG colours and
prints a warning listing those codes — check the output before
committing.

## Expected result

One set of alpha WebP files per flag at 160/240/480/960px wide,
natural aspect, transparent outside the flag shape. The site already
presents flags for treatment F (no border/plate, drop-shadow); when
these assets land, only the files under `web/static/flags/` change.

## Somaliland (xs) — no master in the archive

`assets/flags/svg/xs.svg` is the public-domain Wikimedia Commons
flag (File:Flag of Somaliland.svg, Government of Somaliland,
1200x600). There is no distressed PNG master for it, so generate
one with the same engine and texture as the other masters, then
the derivatives:

```sh
pip install Pillow cairosvg numpy
mkdir -p /tmp/xs-masters
python3 tools/flags/render_flag.py \
    --input assets/flags/svg/xs.svg \
    --texture assets/textures/grunge_texture.jpg \
    --output /tmp/xs-masters/xs.png --no-watermark
python3 tools/flags/make_transparent_flags.py \
    --masters-dir /tmp/xs-masters \
    --svg-dir assets/flags/svg \
    --output-dir web/static/flags --only xs
```

Expected: `xs-160/240/480/960.webp` at 2:1 (160x80 … 960x480).
Commit those four files, then update
`TestCountryRegistryFlagAssets` in countries_test.go to require
zero missing assets.
