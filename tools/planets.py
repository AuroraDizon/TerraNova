# Draws the planets people can choose as icons: python3 tools/planets.py web/img/planets [name ...]
# (numpy, scipy, Pillow). All are made here from noise, except our own solar system, which wraps the maps
# in MAPS (see web/img/planets/CREDITS.txt) round a globe.
import sys, os, numpy as np
from PIL import Image
from scipy.ndimage import map_coordinates as mc, gaussian_filter as gf
S = 720; OUT = 360; MAPS = os.environ.get("MAPS", "maps")
Y, X = np.mgrid[0:S, 0:S].astype(np.float32); X = (X - S / 2 + .5) / (S / 2); Y = (Y - S / 2 + .5) / (S / 2)
nrm = lambda v: np.array(v, np.float32) / np.linalg.norm(v)
SUN = nrm([-.62, -.52, .66])
sm = lambda a, b, x: (lambda t: t * t * (3 - 2 * t))(np.clip((x - a) / (b - a), 0, 1))
col = lambda s: (np.array([int(s[i:i + 2], 16) for i in (1, 3, 5)], np.float32) / 255) ** 2.2
def ramp(t, stops):  # "0:#112233 .5:#..."
    k = [x.split(":") for x in stops.split()]; p = [float(a) for a, _ in k]; c = np.array([col(b) for _, b in k])
    return np.stack([np.interp(t, p, c[:, i]) for i in range(3)], -1).astype(np.float32)

class Noise:
    def __init__(s, seed): s.g = np.random.default_rng(seed).random((48, 48, 48), np.float32) * 2 - 1
    def at(s, p, f):
        q = p * f + 11.3; i = np.floor(q); t = q - i; q = i + t * t * (3 - 2 * t)
        return mc(s.g, [q[..., 0], q[..., 1], q[..., 2]], order=1, mode="grid-wrap")
    def fbm(s, p, f=2., n=6, gain=.5):
        a, o, w = 1., 0, 0
        for k in range(n): o = o + a * s.at(p + k * 7.7, f); w += a; a *= gain; f *= 2.03
        return o / w * 1.9
    def ridge(s, p, f=2., n=5):
        a, o, w = 1., 0, 0
        for k in range(n): o = o + a * (1 - np.abs(s.at(p + k * 5.1, f)) * 2.2); w += a; a *= .5; f *= 2.05
        return np.clip(o / w, 0, 1)
    def warp(s, p, f, k): return p + k * np.stack([s.fbm(p + o, f, 3) for o in (3.1, 9.7, 17.3)], -1)

class Ball:
    """points of a tilted globe seen from the front"""
    def __init__(s, r, tilt=18, spin=0, lean=12):
        s.r = r; s.x, s.y = X / r, Y / r; s.q = s.x ** 2 + s.y ** 2; s.z = np.sqrt(np.clip(1 - s.q, 0, 1)); k = np.where(s.q > 1, 1 / np.sqrt(np.clip(s.q, 1, None)), 1)
        x, y, z = s.x * k, s.y * k, s.z; a, b, c = np.radians([tilt, lean, spin])
        x, y = x * np.cos(a) + y * np.sin(a), -x * np.sin(a) + y * np.cos(a)
        y, z = y * np.cos(b) - z * np.sin(b), y * np.sin(b) + z * np.cos(b)
        x, z = x * np.cos(c) + z * np.sin(c), -x * np.sin(c) + z * np.cos(c); s.p = np.stack([x, y, z], -1); s.lat = -y
    def light(s, h=None, bump=0, soft=.10, sun=SUN):
        n = np.stack([s.x, s.y, s.z], -1)
        if h is not None:
            gy, gx = np.gradient(gf(h, .8)); n = n - bump * np.stack([gx, gy, np.zeros_like(gx)], -1) * S / 100; n /= np.linalg.norm(n, axis=-1, keepdims=True)
        d = n @ sun; s.d = s.x * sun[0] + s.y * sun[1] + s.z * sun[2]; return np.clip(d, 0, 1) * sm(-soft, soft * 1.5, s.d)
    def alpha(s): return np.clip((1 - np.sqrt(s.q)) * s.r * S / 2 + .5, 0, 1)

