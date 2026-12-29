#!/usr/bin/env python3
"""Generate 160px/240px flag thumbnails for bucket grids.

Downscales the committed framed 480px WebP derivatives (frame C, exact 3:2)
in web/static/flags/ to <code>-240.webp and <code>-160.webp beside them.
Thumbnails are generated ahead of time and committed, like the 480/960
derivatives; the site never generates flag images per visitor request.

Usage: python3 tools/make_thumbnails.py [--force]
Requires Pillow.
"""

import argparse
import sys
from pathlib import Path

from PIL import Image

ROOT = Path(__file__).resolve().parent.parent
FLAGS_DIR = ROOT / "web" / "static" / "flags"
SIZES = (240, 160)
QUALITY = 80


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--force", action="store_true",
                        help="regenerate even if the thumbnail exists")
    args = parser.parse_args()

    sources = sorted(FLAGS_DIR.glob("*-480.webp"))
    if not sources:
        print(f"no *-480.webp derivatives in {FLAGS_DIR}", file=sys.stderr)
        return 1

    written = skipped = 0
    total_bytes = 0
    for src in sources:
        code = src.name.removesuffix("-480.webp")
        with Image.open(src) as img:
            if img.size != (480, 320):
                print(f"unexpected size {img.size} for {src.name}", file=sys.stderr)
                return 1
            for width in SIZES:
                out = FLAGS_DIR / f"{code}-{width}.webp"
                if out.exists() and not args.force:
                    skipped += 1
                    continue
                # 160px wide cannot be exact 3:2 in whole pixels
                # (160*2/3 = 106.67); round to 107. 240x160 is exact.
                thumb = img.resize((width, round(width * 2 / 3)), Image.LANCZOS)
                thumb.save(out, "WEBP", quality=QUALITY, method=6)
                written += 1
                total_bytes += out.stat().st_size

    print(f"[SUMMARY] {len(sources)} flags x {len(SIZES)} sizes: "
          f"{written} written ({total_bytes / 1e6:.1f} MB), {skipped} skipped")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
