#!/usr/bin/env python3
"""Draws Solarium's logo: a map of the solar system in points of light, in an oval of night with
cloudy fire burning round it, dark and middle blue with some purple. Needs Pillow and numpy.

    python3 tools/logo.py OUTFOLDER [seed]
    python3 tools/logo.py OUTFOLDER seed ring      only the fire, as a circle: solarium-fire.webp, which the window
                                                   and the website stretch round their whole solar system
"""
import math, os, sys
import numpy as np
from PIL import Image

out = sys.argv[1]
seed = int(sys.argv[2]) if len(sys.argv) > 2 else 21
os.makedirs(out, exist_ok=True)

def noise(rng, x, y, n=256):
    g = rng.random((n, n)).astype(np.float32)
    i, j = np.floor(x).astype(int), np.floor(y).astype(int)
    u, v = x - i, y - j
    u, v = u*u*u*(u*(u*6-15)+10), v*v*v*(v*(v*6-15)+10)
    a, b, c, d = g[j % n, i % n], g[j % n, (i+1) % n], g[(j+1) % n, i % n], g[(j+1) % n, (i+1) % n]
    return (a*(1-u)+b*u)*(1-v)+(c*(1-u)+d*u)*v

def fbm(rng, x, y, octaves):
    s, a, t = 0, .5, 0
    for _ in range(octaves):
        s = s + a*noise(rng, x, y); t += a
        x, y, a = x*2.03+17.1, y*2.01+9.7, a*.5
    return s/t

def smooth(a, b, x):
    t = np.clip((x-a)/(b-a), 0, 1)
    return t*t*(3-2*t)

# The orb is an oval, tilted like the orbits in it, and flies along its length to the upper right. What burns off
# it trails to the lower left. The flow is worked out where the oval is a circle and the way ahead is (1, 0).
LEAN, OVAL = math.radians(-24), .62
RINGS, MIDDLES = [.70, .79, .85], [(.15, -.07), (.09, -.04), (.05, -.02)]

ONLY_FIRE = "ring" in sys.argv
if ONLY_FIRE:
    LEAN, OVAL, RINGS[0], MIDDLES[0] = 0, 1, .74, (.03, 0)

def flat(x, y):
    """From the picture (from the orb's middle) to where the oval is a circle."""
    return x*math.cos(LEAN)+y*math.sin(LEAN), (-x*math.sin(LEAN)+y*math.cos(LEAN))/OVAL

def back_to_oval(a, b):
    b = b*OVAL
    return a*math.cos(LEAN)-b*math.sin(LEAN), a*math.sin(LEAN)+b*math.cos(LEAN)

def lerp(g, x, y):
    """g at places given in cells, wrapping round."""
    n = g.shape[0]
    i, j = np.floor(x).astype(np.int32), np.floor(y).astype(np.int32)
    u, v = x-i, y-j
    i, j = i % n, j % n
    k, l = (i+1) % n, (j+1) % n
    f = g.ravel()
    a, b = f[j*n+i], f[j*n+k]
    c, d = f[l*n+i], f[l*n+k]
    a = a+(b-a)*u; c = c+(d-c)*u
    return a+(c-a)*v

