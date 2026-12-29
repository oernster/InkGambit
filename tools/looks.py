"""Makes InkGambit's pieces and its wooden board from numbers alone.

    python -m pip install numpy pillow scipy
    python tools/looks.py

Written to internal/ui/look/art: the twelve Staunton pieces and the board of walnut and maple as pictures, the outlines of
the six shapes as text. The app itself draws the other sets from those outlines and the other boards from nothing.
Five pieces are turned from an outline; the knight is modelled in relief (tools/shapes.py).
"""

from pathlib import Path

import numpy as np
from PIL import Image, ImageDraw, ImageFilter
from scipy import ndimage as nd

from shapes import KINDS, LEVELS, N, grid, shape

OUT = Path(__file__).resolve().parents[1] / "internal/ui/look/art"
CELL = 190  # a square of the board on a game's page
QUALITY = 93
SIDES = "wb"
LIGHT = np.array([-0.52, 0.58, 0.63]) / np.linalg.norm([-0.52, 0.58, 0.63])


def smooth(rng, h, w, sy, sx):
    """soft noise, longer in one direction than the other"""
    small = rng.random((max(3, h // sy), max(3, w // sx)))
    im = Image.fromarray((small * 255).astype("uint8")).resize((w, h), Image.BICUBIC)
    return np.asarray(im, float) / 255


def wood(w, h, dark, light, seed, rings, upright=False):
    if upright:
        return wood(h, w, dark, light, seed, rings).transpose(Image.ROTATE_90)
    rng = np.random.default_rng(seed)
    y = np.linspace(0, h / 420, h)[:, None]
    bend = smooth(rng, h, w, 160, 700) * 1.1 + smooth(rng, h, w, 60, 420) * 0.25
    ring = (np.sin((y + bend) * rings * 2) + 1) / 2
    fine = smooth(rng, h, w, 2, 130)
    pore = (smooth(rng, h, w, 2, 34) > 0.74) * 0.22
    broad = 0.25 * (smooth(rng, h, w, 200, 500) - 0.5)
    v = np.clip(0.25 + 0.42 * ring**1.5 + 0.42 * (fine - 0.5) - pore + broad, 0, 1)
    a, b = np.array(dark, float), np.array(light, float)
    return Image.fromarray((a + (b - a) * v[..., None]).astype("uint8"))


def layer(colour, alpha):
    planes = [np.full((N, N), c) for c in colour] + [alpha]
    return Image.fromarray(np.dstack(planes).astype("uint8"), "RGBA")


def staunton(side, kind):
    """a solid wooden piece on a clear ground, light from the upper left"""
    mask, n, cuts = shape(kind)
    pale = side == "w"
    if pale:
        ground = wood(N, N, (196, 150, 92), (246, 222, 172), 21, 5, True)
    else:
        ground = wood(N, N, (40, 12, 8), (104, 42, 26), 34, 5, True)
    lit = np.clip((n * LIGHT).sum(2), 0, 1)
    half = LIGHT + np.array([0, 0, 1])
    half /= np.linalg.norm(half)
    gloss = np.clip((n * half).sum(2), 0, 1) ** 38
    away = np.clip(1 - n[..., 2], 0, 1)
    shade = (0.42 + 0.74 * lit) * (1 - 0.30 * away**3)
    out = np.asarray(ground, float) * shade[..., None]
    out += (150 if pale else 125) * gloss[..., None]
    if pale:
        out *= (1 - 0.72 * cuts)[..., None]
    else:  # a dark piece keeps a lit edge, so that it stands out from a dark square
        out += np.array([120, 74, 52]) * (away**2.2 * 0.8)[..., None]
        out += (np.array([232, 196, 150]) - out) * (0.62 * cuts)[..., None]
    body = Image.fromarray(
        np.dstack([np.clip(out, 0, 255), mask * 255]).astype("uint8"), "RGBA"
    )
    # an edge round it: dark round a pale piece, pale round a dark one
    grown = np.clip(nd.gaussian_filter(nd.grey_dilation(mask, size=(9, 9)), 1.2), 0, 1)
    if pale:
        back = layer((58, 30, 14), grown * 225)
    else:
        back = layer((236, 206, 160), grown * 205)
    back.alpha_composite(body)
    return back.resize((CELL, CELL), Image.LANCZOS)


def board():
    """the 64 squares of walnut and maple with h1 pale, as White sees them"""
    q, big = CELL, CELL * 8
    dark = wood(big, big, (112, 66, 36), (172, 114, 68), 5, 6)
    pale = wood(big, big, (218, 186, 136), (246, 226, 186), 8, 6)
    rng = np.random.default_rng(2)
    for plank in (dark, pale):  # the grain of neighbouring squares is not one plank
        copy = plank.copy()
        for r in range(8):
            for f in range(8):
                a, b = rng.integers(0, 8, 2) * q
                plank.paste(copy.crop((a, b, a + q, b + q)), (f * q, r * q))
    mask, line = Image.new("L", (big, big), 0), Image.new("L", (big, big), 0)
    d = ImageDraw.Draw(mask)
    for r in range(8):
        for f in range(8):
            if (r + f) % 2:  # from the upper left: a8 is pale
                d.rectangle([f * q, r * q, f * q + q - 1, r * q + q - 1], 255)
    pale.paste(dark, mask=mask)
    d = ImageDraw.Draw(line)
    for v in range(q, big, q):
        d.line([(v, 0), (v, big)], 120, q // 90)
        d.line([(0, v), (big, v)], 120, q // 90)
    pale.paste((60, 32, 16), mask=line.filter(ImageFilter.GaussianBlur(0.6)))
    return pale


def contours(field):
    """the lines round all of a field above a half, in tenths of a pixel, with what is inside on one hand"""
    f = np.pad(field, 1)
    nexts = {}

    def cross(y, x, down):
        """where the field is a half between a point and the next one across or down"""
        a, b = f[y, x], f[y + down, x + 1 - down]
        t = (0.5 - a) / (b - a)
        return (x + t * (1 - down), y + t * down)

    on = f > 0.5
    some = on[:-1, :-1] + 0 + on[:-1, 1:] + on[1:, :-1] + on[1:, 1:]
    for y, x in zip(*np.nonzero((some > 0) & (some < 4))):
        sides = [(y, x, 0), (y, x + 1, 1), (y + 1, x, 0), (y, x, 1)]
        ring = [on[y, x], on[y, x + 1], on[y + 1, x + 1], on[y + 1, x]]
        ins = [i for i in range(4) if not ring[i] and ring[(i + 1) % 4]]
        outs = [i for i in range(4) if ring[i] and not ring[(i + 1) % 4]]
        for i in ins:
            o = min(outs, key=lambda j: (j - i) % 4)
            nexts[sides[i]] = sides[o]
    while nexts:
        at = first = next(iter(nexts))
        line = []
        while True:
            line.append(cross(*at))
            at = nexts.pop(at)
            if at == first:
                break
        yield simpler(np.array(line) - 0.5)


def simpler(line, off=0.3):
    """a closed line with only the points that are needed to stay within so much of it"""
    far = int(np.argmax(np.hypot(*(line - line[0]).T)))
    ends = np.vstack([line, line[:1]])

    def part(a, b):
        if b - a < 2:
            return [a]
        way = ends[b] - ends[a]
        d = ends[a + 1 : b] - ends[a]
        long = np.hypot(*way)
        gap = np.abs(way[0] * d[:, 1] - way[1] * d[:, 0]) / long if long else np.hypot(*d.T)
        m = int(np.argmax(gap))
        if gap[m] <= off:
            return [a]
        return part(a, a + 1 + m) + part(a + 1 + m, b)

    return ends[part(0, far) + part(far, len(line))]


def outlines(kind):
    """what a flat set is drawn from: a wider shape for the pale edge, the shape, what a thin or a thick outline
    leaves of it and the lines on it"""
    mask, _, cuts = shape(kind)
    up = grid()[1]
    within = nd.grey_erosion(mask, size=(13, 13))
    lines = np.clip(cuts * 1.6, 0, 1)
    for v in LEVELS[kind]:
        lines = np.maximum(lines, np.clip(1 - (np.abs(up - v) * N - 2.6), 0, 1) * within)
    yield "halo", nd.grey_dilation(mask, size=(15, 15))
    yield "shape", mask
    yield "thin", nd.grey_erosion(mask, size=(15, 15))
    yield "thick", nd.grey_erosion(mask, size=(19, 19))
    yield "lines", lines


def written(kind):
    for name, field in outlines(kind):
        for line in contours(field):
            if len(line) > 2:
                points = " ".join(f"{round(x * 10)},{round(y * 10)}" for x, y in line)
                yield f"{kind} {name} {points}\n"


if __name__ == "__main__":
    OUT.mkdir(parents=True, exist_ok=True)
    for side in SIDES:
        for kind in KINDS:
            staunton(side, kind).save(OUT / f"{side}{kind}.png", optimize=True)
    board().save(OUT / "board.jpg", quality=QUALITY)
    text = "".join(line for kind in KINDS for line in written(kind))
    (OUT / "outlines.txt").write_text(text, encoding="ascii", newline="\n")