def finish(b, rgb, air=None, thick=1., halo=.5):
    """limb darkening, a thin atmosphere lit by the sun, then the colors a screen shows"""
    a = b.alpha(); rgb = rgb * (.45 + .55 * b.z ** .45)[..., None]
    if air is not None:
        f = (1 - b.z) ** 2.6 * sm(-.25, .5, b.d) * thick; rgb = rgb * (1 - .5 * f)[..., None] + f[..., None] * air
    rgb = 1 - np.exp(-np.clip(rgb, 0, None) * 1.9); A = a
    if air is not None and halo:
        out = np.clip(np.sqrt(b.q) - 1, 0, None); h = np.exp(-out / .022) * sm(-.35, .6, (b.x * SUN[0] + b.y * SUN[1]) / np.sqrt(np.clip(b.q, 1e-6, None))) * halo * (1 - a) * sm(1, .97, np.hypot(X, Y))
        A = a + h; rgb = (rgb * a[..., None] + (air / air.max()) ** .8 * h[..., None]) / np.clip(A, 1e-6, None)[..., None]
    return np.clip(rgb, 0, 1), A

def craters(p, seed, n, lo, hi):
    r = np.random.default_rng(seed); c = r.normal(size=(n, 3)); c /= np.linalg.norm(c, axis=1, keepdims=True); R = lo * (hi / lo) ** (r.random(n) ** 2.6); h = np.zeros(p.shape[:2], np.float32); ray = np.zeros_like(h)
    for k in range(n):
        if (p[..., 0] * c[k, 0] + p[..., 1] * c[k, 1] + p[..., 2] * c[k, 2]).max() < .2: continue
        d = np.sqrt(np.clip(2 - 2 * (p @ c[k].astype(np.float32)), 0, None)) / R[k]; m = d < 2.2
        h[m] += (R[k] * np.where(d < 1, (d ** 2.6 - 1) * .8 + .45 * d ** 8, .45 * np.exp(-(d - 1) * 3.2)))[m]
        if r.random() < .06: ray += np.exp(-d / 2.6) * .5
    return h, ray

def rocky(seed, stops, f=1.7, bump=5., crat=0, big=.22, air=None, thick=1., clouds=0, sea=None, level=0., glow=None, ice=0, tint=.5, tilt=18):
    N = Noise(seed); b = Ball(.94, tilt, seed * 37); p = b.p; q = N.warp(p, f, .35); h = N.fbm(q, f, 8, .54); fine = N.fbm(p, f * 9, 4)
    c = ramp(np.clip(.5 + h * .62 + fine * .10, 0, 1), stops); H = h * .035 + fine * .004
    if crat: k, ray = craters(p, seed, crat, .018, big); H = H * .5 + k * .5; c = c * (1 + np.clip(k * 3, -.35, .4) + ray * .5)[..., None]
    gloss = 0
    if sea is not None:
        w = sm(level + .02, level - .02, h + fine * .06); deep = sm(level, level - .5, h); s = ramp(deep, sea); c = c * (1 - w[..., None]) + s * w[..., None]; H = H * (1 - w); gloss = w
    if ice: i = sm(ice, ice + .09, np.abs(b.lat) + fine * .10 + h * .07)[..., None]; c = c * (1 - i) + np.array([.80, .88, .95]) * i; gloss = gloss * (1 - i[..., 0])
    l = b.light(H, bump * 6); cl = 0
    if clouds: cl = np.clip((N.fbm(N.warp(p * np.array([1, 1.7, 1]), 1.6, .55), 2.3, 7, .56) + clouds - .45) * 2.1, 0, .96); l0 = b.light(cl * .02, 14)
    rgb = c * l[..., None] * 1.5
    hv = nrm(SUN + np.array([0, 0, 1])); sp = np.clip(b.x * hv[0] + b.y * hv[1] + b.z * hv[2], 0, 1); rgb = rgb + (gloss * (.45 * sp ** 60 + .10 * sp ** 9) * (l > 0))[..., None] * np.array([1, .95, .85])
    if clouds: rgb = rgb * (1 - cl[..., None]) + cl[..., None] * l0[..., None] * np.array([1., 1., 1.02]) * 1.25
    if glow: # hot cracks
        r = N.ridge(N.warp(p, 2.2, .25), 2.4, 4); g = np.clip((r - .60) * 4.2, 0, 1) * sm(.55, -.05, h); rgb = rgb * (1 - .8 * g[..., None]) + ramp(g, glow) * (g ** 1.2 * 2.2)[..., None] + gf(g, 9)[..., None] * ramp(np.full_like(g, .45), glow) * .55
    return finish(b, rgb + c * .006, None if air is None else col(air), thick)

