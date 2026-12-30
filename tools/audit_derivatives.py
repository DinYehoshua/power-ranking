#!/usr/bin/env python3
"""Audit the committed flag derivatives (treatment F, Din 2026-12-29/30).

Every served flag is a transparent natural-shape WebP: exact requested
width, height following the source SVG's natural aspect (Nepal stays
non-rectangular, Switzerland stays square), weathering clipped to the
flag shape. Checks, for every code in assets/flags/svg:
  - all four widths present (160/240/480/960)
  - exact width, aspect within 2% of the source SVG
  - size budgets: thumbnails (160/240px) <= 15 KB, 480px <= 50 KB,
    960px <= 160 KB (budgets relaxed by Din's decision 2026-12-29)
One documented budget exception: va (Vatican) — detailed square emblem,
53.9 KB at 480px and 205.1 KB at 960px; the Vatican is excluded from
the ranking, so it is never a hero/card flag. Any other violation
exits 1.

Usage: python3 tools/audit_derivatives.py
Requires Pillow.
"""
import re
import sys
from pathlib import Path

from PIL import Image

ROOT = Path(__file__).resolve().parent.parent
FLAGS_DIR = ROOT / "web" / "static" / "flags"
SVG_DIR = ROOT / "assets" / "flags" / "svg"

# width -> max bytes
LIMITS = {960: 160_000, 480: 50_000, 240: 15_000, 160: 15_000}
BUDGET_EXCEPTIONS = {"va"}  # see docstring


def svg_aspect(path: Path) -> float | None:
    text = path.read_text(errors="ignore")[:3000]
    mw = re.search(r'\bwidth="([0-9.]+)"', text)
    mh = re.search(r'\bheight="([0-9.]+)"', text)
    if not mw or not mh:
        return None
    return float(mw.group(1)) / float(mh.group(1))


def main() -> int:
    violations: list[str] = []
    exceptions: list[str] = []
    by_width: dict[int, list[int]] = {w: [] for w in LIMITS}

    codes = sorted(p.stem.lower() for p in SVG_DIR.glob("*.svg"))
    if not codes:
        print(f"No source SVGs in {SVG_DIR}")
        return 1

    for code in codes:
        aspect = svg_aspect(SVG_DIR / f"{code}.svg")
        for width, max_bytes in LIMITS.items():
            path = FLAGS_DIR / f"{code}-{width}.webp"
            if not path.exists():
                violations.append(f"{path.name}: missing")
                continue
            size = path.stat().st_size
            by_width[width].append(size)
            with Image.open(path) as img:
                if img.width != width:
                    violations.append(
                        f"{path.name}: width {img.width}, want {width}")
                if aspect is not None:
                    got = img.width / img.height
                    if abs(got - aspect) / aspect > 0.02:
                        violations.append(
                            f"{path.name}: aspect {got:.3f}, "
                            f"source SVG {aspect:.3f}")
            if size > max_bytes:
                note = f"{path.name}: {size} bytes > {max_bytes} budget"
                if code in BUDGET_EXCEPTIONS:
                    exceptions.append(note)
                else:
                    violations.append(note)

    # Nepal must carry real transparency; Switzerland must be square.
    with Image.open(FLAGS_DIR / "np-480.webp") as img:
        if "A" not in img.getbands() or img.getchannel("A").getextrema()[0] > 10:
            violations.append("np-480.webp: no real transparency")
    with Image.open(FLAGS_DIR / "ch-480.webp") as img:
        if img.size != (480, 480):
            violations.append(f"ch-480.webp: dimensions {img.size}, want (480, 480)")

    for width in sorted(LIMITS, reverse=True):
        sizes = by_width[width]
        if sizes:
            print(f"{width}px: n={len(sizes)} max={max(sizes)} B "
                  f"mean={sum(sizes) / len(sizes):.0f} B "
                  f"total={sum(sizes) / 1e6:.2f} MB budget={LIMITS[width]} B")
    if exceptions:
        print("\nDocumented budget exception(s):")
        for e in exceptions:
            print(f"  - {e}")
    if violations:
        print(f"\n{len(violations)} violation(s):")
        for v in violations:
            print(f"  - {v}")
        return 1
    print("\nAll derivatives present, natural aspect, within budget "
          "(documented exceptions aside).")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
