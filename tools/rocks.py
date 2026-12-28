#!/usr/bin/env python3
"""Draws the rocks of the asteroid belt (the same way as Pallas's own) and cuts out Pallas itself,
from the two pictures in Pallas's web folder.
    python3 tools/rocks.py PALLAS/web web/img"""
import sys, numpy as np
from multiprocessing import Pool
from scipy.ndimage import map_coordinates, gaussian_filter, binary_erosion
from PIL import Image

L = np.array([-.80, .46, .38]); L /= np.linalg.norm(L)
def rock(seed, S=300):
    r = np.random.default_rng(seed); W, H = 900, 450
    lo = (np.arange(W) + .5) / W * 2 * np.pi; la = (np.arange(H) + .5) / H * np.pi - np.pi / 2
    P = np.stack([np.cos(la)[:, None] * np.cos(lo), np.repeat(np.sin(la)[:, None], W, 1), np.cos(la)[:, None] * np.sin(lo)])
    h = np.zeros((H, W))
    for f, a in [(1.1, .20), (2.3, .10), (5, .035), (11, .015), (24, .007), (50, .0035)]:
        g = r.standard_normal((24, 24, 24)); h += a * map_coordinates(g, (P * f + 9) % 24, order=1, mode='grid-wrap')
    for _ in range(90):
        c = r.standard_normal(3); c /= np.linalg.norm(c); R = min(.55, .05 * r.random() ** (-1 / 1.7))
        d = np.arccos(np.clip((c[:, None, None] * P).sum(0), -1, 1)) / R
        h += np.where(d < 1, d ** 2.2 - 1, 0) * R * .22 + np.exp(-(np.abs(d - 1) / .2) ** 1.5) * R * .05
    ax = np.array([1, r.uniform(.55, .85), r.uniform(.6, .9)]); t = r.uniform(0, np.pi); ct, st = np.cos(t), np.sin(t)
    def F(X, Y, Z):
        X, Y = X * ct + Y * st, -X * st + Y * ct
        x, y, z = X / ax[0], Y / ax[1], Z / ax[2]; q = np.sqrt(x * x + y * y + z * z) + 1e-9
        u = (np.arctan2(z, x) % (2 * np.pi)) / 2 / np.pi * W - .5; v = (np.arcsin(np.clip(y / q, -1, 1)) + np.pi / 2) / np.pi * H - .5
        return q - 1 - map_coordinates(h, [v, u], order=1, mode='nearest')
    s = np.linspace(-1.5, 1.5, S); X, Y = np.meshgrid(s, -s); Z = np.full_like(X, 1.6); hit = np.zeros(X.shape, bool)
    for _ in range(90):
        f = F(X, Y, Z); hit |= f < .004; Z = np.where(hit | (Z < -1), Z, Z - np.clip(f * .5, .003, .1))
    e = 3 / S; N = np.stack([F(X + e, Y, Z) - F(X - e, Y, Z), F(X, Y + e, Z) - F(X, Y - e, Z), F(X, Y, Z + e) - F(X, Y, Z - e)]); N /= np.linalg.norm(N, axis=0) + 1e-9
    lit = np.ones_like(X)
    for i in range(1, 26):
        k = .012 * i ** 1.3; lit = np.minimum(lit, np.clip(1 + F(X + L[0] * k, Y + L[1] * k, Z + L[2] * k) / .02, 0, 1))
    m = np.clip((N * L[:, None, None]).sum(0), 0, 1) * lit * .8 + .012
    warm = r.uniform(0, 1); tint = np.array([.72, .82, 1]) * (1 - warm) + np.array([1, .9, .78]) * warm
    col = np.clip(m[..., None] * tint, 0, 1) ** (1 / 2.0)
    al = gaussian_filter(binary_erosion(hit, iterations=1).astype(float), .8)
    im = Image.fromarray((np.dstack([col, al]) * 255).astype('u1')); return im.crop(im.getchannel('A').point(lambda v: 255 * (v > 8)).getbbox())

def one(seed):
    im = rock(seed, 260); im.thumbnail((124, 124), Image.LANCZOS)
    c = Image.new('RGBA', (128, 128)); c.paste(im, ((128 - im.width) // 2, (128 - im.height) // 2)); return c

if __name__ == '__main__':
    src, out = sys.argv[1:3]
    with Pool() as p: rocks = p.map(one, range(200, 216), 1)
    sheet = Image.new('RGBA', (128 * 8, 256))   # 8 across, 2 down
    for i, im in enumerate(rocks): sheet.paste(im, (i % 8 * 128, i // 8 * 128))
    sheet.save(out + '/rocks.webp', quality=88)
    b = Image.blend(*(Image.open(f'{src}/{f}.webp').convert('RGBA') for f in ('pallas', 'pallas-lit')), .15); b = b.crop(b.getchannel('A').point(lambda v: 255 * (v > 8)).getbbox())
    q = max(b.size); im = Image.new('RGBA', (q, q)); im.paste(b, ((q - b.width) // 2, (q - b.height) // 2))
    im.resize((384, 384), Image.LANCZOS).save(out + '/pallas.webp', quality=92)
