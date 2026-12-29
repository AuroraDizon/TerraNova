#!/usr/bin/env python3
"""Plutonia's planet for Terra Nova: Plutonia's own picture of Pluto (web/pluto.webp there, from NASA's photo), with its
heart brought out so that it's still a heart at the size of a planet, in the ring of Plutonia's logo.
    python3 tools/pluto.py PLUTONIA web/img/plutonia.webp"""
import re, sys
import numpy as np
from PIL import Image, ImageDraw, ImageFilter
home, out = sys.argv[1:3]

p = Image.open(home + '/web/pluto.webp').convert('RGBA'); N = p.width
def bezier(*q):
    t = np.linspace(0, 1, 60)[:, None]; a, b, c, d = (np.array(v, float) for v in q)
    return a * (1 - t) ** 3 + 3 * b * t * (1 - t) ** 2 + 3 * c * t * t * (1 - t) + d * t ** 3
# along the edge of the bright plain on the left, and of the paler highlands on the right
edge = np.vstack([bezier((728, 440), (690, 330), (580, 285), (490, 345)), bezier((490, 345), (380, 425), (365, 560), (430, 650)),
    bezier((430, 650), (490, 735), (585, 800), (655, 885)), bezier((655, 885), (760, 800), (900, 740), (935, 600)),
    bezier((935, 600), (965, 480), (900, 385), (830, 385)), bezier((830, 385), (775, 385), (735, 410), (728, 440))]) * N / 1000
m = Image.new('L', (N, N)); ImageDraw.Draw(m).polygon([tuple(v) for v in edge], fill=255)
a = np.asarray(p).astype(np.float32) / 255; rgb, l = a[..., :3], a[..., :3].mean(-1)
wide = np.asarray(m.filter(ImageFilter.GaussianBlur(N * .022))).astype(np.float32) / 255
rng, rough = np.random.default_rng(1930), 0                    # a ragged shore, as ice has
for cells, much in ((22, .30), (60, .26), (150, .20), (400, .10)):
    rough = rough + much * (np.asarray(Image.fromarray(rng.random((cells, cells), np.float32)).resize((N, N), Image.BICUBIC)) - .5)
soft = np.clip((wide + rough - .5) / .16 + .5, 0, 1) * np.clip(wide * 6, 0, 1)
# the ground itself gives the edge its shape: dark mountains stay outside the heart
broad = np.asarray(Image.fromarray((l * 255).astype('u1')).filter(ImageFilter.GaussianBlur(N * .03))).astype(np.float32) / 255
soft *= np.clip((l / np.maximum(broad, .05) - .55) / .3, 0, 1)
even = np.clip((.74 / np.maximum(broad, .3)) ** .8, .86, 1.6)          # the heart, evenly lit
y, x = np.mgrid[0:N, 0:N] / N
night = np.clip((1.62 - x - y) / .22, .35, 1) ** .6            # but still darker towards the night side
warm = np.array([1.0, .84, .71])                               # the rest: Pluto's own reddish brown
rest = (rgb * .50 + (rgb ** 1.8) * .30) * warm
heart = np.clip(rgb * even[..., None] * night[..., None] * np.array([1.06, 1.0, .93]), 0, 1)
rgb = rest * (1 - soft[..., None]) + heart * soft[..., None]
full = Image.fromarray((np.dstack([np.clip(rgb, 0, 1), a[..., 3]]) * 255).round().astype('u1'))
cut = lambda size: full.resize((size, size), Image.LANCZOS)

src = open(home + '/tools/art.py').read()
exec(src[src.index('def logo('):src.index('\nbig = ')])          # the ring, as Plutonia draws it
logo(720, True, .04, .90).resize((360, 360), Image.LANCZOS).save(out, quality=92)
if len(sys.argv) > 3: full.save(sys.argv[3])
