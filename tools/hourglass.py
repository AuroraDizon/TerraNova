# The hourglass: python3 tools/hourglass.py glass|sand out.png 700 1280 256 (needs the bpy package). Saved as webp in web/img.
import bpy, math, sys, numpy as np
from mathutils import Vector
what, out, W, H, SPP = sys.argv[1], sys.argv[2], int(sys.argv[3]), int(sys.argv[4]), int(sys.argv[5])
bpy.ops.wm.read_factory_settings(use_empty=True)
sc = bpy.context.scene
# inner radius of the glass by height; the page uses the same table
Z = [0, .05, .12, .22, .34, .48, .62, .76, .88, .96, 1.0]
R = [.040, .052, .105, .215, .335, .425, .468, .470, .430, .375, .345]
def smooth(n=161):
    # monotone cubic through the points
    z, r = np.array(Z), np.array(R); h = np.diff(z); d = np.diff(r) / h
    m = np.zeros(len(z)); m[0] = 0; m[-1] = d[-1]
    for i in range(1, len(z) - 1):
        m[i] = 0 if d[i-1] * d[i] <= 0 else 3 * (h[i-1] + h[i]) / ((2*h[i] + h[i-1]) / d[i-1] + (h[i] + 2*h[i-1]) / d[i])
    t = np.linspace(0, 1, n); k = np.clip(np.searchsorted(z, t, side="right") - 1, 0, len(h) - 1); s = (t - z[k]) / h[k]
    y = ((1+2*s)*(1-s)**2)*r[k] + s*(1-s)**2*h[k]*m[k] + s*s*(3-2*s)*r[k+1] + s*s*(s-1)*h[k]*m[k+1]
    full = np.concatenate([y[:0:-1], y]); full = np.concatenate([full, 2*full[-1] - full[-2:-22:-1]]); full = np.concatenate([full[20:0:-1]*0 + full[0], full])  # soften the joins
    g = np.exp(-(np.arange(-20, 21) / 7.0) ** 2 / 2); g /= g.sum(); q = np.convolve(full, g, "same")[20 + n - 1:20 + 2*n - 1]; q += (y[0] - q[0]) * np.exp(-t / .04)
    return t, q
def lathe(name, pts, mat, seg=160, at=(0, 0), closed=False):
    v, f = [], []
    n = len(pts)
    for z, r in pts:
        for j in range(seg):
            a = 2 * math.pi * j / seg; v.append((at[0] + r * math.cos(a), at[1] + r * math.sin(a), z))
    for i in range(n if closed else n - 1):
        for j in range(seg):
            a, b = i * seg + j, i * seg + (j + 1) % seg; c, d = ((i + 1) % n) * seg + (j + 1) % seg, ((i + 1) % n) * seg + j
            f.append((a, b, c, d))
    if not closed:
        f += [tuple(range(seg))[::-1], tuple(range((n-1)*seg, n*seg))]
    m = bpy.data.meshes.new(name); m.from_pydata(v, [], f); m.polygons.foreach_set("use_smooth", [len(p.vertices) == 4 for p in m.polygons]); m.materials.append(mat)
    o = bpy.data.objects.new(name, m); sc.collection.objects.link(o)
    bpy.context.view_layer.objects.active = o; o.select_set(True); bpy.ops.object.mode_set(mode="EDIT"); bpy.ops.mesh.select_all(action="SELECT"); bpy.ops.mesh.normals_make_consistent(inside=False); bpy.ops.object.mode_set(mode="OBJECT"); o.select_set(False)
    return o
def material(name):
    m = bpy.data.materials.new(name); m.use_nodes = True
    return m, m.node_tree, m.node_tree.nodes["Principled BSDF"]
gold, _, p = material("gold")
p.inputs["Base Color"].default_value = (1.0, .76, .42, 1); p.inputs["Metallic"].default_value = 1; p.inputs["Roughness"].default_value = .16
glass, _, p = material("glass")
p.inputs["Base Color"].default_value = (1, 1, 1, 1); p.inputs["Roughness"].default_value = 0; p.inputs["IOR"].default_value = 1.46; p.inputs["Transmission Weight"].default_value = 1
sand, nt, p = material("sand")
p.inputs["Roughness"].default_value = .75
tc = nt.nodes.new("ShaderNodeTexCoord")
def noise(scale, detail):
    n = nt.nodes.new("ShaderNodeTexNoise"); n.inputs["Scale"].default_value = scale; n.inputs["Detail"].default_value = detail; nt.links.new(tc.outputs["Object"], n.inputs["Vector"]); return n
fine, soft = noise(150, 2), noise(5, 3)
ramp = nt.nodes.new("ShaderNodeValToRGB"); e = ramp.color_ramp.elements
e[0].position, e[0].color = .3, (.055, .012, .17, 1); e[1].position, e[1].color = .72, (.47, .19, .85, 1); x = e.new(.5); x.color = (.20, .058, .48, 1)
mix = nt.nodes.new("ShaderNodeMath"); mix.operation = "MULTIPLY_ADD"; mix.inputs[1].default_value = .25; nt.links.new(soft.outputs["Fac"], mix.inputs[0])
sub = nt.nodes.new("ShaderNodeMath"); sub.operation = "MULTIPLY"; sub.inputs[1].default_value = .78; nt.links.new(fine.outputs["Fac"], sub.inputs[0]); nt.links.new(sub.outputs[0], mix.inputs[2])
nt.links.new(mix.outputs[0], ramp.inputs[0]); nt.links.new(ramp.outputs[0], p.inputs["Base Color"])
b = nt.nodes.new("ShaderNodeBump"); b.inputs["Strength"].default_value = .55; b.inputs["Distance"].default_value = .006; nt.links.new(fine.outputs["Fac"], b.inputs["Height"]); nt.links.new(b.outputs[0], p.inputs["Normal"])
z, r = smooth()
wall = .022
if what == "profile":
    import json; json.dump([round(float(a), 4) for a in r[::4]], open(out, "w")); sys.exit()