def bands(b, N, stops, n=5., swirl=.05, contrast=1., storm=None, seed=0):
    p = b.p; w = N.fbm(p * np.array([1, 3, 1]), 2.6, 6, .58) * swirl + N.fbm(p * np.array([1.4, 7, 1.4]), 3, 5) * swirl * .5; la = b.lat + w; spot = 0
    if storm:
        x, y, z, s, _ = storm; c = nrm([x, y, z]); d = np.hypot((p @ nrm(np.cross([0, 1, 0], c))) / (s * 1.75), (p @ nrm(np.cross(c, np.cross([0, 1, 0], c)))) / s) + (p @ c < 0) * 9
        an = np.arctan2(p @ nrm(np.cross(c, np.cross([0, 1, 0], c))), p @ nrm(np.cross([0, 1, 0], c))); la = la + np.exp(-d ** 2 / 2.2) * .07 * np.sin(an * 1 + 3 * d); spot = sm(1.05, .8, d); swirlin = .5 + .5 * np.sin(d * 9 + an + N.fbm(p, 9, 4) * 2)
    r = np.random.default_rng(seed); t = np.zeros_like(la)
    for k in range(9): t += np.sin(la * n * (1 + k * .73) * 2.1 + r.random() * 6.3) / (1 + k * .45)
    fine = N.fbm(np.stack([p[..., 0] * .5, la * 9, p[..., 2] * .5], -1), 4, 5); c = ramp(np.clip(.5 + t * .15 * contrast + fine * .16, 0, 1), stops)
    if storm: c = c * (1 - .92 * spot[..., None]) + ramp(np.clip(swirlin * .8 + .1, 0, 1), storm[4]) * (.92 * spot)[..., None]
    return c
