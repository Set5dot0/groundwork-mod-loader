"""Build the original Quarry Side Dump model with Blender 4.3 or later."""

from math import cos, pi, sin
from pathlib import Path

import bpy
from mathutils import Matrix, Vector

OUTPUT = Path(__file__).resolve().parent.parent
PREVIEW = OUTPUT / "Test_Yard"
PREVIEW.mkdir(exist_ok=True)
AXLES = (-2.45, -3.68, -4.91)
RADIUS = 0.563
HINGE_STATIONS = (3.48, -3.94)

bpy.ops.object.select_all(action="SELECT")
bpy.ops.object.delete(use_global=False)
scene = bpy.context.scene
scene.unit_settings.system = "METRIC"


def point(xyz):
    x, y, z = xyz
    return Vector((x, -z, y))


def color_channel(value):
    return value / 12.92 if value <= 0.04045 else ((value + 0.055) / 1.055) ** 2.4


def material(name, hexadecimal, metal=0.0, roughness=0.5):
    rgb = tuple(color_channel(int(hexadecimal[i:i + 2], 16) / 255) for i in (0, 2, 4))
    result = bpy.data.materials.new(name)
    result.diffuse_color = (*rgb, 1.0)
    result.use_nodes = True
    shader = result.node_tree.nodes.get("Principled BSDF")
    shader.inputs["Base Color"].default_value = (*rgb, 1.0)
    shader.inputs["Metallic"].default_value = metal
    shader.inputs["Roughness"].default_value = roughness
    return result


paint = material("Quarry yellow powder coat", "F4AB23", 0.22, 0.31)
gold = material("Reinforcement orange", "BA6919", 0.38, 0.41)
steel = material("Steel liner", "39434B", 0.48, 0.45)
frame = material("Graphite chassis", "202629", 0.44, 0.42)
metal = material("Machined zinc and chrome", "B0B8BC", 0.65, 0.27)
rubber = material("Tire rubber", "222424", 0.02, 0.79)
matte = material("Mudflap rubber", "181C20", 0.0, 0.84)
tarp_material = material("Charcoal canvas", "363A3D", 0.0, 0.93)
lettering = material("Dark stencil", "272320", 0.0, 0.48)
white = material("White reflector", "ECE7D9", 0.18, 0.43)
red = material("Red reflector", "B6252A", 0.14, 0.41)
red_lens = material("Red lamp lens", "8B1519", 0.04, 0.26)
amber_lens = material("Amber lamp lens", "BC5C0D", 0.02, 0.27)
reverse_lens = material("Reverse lamp lens", "DED8C7", 0.02, 0.25)


def parent_object(name, parent=None, xyz=(0, 0, 0)):
    obj = bpy.data.objects.new(name, None)
    scene.collection.objects.link(obj)
    obj.parent = parent
    obj.location = point(xyz)
    obj.empty_display_size = 0.12
    return obj


rig = parent_object("QuarrySideDump")
rig["Length_m"] = 10.52
rig["Width_m"] = 2.66
rig["Target_capacity_m3"] = 22.0
chassis = parent_object("Chassis", rig)
landing_gear = parent_object("LandingGear", chassis)
tub = parent_object("TipTub", rig)
cover = parent_object("TarpCover", tub)
roller = parent_object("TarpRoller", tub, (0, 3.145, 0))
load = parent_object("LoadAnchor", tub, (0, 1.74, 0.18))
left_pivot = parent_object("PivotLeft", rig, (-1.05, 1.59, 0))
right_pivot = parent_object("PivotRight", rig, (1.05, 1.59, 0))
parent_object("Kingpin", rig, (0, 1.20, 4.04))
for side, x in [("Left", -1.24), ("Right", 1.24)]:
    parent_object("Discharge" + side, tub, (x, 3.065, 0.2))


def attach(obj, parent, mat):
    obj.parent = parent
    if mat:
        obj.data.materials.append(mat)
    return obj


def mesh(name, vertices, faces, parent, mat):
    data = bpy.data.meshes.new(name)
    data.from_pydata([point(v) for v in vertices], [], faces)
    data.update()
    obj = bpy.data.objects.new(name, data)
    scene.collection.objects.link(obj)
    return attach(obj, parent, mat)


def bevel(obj, width):
    if width:
        rounded = obj.modifiers.new("Fabrication edges", "BEVEL")
        rounded.width = width
        rounded.segments = 2
        obj.modifiers.new("Weighted normals", "WEIGHTED_NORMAL")
    return obj


