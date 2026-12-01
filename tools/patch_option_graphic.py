#!/usr/bin/env python3
"""Patch interface/option_graphic.png of a GX data folder (idempotent).

* removes "Color Bit" and its value box (Anti Aliasing is a checkbox);
* adds 146 px of black Etc. Option area (and shifts the bottom frame down) so
  four more unlabeled checkboxes fit.

* lays the Etc. Option area out as an Own/Others grid (shadows, capes,
  helmets, skill and enchant effects) followed by single toggles (map
  effects, water, mob effects, anti aliasing, vsync), in evenly spaced rows;
* fills the grown area with real panel bands so it does not look stretched.

Usage: tools/patch_option_graphic.py <data dir> [pristine.png] [font.ttf]
The default pristine backup is stored in .local/option-art/<data-dir-name>
beside the data directory. Supply pristine.png to use a different backup.
"""
import sys
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont
from option_art import load_option_art

GROW, SPLIT = 146, 469
# Etc. Option grid (art coordinates); GameMenu.checks uses the same values.
ROW0, ROW = 404, 24
LEFT_X, RIGHT_X, OWN_X, OTHERS_X = 35, 156, 190, 245
PAIRS = ["Shadows", "Capes", "Helmets", "Skill Effects", "Enchant Effects"]
SINGLES = [("Map Effects", "Water Surface"), ("Mob Effects", None), ("Anti Aliasing", "VSync")]
LABEL_SIZE = 11          # extra black rows inserted before row 469 (below the last checkbox)
data = Path(sys.argv[1])
root = Path(__file__).resolve().parents[1]
font_path = sys.argv[3] if len(sys.argv) > 3 else str(root / "resources/fonts/ui.ttf")
backup = Path(sys.argv[2]) if len(sys.argv) > 2 else None
target, src = load_option_art(data, "option_graphic.png", backup)
W, H = src.size
out = Image.new("RGBA", (W, H), (0, 0, 0, 0))
out.paste(src.crop((0, 0, W, SPLIT)), (0, 0))
# Fill the grown area with real 24-row bands of the Etc. panel instead of
# repeating single rows (which looked stretched): the frame columns come from
# rows 446-470 and the interior from the blank patch right of "Effect On/Off",
# mirrored horizontally to cover the left half; every other band is flipped
# vertically so band seams join on identical rows.
BAND = 24
band = src.crop((0, 446, W, 446 + BAND))
blank = src.crop((140, 446, 290, 446 + BAND))
band.paste(blank.transpose(Image.FLIP_LEFT_RIGHT).crop((150 - 124, 0, 150, BAND)), (16, 0))
for i, y in enumerate(range(SPLIT, SPLIT + GROW, BAND)):
    piece = band if i % 2 == 0 else band.transpose(Image.FLIP_TOP_BOTTOM)
    out.paste(piece.crop((0, 0, W, min(BAND, SPLIT + GROW - y))), (0, y))
out.paste(src.crop((0, SPLIT, W, H - GROW)), (0, SPLIT + GROW))

# Remove "Color Bit" and its value box: Anti Aliasing is a checkbox below.
patch = out.crop((141, 82, 157, 104))
for x in range(150, 290, 16):
    out.paste(patch, (x, 82))
d = ImageDraw.Draw(out)
# Clear the whole original Etc. Option interior (its rows and the gap left by
# "Effect On/Off") with the same panel bands as the grown area, then lay out
# nine evenly spaced rows: a header, five Own/Others pairs and three rows of
# single toggles. Keep in sync with GameMenu.checks.
for i, y in enumerate(range(ROW0 - 7, SPLIT, BAND)):
    piece = band if i % 2 == 0 else band.transpose(Image.FLIP_TOP_BOTTOM)
    out.paste(piece.crop((0, 0, W, min(BAND, SPLIT - y))), (0, y))
box = src.crop((32, 401, 54, 421))
font = ImageFont.truetype(font_path, LABEL_SIZE)
d.fontmode = "L"                  # the row labels are antialiased, unlike "Resolution"


def text_width(label):
    return sum(d.textlength(ch, font=font) + 1.5 for ch in label) - 1.5


def label_at(x, y, label):
    """Bold, 1 px tracking and a drop shadow, like the original rows."""
    for dx, dy, fill in ((1, 1, (0, 0, 0, 220)), (0, 0, (226, 222, 214, 255))):
        cx = x + dx
        for ch in label:
            d.text((cx, y + 2 + dy), ch, font=font, fill=fill)
            d.text((cx + 1, y + 2 + dy), ch, font=font, fill=fill)
            cx += d.textlength(ch, font=font) + 1.5


def checkbox(x, y):
    out.paste(box, (x - 3, y - 3))


for column, title in ((OWN_X, "Own"), (OTHERS_X, "Others")):
    label_at(column + 8 - round(text_width(title) / 2), ROW0, title)
for row, label in enumerate(PAIRS, 1):
    y = ROW0 + row * ROW
    label_at(LEFT_X, y, label)
    checkbox(OWN_X, y)
    checkbox(OTHERS_X, y)
for row, pair in enumerate(SINGLES, 1 + len(PAIRS)):
    y = ROW0 + row * ROW
    for x, label in zip((LEFT_X, RIGHT_X), pair):
        if label:
            checkbox(x, y)
            label_at(x + 21, y, label)
out.save(target)
print("patched", target)