def fire(S, R, middle, layer, steps=78, N=320):
    """Gas streaming off the ring, as a fluid would. The flow is worked out on a small grid; then every point
    of the picture is followed back along it, gathering what the ring gave off on the way. That keeps the
    fine threads which real smoke has. Gives the young, hot gas and the old, cool smoke."""
    rng = np.random.default_rng(seed*100+layer)
    p = (np.arange(N, dtype=np.float32)+.5)/N*2-1
    H, G = 1.65, -.15                                    # half the grid's width, and its middle, behind the orb's
    X, Y = np.meshgrid(p*H+G, p*H); r = np.hypot(X, Y)+1e-6; nx, ny = X/r, Y/r
    front = nx                      # 1 where it meets the wind, -1 in its lee
    f = np.fft.fftfreq(N)*N*math.pi/H; KX, KY = np.meshgrid(f, f); K2 = KX**2+KY**2; K2[0, 0] = 1
    calm = np.exp(-K2*1.2e-6)
    shell = np.exp(-((r-R-.012)/.030)**2).astype(np.float32); sx, sy = np.meshgrid(p, p); edge = 1-smooth(.86, .99, np.maximum(np.abs(sx), np.abs(sy)))
    # the wind parts in front of the ring, runs along its sides and closes behind it
    q, wind = np.minimum((R/np.maximum(r, R))**2, 1), .92
    ur, ut = -wind*(1-q)*front, wind*(1+q)*ny
    wx, wy = ur*nx-ut*ny, ur*ny+ut*nx
    lee = .50*(1-smooth(-.70, .05, front))   # it breaks away at the sides, and trails off broad
    wx, wy = wx*(1-lee)-wind*lee, wy*(1-lee)
    layers = [rng.random((64, 64)).astype(np.float32) for _ in range(4)]
    def patch(x, y, t, size):                            # clumps on the ring that come and go
        a = lerp(layers[0], x*size+t*.9+40, y*size+40)*.62+lerp(layers[1], x*size*2.3-t*1.3+40, y*size*2.3+t+40)*.38
        return a
    # turbulence as in real gas: eddies of every size, the small ones weaker by Kolmogorov's law
    kk = np.sqrt(K2)/math.pi; kk[0, 0] = 1
    amp = np.where((kk > 3) & (kk < 90), kk**(-8/3-.35), 0); eddies = []
    for _ in range(3):
        F = amp*np.exp(2j*math.pi*rng.random((N, N)))
        a, b = np.fft.ifft2(1j*KY*F).real, np.fft.ifft2(-1j*KX*F).real
        k = math.sqrt(float((a*a+b*b).mean())); eddies.append(((a/k).astype(np.float32), (b/k).astype(np.float32)))
    free = smooth(-.02, .30, (r-R)/(1-R))                # it breaks up more, the further from the ring
    u, v, dt, flow = np.zeros((N, N), np.float32), np.zeros((N, N), np.float32), .011, []
    for n in range(steps):
        t = n*.055
        m = np.clip(patch(X, Y, t, 3.4)-.40, 0, 1)*shell
        kick = patch(X, Y, t+7, 7.5)-.5
        u += dt*(m*nx*62+shell*(-ny*7+kick*nx*30)); v += dt*(m*ny*62+shell*(nx*7+kick*ny*30))
        w = (np.roll(v, -1, 1)-np.roll(v, 1, 1)-np.roll(u, -1, 0)+np.roll(u, 1, 0))*N/4/H   # keep small eddies alive
        gw = np.abs(w); gx, gy = np.roll(gw, -1, 1)-np.roll(gw, 1, 1), np.roll(gw, -1, 0)-np.roll(gw, 1, 0)
        q = np.hypot(gx, gy)+1e-3; u += dt*.055*gy/q*w; v -= dt*.055*gx/q*w
        bx, by = (sx-u*dt/H+1)*N/2-.5, (sy-v*dt/H+1)*N/2-.5
        u, v = lerp(u, bx, by)*edge*.994, lerp(v, bx, by)*edge*.994
        U, V = np.fft.fft2(u), np.fft.fft2(v)
        D = (KX*U+KY*V)/K2                               # what goes in comes out: no gas piles up
        u, v = np.fft.ifft2((U-KX*D)*calm).real.astype(np.float32), np.fft.ifft2((V-KY*D)*calm).real.astype(np.float32)
        c = [max(0, math.cos(t*.55-k*2.094))**1 for k in range(3)]; h = (.07+.27*free)/math.sqrt(sum(k*k for k in c))
        tu, tv = sum(k*e[0] for k, e in zip(c, eddies)), sum(k*e[1] for k, e in zip(c, eddies))
        out_ = (.30+.04*front)*np.exp(-np.maximum(r-R, 0)*4.5)
        flow.append(((u*.30+tu*h+nx*out_+wx).astype(np.float32), (v*.30+tv*h+ny*out_+wy).astype(np.float32)))
    q = (np.arange(S, dtype=np.float32)+.5)/S*2-1
    PX, PY = flat(*np.meshgrid(q-middle[0], q-middle[1])); on = np.hypot(PX, PY) > R-.17
    x, y = PX[on], PY[on]
    young, old, tex = np.zeros_like(x), np.zeros_like(x), np.zeros_like(x)
    def burn(x, y, t):                                   # what the ring gives off, there and then
        near = np.exp(-((np.sqrt(x*x+y*y)-R+.018)/.026)**2)*.62
        thread = (1-np.abs(2*patch(x, y, t, 13.)-1))**5
        clump = np.clip(patch(x, y, t+3, 4.)*2.1-.62, 0, 1.4)
        return near*(clump*.35+thread*(.25+clump)*1.5)
    def torn(x, y, size):                                # sharp, wrinkled threads, as in pictures of the sun's plasma
        t, a = 0, .55
        for k in range(5):
            t = t+a*(1-np.abs(2*lerp(layers[k % 4], x*size+31*k, y*size+17*k)-1))**2.6; size *= 2.07; a *= .62
        return t
    for n in range(steps-1, -1, -1):
        age = steps-1-n; u, v = flow[n]; g = 0
        for half in (0, 1):
            cx, cy = ((x-G)/H+1)*N/2-.5, (y/H+1)*N/2-.5
            x = x-lerp(u, cx, cy)*dt/2; y = y-lerp(v, cx, cy)*dt/2
            g = g+burn(x, y, n*.030)*.5
        young += g*math.exp(-age/17.); old += g*math.exp(-age/60.)
        if age in (7, 17, 30): tex += torn(x, y, {7: 9., 17: 7., 30: 5.5}[age])/3  # then the wind has drawn it out along its way
    a, b = np.zeros((S, S), np.float32), np.zeros((S, S), np.float32); tex = np.clip((tex-.34)*3.1, 0, 2.4)**1.5; a[on], b[on] = young*(.12+1.25*tex), old*(.30+1.0*tex)
    return a, b

