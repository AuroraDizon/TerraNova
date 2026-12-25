# The metal ring round a planet: python3 tools/ring.py out.png 640 200 (needs the bpy package).
import bpy, math, sys, numpy as np
out, S, SPP = sys.argv[1], int(sys.argv[2]), int(sys.argv[3])
bpy.ops.wm.read_factory_settings(use_empty=True); sc = bpy.context.scene
def lathe(name, pts, mat, seg=256):
    n = len(pts); v = [(r * math.cos(2*math.pi*j/seg), r * math.sin(2*math.pi*j/seg), z) for r, z in pts for j in range(seg)]
    f = [(i*seg+j, i*seg+(j+1)%seg, ((i+1)%n)*seg+(j+1)%seg, ((i+1)%n)*seg+j) for i in range(n) for j in range(seg)]
    m = bpy.data.meshes.new(name); m.from_pydata(v, [], f); m.polygons.foreach_set("use_smooth", [True]*len(f)); m.materials.append(mat)
    o = bpy.data.objects.new(name, m); sc.collection.objects.link(o); bpy.context.view_layer.objects.active = o; o.select_set(True)
    bpy.ops.object.mode_set(mode="EDIT"); bpy.ops.mesh.select_all(action="SELECT"); bpy.ops.mesh.normals_make_consistent(inside=False); bpy.ops.object.mode_set(mode="OBJECT"); o.select_set(False)
def metal(rough):
    m = bpy.data.materials.new("m"); m.use_nodes = True; p = m.node_tree.nodes["Principled BSDF"]
    p.inputs["Base Color"].default_value = (.93, .93, .94, 1); p.inputs["Metallic"].default_value = 1; p.inputs["Roughness"].default_value = rough; return m
def rounded(q, k=9):
    a = np.array(q + q[:1]); t = np.linspace(0, len(q), len(q)*10, endpoint=False); c = np.stack([np.interp(t, np.arange(len(a)), a[:, i]) for i in (0, 1)], 1)
    w = np.hanning(k); w /= w.sum(); return [tuple(x) for x in np.stack([np.convolve(np.pad(c[:, i], k//2, mode="wrap"), w, "valid") for i in (0, 1)], 1)]
# a wide polished band with a fine bead inside it
lathe("band", rounded([(.862, 0), (.872, .05), (.90, .085), (.945, .085), (.982, .045), (.99, 0), (.98, -.04), (.87, -.04)]), metal(.13))
lathe("bead", rounded([(.832, 0), (.838, .028), (.85, .034), (.862, .02), (.862, -.02), (.838, -.02)]), metal(.2))
w, h = 1024, 512; yy, xx = np.mgrid[0:h, 0:w]; az = xx / w * 360 - 180; el = yy / h * 180 - 90
def box(a, e, da, de, soft=4):
    d = np.abs((az - a + 180) % 360 - 180); g = lambda v, s: 1 / (1 + np.exp((v - s) / (soft / 4))); return g(d, da) * g(np.abs(el - e), de)
img = np.full((h, w), .035) + 9 * box(125, 38, 26, 13) + 5 * box(-40, 30, 16, 10) + 1.6 * box(35, 22, 12, 24, 12) + 1.2 * box(-125, 25, 30, 12, 14) + .5 * box(0, 85, 180, 9, 14)
px = np.dstack([img, img, img, np.ones_like(img)]).astype(np.float32)
im = bpy.data.images.new("env", w, h, float_buffer=True); im.colorspace_settings.name = "Linear Rec.709"; im.pixels.foreach_set(px.ravel())
wd = bpy.data.worlds.new("w"); sc.world = wd; wd.use_nodes = True; en = wd.node_tree.nodes.new("ShaderNodeTexEnvironment"); en.image = im; wd.node_tree.links.new(en.outputs[0], wd.node_tree.nodes["Background"].inputs[0])
cam = bpy.data.cameras.new("c"); co = bpy.data.objects.new("c", cam); sc.collection.objects.link(co); sc.camera = co; co.location = (0, 0, 9); cam.sensor_width = 24; cam.lens = 24 * 9 / 2.0
sc.render.engine = "CYCLES"; c = sc.cycles; c.samples = SPP; c.use_denoising = True; c.sample_clamp_indirect = 6
sc.render.film_transparent = True; sc.render.resolution_x = sc.render.resolution_y = S; sc.render.image_settings.file_format = "PNG"; sc.render.image_settings.color_mode = "RGBA"
sc.view_settings.view_transform = "AgX"; sc.view_settings.look = "AgX - Medium High Contrast"; sc.render.threads_mode = "FIXED"; sc.render.threads = 4; sc.render.filepath = out; bpy.ops.render.render(write_still=True)
