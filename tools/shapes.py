"""The shapes of the six chess pieces, in parts of a square: which points they cover, which way their surface faces and the
cuts in it. tools/looks.py makes every set from them."""

from functools import lru_cache

import numpy as np
from PIL import Image, ImageDraw
from scipy import ndimage as nd
from scipy.interpolate import PchipInterpolator, splev, splprep

N = 640  # a square as its piece is made
FOOT = 0.945
KINDS = "PNBRQK"

# The outline of each turned piece: height above the foot line, radius.
BASE = [(0, 0.275), (0.035, 0.280), (0.055, 0.270), (0.065, 0.235), (0.085, 0.245), (0.105, 0.235), (0.120, 0.195)]
TURNED = {
    "P": [(0, 0.215), (0.030, 0.220), (0.048, 0.210), (0.058, 0.180), (0.076, 0.188), (0.094, 0.176), (0.110, 0.140)]
    + [(0.17, 0.092), (0.24, 0.070), (0.300, 0.066), (0.312, 0.120), (0.326, 0.128), (0.340, 0.120), (0.352, 0.080)],
    "R": BASE
    + [(0.19, 0.165), (0.30, 0.148), (0.40, 0.150), (0.412, 0.190), (0.430, 0.198), (0.446, 0.186), (0.458, 0.172)]
    + [(0.478, 0.205), (0.500, 0.212), (0.600, 0.216)],
    "B": BASE
    + [(0.20, 0.130), (0.32, 0.092), (0.400, 0.084), (0.412, 0.150), (0.428, 0.158), (0.444, 0.148), (0.456, 0.100)]
    + [(0.470, 0.125), (0.482, 0.128), (0.494, 0.098), (0.530, 0.125), (0.570, 0.140), (0.610, 0.134), (0.660, 0.104)]
    + [(0.700, 0.062), (0.722, 0.030)],
    "Q": BASE
    + [(0.21, 0.140), (0.36, 0.096), (0.480, 0.086), (0.492, 0.158), (0.508, 0.166), (0.524, 0.156), (0.536, 0.108)]
    + [(0.550, 0.136), (0.564, 0.140), (0.578, 0.106), (0.640, 0.122), (0.720, 0.160), (0.775, 0.196)],
    "K": BASE
    + [(0.22, 0.146), (0.38, 0.104), (0.510, 0.094), (0.522, 0.166), (0.540, 0.175), (0.558, 0.164), (0.570, 0.116)]
    + [(0.584, 0.144), (0.598, 0.148), (0.612, 0.114), (0.680, 0.130), (0.750, 0.158), (0.778, 0.172), (0.790, 0.160)]
    + [(0.806, 0.085), (0.816, 0.035)],
}
BALLS = {"P": (0.425, 0.108), "B": (0.738, 0.030), "Q": (0.822, 0.040)}
CROSS = 0.872  # the middle of the king's
KNIGHT_FOOT = BASE[:-1] + [(0.120, 0.215)]
# The knight's head, x and y from the upper left.
KNIGHT = [
    (0.505, 0.165), (0.455, 0.235), (0.392, 0.292), (0.318, 0.372), (0.238, 0.470), (0.196, 0.530), (0.196, 0.585), (0.232, 0.625),
    (0.290, 0.622), (0.345, 0.580), (0.418, 0.558), (0.462, 0.562), (0.448, 0.632), (0.375, 0.712), (0.322, 0.775), (0.312, 0.832),
    (0.700, 0.832), (0.722, 0.740), (0.752, 0.610), (0.744, 0.480), (0.700, 0.362), (0.632, 0.275), (0.566, 0.222), (0.545, 0.205),
]
# Strokes cut into it: points, width, depth. The locks of the mane fall from the crest to the nape.
STROKES = [
    ([(0.560, 0.235), (0.600, 0.330), (0.560, 0.420)], 0.011, 0.016),
    ([(0.622, 0.285), (0.655, 0.390), (0.600, 0.500)], 0.011, 0.016),
    ([(0.676, 0.352), (0.700, 0.470), (0.628, 0.585)], 0.011, 0.016),
    ([(0.712, 0.440), (0.716, 0.560), (0.640, 0.665)], 0.011, 0.016),
    ([(0.728, 0.560), (0.712, 0.660), (0.640, 0.745)], 0.011, 0.016),
    ([(0.520, 0.250), (0.500, 0.330), (0.505, 0.430), (0.470, 0.520)], 0.012, 0.018),  # the cheek
    ([(0.232, 0.590), (0.275, 0.572), (0.315, 0.540)], 0.010, 0.016),  # the mouth
    ([(0.480, 0.215), (0.500, 0.245), (0.520, 0.235)], 0.010, 0.012),  # the ear
]
EYE, NOSE = (0.372, 0.352, 0.412, 0.384), (0.226, 0.522, 0.246, 0.546)
# Heights at which a flat drawing has a line across.
LEVELS = {
    "P": (0.052, 0.100, 0.306, 0.346), "N": (0.060, 0.112, 0.116), "B": (0.060, 0.112, 0.406, 0.450),
    "R": (0.060, 0.112, 0.406, 0.468), "Q": (0.060, 0.112, 0.486, 0.530), "K": (0.060, 0.112, 0.516, 0.564),
}


