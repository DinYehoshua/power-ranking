#!/usr/bin/env python3
"""Audit the flag asset set.

Reports counts, total sizes, codes missing an SVG or PNG counterpart, and
groups of byte-identical files. Exits non-zero when the SVG and PNG code
sets differ, so it can gate CI once the asset layout is settled.

Usage:
    python3 tools/audit_assets.py [--root PATH]
"""

import argparse
import hashlib
import sys
from collections import defaultdict
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parent.parent


def collect(directory: Path, suffix: str) -> dict:
    """Map flag code -> file path for one asset directory."""
    if not directory.is_dir():
        return {}
    return {
        path.stem: path
        for path in sorted(directory.iterdir())
        if path.is_file() and path.suffix.lower() == suffix
    }


def identical_groups(files: dict) -> list:
    """Groups of codes whose files are byte-identical."""
    by_hash = defaultdict(list)
    for code, path in files.items():
        digest = hashlib.sha256(path.read_bytes()).hexdigest()
        by_hash[digest].append(code)
    return sorted(
        sorted(codes) for codes in by_hash.values() if len(codes) > 1
    )


def total_mb(files: dict) -> float:
    return sum(path.stat().st_size for path in files.values()) / 1_000_000


def audit(root: Path, svg_dir: Path = None, masters_dir: Path = None) -> int:
    svg_dir = svg_dir or root / "assets" / "flags" / "svg"
    if not svg_dir.is_dir():  # pre-restructure layout
        svg_dir = root / "flags" / "svg"
    masters_dir = masters_dir or root / "flags" / "png_ready"
    for label, directory in (("SVG", svg_dir), ("masters", masters_dir)):
        if not directory.is_dir():
            print(
                f"{label} directory not present: {directory} "
                "(partial/sparse checkout, or masters in the private archive?)"
            )
            return 2
    svgs = collect(svg_dir, ".svg")
    pngs = collect(masters_dir, ".png")

    print(f"SVG source flags:  {len(svgs):4d} files, {total_mb(svgs):8.1f} MB")
    print(f"PNG masters:       {len(pngs):4d} files, {total_mb(pngs):8.1f} MB")

    missing_png = sorted(set(svgs) - set(pngs))
    missing_svg = sorted(set(pngs) - set(svgs))
    if missing_png:
        print(f"Codes without PNG: {', '.join(missing_png)}")
    if missing_svg:
        print(f"Codes without SVG: {', '.join(missing_svg)}")

    for label, files in (("SVG", svgs), ("PNG", pngs)):
        for group in identical_groups(files):
            print(f"Identical {label} files: {' = '.join(group)}")

    if missing_png or missing_svg:
        print("FAIL: SVG and PNG code sets differ")
        return 1
    print("OK: every code has both an SVG source and a PNG master")
    return 0


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--root",
        type=Path,
        default=REPO_ROOT,
        help="Repository root (default: this repo)",
    )
    parser.add_argument("--svg-dir", type=Path, default=None)
    parser.add_argument(
        "--masters-dir",
        type=Path,
        default=None,
        help="PNG masters directory (default: flags/png_ready staging)",
    )
    args = parser.parse_args()
    return audit(args.root, args.svg_dir, args.masters_dir)


if __name__ == "__main__":
    sys.exit(main())
