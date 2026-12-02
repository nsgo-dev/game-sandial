"""Compose the banner's right-hand scene from the game's art.

Usage: python3 scene.py OUT_DIR
Writes scene-light.png (coast at noon) and scene-dark.png (coast under the
twilight card) at 1440 x 640, the size of the banner's scene panel at 2x.
"""
import sys
from pathlib import Path
from PIL import Image, ImageChops

ROOT = Path(__file__).resolve().parents[2]
ART = ROOT / "art"
W, H = 1440, 640


def load(path):
    im = Image.open(ART / path).convert("RGBA")
    # The sources are keyed on green; pull green out of soft edges.
    r, g, b, a = im.split()
    g = ImageChops.darker(g, ImageChops.lighter(r, b).point(lambda v: min(255, v + 24)))
    return Image.merge("RGBA", (r, g, b, a))


def fit(im, height):
    im = im.crop(im.getbbox())
    return im.resize((round(im.width * height / im.height), height), Image.LANCZOS)


def tint(im, multiply, add, sat):
    """Apply a time-of-day card: c' = (l + (c - l) * sat) * multiply + add."""
    r, g, b, a = im.split()
    l = Image.merge("RGB", (r, g, b)).convert("L")
    out = []
    for ch, m, d in zip((r, g, b), multiply, add):
        mixed = Image.blend(l, ch, sat)
        out.append(mixed.point(lambda v, m=m, d=d: min(255, round(v * m / 255 + d))))
    return Image.merge("RGBA", (*out, a))


def scene(echo):
    layers = ["backdrop", "far", "middle", "near"]
    full = Image.new("RGBA", (3840, 2160))
    for name in layers:
        full.alpha_composite(Image.open(ART / "style/coast-scene" / f"{name}.png").convert("RGBA"))
    # Crop to the panel's 9:4 shape, keeping the wreck and the lighthouse.
    x0 = 620
    cw = 3840 - x0
    ch = round(cw * H / W)
    y0 = 2160 - ch - 40
    bg = full.crop((x0, y0, x0 + cw, y0 + ch)).resize((W, H), Image.LANCZOS)

    ground = 618
    bird = fit(load("zones/coast/enemies/scavenger-bird/move-01.png"), 120)
    bg.alpha_composite(bird, (380, 36))

    crab = fit(load("zones/coast/enemies/rust-crab-guard/windup-02.png"), 270).transpose(Image.FLIP_LEFT_RIGHT)
    bg.alpha_composite(crab, (1060, ground - crab.height))

    hero = fit(load("characters/ilo/knife-ready.png"), 470)
    # Echoes of earlier runs trail behind Ilo.
    for i, alpha in ((2, 0.22), (1, 0.42)):
        ghost = Image.new("RGBA", hero.size, echo)
        ghost.putalpha(hero.getchannel("A").point(lambda v: round(v * alpha)))
        bg.alpha_composite(ghost, (640 - i * 70, ground - hero.height))
    bg.alpha_composite(hero, (640, ground - hero.height))
    return bg


def main(out):
    out = Path(out)
    out.mkdir(parents=True, exist_ok=True)
    # Light: the coast at noon. Dark: the twilight card of the continent's center.
    tint(scene((70, 190, 200)), (255, 255, 255), (8, 8, 8), 1.0).save(out / "scene-light.png")
    tint(scene((150, 230, 255)), (0x8C, 0x7C, 0xAA), (0x16, 0x10, 0x32), 0.85).save(out / "scene-dark.png")


if __name__ == "__main__":
    main(sys.argv[1])