def box(name, xyz, size, parent, mat, edge=0.016):
    bpy.ops.mesh.primitive_cube_add(size=1, location=point(xyz))
    obj = bpy.context.object
    obj.name = name
    obj.dimensions = (size[0], size[2], size[1])
    bpy.ops.object.transform_apply(location=False, rotation=False, scale=True)
    return bevel(attach(obj, parent, mat), edge)


def tube(name, start, end, radius, parent, mat, sides=24, edge=0.009):
    a, b = point(start), point(end)
    v = b - a
    bpy.ops.mesh.primitive_cylinder_add(vertices=sides, radius=radius, depth=v.length,
                                      location=a + v * 0.5)
    obj = bpy.context.object
    obj.name = name
    obj.rotation_euler = v.to_track_quat("Z", "Y").to_euler()
    for face in obj.data.polygons:
        face.use_smooth = len(face.vertices) == 4
    return bevel(attach(obj, parent, mat), edge)


def beam(name, start, end, width, thickness, parent, mat):
    a, b = point(start), point(end)
    middle = (a + b) * 0.5
    obj = box(name, (middle.x, middle.z, -middle.y),
              (width, (b - a).length, thickness), parent, mat, 0.009)
    obj.rotation_euler = (b - a).to_track_quat("Z", "Y").to_euler()
    return obj


def plate(name, outline, z, depth, parent, mat):
    """Extrude a closed cross section along the trailer length."""
    if sum(a[0] * b[1] - a[1] * b[0] for a, b in
           zip(outline, outline[1:] + outline[:1], strict=True)) < 0:
        outline = outline[::-1]
    count = len(outline)
    vertices = [(x, y, z + offset) for offset in (-depth / 2, depth / 2) for x, y in outline]
    faces = [tuple(reversed(range(count))), tuple(range(count, 2 * count))]
    for i in range(count):
        j = (i + 1) % count
        faces.append((i, j, j + count, i + count))
    return bevel(mesh(name, vertices, faces, parent, mat), 0.009)


def mark(name, label, x, y, z, size, parent, mat, side):
    curve = bpy.data.curves.new(name, "FONT")
    font = Path("/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf")
    if font.is_file():
        curve.font = bpy.data.fonts.load(str(font), check_existing=True)
    curve.body = label
    curve.size = size
    curve.align_x = "CENTER"
    curve.align_y = "CENTER"
    curve.resolution_u = 4
    curve.extrude = 0.002
    curve.materials.append(mat)
    obj = bpy.data.objects.new(name, curve)
    scene.collection.objects.link(obj)
    obj.parent = parent
    obj.location = point((x, y, z))
    normal = Vector((side, 0, 0)) if side else Vector((0, 1, 0))
    up = Vector((0, 0, 1))
    obj.rotation_euler = Matrix((up.cross(normal), up, normal)).transposed().to_euler()
    bpy.ops.object.select_all(action="DESELECT")
    obj.select_set(True)
    bpy.context.view_layer.objects.active = obj
    bpy.ops.object.convert(target="MESH")


# Chassis, fifth-wheel plate, landing gear, and DOT lighting.
for side in (-1, 1):
    x = side * 0.54
    box("Main chassis rail", (x, 1.22, -0.13), (0.19, 0.36, 10.26), chassis, frame, 0.034)
    box("Welded rail cap", (x, 1.405, -0.13), (0.245, 0.038, 10.26), chassis, steel)
    box("Landing-gear telescoping outer", (side * 0.67, 1.02, 2.17),
        (0.15, 0.63, 0.19), chassis, frame)
    box("Landing-gear telescoping inner", (side * 0.67, 0.66, 2.17),
        (0.105, 0.29, 0.13), landing_gear, metal)
    box("Landing pad raised", (side * 0.67, 0.50, 2.17),
        (0.29, 0.045, 0.25), landing_gear, frame)
    beam("Landing-gear diagonal", (side * 0.65, 0.88, 2.17),
         (side * 0.55, 1.28, 1.63), 0.063, 0.068, chassis, frame)
    box("Stainless mudguard", (side * 1.02, 1.17, -3.71),
        (0.60, 0.085, 3.52), chassis, frame)
    box("Rubber mudflap", (side * 1.03, 0.66, -5.32),
        (0.58, 0.66, 0.035), chassis, matte)
    box("Mudflap mounting strip", (side * 1.03, 0.98, -5.34),
        (0.58, 0.049, 0.042), chassis, metal)
    for z in (3.20, 0.5, -2.04, -4.72):
        box("Side marker bezel", (side * 1.19, 1.426, z),
            (0.06, 0.14, 0.223), chassis, frame)
        box("Side marker lens", (side * 1.227, 1.429, z),
            (0.033, 0.076, 0.146), chassis, amber_lens)
    box("Side lamp and tape rail", (side * 1.142, 1.505, -0.43),
        (0.122, 0.155, 9.45), chassis, frame, 0.014)
    for z in (3.86, 2.92, 1.98, 1.04, 0.10, -0.84, -1.78, -2.72, -3.66, -4.60):
        for offset, mat in ((-0.125, red), (0.125, white)):
            box("Retroreflective tape", (side * 1.207, 1.535, z + offset),
                (0.012, 0.049, 0.25), chassis, mat, 0.003)
    for x_lamp, mat in ((0.82, red_lens), (1.04, red_lens), (0.59, reverse_lens)):
        tube("Rear lamp bezel", (side * x_lamp, 1.08, -5.34),
             (side * x_lamp, 1.08, -5.385), 0.099, chassis, frame)
        tube("Rear lamp lens", (side * x_lamp, 1.08, -5.384),
             (side * x_lamp, 1.08, -5.397), 0.077, chassis, mat)
