# Colors the ring from tools/ring.py and draws the plain sun: python3 tools/ring.py /tmp/ring.png 512 128; python3 tools/rings.py web/img
import numpy as np, sys
from PIL import Image
im = np.asarray(Image.open("/tmp/ring.png").convert("RGBA")).astype(float) / 255; out = sys.argv[1]
l = (im[..., :3] * [.3, .6, .1]).sum(-1)
# dark, middle and bright of each metal; the brightest spots stay nearly white
T = {"silver": ("#101218", "#9aa0ad", "#ffffff"), "gold": ("#1c0f02", "#c98a2b", "#fff1c4"), "copper": ("#1a0803", "#b8623a", "#ffe0c8"), "red": ("#160205", "#a01722", "#ffc4bd"), "blue": ("#020a1e", "#2660c4", "#cfe6ff"), "green": ("#03130a", "#23824d", "#cff7da"), "violet": ("#0d0420", "#7440c8", "#ecdcff"), "black": ("#050608", "#3c4049", "#dfe4ee")}
hx = lambda s: np.array([int(s[i:i+2], 16) / 255 for i in (1, 3, 5)])
prev = []
for n, (a, b, c) in T.items():
    a, b, c = map(hx, (a, b, c)); t = l[..., None]; rgb = np.where(t < .5, a + (b - a) * t * 2, b + (c - b) * (t * 2 - 1))
    x = Image.fromarray((np.dstack([rgb, im[..., 3]]) * 255).round().astype(np.uint8), "RGBA").resize((384, 384), Image.LANCZOS); x.save(f"{out}/ring-{n}.webp", quality=90, method=6); prev.append(x)
s = Image.new("RGBA", (1600, 800), "#070810")
for i, x in enumerate(prev): s.alpha_composite(x, (i % 4 * 400 + 8, i // 4 * 400 + 8))
s.save("/tmp/rings.png")
# a sun of our own, for when the middle opens nothing: grain, darker towards the edge
N = 640; rng = np.random.default_rng(4); yy, xx = np.mgrid[0:N, 0:N]; r = np.hypot(xx - N/2 + .5, yy - N/2 + .5) / (N/2 - 4)
def nz(p):
    f = np.fft.fftfreq(N)[:, None] ** 2 + np.fft.rfftfreq(N)[None] ** 2; f[0, 0] = 1; z = np.fft.irfft2(np.fft.rfft2(rng.standard_normal((N, N))) * f ** (-p / 2) * np.exp(-f * 60), (N, N)); return z / z.std()
mu = np.sqrt(np.clip(1 - r * r, 0, 1)); t = np.clip(.30 + .62 * mu ** .55 + .035 * nz(.6) + .045 * nz(1.7), 0, 1)[..., None]
k = [hx(x) for x in ("#5a1402", "#e0761a", "#ffc45a", "#fff6d8")]; q = t * 3; i = np.clip(q.astype(int), 0, 2); K = np.array(k); c = K[i[..., 0]] + (K[i[..., 0] + 1] - K[i[..., 0]]) * (q - i)
Image.fromarray((np.dstack([c, np.clip((1 - r) * (N / 2) / 1.5, 0, 1)]) * 255).round().astype(np.uint8), "RGBA").resize((512, 512), Image.LANCZOS).save(f"{out}/sun.webp", quality=88, method=6)
s2 = Image.new("RGBA", (512, 512), "#070810"); s2.alpha_composite(Image.open(f"{out}/sun.webp").convert("RGBA")); s2.resize((400, 400)).save("/tmp/sun.png")
