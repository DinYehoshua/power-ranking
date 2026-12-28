# Distressed Flag Generator

A production-ready Python script that transforms flat 2D flag images into heavily weathered, vintage flags with a "medieval war room" aesthetic. Applies grunge textures, color grading, and dramatic vignette effects.

## Features

- **Texture Overlay** with advanced blend modes (Multiply, Overlay, Soft Light)
- **Color Grading** - desaturation and darkening for aged look
- **Heavy Vignette** - dark brown edges for dramatic "war map" feel
- **Warm Color Shift** - subtle sepia tint for historical aesthetic
- **Alpha Channel Preservation** - works with transparent PNGs
- **Fast Processing** - seconds instead of minutes (pure Python, no 3D rendering)

## Requirements

- Python 3.8+
- Pillow
- NumPy

### Installation

```bash
pip install Pillow numpy
```

Or with a requirements file:

```bash
pip install -r requirements.txt
```

## Usage

### Basic Usage

```bash
python render_flag.py --input flag.png --texture grunge.jpg --output result.png
```

### With Custom Settings

```bash
python render_flag.py \
    --input flags/usa.png \
    --texture textures/grunge.jpg \
    --output output/usa_distressed.png \
    --blend-mode overlay \
    --vignette-strength 0.8 \
    --desaturation 0.4 \
    --texture-opacity 0.7
```

### Short Form

```bash
python render_flag.py -i flag.png -t grunge.jpg -o result.png
```

## Command-Line Arguments

### Required Arguments

| Argument | Short | Description |
|----------|-------|-------------|
| `--input` | `-i` | Path to the input flag image (PNG, JPG, etc.) |
| `--texture` | `-t` | Path to the grunge/scratch texture image |
| `--output` | `-o` | Path for the output distressed flag image |

### Optional Arguments

| Argument | Default | Range | Description |
|----------|---------|-------|-------------|
| `--desaturation` | 0.35 | 0.0 - 1.0 | How much to desaturate (0=none, 1=grayscale) |
| `--darkness` | 0.15 | 0.0 - 1.0 | How much to darken the base image |
| `--texture-opacity` | 0.6 | 0.0 - 1.0 | Texture blend strength |
| `--vignette-strength` | 0.7 | 0.0 - 1.0 | Vignette darkness intensity |
| `--blend-mode` | overlay | - | Blend mode: `multiply`, `overlay`, `soft_light` |

## Blend Modes Explained

| Mode | Effect | Best For |
|------|--------|----------|
| `multiply` | Darkens image, blacks stay black | Heavy dirt, dark grime |
| `overlay` | Increases contrast, balanced texture | General distressing (recommended) |
| `soft_light` | Subtle, gentle texture application | Light weathering |

## Grunge Textures

You need to provide your own grunge texture. Good sources:

- [Textures.com](https://www.textures.com/) - Free grunge/scratch textures
- [Unsplash](https://unsplash.com/) - Search "grunge texture"
- [Pexels](https://www.pexels.com/) - Search "scratched surface"

### Texture Tips

- Higher resolution textures produce better results
- Grayscale textures work well (color is ignored in multiply mode)
- Look for: scratches, dust, dirt, paper creases, concrete, rust

## Batch Processing

Process multiple flags with a shell script:

```bash
#!/bin/bash
# batch_distress.sh

INPUT_DIR="./flags"
OUTPUT_DIR="./distressed"
TEXTURE="./textures/grunge.jpg"

mkdir -p "$OUTPUT_DIR"

for flag in "$INPUT_DIR"/*.png; do
    filename=$(basename "$flag" .png)
    echo "Processing: $filename"
    python render_flag.py \
        --input "$flag" \
        --texture "$TEXTURE" \
        --output "$OUTPUT_DIR/${filename}_distressed.png"
done
```

## Processing Pipeline

The script applies effects in this order:

1. **Load Images** - Flag and texture converted to RGBA
2. **Resize Texture** - Center-cropped to match flag dimensions
3. **Color Grading** - Desaturate + darken + reduce contrast
4. **Texture Blend** - Apply grunge using selected blend mode
5. **Vignette** - Radial dark-brown gradient from edges
6. **Final Touches** - Warm tint + subtle sharpening

## Output

- Format: PNG (preserves transparency)
- Color: RGBA
- Optimized file size

## Examples

### Light Distressing
```bash
python render_flag.py -i flag.png -t grunge.jpg -o result.png \
    --desaturation 0.2 \
    --texture-opacity 0.4 \
    --vignette-strength 0.5 \
    --blend-mode soft_light
```

### Heavy Battle-Worn
```bash
python render_flag.py -i flag.png -t grunge.jpg -o result.png \
    --desaturation 0.5 \
    --darkness 0.25 \
    --texture-opacity 0.8 \
    --vignette-strength 0.9 \
    --blend-mode multiply
```

### Balanced (Default)
```bash
python render_flag.py -i flag.png -t grunge.jpg -o result.png
```

## Troubleshooting

### "ModuleNotFoundError: No module named 'PIL'"
```bash
pip install Pillow
```

### "ModuleNotFoundError: No module named 'numpy'"
```bash
pip install numpy
```

### Output looks too dark
- Reduce `--darkness` (try 0.1)
- Reduce `--texture-opacity` (try 0.4)
- Use `--blend-mode soft_light` instead of multiply

### Output looks too washed out
- Increase `--texture-opacity` (try 0.7)
- Increase `--vignette-strength` (try 0.8)
- Use `--blend-mode multiply` for darker result

## License

MIT License - Free for commercial and personal use.