def rings_on(b, rgb, A, tilt, lean, inner, outer, stops, seed, dens=1.):
    """a flat ring round the globe: behind it, in front of it, each shading the other"""
    a = np.radians(tilt); u = X * np.cos(a) + Y * np.sin(a); v = -X * np.sin(a) + Y * np.cos(a); s = np.sin(np.radians(lean)); rr = np.hypot(u, v / s) / b.r
    r = np.random.default_rng(seed); g = np.linspace(0, 1, 700); prof = np.clip(.62 + sum(np.sin(g * f + r.random() * 6) / (1 + i * .3) for i, f in enumerate((9, 17, 31, 63, 121, 190))) * .17, .06, 1); prof *= 1 - .93 * np.exp(-((g - .70) / .016) ** 2); prof *= sm(0, .07, g) * sm(1, .965, g)
    t = np.clip((rr - inner) / (outer - inner), 0, 1); o = np.interp(t, g, gf(prof, .9)) * (rr > inner) * (rr < outer) * dens; c = ramp(t, stops) * .95
    P = np.stack([u * np.cos(a) - v * 0 , v, v / s * np.cos(np.radians(lean))], -1) / b.r; zz = v / s / b.r * np.cos(np.radians(lean)); px, py = X / b.r, Y / b.r; along = px * SUN[0] + py * SUN[1] + zz * SUN[2]; off = np.sqrt(np.clip(px ** 2 + py ** 2 + zz ** 2 - along ** 2, 0, None)); dark = sm(1.03, .95, off) * (along < 0); c = c * (1 - .93 * dark)[..., None]
    c = 1 - np.exp(-c * 1.9); front = v > 0; hide = np.where(front, 0, b.alpha()); o = o * (1 - hide)
    shade = np.zeros_like(rr); nx, ny, nz = b.x, b.y, b.z # the ring's shadow on the globe
    N = np.array([np.sin(a) * np.cos(np.radians(lean)), -np.cos(a) * np.cos(np.radians(lean)), np.sin(np.radians(lean))]); k = -(nx * N[0] + ny * N[1] + nz * N[2]) / (SUN @ N); hit = np.sqrt((nx + k * SUN[0]) ** 2 + (ny + k * SUN[1]) ** 2 + (nz + k * SUN[2]) ** 2); shade = np.interp(np.clip((hit - inner) / (outer - inner), 0, 1), g, gf(prof, 4)) * (k > 0) * (hit > inner) * (hit < outer)
    rgb = rgb * (1 - .72 * shade * b.alpha())[..., None]; A2 = o + A * (1 - o); return (c * o[..., None] + rgb * (A * (1 - o))[..., None]) / np.clip(A2, 1e-6, None)[..., None], A2
def gas(seed, stops, n=5., swirl=.05, contrast=1., storm=None, air="#ffffff", ring=None, tilt=16, lean=14):
    N = Noise(seed); b = Ball(.56 if ring else .94, tilt, seed * 31, lean); c = bands(b, N, stops, n, swirl, contrast, storm, seed); l = b.light(soft=.16)
    rgb, A = finish(b, c * l[..., None] * 1.55 + c * .004, col(air) * .8, .55, .25)
    return rings_on(b, rgb, A, tilt, lean + 6, *ring[:2], ring[2], seed, ring[3] if len(ring) > 3 else 1.) if ring else (rgb, A)

def icy(seed, stops, crack, air="#bfe0ff", width=.80, crat=0, cover=1.):
    N = Noise(seed); b = Ball(.94, 12, seed * 41); p = b.p; h = N.fbm(N.warp(p, 1.5, .3), 1.7, 7, .55); c = ramp(np.clip(.5 + h * .6, 0, 1), stops)
    r = np.maximum(N.ridge(N.warp(p, 1.3, .35), 1.5, 2), N.ridge(N.warp(p + 5, 1.6, .3), 2.6, 2) * .985); k = np.clip((r - width) / (1 - width) * 1.5, 0, 1) ** 1.3 * cover; c = c * (1 - .75 * k[..., None]) + col(crack) * (.75 * k)[..., None]
    H = h * .018 - k * .010 + N.fbm(p, 14, 4) * .003
    if crat: q, ray = craters(p, seed, crat, .015, .12); H = H + q * .4; c = c * (1 + np.clip(q * 2, -.3, .3) + ray * .4)[..., None]
    l = b.light(H, 32); hv = nrm(SUN + np.array([0, 0, 1])); sp = np.clip(b.x * hv[0] + b.y * hv[1] + b.z * hv[2], 0, 1)
    return finish(b, c * l[..., None] * 1.35 + (.10 * sp ** 22 * (l > 0))[..., None], col(air) * .8, .8, .35)