for z in (4.95, 4.00, 3.48, 2.15, 0.15, -1.49, -3.94, -5.13):
    at_hinge = z in HINGE_STATIONS
    height = 1.37
    depth = 0.32 if at_hinge else 0.22
    width = 2.12 if at_hinge else 2.37
    x = 0.135 if at_hinge else 0.0
    box("Fabricated crossmember", (x, height, z), (width, 0.18, depth), chassis, frame)

for z in HINGE_STATIONS:
    frame_top = 1.46
    seat_height = max(frame_top + 0.043, 1.54)
    # The left pin stays on the frame. Its sleeve and welded saddle tip with the tub.
    for offset in (-0.146, 0.146):
        box("Hinge foot plate", (-0.999, 1.457, z + offset),
            (0.375, 0.15, 0.09), chassis, frame, 0.012)
        plate("Frame hinge cheek", [(-1.17, 1.48), (-0.845, 1.485), (-0.966, 1.642),
                                   (-1.05, 1.672), (-1.128, 1.628)],
              z + offset, 0.054, chassis, frame)
    tube("Left hinge through pin", (-1.05, 1.59, z - 0.198),
         (-1.05, 1.59, z + 0.198), 0.049, chassis, metal)
    tube("Left tub hinge sleeve", (-1.05, 1.59, z - 0.105),
         (-1.05, 1.59, z + 0.105), 0.091, tub, gold)
    plate("Welded tub saddle", [
        (-1.11, 1.591), (-0.92, seat_height), (0.72, seat_height),
        (0.768, 1.851), (0.49, 1.694), (-0.49, 1.694),
        (-0.78, 1.854), (-0.942, 2.126), (-1.074, 1.855),
    ], z, 0.166, tub, gold)

    # Both right feet settle onto isolated chassis pads in the transport position.
    pad_base = frame_top - 0.023
    pad_top = seat_height - 0.023
    box("Right bucket rest pedestal", (0.64, (pad_base + pad_top) / 2, z),
        (0.26, pad_top - pad_base, 0.27), chassis, frame, 0.012)
    box("Right bucket rest pad", (0.64, seat_height - 0.011, z),
        (0.229, 0.024, 0.236), chassis, rubber, 0.006)
    box("Right tub wear shoe", (0.64, seat_height + 0.012, z),
        (0.19, 0.025, 0.204), tub, steel, 0.007)

box("Fifth-wheel plate", (0, 1.23, 4.04), (1.57, 0.061, 1.45), chassis, metal, 0.03)
tube("Kingpin shank", (0, 1.20, 4.04), (0, 1.052, 4.04), 0.051, chassis, metal)
tube("Kingpin head", (0, 1.056, 4.04), (0, 1.02, 4.04), 0.070, chassis, metal)
box("Rear lamp bar", (0, 1.073, -5.30), (2.47, 0.267, 0.15), chassis, frame)
for x in (-0.99, -0.65, -0.31, 0.31, 0.65, 0.99):
    box("Rear bar reflector", (x, 1.215, -5.383), (0.24, 0.045, 0.013),
        chassis, red if x < 0 else white, 0.004)