if what == "glass":
    half_in = list(zip(z, r)); half_out = [(a, q + wall) for a, q in half_in]
    out_p = [(-a, q) for a, q in half_out[::-1]] + half_out[1:]; in_p = [(-a, q) for a, q in half_in[::-1]] + half_in[1:]
    lathe("glass", out_p + in_p[::-1], glass, closed=True)
    # turned caps, the same above and below
    cap = [(.985, .40), (.985, .56), (1.0, .60), (1.02, .615), (1.045, .60), (1.055, .57), (1.075, .565), (1.09, .60), (1.115, .64), (1.145, .65), (1.17, .635), (1.185, .60), (1.19, .54), (1.20, .50), (1.215, .30), (1.22, .001)]
    def rounded(q):
        a = np.array(q); t = np.arange(len(a)); tt = np.linspace(0, len(a) - 1, len(a) * 8)
        c = np.stack([np.interp(tt, t, a[:, i]) for i in (0, 1)], 1); k = np.hanning(9); k /= k.sum()
        s = np.stack([np.convolve(np.pad(c[:, i], 4, mode="edge"), k, "valid") for i in (0, 1)], 1); return [tuple(x) for x in s]
    cp = rounded(cap); lathe("top", cp, gold); lathe("bottom", [(-a, q) for a, q in cp], gold)
    post = [(0, .034), (.035, .052), (.07, .034), (.09, .040), (.11, .027), (.5, .022), (.80, .026), (.83, .039), (.86, .026), (.93, .029), (1.0, .040)]
    pp = rounded(post); full = [(-a, q) for a, q in pp[::-1]] + pp[1:]
    for x in (-.565, .565): lathe("post", full, gold, 64, (x, -.10))
else:
    s = [(a * .998, q - .004) for a, q in zip(z, r)]
    lathe("sand", [(-a, q) for a, q in s[::-1]] + s[1:], sand)
# a dark studio: tall softboxes left and right, a small one above, a violet glow behind
w, h = 1024, 512
yy, xx = np.mgrid[0:h, 0:w]; az = (xx / w) * 360 - 180; el = yy / h * 180 - 90
def box(a, e, da, de, soft=4):
    d = np.abs((az - a + 180) % 360 - 180); g = lambda v, s: 1 / (1 + np.exp((v - s) / (soft / 4))); return g(d, da) * g(np.abs(el - e), de)
img = np.zeros((h, w, 4), np.float32); img[..., 3] = 1
base = .02 + .05 * np.clip((el + 90) / 180, 0, 1) ** 2
def add(m, c):
    for i in range(3): img[..., i] += m * c[i]
add(base, (1, 1, 1)); 
FRONT = -90  # where the camera is
add(box(FRONT, 0, 46, 60, 40), (.34, .33, .31)); add(box(FRONT - 62, 12, 9, 48), (9, 9, 9.6)); add(box(FRONT + 70, 5, 5, 40), (5, 5.2, 6)); add(box(FRONT + 20, 66, 34, 9), (6, 5.8, 5.6)); add(box(FRONT + 180, 0, 50, 35, 40), (.14, .13, .16)); add(box(FRONT - 20, -55, 40, 8, 12), (.35, .33, .33))
im = bpy.data.images.new("env", w, h, float_buffer=True); im.colorspace_settings.name = "Linear Rec.709"; im.pixels.foreach_set(img.ravel())
wd = bpy.data.worlds.new("w"); sc.world = wd; wd.use_nodes = True; en = wd.node_tree.nodes.new("ShaderNodeTexEnvironment"); en.image = im
wd.node_tree.links.new(en.outputs[0], wd.node_tree.nodes["Background"].inputs[0]); wd.node_tree.nodes["Background"].inputs[1].default_value = 1.0
cam = bpy.data.cameras.new("c"); co = bpy.data.objects.new("c", cam); sc.collection.objects.link(co); sc.camera = co
co.location = (0, -11, 0); co.rotation_euler = (math.pi / 2, 0, 0); cam.sensor_fit = "VERTICAL"; cam.sensor_height = 24; cam.lens = 24 * 11 / 2.56  # 2.56 units of height at the middle
sc.render.engine = "CYCLES"; c = sc.cycles; c.samples = SPP; c.use_denoising = True; c.film_transparent_glass = True; c.max_bounces = 16; c.transmission_bounces = 12; c.caustics_reflective = False; c.caustics_refractive = False; c.sample_clamp_indirect = 6
sc.render.film_transparent = True; sc.render.resolution_x, sc.render.resolution_y = W, H; sc.render.image_settings.file_format = "PNG"; sc.render.image_settings.color_mode = "RGBA"
sc.view_settings.view_transform = "AgX" if what == "glass" else "Standard"
sc.view_settings.look = "AgX - Medium High Contrast" if what == "glass" else "None"
sc.render.threads_mode = "FIXED"; sc.render.threads = 4
sc.render.filepath = out; bpy.ops.render.render(write_still=True)
