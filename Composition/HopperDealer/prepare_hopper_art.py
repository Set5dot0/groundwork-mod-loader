"""Bake the Quarry Hopper dealer render for the native dealer UI."""
import argparse
import sys
from pathlib import Path

from PIL import Image

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "DealerThumbnails"))
from prepare_rectangles import collect_rectangles


def prepare(source, destination):
    with Image.open(source) as original:
        image = original.convert("RGBA")
    bounds = image.getchannel("A").getbbox()
    if not bounds:
        raise ValueError("The dealer image is transparent")
    image = image.crop(bounds)
    image.thumbnail((204, 204), Image.Resampling.LANCZOS)
    framed = Image.new("RGBA", (image.width + 4, image.height + 4))
    framed.paste(image, (2, 2))
    tiles = collect_rectangles(framed)
    lines = [
        "/* Generated from the hopper's in-game model render. */",
        f"enum {{ hopper_width = {framed.width}, hopper_height = {framed.height} }};",
        "static const ThumbnailRect hopper_rects[] = {",
    ]
    for start in range(0, len(tiles), 4):
        row = ["{" + ", ".join(str(value) for value in rect) + "}"
               for rect in tiles[start:start + 4]]
        lines.append("    " + ", ".join(row) + ",")
    lines.append("};")
    destination.write_text("\n".join(lines) + "\n")
    print(f"Built {framed.width} x {framed.height} artwork from {len(tiles)} rectangles")


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("input", type=Path)
    cli.add_argument("output", type=Path, nargs="?",
                     default=Path(__file__).with_name("hopper_rectangles.inc"))
    options = cli.parse_args()
    prepare(options.input, options.output)
