"""Makes the background sounds in web/sounds: python3 tools/sounds.py <folder with the recordings>
Needs numpy, scipy and ffmpeg. The recordings (rain, stream, fireplace, summer-night, birds, wind .ogg)
come with the program Blanket; see web/sounds/CREDITS.txt."""
import subprocess, sys, os
import numpy as np
from scipy.signal import butter, sosfilt, fftconvolve
SR = 48000
SRC, OUT = sys.argv[1], os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "web", "sounds")
rng = np.random.default_rng(7)
n = lambda s: int(s * SR)
def band(x, lo=None, hi=None, order=2):
    if lo: x = sosfilt(butter(order, lo, "high", fs=SR, output="sos"), x, axis=0)
    if hi: x = sosfilt(butter(order, hi, "low", fs=SR, output="sos"), x, axis=0)
    return x
def noise(s, colour=0):  # stereo; colour 0 white, 1 pink, 2 brown; it joins up with itself
    m = n(s); f = np.fft.rfftfreq(m, 1 / SR); f[0] = 1
    a = np.maximum(f, 20) ** (-colour / 2)
    x = np.stack([np.fft.irfft(a * np.exp(2j * np.pi * rng.random(len(f))), m) for _ in range(2)], 1)
    return x / x.std()
def slow(s, every, lo=0, hi=1):  # a wandering line that joins up with itself
    k = max(4, int(s / every)); p = rng.random(k); t = np.linspace(0, k, n(s), endpoint=False); i = t.astype(int); u = t - i; u = u * u * (3 - 2 * u)
    return (lo + (hi - lo) * (p[i] * (1 - u) + p[(i + 1) % k] * u))[:, None]
def read(name, start=0, s=None, extra=""):
    cmd = ["ffmpeg", "-v", "error", "-ss", str(start), "-i", os.path.join(SRC, name + ".ogg")] + (["-t", str(s)] if s else []) + (["-af", extra] if extra else []) + ["-ar", str(SR), "-ac", "2", "-f", "f32le", "-"]
    return np.frombuffer(subprocess.run(cmd, capture_output=True, check=True).stdout, np.float32).reshape(-1, 2).astype(float)
def ring(x, fade=3.0):  # the end melts into the beginning
    k = n(fade); w = np.sin(np.linspace(0, np.pi / 2, k))[:, None]
    y = x[:-k].copy(); y[:k] = x[:k] * w + x[-k:] * w[::-1]; return y
def tame(x, rms, peak=.7):  # as loud as the others, with sudden cracks rounded off
    x = x * 10 ** (rms / 20) / np.sqrt((x ** 2).mean()); return np.tanh(x / peak) * peak
def room(x, s, hi, wet):
    t = np.arange(n(s)) / SR; r = band(rng.standard_normal((n(s), 2)), 150, hi) * np.exp(-t * 6.9 / s)[:, None]; r /= np.sqrt((r ** 2).sum(0))
    y = np.vstack([x, np.zeros((n(s), 2))]); return y * (1 - wet) + np.stack([fftconvolve(x[:, c], r[:, c])[:len(y)] if len(y) <= len(x) + n(s) - 1 else np.pad(fftconvolve(x[:, c], r[:, c]), (0, 1)) for c in (0, 1)], 1) * wet
def pan(x, p): return np.stack([x * np.cos((p + 1) * np.pi / 4), x * np.sin((p + 1) * np.pi / 4)], 1)
def write(name, x, rate=88):
    print(f"{name:12} {len(x)/SR:5.1f} s  mean {20*np.log10(np.sqrt((x**2).mean())):.1f} dB  peak {np.abs(x).max():.2f}")
    p = subprocess.run(["ffmpeg", "-v", "error", "-y", "-f", "f32le", "-ar", str(SR), "-ac", "2", "-i", "-", "-c:a", "libopus", "-b:a", f"{rate}k", "-map_metadata", "-1", os.path.join(OUT, name + ".ogg")], input=x.astype(np.float32).tobytes(), check=True)
def ends(x, s=.02): k = n(s); x[-k:] *= np.linspace(1, 0, k)[:, None]; return x
def wrap(x, add, at):  # put a sound in, going on at the beginning if it runs over the end
    i = (np.arange(len(add)) + at) % len(x); np.add.at(x, i, add)

LOUD = -27
os.makedirs(OUT, exist_ok=True)
write("white", tame(band(np.vstack([noise(20)] * 2), None, 11000, 1)[-n(20):], LOUD), 96)
write("rain", tame(ring(band(read("rain", 8, 66), 70)), LOUD))
write("river", tame(ring(band(read("stream", 20, 66), 90)), LOUD))

# the soft roar of a fire: low noise that breathes, and a flutter on top
def roar(s):
    a = band(np.vstack([noise(s, 2)] * 2), 45, 260)[-n(s):] * (slow(s, .22, .35, 1) * slow(s, 2.5, .6, 1)); b = band(np.vstack([noise(s, 1)] * 2), 300, 1400, 1)[-n(s):] * slow(s, .12, .1, 1) * slow(s, 3, .4, 1)
    return a / a.std() + .22 * b / b.std()