box("Rear plate", (0, 1.046, -5.386), (0.34, 0.124, 0.019), chassis, white)
mark("Rear plate lettering", "QS-22", 0, 1.046, -5.402, 0.095, chassis, lettering, 0)
box("Forward electrical panel", (0, 1.697, 4.981), (0.68, 0.215, 0.10), chassis, frame)
for x, mat in ((-0.22, red), (0.0, metal), (0.22, paint)):
    tube("Gladhand or electrical socket", (x, 1.71, 5.0), (x, 1.71, 5.118),
         0.047, chassis, mat, 16)

wheel_names = (("FR", "FL"), ("MR", "ML"), ("RR", "RL"))
for z, names in zip(AXLES, wheel_names):
    tube("Axle beam", (-1.01, RADIUS, z), (1.01, RADIUS, z), 0.073, chassis, steel)
    for side, name in zip((-1, 1), names):
        wheel = parent_object("Platform_Trailer_Wheels_" + name, rig, (side * 1.05, RADIUS, z))
        tube("Air suspension", (side * 0.57, 0.78, z), (side * 0.57, 1.273, z),
             0.117, chassis, rubber)
        beam("Trailing arm", (side * 0.58, 0.61, z),
             (side * 0.58, 1.121, z + 0.42), 0.09, 0.10, chassis, steel)
        for shift in (0.095, -0.187):
            # Revolve a shoulder profile so the wheel's exact radius stays at the ground plane.
            meridian = ((-0.125, 0.31), (-0.135, 0.46), (-0.109, 0.534),
                        (-0.071, RADIUS), (0.071, RADIUS), (0.109, 0.534),
                        (0.135, 0.46), (0.125, 0.31))
            vertices = [
                (side * (shift + offset), radius * cos(2 * pi * i / 48),
                 radius * sin(2 * pi * i / 48))
                for offset, radius in meridian for i in range(48)
            ]
            faces = []
            for row in range(len(meridian)):
                for i in range(48):
                    j, next_row = (i + 1) % 48, (row + 1) % len(meridian)
                    face = (48 * row + i, 48 * row + j, 48 * next_row + j, 48 * next_row + i)
                    faces.append(face if side == 1 else face[::-1])
            tire = mesh("Dual radial", vertices, faces, wheel, rubber)
            for face in tire.data.polygons:
                face.use_smooth = True
            for ring in (-0.043, 0.0, 0.043):
                tube("Tread groove", (side * (shift + ring - 0.008), 0, 0),
                     (side * (shift + ring + 0.008), 0, 0), RADIUS + 0.001,
                     wheel, matte, 48, 0)
        tube("Pressed rim", (side * 0.196, 0, 0), (side * 0.232, 0, 0),
             0.32, wheel, metal, 36)
        tube("Recessed rim center", (side * 0.232, 0, 0), (side * 0.247, 0, 0),
             0.243, wheel, steel, 36)
        tube("Hub cover", (side * 0.247, 0, 0), (side * 0.282, 0, 0),
             0.107, wheel, metal, 24)
        for i in range(10):
            y, dz = 0.174 * cos(2 * pi * i / 10), 0.174 * sin(2 * pi * i / 10)
            tube("Wheel lug", (side * 0.243, y, dz), (side * 0.263, y, dz),
                 0.019, wheel, metal, 6, 0.002)

# Open, double-walled tub with sloped sidewalls and capped end bulkheads.
outer = [(-1.245, 3.055), (-1.10, 2.37), (-0.78, 1.83), (-0.51, 1.67),
         (0.51, 1.67), (0.78, 1.83), (1.10, 2.37), (1.245, 3.055)]
inner = [(-1.185, 3.068), (-1.041, 2.399), (-0.734, 1.881), (-0.492, 1.739),
         (0.492, 1.739), (0.734, 1.881), (1.041, 2.399), (1.185, 3.068)]
front, rear = 4.66, -4.86


def skin(name, outline, near, far, mat, reverse=False):
    vertices = [(x, y, z) for z in (near, far) for x, y in outline]
    width = len(outline)
    faces = [(i, i + 1, i + 1 + width, i + width) for i in range(width - 1)]
    return mesh(name, vertices, [f[::-1] for f in faces] if reverse else faces, tub, mat)


skin("Powder-coated outer tub", outer, front, rear, paint, reverse=True)
skin("Full-length wear liner", inner, front - 0.09, rear + 0.09, steel)
for i in (0, -1):
    skin("Lip weld cap", [outer[i], inner[i]], front, rear, metal, reverse=i == 0)
