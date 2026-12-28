#!/usr/bin/env python3
"""Generate framed WebP flag derivatives for the web UI.

Every flag is composed into a fixed 3:2 frame (treatment C, decided
2026-12-28): a blurred, darkened cover-crop of the flag itself fills the
frame, and the whole flag sits centered and uncropped on top. Frames are
therefore symmetrical in lists and cards even though real flag aspect
ratios range from square (CH) to portrait (NP).

Derivatives are generated ahead of time, never per visitor request. Run
this when masters change or the frame design changes, and commit the
result under web/static/flags/.

Usage:
    python3 tools/make_web_derivatives.py
    python3 tools/make_web_derivatives.py --input-dir flags/png_ready --force
"""

import argparse
import sys
from concurrent.futures import ProcessPoolExecutor, as_completed
from pathlib import Path
from typing import Tuple

from PIL import Image, ImageEnhance, ImageFilter

REPO_ROOT = Path(__file__).resolve().parent.parent
# Frame widths in px; height is always width * 2/3 (3:2).
FRAME_WIDTHS = (480, 960)
BACKDROP_BRIGHTNESS = 0.55
WEBP_QUALITY = 82


def frame_flag(image: Image.Image, width: int) -> Image.Image:
    """Compose one flag into a fixed 3:2 frame of the given width."""
    height = width * 2 // 3
    flag = image.convert("RGBA")

    # Backdrop: cover-crop, blur, darken.
    scale = max(width / flag.width, height / flag.height)
    backdrop = flag.resize(
        (round(flag.width * scale), round(flag.height * scale)),
        Image.LANCZOS,
    )
    left = (backdrop.width - width) // 2
    top = (backdrop.height - height) // 2
    backdrop = backdrop.crop((left, top, left + width, top + height))
    backdrop = backdrop.convert("RGB").filter(
        ImageFilter.GaussianBlur(max(6, width // 40))
    )
    backdrop = ImageEnhance.Brightness(backdrop).enhance(BACKDROP_BRIGHTNESS)

    # Foreground: whole flag, contained, centered.
    contained = flag.copy()
    contained.thumbnail((width, height), Image.LANCZOS)
    backdrop.paste(
        contained,
        ((width - contained.width) // 2, (height - contained.height) // 2),
        contained,
    )
    return backdrop


def derivative_path(output_dir: Path, code: str, width: int) -> Path:
    return output_dir / f"{code}-{width}.webp"


def process_master(
    master: Path, output_dir: Path, force: bool
) -> Tuple[str, int]:
    """Write all frame sizes for one master. Returns (code, bytes written)."""
    code = master.stem
    targets = [derivative_path(output_dir, code, w) for w in FRAME_WIDTHS]
    if not force and all(target.exists() for target in targets):
        return code, 0
    with Image.open(master) as image:
        image.load()
        written = 0
        for width, target in zip(FRAME_WIDTHS, targets):
            frame_flag(image, width).save(
                target, "WEBP", quality=WEBP_QUALITY, method=6
            )
            written += target.stat().st_size
    return code, written


def parse_arguments() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--input-dir",
        type=Path,
        default=REPO_ROOT / "flags" / "png_ready",
        help="Directory of PNG masters (default: flags/png_ready)",
    )
    parser.add_argument(
        "--output-dir",
        type=Path,
        default=REPO_ROOT / "web" / "static" / "flags",
        help="Derivative output directory (default: web/static/flags)",
    )
    parser.add_argument(
        "--workers", type=int, default=None, help="Parallel workers"
    )
    parser.add_argument(
        "--force",
        action="store_true",
        help="Regenerate derivatives that already exist",
    )
    return parser.parse_args()


def main() -> int:
    args = parse_arguments()
    if not args.input_dir.is_dir():
        print(f"[ERROR] Masters directory not found: {args.input_dir}")
        print("Masters live in the private archive; point --input-dir at them.")
        return 1

    masters = sorted(args.input_dir.glob("*.png"))
    if not masters:
        print(f"[ERROR] No PNG masters in: {args.input_dir}")
        return 1

    args.output_dir.mkdir(parents=True, exist_ok=True)
    total_bytes = 0
    with ProcessPoolExecutor(max_workers=args.workers) as executor:
        futures = [
            executor.submit(process_master, master, args.output_dir, args.force)
            for master in masters
        ]
        for done, future in enumerate(as_completed(futures), start=1):
            code, written = future.result()
            total_bytes += written
            print(f"\r[{done}/{len(masters)}] {code}", end="", flush=True)
    print()
    print(
        f"[SUMMARY] {len(masters)} flags x {len(FRAME_WIDTHS)} sizes, "
        f"{total_bytes / 1_000_000:.1f} MB written to {args.output_dir}"
    )
    return 0


if __name__ == "__main__":
    sys.exit(main())