def star(seed, stops, glow, spots=0., grain=1., r=.80, flare=1.):
    N = Noise(seed); b = Ball(r, 10, seed * 23); p = b.p; g = N.ridge(N.warp(p, 5, .10), 10, 3); big = N.fbm(N.warp(p, 1.6, .4), 2.0, 5); t = .60 + .26 * (g - .5) * grain + .24 * big + .16 * b.z ** .6 - .06
    if spots: s = N.fbm(p * np.array([1, 1.5, 1]) + 4, 5.2, 4); t = t - sm(.42, .62, s) * spots * .55 * sm(.8, .5, np.abs(b.lat))
    t = t * (.62 + .38 * b.z ** .5); rgb = ramp(np.clip(t, 0, 1), stops); a = b.alpha(); rgb = 1 - np.exp(-rgb * 2.6)
    q = np.sqrt(b.q); an = np.arctan2(b.y, b.x); e = np.stack([np.cos(an) * 1.6, np.sin(an) * 1.6, np.clip(q, 0, 3) * .55], -1); f = 1 + flare * .55 * N.fbm(e, 2.2, 5); o = np.clip(q - 1, 0, None)
    h = (np.exp(-o / .035) * .85 + np.exp(-o / .11) * .55 * f) * sm(1, .86, np.hypot(X, Y)); h = np.clip(h, 0, 1) * (1 - a); G = col(glow); rim = (1 - b.z) ** 3 * a
    rgb = rgb + rim[..., None] * G * .35; A = a + h; return np.clip((rgb * a[..., None] + (1 - np.exp(-(G / G.max()) * 2.4)) * h[..., None]) / np.clip(A, 1e-6, None)[..., None], 0, 1), A
def eclipse(seed):
    N = Noise(seed); q = np.hypot(X, Y) / .62; an = np.arctan2(Y, X); e = np.stack([np.cos(an) * 2.2, np.sin(an) * 2.2, q * .35], -1); f = np.clip(.75 + .9 * N.fbm(e, 2.6, 6, .55), .1, 2); o = np.clip(q - 1, 0, None)
    h = np.exp(-o / .025) * 1.2 + np.exp(-o / .20) * .75 * f; bead = np.exp(-((X + .40) ** 2 + (Y + .475) ** 2) / .0022) * 3 + np.exp(-np.hypot(X + .40, Y + .475) / .07) * .9
    a = np.clip((1 - q) * .62 * S / 2 + .5, 0, 1); k = (h * (1 - a) + bead * (1 - .85 * a)); k *= sm(1, .82, np.hypot(X, Y)); c = 1 - np.exp(-k[..., None] * np.array([1.5, 1.42, 1.3])); A = np.maximum(a, np.clip(c.max(-1), 0, 1)); return np.clip(c / np.clip(A, 1e-6, None)[..., None], 0, 1), A

def real(name, spin=0, tilt=0, lean=0, gain=1.5, air=None, thick=1., halo=.4, ring=None, bump=0, tint=None, relief=0, detail=0):
    m = np.asarray(Image.open(f"{MAPS}/{name}.webp").convert("RGB"), np.float32) / 255; m = m ** 2.2; b = Ball(.56 if ring else .94, tilt, 0, lean); p = b.p; h, w = m.shape[:2]
    u = ((np.arctan2(p[..., 0], p[..., 2]) + np.radians(spin)) / (2 * np.pi) + .5) % 1 * w - .5; v = np.clip(np.arccos(np.clip(-p[..., 1], -1, 1)) / np.pi * h - .5, 0, h - 1)
    c = np.stack([mc(m[..., i], [v, u], order=1, mode="grid-wrap") for i in range(3)], -1); g = c.mean(-1)
    if tint: c = ramp(np.clip(g ** .45 * 1.15, 0, 1), tint)
    N = Noise(5); f = N.fbm(p, 16, 4) * detail; c = c * (1 + f)[..., None]; l = b.light(gf(g ** .45, .7) * .02 * bump + f * .006 * relief, 8 if bump or relief else 0, soft=.12)
    rgb, A = finish(b, c * l[..., None] * gain + c * .004, None if air is None else col(air), thick, halo)
    return rings_on(b, rgb, A, tilt, lean + 3, 1.24, 1.76, ring, 3) if ring else (rgb, A)