def layered(job):
    return fire(*job)

def grow(m, S):
    if m.shape[0] == S: return m
    return np.asarray(Image.fromarray(m).resize((S, S), Image.BICUBIC), np.float32)


def draw(S, level, gas):
    """level 0: the full picture, 1: for 48 to 64 pixels, 2: for 16 to 32 pixels."""
    rng = np.random.default_rng(seed)
    p = (np.arange(S, dtype=np.float32)+.5)/S*2-1
    mx, my = MIDDLES[level]; far = np.maximum(np.abs(p[None, :]), np.abs(p[:, None]))
    X, Y = np.meshgrid(p-mx, p-my)
    FA, FB = flat(X, Y); r, th = np.hypot(FA, FB), np.arctan2(FB, FA)
    steep = np.hypot(FA, FB/OVAL)/np.maximum(r, 1e-3)    # to turn a difference in r into a distance in the picture
    R = RINGS[level]
    E = np.zeros((S, S, 3), np.float32)
    add = lambda m, c: E.__iadd__(m[..., None]*np.array(c, np.float32))

    # --- violet fire and star cloud: noise pulled into long tongues that swirl round the ring
    over = (r-R)/(1-R)                       # 0 at the ring, 1 at the edge of the picture
    w1 = fbm(rng, X*2.4+20, Y*2.4+20, 5)-.5
    w2 = fbm(rng, X*2.4+50, Y*2.4+50, 5)-.5
    away = 1-smooth(.74, .985, far)
    front = FA/np.maximum(r, 1e-3)
    young, old = (np.maximum(grow(m, S), 0) for m in gas)
    # the light comes from the ring, so smoke with smoke in front of it is darker
    shade = np.zeros_like(old)
    for q in (.008, .018, .032, .052):
        k = np.maximum(r-q, R)/np.maximum(r, 1e-3)
        shade += lerp(old, (X*k+mx+1)*S/2-.5, (Y*k+my+1)*S/2-.5)*(r > R)
    lit = .35+.65*np.exp(-shade*.12)
    smoke = (1-np.exp(-(old*.33)**1.25))*away
    hot = (1-np.exp(-(young*.26)**1.6))*away
    back = np.maximum(0, -FA-R*.80)       # how far down the tail
    dim = np.exp(-back*3.1-np.maximum(r-R, 0)*.6)
    # dark and middle blues, with purple only here and there
    lean_ = smooth(.07, .22, w1+.35*w2)*.9
    mix = lambda c, d: (1-lean_)[..., None]*np.array(c, np.float32)+lean_[..., None]*np.array(d, np.float32)
    E += (smoke*lit*dim)[..., None]*mix((.030, .165, .74), (.44, .12, .84))
    E += (smoke**2.2*dim*.95)[..., None]*mix((.16, .46, 1.0), (.66, .34, 1.0))
    E += hot[..., None]*mix((.06, .32, .98), (.50, .28, 1.0))*.95
    add(hot**2.4*1.1, (.52, .78, 1.0))
    add(np.exp(-np.maximum(r-R, 0)/.030)*np.maximum(front+.25, 0)**1.5*(r > R)*.12, (.10, .30, 1.0))  # pressed flat in front
    body = smoke

    if ONLY_FIRE:
        E = 1-np.exp(-E*1.35)
        A = np.maximum(np.clip(E.max(-1)*1.06, 0, 1), np.clip(smoke*dim*.45, 0, .6))*(1-smooth(.95, .995, far))
        return np.dstack([np.clip(E/np.maximum(A, 1e-3)[..., None], 0, 1), A])

    # --- the night inside
    ragged = (w1*.10+(fbm(rng, FA*6+90, FB*6+90, 5)-.5)*.09) if level == 0 else 0   # the night ends in tatters
    inside = 1-smooth(R-.075, R+.012, r+ragged)
    n1 = fbm(rng, X*2.1+5+w1, Y*2.1+5+w2, 6); n2 = fbm(rng, X*2.9+33, Y*2.9+33, 6)
    E *= (1-(1-smooth(R-.13, R-.015, r+ragged))*.93)[..., None]
    add(inside, (.010, .013, .040))
    add(inside*np.clip(n1-.42, 0, 1)*1.05, (.16, .16, .60)); add(inside*np.clip(n2-.47, 0, 1)*1.0, (.42, .12, .60))
    add(inside*np.exp(-(r/(R*.42))**2)*.16, (.55, .50, 1.0))
    add(inside*smooth(R*.62, R, r)**2*.20, (.14, .38, .95))  # the ring lights the edge

    # --- points of light
    f = R/[.70, .78, .84][level]                         # sizes are for a ring that fills the picture
    def point(x, y, core, c, a, halo=5.0, hazy=.16):
        core = core*f
        k = core*halo*2.6
        x0, x1 = max(0, int((x+mx-k+1)/2*S)), min(S, int((x+mx+k+1)/2*S)+2)
        y0, y1 = max(0, int((y+my-k+1)/2*S)), min(S, int((y+my+k+1)/2*S)+2)
        if x0 >= x1 or y0 >= y1: return
        q = (X[y0:y1, x0:x1]-x)**2+(Y[y0:y1, x0:x1]-y)**2
        g = np.exp(-q/(2*core*core)); h = np.exp(-np.sqrt(q)/(core*halo*.42))*smooth(k*k, 0, q)
        c = np.array(c, np.float32); white = c*.35+.65
        E[y0:y1, x0:x1] += a*(g[..., None]*white+hazy*h[..., None]*c)

    icy, violet, pale, gold = (.52, .78, 1), (.72, .50, 1), (.85, .92, 1), (1, .78, .42)
    if level < 2:
        for _ in range(620 if level == 0 else 60):       # far stars, thicker in a band
            a, q = rng.random()*2*math.pi, math.sqrt(rng.random())*R*.96
            m = rng.random()**7
            point(*back_to_oval(q*math.cos(a), q*math.sin(a)), .0011+.0017*m, [pale, icy, violet, gold][rng.choice(4, p=[.45, .3, .2, .05])], .16+.85*m)
    tilt, lean = (.60, .56, .52)[level], LEAN
    def at(rad, a):
        u, v = f*rad*(math.cos(a)-.085), f*rad*tilt*math.sin(a)   # the wind pushes the orbits back a little
        return u*math.cos(lean)-v*math.sin(lean), u*math.sin(lean)+v*math.cos(lean)
    orbits = [[(.155, 2.5, .0105, gold), (.225, 5.35, .0125, (1, .72, .55)), (.300, .95, .0140, (.45, .78, 1)), (.375, 3.55, .0120, (1, .55, .42)),
               (.462, 5.95, .0230, (1, .84, .62)), (.548, 2.02, .0195, (.98, .86, .60)), (.622, 4.35, .0160, (.50, .92, 1))],
              [(.27, .95, .030, icy), (.44, 3.4, .036, gold), (.62, 5.75, .044, violet)],
              [(.52, 5.75, .085, (.62, .84, 1))]][level]
    for i, (rad, where, size, c) in enumerate(orbits):
        size *= [1.45, 1.15, 1.1][level]
        line = icy if i % 2 == 0 else violet
        count = [int(150+rad*620), 90, 64][level]
        for k in range(count):                          # an orbit is a string of points, brightest behind its planet
            a = 2*math.pi*(k+rng.random()*.5)/count
            behind = ((where-a) % (2*math.pi))/(2*math.pi)
            m = (.17+.95*(1-behind)**5)*(.55+.9*rng.random())
            j = [.0015, .001, 0][level]
            x, y = at(rad+rng.normal()*j, a)
            point(x, y, [.0020+.0013*rng.random(), .0095, .026][level], line, m*[.92, .75, .50][level], hazy=[.20, .05, 0][level])
        x, y = at(rad, where)
        if level:
            point(x, y, size*.62, c, 1.5, halo=3, hazy=.12)
            continue
        # a planet: a small ball of points, like a star cluster, round a bright heart
        for _ in range(int(60+size*5200)):
            a, q = rng.random()*2*math.pi, size*min(1.25, abs(rng.normal())*.62)
            point(x+f*q*math.cos(a), y+f*q*math.sin(a), .0013+.0012*rng.random(), c, .28+.45*rng.random(), hazy=.22)
        point(x, y, size*.30, c, 1.0, halo=9, hazy=.62)
        if i == 5:                                       # Saturn's ring
            for k in range(96):
                a = 2*math.pi*k/96
                point(x+size*2.05*math.cos(a)*.95-size*.62*math.sin(a)*.42, y+size*2.05*math.cos(a)*-.42+size*.62*math.sin(a)*.9, .0014, gold, .55, hazy=.1)
    if level == 0:                                       # the asteroid belt, between Mars and Jupiter
        for _ in range(420):
            a = rng.random()*2*math.pi; x, y = at(.418+rng.normal()*.0085, a)
            point(x, y, .0011+.0009*rng.random(), pale, .10+.42*rng.random()**2, hazy=.08)
        for _ in range(900):                             # the sun, also of points
            a, q = rng.random()*2*math.pi, abs(rng.normal())*.040
            point(q*math.cos(a), q*math.sin(a), .0012+.0014*rng.random(), gold if rng.random() < .7 else pale, .25+.4*rng.random(), hazy=.08)
    sun = [.026, .066, .150][level]*f
    point(0, 0, sun/f, (1, [.80, .74, .62][level], [.46, .32, .14][level]), 1.5, halo=[8, 5, 3][level], hazy=[.55, .45, .20][level])
    if level < 2:
        for a, l in ((lean, 9.5), (lean+math.pi/2, 5.5)):   # a soft flare along the orbits' plane
            u, v = X*math.cos(a)+Y*math.sin(a), -X*math.sin(a)+Y*math.cos(a)
            add(np.exp(-np.abs(u)/(sun*l*.36))*np.exp(-(v/(sun*.13))**2)*.55*inside, (1, .88, .68))

    # --- no line round it: the fire itself is the edge. Only the tiniest icons get a soft rim, or they'd fall apart
    if level:
        k = [0, .020, .040][level]; d = (r-R)/steep
        add(np.exp(-(d/k)**2)*(.8+.3*front)*[0, .35, .85][level], (.20, .52, 1.0))
    if level == 0:
        for _ in range(300):                            # sparks torn off with it
            a, q = rng.random()*2*math.pi, R+abs(rng.normal())*.05
            x, y = q*math.cos(a)-rng.random()**1.6*1.1, q*math.sin(a)*(.8+.2*rng.random())
            if math.hypot(x, y) < R: continue
            x, y = back_to_oval(x, y)
            yi, xi = int((y+my+1)/2*S), int((x+mx+1)/2*S)
            if not (0 <= yi < S and 0 <= xi < S): continue
            m = rng.random()**3
            point(x, y, .0013+.0021*m, violet if rng.random() < .25 else icy, (.15+.9*m)*min(1, smoke[yi, xi]*1.7)*away[yi, xi])

    E = 1-np.exp(-E*1.35)                                # like film: bright parts run to white, never to a flat edge
    A = np.maximum(inside, np.clip(E.max(-1)*1.06, 0, 1))
    A = np.maximum(A, np.clip(smoke*dim*.55, 0, .7))
    A *= 1-smooth(.95, .995, far)
    rgb = np.clip(E/np.maximum(A, 1e-3)[..., None], 0, 1)
    m = np.dstack([rgb, A])
    return m

