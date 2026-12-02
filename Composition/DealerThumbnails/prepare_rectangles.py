"""Convert the mod authors' PNG cards to compact colored UI rectangles."""

import argparse
from pathlib import Path

from PIL import Image


CARDS = {
    "coupe": ("coupe", "Orange_Road_Coupe_Store_Card.png"),
    "slots": ("paydirt", "Paydirt_Dealer_Card.png"),
    "tanker": ("tanker", "Ready-Set-Gas_Semi_Store_Card.png"),
    "dump": ("sidedump", "Quarry_Side_Dump_Store_Card.png"),
}


def similar(left, right):
    return (left[3] and right[3]
            and abs(left[3] - right[3]) <= 2
            and all(abs(a - b) <= 5 for a, b in zip(left[:3], right[:3])))


def collect_rectangles(im):
    rectangles = []
    active = {}
    for y in range(im.height):
        row = [im.getpixel((x, y)) for x in range(im.width)]
        next_row = {}
        x = 0
        while x < im.width:
            color = row[x]
            right = x + 1
            while right < im.width and (row[right] == color or similar(row[right], color)):
                right += 1
            if color[3]:
                width = right - x
                representative = tuple(round(sum(t[channel] for t in row[x:right]) / width)
                                       for channel in range(4))
                key = (x, width)
                index = active.get(key)
                if index is None or not similar(rectangles[index][4:], representative):
                    index = len(rectangles)
                    rectangles.append([x, y, width, 1, *representative])
                else:
                    rectangles[index][3] += 1
                next_row[key] = index
            x = right
        active = next_row
    return rectangles


def srgb_to_linear(value):
    if value <= 0.04045:
        return value / 12.92
    return ((value + 0.055) / 1.055) ** 2.4


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mod_root", type=Path, help="Four extracted mod packages")
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    lines = [
        "/* Generated from the mod authors' dealer art by prepare_rectangles.py. */",
        "static const float srgb_linear[] = {",
    ]
    for offset in range(0, 256, 8):
        lines.append("    " + ", ".join(f"{srgb_to_linear(level / 255):.9f}f"
                                       for level in range(offset, offset + 8)) + ",")
    lines.append("};")
    for key, (mod, filename) in CARDS.items():
        with Image.open(args.mod_root / mod / filename) as source:
            im = source.convert("RGBA")
        if key == "slots":
            # Frame the cabinet and its immediate background.
            gutter = round(im.width * 0.19)
            im = im.crop((gutter, 0, im.width - gutter, im.height))
        else:
            left, top, right, bottom = im.getchannel("A").getbbox()
            im = im.crop((left - 12, top - 12, right + 12, bottom + 12))
        im.thumbnail((208, 208), Image.Resampling.LANCZOS)
        rects = collect_rectangles(im)
        lines.extend([
            "",
            f"#if DEALER_{key.upper()}",
            f"enum {{ {key}_width = {im.width}, {key}_height = {im.height} }};",
            f"static const ThumbnailRect {key}_rects[] = {{",
        ])
        for offset in range(0, len(rects), 4):
            chunk = (str(rect).replace("[", "{").replace("]", "}") for rect in rects[offset:offset + 4])
            lines.append("    " + ", ".join(chunk) + ",")
        lines.extend(["};", "#endif"])
        print(f"{filename} {im.width} × {im.height}, {len(rects)} rectangles")
    args.output.write_text("\n".join(lines) + "\n")


if __name__ == "__main__":
    main()
