"""Fit the load, wheels and mudguards to the v0.1.9 Quarry Side Dump GLB."""
import argparse
from hashlib import sha256
from pathlib import Path

import numpy as np

from prepare_native_model import Geometry, WHEELS, read_glb, write_glb

SOURCE_HASH = "779948af1027f38c5c501d8b414357c934160a586b1b6241c5822e5dff38dfa7"
OLD_RADIUS, RADIUS = 0.399, 0.465
LIFT = RADIUS - OLD_RADIUS
# The liner faces are at -4.77 and 4.57 m in chassis space. Overlap the
# inside surface 5 mm at each end so no daylight shows along the steel.
HALF_LENGTH = 4.675
LINER_HEIGHT = (0.0, 0.142, 0.660, 1.329)
LINER_WIDTH = (0.492, 0.734, 1.041, 1.185)
EDGE_HEIGHT = 1.21
SEAM = 0.005
FLOOR_LIFT = 0.003
EDGE_WIDTH = float(np.interp(EDGE_HEIGHT + FLOOR_LIFT, LINER_HEIGHT, LINER_WIDTH)) + SEAM
AXLES = np.array([-1.493, -2.772, -4.039])


def normals(positions, indices):
    tri = indices.reshape(-1, 3)
    a, b, c = positions[tri].transpose(1, 0, 2)
    faces = np.cross(b - a, c - a)
    sums = np.zeros(positions.shape, dtype=float)
    for vertex in tri.T:
        np.add.at(sums, vertex, faces)
    lengths = np.linalg.norm(sums, axis=1)
    if (lengths < 1e-10).any():
        raise ValueError("Degenerate cargo surface")
    return sums / lengths[:, None]


def fit_soil(geometry, part):
    attrs = part["attributes"]
    pos = geometry.values(attrs["POSITION"]).astype(float)
    # The first 43 x 17 vertices are the top grid from add_cargo_display.py.
    roof = pos[:43*17].reshape(43, 17, 3)
    old_edge = np.interp(pos[:, 0], roof[:, 0, 0], roof[:, 0, 1])
    old_width = np.interp(np.minimum(pos[:, 1], old_edge), LINER_HEIGHT, LINER_WIDTH) - 0.027
    new_y = np.where(pos[:, 1] >= old_edge, EDGE_HEIGHT + pos[:, 1] - old_edge,
                     pos[:, 1] * EDGE_HEIGHT / old_edge)
    roof_height = np.minimum(new_y / EDGE_HEIGHT, 1.0)
    # A straight-sided solid fits inside the concave liner at every fill
    # level. Its top perimeter follows the actual steel cross section.
    new_width = 0.465 + roof_height * (EDGE_WIDTH - 0.465)
    pos[:, 2] *= new_width / old_width
    pos[:, 0] *= HALF_LENGTH / 4.62
    pos[:, 1] = new_y
    attrs["POSITION"] = geometry.append(pos, "VEC3", 5126, bounds=True)
    attrs["NORMAL"] = geometry.append(normals(pos, geometry.values(part["indices"])), "VEC3", 5126)


def fit_wheels(geometry, nodes):
    # Bake into each shared accessor once. Preserve the stock-derived wheel
    # names and centric spin axes so suspension and wheel animations still bind.
    factors = np.array([1.0, RADIUS / OLD_RADIUS, RADIUS / OLD_RADIUS])
    new_positions, new_normals = {}, {}
    for name in WHEELS:
        node = nodes[name]
        assert np.isclose(node["translation"][1], OLD_RADIUS)
        node["translation"][1] += LIFT
        for part in geometry.meshes[node["mesh"]]["primitives"]:
            attrs = part["attributes"]
            pos, normal = attrs["POSITION"], attrs["NORMAL"]
            if pos not in new_positions:
                scaled = geometry.values(pos) * factors
                new_positions[pos] = geometry.append(scaled, "VEC3", 5126, bounds=True)
            if normal not in new_normals:
                adjusted = geometry.values(normal) / factors
                adjusted /= np.linalg.norm(adjusted, axis=1)[:, None]
                new_normals[normal] = geometry.append(adjusted, "VEC3", 5126)
            attrs["POSITION"], attrs["NORMAL"] = new_positions[pos], new_normals[normal]


def fit_chassis(geometry, node):
    for part in geometry.meshes[node["mesh"]]["primitives"]:
        attrs = part["attributes"]
        material = geometry.document["materials"][part["material"]]["name"]
        pos = geometry.values(attrs["POSITION"]).astype(float)
        x, y, z = pos.T
        if material == "Graphite chassis":
            guard = (abs(x) > .739) & (y > .976) & (y < 1.064) & (z > -4.467) & (z < -1.073)
            assert guard.sum() == 257
            pos[guard, 1] += 2 * LIFT
            pos[guard, 2] += (pos[guard, 2] + 2.77) * (LIFT / 1.695)
        elif material == "Steel liner":
            # Axle shafts and both ends of each trailing arm are below the
            # chassis rails. Raise these pieces together to keep their alignment.
            axle = (abs(z[:, None] - AXLES).min(axis=1) < .10) & (y < .52)
            upper_arm = (abs(z[:, None] - (AXLES + .42)).min(axis=1) < .09) & (abs(x) < .66) & (y > 1.08) & (y < 1.15)
            assert axle.sum() > 200 and upper_arm.sum() >= 24
            pos[axle | upper_arm, 1] += LIFT
        else:
            continue
        attrs["POSITION"] = geometry.append(pos, "VEC3", 5126, bounds=True)


def fit(source, destination):
    if sha256(source.read_bytes()).hexdigest() != SOURCE_HASH:
        raise ValueError("Expected Quarry Side Dump v0.1.9 GLB")
    doc, blob = read_glb(source)
    geometry = Geometry(doc, blob)
    nodes = {n["name"]: n for n in geometry.nodes}
    soil, = geometry.meshes[nodes["Platform_Trailer_Ramp_R"]["mesh"]]["primitives"]
    fit_soil(geometry, soil)
    fit_wheels(geometry, nodes)
    fit_chassis(geometry, nodes["Platform_Trailer"])
    nodes["QuarrySideDump"]["extras"]["VisualWheelRadius_m"] = RADIUS
    write_glb(destination, doc, geometry.repack())


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    fit(args.source, args.output)