def shrink(m, n):
    S = m.shape[0]; f = S//n
    q = m.copy(); q[..., :3] *= q[..., 3:]
    q = q[:n*f, :n*f].reshape(n, f, n, f, 4).mean((1, 3))
    q[..., :3] /= np.maximum(q[..., 3:], 1e-4)
    return Image.fromarray((np.clip(q, 0, 1)*255+.5).astype(np.uint8), "RGBA")

def main():
    from concurrent.futures import ProcessPoolExecutor
    quick = "quick" in sys.argv
    big, depth = (1024, 3) if quick else (2048, 3)
    jobs = [(big//2 if quick else 1280, RINGS[0], MIDDLES[0], n) for n in range(depth)]+[(256, RINGS[1], MIDDLES[1], 0), (256, RINGS[2], MIDDLES[2], 0)]
    with ProcessPoolExecutor(6) as ex:                   # several sheets of gas behind one another, for depth
        gas = list(ex.map(layered, jobs[:depth] if ONLY_FIRE else jobs))
        deep = [sum(g[k] for g in gas[:depth])/depth**.8 for k in (0, 1)]
        if ONLY_FIRE:
            m = Image.fromarray((np.clip(draw(big, 0, deep), 0, 1)*255+.5).astype(np.uint8), "RGBA")
            return m.resize((1536, 1536), Image.LANCZOS).save(os.path.join(out, "solarium-fire.webp"), quality=84)
        full, mid, small = ex.map(draw, (big, 768, 768), (0, 1, 2), (deep, gas[-2], gas[-1]))
    pics = {n: shrink(full, n) for n in (1024, 512, 256, 128)}
    pics[64], pics[48] = shrink(mid, 64), shrink(mid, 48)
    pics[32], pics[24], pics[16] = shrink(small, 32), shrink(small, 24), shrink(small, 16)
    for n, m in pics.items(): m.save(os.path.join(out, f"Solarium {n}.png"))
    pics[256].save(os.path.join(out, "solarium.ico"), sizes=[(n, n) for n in (16, 24, 32, 48, 64, 128, 256)], append_images=[pics[n] for n in (16, 24, 32, 48, 64, 128)])
    bg = Image.new("RGB", (1500, 1060), (4, 5, 11)); bg.paste(pics[1024], (10, 18), pics[1024]); y = 30
    for n in (256, 128, 64, 48, 32, 24, 16):
        bg.paste(pics[n], (1100, y), pics[n]); y += n+24
    light = Image.new("RGB", (110, 400), (235, 238, 244)); y = 20
    for n in (64, 48, 32, 24, 16): light.paste(pics[n], (20, y), pics[n]); y += n+20
    bg.paste(light, (1380, 330)); bg.save(os.path.join(out, "preview.png"))

if __name__ == "__main__": main()
