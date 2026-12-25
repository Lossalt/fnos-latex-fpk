#!/usr/bin/env python3
"""Generate the fnos-latex app icons with Pillow.

Renders one 1024px master and downsamples it to the sizes fnOS and the desktop
entry expect. Run from anywhere:

    python3 scripts/make-icons.py
"""

import os
from pathlib import Path

from PIL import Image, ImageDraw, ImageFilter, ImageFont

ROOT = Path(__file__).resolve().parent.parent
MASTER = 1024
BG_TOP = (10, 44, 78)
BG_BOTTOM = (10, 104, 104)
PAPER = (250, 248, 242, 255)
INK = (14, 54, 86, 255)
TEAL = (10, 103, 103, 255)
MUTED = (92, 105, 116, 255)

LATEX_FONT_CANDIDATES = [
    "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf",
    "/usr/share/fonts/truetype/liberation/LiberationSerif-Bold.ttf",
    "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf",
]
CJK_FONT_CANDIDATES = [
    os.environ.get("FNOS_LATEX_CJK_FONT", ""),
    "/usr/share/fonts/opentype/noto/NotoSerifCJK-Bold.ttc",
    "/usr/share/fonts/truetype/wqy/wqy-zenhei.ttc",
]


def pick_font(candidates, size):
    for path in candidates:
        if Path(path).is_file():
            try:
                return ImageFont.truetype(path, size)
            except OSError:
                continue
    return ImageFont.load_default()


def vertical_gradient(width, height, top, bottom):
    img = Image.new("RGBA", (width, height))
    draw = ImageDraw.Draw(img)
    for y in range(height):
        t = y / max(height - 1, 1)
        color = tuple(round(top[i] + (bottom[i] - top[i]) * t) for i in range(3)) + (255,)
        draw.line([(0, y), (width, y)], fill=color)
    return img


def centered_text(draw, box, text, font, fill):
    """Draw text centered inside (x0, y0, x1, y1) using the real glyph bbox."""
    x0, y0, x1, y1 = box
    left, top, right, bottom = draw.textbbox((0, 0), text, font=font)
    w, h = right - left, bottom - top
    x = x0 + (x1 - x0 - w) / 2 - left
    y = y0 + (y1 - y0 - h) / 2 - top
    draw.text((x, y), text, font=font, fill=fill)


def build_master():
    canvas = Image.new("RGBA", (MASTER, MASTER), (0, 0, 0, 0))
    gradient = vertical_gradient(MASTER, MASTER, BG_TOP, BG_BOTTOM)
    mask = Image.new("L", (MASTER, MASTER), 0)
    ImageDraw.Draw(mask).rounded_rectangle(
        (0, 0, MASTER - 1, MASTER - 1), radius=210, fill=255
    )
    canvas.paste(gradient, (0, 0), mask)
    draw = ImageDraw.Draw(canvas)

    # Soft offset shadow for the paper sheet.
    shadow = Image.new("RGBA", (MASTER, MASTER), (0, 0, 0, 0))
    ImageDraw.Draw(shadow).rounded_rectangle(
        (252, 178, 800, 892), radius=48, fill=(0, 0, 0, 90)
    )
    shadow = shadow.filter(ImageFilter.GaussianBlur(18))
    canvas.alpha_composite(shadow)

    # Paper sheet with a folded top-right corner.
    draw.rounded_rectangle((232, 150, 792, 874), radius=46, fill=PAPER)
    fold = 104
    draw.polygon(
        [(792 - fold, 150), (792, 150), (792, 150 + fold)], fill=(226, 221, 208, 255)
    )
    draw.line(
        [(792 - fold, 150), (792 - fold, 150 + fold), (792, 150 + fold)],
        fill=(198, 190, 172, 255),
        width=5,
    )

    tex_font = pick_font(LATEX_FONT_CANDIDATES, 272)
    cjk_font = pick_font(CJK_FONT_CANDIDATES, 104)
    tag_font = pick_font(CJK_FONT_CANDIDATES, 64)

    centered_text(draw, (232, 250, 792, 560), "TeX", tex_font, INK)

    # Small red rule under TeX.
    draw.rounded_rectangle((432, 566, 592, 580), radius=7, fill=(178, 58, 45, 255))

    centered_text(draw, (232, 610, 792, 750), "中文排版", cjk_font, TEAL)
    centered_text(draw, (232, 760, 792, 844), "飞牛 LaTeX", tag_font, MUTED)
    return canvas


def main():
    master = build_master()
    targets = {
        ROOT / "ICON.PNG": 64,
        ROOT / "ICON_256.PNG": 256,
        ROOT / "app" / "ui" / "images" / "icon_64.png": 64,
        ROOT / "app" / "ui" / "images" / "icon_256.png": 256,
    }
    for path, size in targets.items():
        path.parent.mkdir(parents=True, exist_ok=True)
        master.resize((size, size), Image.LANCZOS).save(path, "PNG", optimize=True)
        print(f"{path.relative_to(ROOT)}  {size}x{size}")


if __name__ == "__main__":
    main()