def pops(x, count, loud):  # a crack: a click that rings for a moment in the wood
    for at in np.sort(rng.random(count)) * len(x) / SR:
        for _ in range(1 + rng.geometric(.45)):
            m = n(.03); t = np.arange(m) / SR; f = rng.uniform(900, 5200)
            c = rng.standard_normal(m) * np.exp(-t * rng.uniform(250, 900)) + .7 * np.sin(2 * np.pi * f * t) * np.exp(-t * rng.uniform(300, 700))
            wrap(x, pan(c * loud * rng.random() ** 3, rng.uniform(-.6, .6)), int((at + rng.exponential(.06)) * SR))
    return x
write("fire", tame(pops(roar(40), 14, 1.2), LOUD + 1))
f = band(read("fireplace", 0, None, "highpass=f=110,afftdn=nr=20:nf=-38"), 150)[n(.3):]
f = np.vstack([ring(f, 1.5)] * 2); f = f / f.std()
write("crackle", tame(pops(roar(len(f) / SR) * .4 + f * .6, 170, 9), LOUD + 1, .6))

c = read("summer-night", 1, 46); c = ring(band(c, 180, 7000), 4)
write("night", tame(c / c.std() + .35 * band(np.vstack([noise(len(c) / SR, 2)] * 2), 80, 500)[-len(c):], LOUD - 3))
def owl(pitch, calls, where):
    x = np.zeros(n(sum(d + g for d, g, _ in calls) + .1)); at = 0
    for d, gap, loud in calls:
        m = n(d); t = np.linspace(0, 1, m); f = pitch * (1 + .035 * np.sin(np.pi * t) - .03 * t ** 3); ph = 2 * np.pi * np.cumsum(f) / SR
        e = np.sin(np.pi * np.minimum(1, t / .24) / 2) ** 2 * np.minimum(1, (1 - t) / .4) ** 1.3; breath = band(rng.standard_normal(m), pitch * .8, pitch * 2.2)
        x[at:at + m] += loud * e * (np.sin(ph) + .13 * np.sin(2 * ph + .4) + .05 * np.sin(3 * ph) + .06 * breath); at += m + n(gap)
    y = room(pan(x, where), 2.0, 1500, .45); return ends(y / np.abs(y).max() * .17, .2)
write("owl-1", owl(318, [(.34, .16, .8), (.12, .07, .55), (.42, .42, 1), (.36, .3, .85), (.44, .1, .8)], -.5), 64)  # a great horned owl
write("owl-2", owl(372, [(.3, .14, .75), (.11, .07, .5), (.38, .38, 1), (.33, .1, .8)], .6), 64)                          # and one further off

# leaves: thousands of small brushes that come and go with the wind
s = 60; gust = (slow(s, 4, 0, 1) * slow(s, 9, .35, 1)) ** 1.4 + .06
leaves = band(np.vstack([noise(s, .6)] * 2), 1100, 7500, 1)[-n(s):] * slow(s, .035, .15, 1) * slow(s, .012, .5, 1) * gust; leaves /= leaves.std()
air = band(np.vstack([noise(s, 2)] * 2), 90, 420)[-n(s):] * (gust * .7 + .3); air /= air.std()
b = band(read("birds", 6, s + 4, "afftdn=nr=14:nf=-42"), 1500, 7500, 2); b = ring(b, 4)[:n(s)]; b /= b.std()
write("forest", tame(leaves + .5 * air + .28 * b, LOUD - 1, .6))

def bowl(f0, s=16):  # each tone twice, a hair apart, which makes it sway
    t = np.arange(n(s)) / SR; x = np.zeros((len(t), 2))
    for ratio, loud, last, sway in [(1, 1, 7.5, .45), (2.74, .42, 4.2, .8), (5.17, .13, 1.9, 1.3), (8.2, .045, .8, 2.1)]:
        for k, p in ((-.5, -.35), (.5, .35)): x += pan(loud * np.sin(2 * np.pi * (f0 * ratio + k * sway) * t + rng.random() * 6) * np.exp(-t / last * 1.6), p)
    x *= (np.minimum(1, t / .012) ** .7)[:, None]; k = n(.05); x[:k] += pan(band(rng.standard_normal(k), 200, 1500) * np.exp(-np.arange(k) / SR * 90) * .12, 0)
    y = room(x, 2.5, 3500, .25)[:len(t)]; return ends(y / np.abs(y).max() * .34, 3)
for i, f0 in enumerate((174.6, 220.0, 261.6)): write(f"bell-{i+1}", bowl(f0), 80)

beats = 12; x = np.zeros((n(beats * 1.06), 2)); step = len(x) / beats
def thump(f, d, loud):
    m = n(.32); t = np.arange(m) / SR; ph = 2 * np.pi * np.cumsum(f * (1 + .7 * np.exp(-t * 45))) / SR
    return pan(loud * (1 - np.exp(-t * 350)) * np.exp(-t / d) * (np.sin(ph) + .45 * np.sin(2 * ph + .5) + .16 * np.sin(3 * ph)) + loud * .25 * band(rng.standard_normal(m), 40, 180) * np.exp(-t / d), 0)
for i in range(beats):
    at = int(step * i + n(.02) + rng.normal(0, .008) * SR); l = rng.uniform(.93, 1.05); wrap(x, thump(52, .060, .5 * l), at); wrap(x, thump(66, .042, .34 * l), at + n(.33))
write("heart", x * .9, 64)
