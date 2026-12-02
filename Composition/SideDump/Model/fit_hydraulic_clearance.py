"""Reposition Quarry Side Dump’s two actuators onto external clevis mounts."""

from argparse import ArgumentParser
from pathlib import Path

import numpy as np

from add_hydraulic_cylinders import PART_PREFIX, existing_color, shell, stage_profile
from prepare_native_model import Geometry, matrix, read_glb, write_glb


BASE_Y = 1.134
TOP_Y = 1.605
BARREL = 0.418
SLEEVE = 0.435
STATIONS = ((3.48, 3.225), (-3.94, -3.685))


def fit_actuators(geometry, nodes):
    orange = existing_color(geometry, "Reinforcement orange")
    chrome = existing_color(geometry, "Machined zinc and chrome")
    barrel_body = BARREL - 0.04
    stages = [
        [shell(geometry, *orange, stage_profile(barrel_body, 0.103)),
         shell(geometry, *chrome, [(barrel_body, 0.105), (barrel_body + 0.005, 0.112),
                                   (BARREL - 0.003, 0.112), (BARREL, 0.108)])],
        *[[shell(geometry, *chrome, stage_profile(SLEEVE, radius))]
          for radius in (0.076, 0.057, 0.039)],
    ]
    stroke = (TOP_Y - BASE_Y - BARREL) / 3
    for index, (previous_z, z) in enumerate(STATIONS):
        end = ("Front", "Rear")[index]
        base = nodes[f"CylinderBase{end}"]
        top = nodes[f"CylinderTop{end}"]
        tub = matrix(nodes["Platform_Trailer_Ramp_L"])
        if not np.allclose(matrix(base)[:3, 3], [0, BASE_Y, previous_z], atol=1e-6):
            raise ValueError(f"Expected original Quarry {end} actuator base")
        if not np.allclose((tub @ matrix(top))[:3, 3], [0, 1.733, previous_z], atol=1e-6):
            raise ValueError(f"Expected original Quarry {end} tub pin")
        base["translation"] = [0, BASE_Y, z]
        local = np.linalg.solve(tub, [0, TOP_Y, z, 1])[:3]
        mount = matrix(top)
        mount[:3, 3] = local
        top["matrix"] = mount.ravel(order="F").tolist()
        for sleeve, primitives in enumerate(stages):
            node = nodes[PART_PREFIX + chr(ord("A") + index * 4 + sleeve)]
            geometry.meshes[node["mesh"]]["primitives"] = primitives
            y = BASE_Y if not sleeve else BASE_Y + BARREL + sleeve * stroke - SLEEVE
            node["translation"] = [0, y, z]


def box(geometry, material, center, size):
    mat, rgba = material
    points, normals, triangles = [], [], []
    half = np.asarray(size) * 0.5
    for axis in range(3):
        u, v = (axis + 1) % 3, (axis + 2) % 3
        for sign in (-1, 1):
            start = len(points)
            n = np.eye(3)[axis] * sign
            for du, dv in ((-1, -1), (1, -1), (1, 1), (-1, 1)):
                corner = n.copy()
                corner[u], corner[v] = du, dv
                points.append(center + corner * half)
                normals.append(n)
            order = (0, 1, 2, 0, 2, 3) if sign > 0 else (0, 2, 1, 0, 3, 2)
            triangles.extend(start + i for i in order)
    index = geometry.append(triangles, "SCALAR", 5123)
    geometry.views[geometry.accessors[index]["bufferView"]]["target"] = 34963
    return {"attributes": {
        "POSITION": geometry.append(points, "VEC3", 5126, bounds=True),
        "NORMAL": geometry.append(normals, "VEC3", 5126),
        "COLOR_0": geometry.append(np.tile(rgba, (len(points), 1)), "VEC4", 5123, normalized=True),
    }, "indices": index, "material": mat}


def pin(geometry, material, y, z, half_length):
    primitive = shell(geometry, *material, stage_profile(2 * half_length, 0.028))
    attrs = primitive["attributes"]
    # Rotate around X so the pin axis runs along the trailer’s length.
    rotation = np.array([[1, 0, 0], [0, 0, -1], [0, 1, 0]])
    p = geometry.values(attrs["POSITION"]) @ rotation.T + [0, y, z - half_length]
    n = geometry.values(attrs["NORMAL"]) @ rotation.T
    attrs["POSITION"] = geometry.append(p, "VEC3", 5126, bounds=True)
    attrs["NORMAL"] = geometry.append(n, "VEC3", 5126)
    return primitive


def add_mounts(geometry, chassis, tub):
    steel = existing_color(geometry, "Steel liner")
    zinc = existing_color(geometry, "Machined zinc and chrome")
    paint = existing_color(geometry, "Reinforcement orange")
    chassis_parts = geometry.meshes[chassis["mesh"]]["primitives"]
    tub_parts = geometry.meshes[tub["mesh"]]["primitives"]
    to_tub = np.linalg.inv(matrix(tub))

    for crossmember, z in STATIONS:
        sign = np.sign(crossmember - z)
        # The bracket bears against the crossmember’s face. The barrel sits
        # in the free bay next to it instead of passing through the beam.
        carrier_face = crossmember - sign * 0.11
        back = carrier_face + sign * 0.022
        front = z - sign * 0.158
        chassis_parts += [
            box(geometry, steel, (0, 1.066, (front + back) / 2), (0.34, 0.028, abs(back - front))),
            box(geometry, steel, (0, 1.201, back), (0.34, 0.262, 0.048)),
            *[box(geometry, steel, (0, 1.122, z + side * 0.133), (0.17, 0.11, 0.025))
              for side in (-1, 1)],
            pin(geometry, zinc, BASE_Y, z, 0.154),
        ]
        plates = [
            box(geometry, paint, (0, 1.67, z), (0.23, 0.02, 0.316)),
            *[box(geometry, paint, (0, 1.613, z + side * 0.133), (0.155, 0.10, 0.025))
              for side in (-1, 1)],
            pin(geometry, zinc, TOP_Y, z, 0.154),
        ]
        for part in plates:
            attrs = part["attributes"]
            p = geometry.values(attrs["POSITION"]) @ to_tub[:3, :3].T + to_tub[:3, 3]
            n = geometry.values(attrs["NORMAL"]) @ to_tub[:3, :3].T
            attrs["POSITION"] = geometry.append(p, "VEC3", 5126, bounds=True)
            attrs["NORMAL"] = geometry.append(n, "VEC3", 5126)
        tub_parts.extend(plates)


def fit(source, output):
    document, blob = read_glb(source)
    geometry = Geometry(document, blob)
    nodes = {node["name"]: node for node in geometry.nodes}
    fit_actuators(geometry, nodes)
    add_mounts(geometry, nodes["Platform_Trailer"], nodes["Platform_Trailer_Ramp_L"])
    root = nodes["QuarrySideDump"]
    root["extras"]["HydraulicCylinderMeshes"] = "Two short-barrel actuators on external clevis mounts"
    write_glb(output, document, geometry.repack())


if __name__ == "__main__":
    parser = ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    fit(args.source, args.output)
