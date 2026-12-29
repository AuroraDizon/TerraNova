#!/usr/bin/env python3
"""Plutonia's planet for Terra Nova: Plutonia's own picture of Pluto (web/pluto.webp there, from NASA's photo), turned until
its heart faces us, with a see-through purple heart laid over it so that it's still a heart at the size of a planet, in the ring of
Plutonia's logo. Needs numpy, scipy and Pillow.
    python3 tools/pluto.py PLUTONIA web/img/plutonia.webp"""
import sys
import numpy as np
from PIL import Image, ImageDraw, ImageFilter
from scipy.ndimage import gaussian_filter, map_coordinates
home, out = sys.argv[1:3]

a = np.asarray(Image.open(home + '/web/pluto.webp').convert('RGB')).astype(np.float32) / 255; N = len(a)
R = .994                                                       # the globe's radius, in half pictures
y, x = ((np.mgrid[0:N, 0:N].astype(np.float32) + .5) / N * 2 - 1) / R
far = np.hypot(x, y); inside = np.clip((1 - far) * N / 2 * R, 0, 1)
k = np.minimum(1, .9995 / np.maximum(far, 1e-6)); u, v = x * k, y * k; w = np.sqrt(np.maximum(0, 1 - u * u - v * v))
# turn the globe; what the photo doesn't show, past its edge, is filled with its mirror image
t = np.radians(-9); s, r = u * np.cos(t) + v * np.sin(t), v * np.cos(t) - u * np.sin(t)
def turned(cx, cy):                                            # with this point of the photo in the middle
    c = np.array([cx, cy, np.sqrt(1 - cx * cx - cy * cy)]); right = np.array([c[2], 0, -c[0]]) / np.hypot(c[0], c[2]); down = np.cross(c, right)
    P = s[..., None] * right + r[..., None] * down + w[..., None] * c
    P += 2 * np.clip(.16 - P[..., 2], 0, None)[..., None] * np.array([0, 0, 1]); P /= np.linalg.norm(P, axis=-1, keepdims=True)
    at = [(P[..., i] * R + 1) / 2 * N - .5 for i in (1, 0)]
    return np.dstack([map_coordinates(a[..., i], at, order=1, mode='nearest') for i in range(3)])
rgb = turned(.385, .20); l = rgb.mean(-1)                      # the heart's middle in the photo

# the heart: both halves alike, with only a slightly ragged shore, as ice has
q = np.linspace(0, 2 * np.pi, 400); hx, hy = 16 * np.sin(q) ** 3, -(13 * np.cos(q) - 5 * np.cos(2 * q) - 2 * np.cos(3 * q) - np.cos(4 * q))
m = Image.new('L', (N, N)); ImageDraw.Draw(m).polygon([(N / 2 + X * N * .0192, N / 2 + (Y - 1.6) * N * .0190) for X, Y in zip(hx, hy)], fill=255)
wide = gaussian_filter(np.asarray(m).astype(np.float32) / 255, N * .016)
rng, rough = np.random.default_rng(1930), 0
for cells, much in ((30, .12), (110, .30), (300, .26)):
    rough = rough + much * (np.asarray(Image.fromarray(rng.random((cells, cells), np.float32)).resize((N, N), Image.BICUBIC)) - .5)
soft = np.clip((wide + rough - .5) / .34 + .5, 0, 1) * np.clip(wide * 6, 0, 1)
ground = (rgb * .50 + rgb ** 1.8 * .30) * np.array([1.0, .84, .71])                              # Pluto's own reddish brown
# A see-through purple over the ground. The plain under the heart is smooth ice, invisible through a tint, so
# it gets the relief of Pluto's cratered land west of it, from the same photo, and
# more of it where that land is smooth, in the upper half.
def relief(l, fine, wide): return np.clip(l / np.maximum(gaussian_filter(l, N * fine), .04), .4, 1.8) * np.clip(gaussian_filter(l, N * fine) / np.maximum(gaussian_filter(l, N * wide), .04), .38, 1.22)
own = relief(l, .008, .06); craters = relief(turned(-.42, -.02).mean(-1), .010, .07)
more = turned(-.45, .27).mean(-1); craters = craters * np.clip(gaussian_filter(more, N * .0012) / np.maximum(gaussian_filter(more, N * .016), .05), .6, 1.4) ** (.8 * np.clip((.02 - y) / .25, 0, 1))
under = (.64 * own ** 1.7 * craters ** 1.9)[..., None] * np.array([1.0, .84, .71])             # the ground, evenly lit
glass = np.array([.585, .445, .88])
rgb = ground * (1 - soft[..., None]) + under * glass * soft[..., None]                          # dark, clear purple glass on it
# light from the upper left, falling off to the night side
day = -.42 * u - .40 * v + .81 * w
rgb = np.clip(rgb * (.17 + .95 * np.clip(day + .06, 0, 1) ** .62)[..., None], 0, 1)
full = Image.fromarray((np.dstack([rgb, inside]) * 255).round().astype('u1'))
cut = lambda size: full.resize((size, size), Image.LANCZOS)

src = open(home + '/tools/art.py').read()
exec(src[src.index('def logo('):src.index('\nbig = ')])          # the ring, as Plutonia draws it
logo(720, True, .04, .90).resize((360, 360), Image.LANCZOS).save(out, quality=92)
if len(sys.argv) > 3: full.save(sys.argv[3])
