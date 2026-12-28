#!/usr/bin/env python3
"""
Batch Flag Processor
====================

A parallel batch-processing wrapper for render_flag.py that processes
all SVG flags through the distressed flag engine.

Usage:
    python batch_process.py

Configuration:
    Edit the constants at the top of this file to adjust paths and settings.

Author: Technical Artist Pipeline
Version: 1.0.0
"""

import os
import sys
import subprocess
from pathlib import Path
from concurrent.futures import ProcessPoolExecutor, as_completed
from typing import Tuple

try:
    from tqdm import tqdm
except ImportError:
    print("[ERROR] tqdm not installed. Run: pip install tqdm")
    sys.exit(1)


# =============================================================================
# CONFIGURATION
# =============================================================================

# Directory containing input SVG flags
INPUT_DIR = Path("/Users/i547928/dev/private/power-ranking/flags/svg")

# Directory for processed PNG output
OUTPUT_DIR = Path("/Users/i547928/dev/private/power-ranking/flags/png_ready")

# Path to the grunge/parchment texture
TEXTURE_PATH = Path("/Users/i547928/dev/private/power-ranking/grunge_texture.jpg")

# Path to the render_flag.py script
RENDER_SCRIPT = Path("/Users/i547928/dev/private/power-ranking/render_flag.py")

# Path to Python interpreter in venv
PYTHON_PATH = Path("/Users/i547928/dev/private/power-ranking/venv/bin/python3")

# Number of parallel workers (None = use all CPU cores)
MAX_WORKERS = None

# File extensions to process
INPUT_EXTENSIONS = {".svg", ".png", ".jpg", ".jpeg"}


# =============================================================================
# PROCESSING FUNCTIONS
# =============================================================================

def process_single_flag(input_path: Path, output_path: Path, texture_path: Path) -> Tuple[str, bool, str]:
    """
    Process a single flag image through render_flag.py.

    Args:
        input_path: Path to input flag file.
        output_path: Path for output PNG file.
        texture_path: Path to grunge texture.

    Returns:
        Tuple of (filename, success, message)
    """
    filename = input_path.name

    try:
        # Build command
        cmd = [
            str(PYTHON_PATH),
            str(RENDER_SCRIPT),
            "--input", str(input_path),
            "--output", str(output_path),
            "--texture", str(texture_path),
        ]

        # Execute render_flag.py as subprocess
        result = subprocess.run(
            cmd,
            capture_output=True,
            text=True,
            timeout=300  # 5 minute timeout per flag
        )

        if result.returncode == 0:
            return (filename, True, "OK")
        else:
            # Extract error message from stderr
            error_msg = result.stderr.strip().split('\n')[-1] if result.stderr else "Unknown error"
            return (filename, False, error_msg)

    except subprocess.TimeoutExpired:
        return (filename, False, "Timeout (exceeded 5 minutes)")
    except Exception as e:
        return (filename, False, str(e))


def get_output_path(input_path: Path, output_dir: Path) -> Path:
    """
    Generate output path, converting any input extension to .png.

    Args:
        input_path: Input file path.
        output_dir: Output directory.

    Returns:
        Output path with .png extension.
    """
    # Keep the base name, change extension to .png
    return output_dir / f"{input_path.stem}.png"


def collect_input_files(input_dir: Path) -> list:
    """
    Collect all processable image files from input directory.

    Args:
        input_dir: Directory to scan.

    Returns:
        List of Path objects for input files.
    """
    files = []
    for ext in INPUT_EXTENSIONS:
        files.extend(input_dir.glob(f"*{ext}"))
        files.extend(input_dir.glob(f"*{ext.upper()}"))
    return sorted(set(files))


# =============================================================================
# MAIN BATCH PROCESSOR
# =============================================================================

def main():
    """Main batch processing function."""
    print("\n" + "=" * 65)
    print("BATCH FLAG PROCESSOR v1.0")
    print("Parallel Distressed Flag Generation")
    print("=" * 65 + "\n")

    # Validate paths
    if not INPUT_DIR.exists():
        print(f"[ERROR] Input directory not found: {INPUT_DIR}")
        sys.exit(1)

    if not TEXTURE_PATH.exists():
        print(f"[ERROR] Texture file not found: {TEXTURE_PATH}")
        sys.exit(1)

    if not RENDER_SCRIPT.exists():
        print(f"[ERROR] Render script not found: {RENDER_SCRIPT}")
        sys.exit(1)

    if not PYTHON_PATH.exists():
        print(f"[ERROR] Python interpreter not found: {PYTHON_PATH}")
        sys.exit(1)

    # Create output directory if needed
    OUTPUT_DIR.mkdir(parents=True, exist_ok=True)

    # Collect input files
    input_files = collect_input_files(INPUT_DIR)

    if not input_files:
        print(f"[ERROR] No image files found in: {INPUT_DIR}")
        sys.exit(1)

    print(f"[CONFIG] Input directory:  {INPUT_DIR}")
    print(f"[CONFIG] Output directory: {OUTPUT_DIR}")
    print(f"[CONFIG] Texture file:     {TEXTURE_PATH}")
    print(f"[CONFIG] Files to process: {len(input_files)}")
    print(f"[CONFIG] Max workers:      {MAX_WORKERS or 'auto (all cores)'}")
    print()

    # Track results
    successful = []
    failed = []

    # Process in parallel with progress bar
    with ProcessPoolExecutor(max_workers=MAX_WORKERS) as executor:
        # Submit all tasks
        future_to_file = {
            executor.submit(
                process_single_flag,
                input_path,
                get_output_path(input_path, OUTPUT_DIR),
                TEXTURE_PATH
            ): input_path
            for input_path in input_files
        }

        # Process completed tasks with progress bar
        with tqdm(total=len(input_files), desc="Processing flags", unit="flag") as pbar:
            for future in as_completed(future_to_file):
                filename, success, message = future.result()

                if success:
                    successful.append(filename)
                    pbar.set_postfix_str(f"✓ {filename}")
                else:
                    failed.append((filename, message))
                    pbar.set_postfix_str(f"✗ {filename}")

                pbar.update(1)

    # Print summary
    print("\n" + "=" * 65)
    print("BATCH PROCESSING COMPLETE")
    print("=" * 65)
    print(f"\n[SUMMARY] Total:      {len(input_files)}")
    print(f"[SUMMARY] Successful: {len(successful)}")
    print(f"[SUMMARY] Failed:     {len(failed)}")

    if failed:
        print("\n[FAILED FILES]")
        for filename, error in failed:
            print(f"  - {filename}: {error}")

    print()


if __name__ == "__main__":
    main()
