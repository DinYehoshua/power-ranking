#!/usr/bin/env python3
"""Audit the committed flag derivatives against the PR0 acceptance limits.

Every served flag must be frame C (exact 3:2) and within its size budget:
480px <= 50 KB (plan card budget), 960px <= 160 KB (hero),
thumbnails (160/240px) <= 15 KB. Budgets relaxed by Din's decision
2026-12-29: the home page is light (Top 10 + contenders + Red Zone),
so detailed flags keep their quality; revisit only if weight bites.
Prints per-size counts, max/mean bytes and every violation; exits 1 if any
file violates dimensions or budget, or if a size is missing for a flag.

Usage: python3 tools/audit_derivatives.py
Requires Pillow.
"""

import sys
from pathlib import Path

from PIL import Image

ROOT = Path(__file__).resolve().parent.parent
FLAGS_DIR = ROOT / "web" / "static" / "flags"

# width -> (expected height, max bytes)
LIMITS = {
    960: (640, 160_000),
    480: (320, 50_000),
    240: (160, 15_000),
    160: (107, 15_000),  # 160*2/3 = 106.67; generator rounds to 107
}


def main() -> int:
    violations: list[str] = []
    by_width: dict[int, list[int]] = {w: [] for w in LIMITS}
    codes: dict[int, set[str]] = {w: set() for w in LIMITS}

    for path in sorted(FLAGS_DIR.glob("*.webp")):
        stem = path.name.removesuffix(".webp")
        code, _, width_s = stem.rpartition("-")
        if not width_s.isdigit() or int(width_s) not in LIMITS:
            violations.append(f"{path.name}: unexpected derivative name")
            continue
        width = int(width_s)
        expected_h, max_bytes = LIMITS[width]
        size = path.stat().st_size
        by_width[width].append(size)
        codes[width].add(code)
        with Image.open(path) as img:
            if img.size != (width, expected_h):
                violations.append(
                    f"{path.name}: dimensions {img.size}, want {(width, expected_h)}")
        if size > max_bytes:
            violations.append(f"{path.name}: {size} bytes > {max_bytes} budget")

    all_codes = set().union(*codes.values()) if codes else set()
    for width in LIMITS:
        missing = all_codes - codes[width]
        if missing:
            violations.append(
                f"{width}px: missing for {len(missing)} flags "
                f"(e.g. {sorted(missing)[:5]})")

    for width in sorted(LIMITS, reverse=True):
        sizes = by_width[width]
        if sizes:
            print(f"{width}px: n={len(sizes)} max={max(sizes)} B "
                  f"mean={sum(sizes) / len(sizes):.0f} B "
                  f"total={sum(sizes) / 1e6:.2f} MB budget={LIMITS[width][1]} B")
        else:
            print(f"{width}px: n=0 (none present)")

    if violations:
        print(f"\n{len(violations)} violation(s):")
        for v in violations:
            print(f"  - {v}")
        return 1
    print("\nAll derivatives within budget, exact 3:2 frame.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