ALL = {
 # our own
 "sol-mercury": lambda: real("mercury", 60, 2, 4, 2.0, bump=1, detail=.12, relief=1),
 "sol-venus": lambda: real("venus", 20, 5, 0, 1.7, "#ffe2a8", .9, tint="0:#6b431c .35:#b98548 .65:#e2bd7c 1:#fbeecb"),
 "sol-earth": lambda: real("earth", 20, 18, 14, 2.3, "#6fb0ff", 1.),
 "sol-moon": lambda: real("moon", 0, 4, 0, 1.9, bump=1.2),
 "sol-mars": lambda: real("mars", 80, 20, 8, 1.9, "#ffb98a", .5, .25, bump=.8, detail=.08, relief=.6),
 "sol-jupiter": lambda: real("jupiter", -60, 6, 6, 1.7, "#ffe9cf", .4, .15),
 "sol-saturn": lambda: real("saturn", 0, 20, 18, 1.9, "#ffe9c0", .3, .1, ring="0:#5b4c38 .3:#a8906a .62:#d8c39a .75:#c2ab82 1:#8d7a5c"),
 "sol-uranus": lambda: real("uranus", 0, 60, 10, 1.8, "#d8fbff", .8, .3, tint="0:#3f7f8c .5:#86bfc6 .8:#b4dfe0 1:#e2f6f4", ),
 "sol-neptune": lambda: real("neptune", 0, 24, 8, 1.9, "#8fb8ff", .8, .35),
 # rocky worlds
 "rocky-desert": lambda: rocky(3, "0:#4a2413 .3:#8a4a22 .5:#bd7a3e .7:#dba968 1:#f3dcae", 1.8, 6, 18, .12, "#ffd2a0", .7),
 "rocky-crater": lambda: rocky(8, "0:#2e2b2a .35:#5d5753 .6:#8d8680 .8:#aca59d 1:#d5cfc7", 1.6, 5, 230, .30),
 "rocky-lava": lambda: rocky(5, "0:#0d0a0a .4:#231c1b .7:#3b302c 1:#5c4c44", 1.7, 7, 0, glow="0:#3a0400 .35:#c22a04 .7:#ff8a1c 1:#ffe9a0", air="#d8501c", thick=.45),
 "rocky-ocean": lambda: rocky(11, "0:#5a4a2c .5:#3f5a2c .62:#4f6d34 .8:#8a7a4e 1:#d8d2c4", 1.5, 6, sea="0:#1c6f8e .3:#0d3f78 1:#04173c", level=.10, clouds=.24, ice=.86, air="#7db8ff"),
 "rocky-jungle": lambda: rocky(21, "0:#142a12 .4:#234a1b .6:#3b6a26 .8:#6f8a3a 1:#b5a870", 1.7, 7, sea="0:#2f8f86 .4:#0f5560 1:#062a35", level=-.22, clouds=.16, air="#a8f0c8"),
 "rocky-violet": lambda: rocky(14, "0:#1d1030 .35:#472a66 .55:#744a92 .75:#a987bd 1:#e6d3ea", 1.9, 6, 60, .16, "#c9a0ff", .9),
 # gas giants
 "gas-amber": lambda: gas(2, "0:#5a2c14 .25:#a5622f .45:#d9a569 .62:#f2ddb6 .8:#c98a50 1:#fbf0da", 5.2, .055, 1, (.25, .33, .9, .155, "0:#7c2410 .5:#b8472a 1:#e8a07a"), "#ffe6c0"),
 "gas-blue": lambda: gas(6, "0:#0a1f55 .3:#1c4aa0 .5:#3a78cf .7:#79aee8 1:#dcefff", 3.6, .05, .85, (-.2, -.25, .95, .11, "0:#07153d .6:#143a80 1:#5d92d6"), "#a9ceff"),
 "gas-violet": lambda: gas(9, "0:#241046 .3:#4f2a86 .5:#8456bb .7:#b890da 1:#f0dcf6", 4.8, .08, 1, (.1, .1, .99, .13, "0:#3a1050 .5:#a04aa8 1:#ffd0f0"), "#dcb8ff"),
 "gas-green": lambda: gas(12, "0:#05302a .3:#0f5f50 .5:#2f9478 .7:#7ec9a2 1:#e2f7d8", 4.2, .06, .9, None, "#b6ffe0"),
 "gas-ringed": lambda: gas(4, "0:#7a5a30 .3:#b48f58 .5:#d9bd86 .7:#efdcb0 1:#fff6dc", 5.5, .025, .8, None, "#fff0cc", (1.26, 1.74, "0:#4a3c2a .3:#a38a62 .65:#e2cda2 1:#8a7656"), 22, 15),
 "gas-rose": lambda: gas(17, "0:#4a1226 .3:#8e3450 .5:#c96a78 .7:#eeb0a4 1:#ffe9dc", 4.4, .05, .9, None, "#ffc8c8", (1.30, 1.72, "0:#3a2030 .4:#9a6a78 .7:#e8c4c0 1:#7a5060", .85), -24, 13),
 # ice and moons
 "ice-blue": lambda: icy(3, "0:#3f7fb0 .4:#7fb6d9 .7:#c2e2f2 1:#ffffff", "#1a4f86"),
 "ice-cracked": lambda: icy(7, "0:#a89a86 .4:#cfc6b6 .7:#ece7dc 1:#ffffff", "#8a5a3c", "#ffffff", .72),
 "ice-dark": lambda: icy(10, "0:#0e141f .4:#26344a .7:#4c6685 1:#9db9d2", "#9fe0ff", "#8fc8ff", .80, 60),
 "moon-sulfur": lambda: rocky(26, "0:#5a2a08 .25:#a8721c .5:#dcb83c .7:#f2e08a 1:#fff8dc", 2.3, 3, 24, .07),
 "moon-rust": lambda: rocky(31, "0:#2c1610 .4:#5e3222 .6:#8a5038 .8:#b57f5c 1:#e0bc98", 1.5, 5, 150, .20),
 "moon-pearl": lambda: rocky(35, "0:#7d7a80 .4:#aaa6aa .6:#ccc8c8 .8:#e2dedb 1:#ffffff", 1.4, 4, 170, .16),
 # stars, for the middle
 "star-gold": lambda: star(3, "0:#5a1200 .35:#d85a08 .6:#ffa726 .82:#ffdc78 1:#fffbe6", "#ff9a2a", .45),
 "star-red": lambda: star(6, "0:#1c0202 .35:#7c1206 .6:#d8360e .82:#ff7a30 1:#ffd29a", "#ff3a14", .55),
 "star-orange": lambda: star(9, "0:#2c0600 .35:#a83004 .6:#f0700e .82:#ffb04a 1:#ffeec0", "#ff6a18", .35),
 "star-blue": lambda: star(12, "0:#06194a .35:#1c5ad8 .6:#5aa6ff .82:#b8e0ff 1:#ffffff", "#4a9aff", .1),
 "star-white": lambda: star(15, "0:#4a5470 .35:#a8b8d8 .6:#e2ebfa .82:#fbfdff 1:#ffffff", "#c8dcff", .05, .8),
 "star-eclipse": lambda: eclipse(4),
}
def make(n):
    rgb, A = ALL[n](); im = np.dstack([np.clip(rgb, 0, 1) ** (1 / 2.2) if not n.startswith("star") else np.clip(rgb, 0, 1) ** (1 / 1.5), np.clip(A, 0, 1)])
    Image.fromarray((im * 255 + .5).astype(np.uint8), "RGBA").convert("RGBa").resize((OUT, OUT), Image.LANCZOS).convert("RGBA").save(f"{sys.argv[1]}/{n}.webp", quality=88, method=6)
if __name__ == "__main__":
    os.makedirs(sys.argv[1], exist_ok=True); names = sys.argv[2:] or list(ALL)
    from multiprocessing import Pool
    with Pool(min(4, os.cpu_count())) as pool: list(pool.imap_unordered(make, names))