def grid():
    """x from the middle line and the height above the foot line"""
    y, x = np.mgrid[0:N, 0:N]
    return (x + 0.5) / N - 0.5, FOOT - (y + 0.5) / N


def turned(points):
    """mask and normals of a surface turned about the middle line"""
    x, up = grid()
    t, r = np.array(points).T
    fine = np.linspace(0, t[-1], 1400)
    rad = nd.gaussian_filter1d(PchipInterpolator(t, r)(fine), 5, mode="nearest")
    here = np.interp(up, fine, rad, left=0, right=0) * ((up >= 0) & (up <= t[-1]))
    s = np.interp(up, fine, np.gradient(rad, fine))
    inside = np.clip((here - np.abs(x)) * N + 0.5, 0, 1) * (here > 0)
    a = np.clip(x / np.where(here > 0, here, 1), -1, 1)
    c = 1 / np.sqrt(1 + s**2)
    return inside, np.dstack([a * c, -s * c, np.sqrt(1 - a**2) * c])


def ball(at, r):
    x, up = grid()
    d = np.hypot(x, up - at)
    n = np.dstack([x / r, (up - at) / r, np.sqrt(np.clip(1 - (d / r) ** 2, 0, 1))])
    return np.clip((r - d) * N + 0.5, 0, 1), n


def bulge(mask, r):
    """the height of a flat shape swollen to a round edge"""
    d = nd.distance_transform_edt(mask > 0.5) / N
    h = np.where(d > r, r, np.sqrt(np.clip(2 * d * r - d * d, 0, None)))
    return nd.gaussian_filter(h, N * 0.006)


def normals(h):
    gy, gx = np.gradient(h * N)
    n = np.dstack([-gx, gy, np.ones_like(h) * 0.75])
    return n / np.linalg.norm(n, axis=2, keepdims=True)


def drawn(draw, k=3):
    im = Image.new("L", (N * k, N * k), 0)
    draw(ImageDraw.Draw(im), N * k)
    return np.asarray(im.resize((N, N), Image.LANCZOS), float) / 255


def curve(points, closed=False, many=500):
    p = np.array(points + points[:1] if closed else points, float)
    near = 0.00004 if closed else 0
    tck, _ = splprep(p.T, s=near, per=closed, k=3 if len(p) > 3 else 2)
    return np.array(splev(np.linspace(0, 1, many), tck)).T


def over(behind, before):
    """one part in front of another"""
    (mask, n), (m, q) = behind, before
    return np.maximum(mask, m), np.where(m[..., None] > 0.5, q, n)


def knight():
    head = drawn(lambda d, k: d.polygon([(a * k, b * k) for a, b in curve(KNIGHT, True)], 255))
    h, cuts = bulge(head, 0.105), np.zeros((N, N))
    for points, wide, deep in STROKES:
        line = curve(points, many=120)
        m = drawn(lambda d, k: d.line([(a * k, b * k) for a, b in line], 255, round(wide * k), joint="curve"))
        m = nd.gaussian_filter(m, N * 0.004)
        h, cuts = h - m * deep, np.maximum(cuts, m * min(1, deep * 60))
    for hole in (EYE, NOSE):
        cuts = np.maximum(cuts, drawn(lambda d, k: d.ellipse([v * k for v in hole], 255)))
    return *over(turned(KNIGHT_FOOT), (head, normals(h))), cuts


def cross(d, k):
    m, y = 0.5 * k, (FOOT - CROSS) * k
    w, t, long = 0.042 * k, 0.017 * k, 0.062 * k
    for a in (-1, 1):
        d.polygon([(m, y - t), (m + a * long, y - w), (m + a * long, y + w), (m, y + t)], 255)
        d.polygon([(m - t, y), (m - w, y + a * long), (m + w, y + a * long), (m + t, y)], 255)


@lru_cache(None)
def shape(kind):
    """mask, normals and dark cuts, from 0 to 1"""
    if kind == "N":
        return knight()
    cuts = np.zeros((N, N))
    x, up = grid()
    mask, n = turned(TURNED[kind])
    if kind in BALLS:
        mask, n = over((mask, n), ball(*BALLS[kind]))
    if kind == "R":  # battlements
        a = np.abs(x) / 0.216
        gap = (up > 0.545) & (((a > 0.20) & (a < 0.42)) | ((a > 0.74) & (a < 0.86)))
        cuts = np.where(gap & (up <= 0.600), 0.75, 0)
        mask = np.where(gap & (up > 0.562), 0, mask)
    if kind == "B":  # the slit of the mitre
        line = [(0.500, FOOT - 0.655), (0.590, FOOT - 0.590)]
        cuts = drawn(lambda d, k: d.line([(p * k, q * k) for p, q in line], 255, round(0.016 * k)))
    if kind == "Q":  # the coronet
        for a in (-0.155, -0.08, 0, 0.08, 0.155):
            mask = np.where((np.hypot(x - a, up - 0.790) < 0.027) & (up > 0.745), 0, mask)
        mask = np.maximum(mask, ball(*BALLS["Q"])[0])
    if kind == "K":
        m = drawn(cross)
        mask, n = over((mask, n), (m, normals(bulge(m, 0.02))))
    return mask, n, np.where(mask > 0.5, cuts, 0)
