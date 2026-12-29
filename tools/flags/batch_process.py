#!/usr/bin/env python3
"""
Batch Flag Processor
====================

A parallel batch-processing wrapper for render_flag.py that processes
all SVG flags through the distressed flag engine.

Usage:
    python3 batch_process.py
    python3 batch_process.py --input-dir flags/svg --output-dir output/flags --workers 4

Paths default to this repository's layout, relative to this file, so the
script works from any working directory and on any machine.
"""

import argparse
import subprocess
import sys
from concurrent.futures import ProcessPoolExecutor, as_completed
from pathlib import Path
from typing import Tuple

REPO_ROOT = Path(__file__).resolve().parent.parent.parent
INPUT_EXTENSIONS = {".svg", ".png", ".jpg", ".jpeg"}


def parse_arguments() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument(
        "--input-dir",
        type=Path,
        default=REPO_ROOT / "assets" / "flags" / "svg",
        help="Directory containing input flag files (default: assets/flags/svg)",
    )
    parser.add_argument(
        "--output-dir",
        type=Path,
        default=REPO_ROOT / "flags" / "png_ready",
        help="Directory for processed PNG output (default: flags/png_ready)",
    )
    parser.add_argument(
        "--texture",
        type=Path,
        default=REPO_ROOT / "assets" / "textures" / "grunge_texture.jpg",
        help="Path to the grunge/parchment texture (default: assets/textures/grunge_texture.jpg)",
    )
    parser.add_argument(
        "--render-script",
        type=Path,
        default=Path(__file__).resolve().parent / "render_flag.py",
        help="Path to render_flag.py (default: alongside this script)",
    )
    parser.add_argument(
        "--python",
        default=sys.executable,
        help="Python interpreter for render_flag.py (default: current interpreter)",
    )
    parser.add_argument(
        "--workers",
        type=int,
        default=None,
        help="Parallel workers (default: all CPU cores)",
    )
    return parser.parse_args()


def process_single_flag(
    input_path: Path,
    output_path: Path,
    texture_path: Path,
    render_script: Path,
    python_path: str,
) -> Tuple[str, bool, str]:
    """Process one flag through render_flag.py. Returns (name, ok, message)."""
    cmd = [
        python_path,
        str(render_script),
        "--input", str(input_path),
        "--output", str(output_path),
        "--texture", str(texture_path),
    ]
    try:
        result = subprocess.run(cmd, capture_output=True, text=True, timeout=300)
    except subprocess.TimeoutExpired:
        return (input_path.name, False, "Timeout (exceeded 5 minutes)")
    except Exception as e:  # noqa: BLE001 - reported per file, batch continues
        return (input_path.name, False, str(e))

    if result.returncode == 0:
        return (input_path.name, True, "OK")
    error_msg = result.stderr.strip().split("\n")[-1] if result.stderr else "Unknown error"
    return (input_path.name, False, error_msg)


def get_output_path(input_path: Path, output_dir: Path) -> Path:
    """Output path for an input flag, with the extension changed to .png."""
    return output_dir / f"{input_path.stem}.png"


def collect_input_files(input_dir: Path) -> list:
    """All processable flag files in a directory, sorted by name."""
    return sorted(
        (
            path
            for path in input_dir.iterdir()
            if path.is_file() and path.suffix.lower() in INPUT_EXTENSIONS
        ),
        key=lambda path: path.name.lower(),
    )


def main() -> int:
    args = parse_arguments()

    for label, path in (
        ("Input directory", args.input_dir),
        ("Texture file", args.texture),
        ("Render script", args.render_script),
    ):
        if not path.exists():
            print(f"[ERROR] {label} not found: {path}")
            return 1

    args.output_dir.mkdir(parents=True, exist_ok=True)
    input_files = collect_input_files(args.input_dir)
    if not input_files:
        print(f"[ERROR] No image files found in: {args.input_dir}")
        return 1

    print(f"[CONFIG] Input directory:  {args.input_dir}")
    print(f"[CONFIG] Output directory: {args.output_dir}")
    print(f"[CONFIG] Texture file:     {args.texture}")
    print(f"[CONFIG] Files to process: {len(input_files)}")
    print(f"[CONFIG] Workers:          {args.workers or 'auto (all cores)'}")

    successful = []
    failed = []
    with ProcessPoolExecutor(max_workers=args.workers) as executor:
        futures = {
            executor.submit(
                process_single_flag,
                input_path,
                get_output_path(input_path, args.output_dir),
                args.texture,
                args.render_script,
                args.python,
            ): input_path
            for input_path in input_files
        }
        for done, future in enumerate(as_completed(futures), start=1):
            filename, success, message = future.result()
            if success:
                successful.append(filename)
            else:
                failed.append((filename, message))
            print(f"\r[{done}/{len(input_files)}] {filename}", end="", flush=True)
    print()

    print(f"[SUMMARY] Total:      {len(input_files)}")
    print(f"[SUMMARY] Successful: {len(successful)}")
    print(f"[SUMMARY] Failed:     {len(failed)}")
    for filename, error in sorted(failed):
        print(f"  - {filename}: {error}")

    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