for name, z, inside_z, reverse in (("Headboard", front, front - 0.09, False),
                                   ("Tail bulkhead", rear, rear + 0.09, True)):
    vertices = [(x, y, z) for x, y in outer]
    mesh(name, vertices, [tuple(range(8))[::-1] if reverse else tuple(range(8))], tub, paint)
    liner = [(x, y, inside_z) for x, y in inner]
    mesh(name + " liner", liner, [tuple(range(8)) if reverse else tuple(range(8))[::-1]], tub, steel)
    box(name + " top edge", (0, 3.055, z), (2.52, 0.10, 0.14), tub, gold)
    for offset in (-0.76, 0, 0.76):
        box(name + " stiffener", (offset, 2.477, z + (-0.07 if reverse else 0.07)),
            (0.122, 1.03, 0.18), tub, gold)
for side in (-1, 1):
    box("Replaceable spill rail", (side * 1.243, 3.055, -0.10),
        (0.133, 0.105, 9.61), tub, gold)
    for z in (4.58, 3.52, 2.34, 1.16, -1.22, -2.43, -3.64, -4.80):
        beam("Upper external tub rib", (side * 1.26, 3.026, z),
             (side * 1.111, 2.354, z), 0.09, 0.13, tub, gold)
        beam("Lower external tub rib", (side * 1.111, 2.354, z),
             (side * 0.770, 1.803, z), 0.09, 0.13, tub, gold)
    box("Quarry badge plate", (side * 1.255, 2.749, 0.0),
        (0.041, 0.351, 2.02), tub, paint, 0.012)
    mark("Quarry badge", "QUARRY", side * 1.278, 2.774, 0.0, 0.34, tub, lettering, side)
    mark("Model badge", "SIDE DUMP  /  QSD-22",
         side * 1.278, 2.638, 0.0, 0.091, tub, lettering, side)

# Export separate kinematic parts for the loader and portable test yard.
for end, z in (("Front", 3.48), ("Rear", -3.94)):
    parent_object("CylinderBase" + end, rig, (0, 1.134, z))
    parent_object("CylinderTop" + end, tub, (0, 1.733, z))
    for part, mat, radius, length in (("Barrel", gold, 0.103, 0.5),
                                      ("Rod", metal, 0.051, 0.5)):
        obj = parent_object("Hydraulic" + part + end, rig, (0, 1.134 if part == "Barrel" else 1.633, z))
        tube("Hydraulic " + part.lower(), (0, 0, 0), (0, length, 0), radius, obj, mat)
box("Canvas", (0, 3.133, -0.10), (2.48, 0.04, 9.52), cover, tarp_material)
for z in (4.5, 3, 1.5, 0, -1.5, -3, -4.5):
    box("Sewn canvas seam", (0, 3.155, z), (2.44, 0.008, 0.038),
        cover, matte, 0.003)
tube("Tarp winding tube", (0, 0, -4.93), (0, 0, 4.68), 0.058, roller, frame)
for z in (-4.94, 4.7):
    tube("Roller cap", (0, 0, z - 0.027), (0, 0, z + 0.027), 0.071, roller, metal)
cover.scale.x = 0.001
cover.location.x = 1.235
roller.location.x = 1.235

# Clean normals on the surface mesh and keep long, detailed assemblies efficient.
for obj in [o for o in scene.objects if o.type == "MESH"]:
    for mod in list(obj.modifiers):
        bpy.context.view_layer.objects.active = obj
        bpy.ops.object.modifier_apply(modifier=mod.name)
for node in [o for o in scene.objects if o.type == "EMPTY"]:
    chunks = {}
    for obj in list(node.children):
        if obj.type == "MESH":
            chunks.setdefault(obj.data.materials[0].name, []).append(obj)
    for mat, objects in chunks.items():
        if len(objects) > 1:
            bpy.ops.object.select_all(action="DESELECT")
            for obj in objects:
                obj.select_set(True)
            bpy.context.view_layer.objects.active = objects[0]
            bpy.ops.object.join()
            objects[0].name = node.name + " " + mat

bpy.ops.file.pack_all()
bpy.ops.wm.save_as_mainfile(filepath=str(OUTPUT / "Quarry_Side_Dump.blend"))
bpy.ops.export_scene.gltf(filepath=str(PREVIEW / "Quarry_Side_Dump.glb"),
                          export_format="GLB", export_extras=True,
                          export_apply=True, export_animations=False)
