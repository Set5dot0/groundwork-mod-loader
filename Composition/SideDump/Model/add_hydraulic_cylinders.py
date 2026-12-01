"""Restore the Quarry's two actuators as independent native render parts."""

from argparse import ArgumentParser
import math
from pathlib import Path

import numpy as np

from prepare_native_model import Geometry, matrix, read_glb, write_glb


PART_PREFIX = "Quarry_Hydraulic_Part_"
BARREL_LENGTH = 0.50
SLEEVE_LENGTH = 0.46
SIDES = 24


def shell(geometry, material, color, profile):
    """Make a capped cylinder with bevels and a machined collar."""
    points, normals, indices = [], [], []
    for (low, inner), (high, outer) in zip(profile, profile[1:]):
        offset = len(points)
        height, delta = high - low, outer - inner
        normal_length = math.hypot(height, delta)
        for y, radius in ((low, inner), (high, outer)):
            for side in range(SIDES):
                theta = math.tau * side / SIDES
                cosine, sine = math.cos(theta), math.sin(theta)
                points.append((radius * cosine, y, radius * sine))
                normals.append((height * cosine / normal_length, -delta / normal_length,
                                height * sine / normal_length))
        for a in range(SIDES):
            b = (a + 1) % SIDES
            indices.extend((offset + a, offset + SIDES + a, offset + SIDES + b,
                            offset + a, offset + SIDES + b, offset + b))

    for edge, direction in ((profile[0], -1), (profile[-1], 1)):
        y, radius = edge
        center = len(points)
        points.append((0, y, 0))
        for side in range(SIDES):
            theta = math.tau * side / SIDES
            points.append((radius * math.cos(theta), y, radius * math.sin(theta)))
            a, b = center + 1 + side, center + 1 + (side + 1) % SIDES
            indices.extend((center, a, b) if direction < 0 else (center, b, a))
        normals.extend([(0, direction, 0)] * (SIDES + 1))

    index = geometry.append(indices, "SCALAR", 5123)
    geometry.views[geometry.accessors[index]["bufferView"]]["target"] = 34963
    return {
        "attributes": {
            "POSITION": geometry.append(points, "VEC3", 5126, bounds=True),
            "NORMAL": geometry.append(normals, "VEC3", 5126),
            "COLOR_0": geometry.append(np.tile(color, (len(points), 1)), "VEC4", 5123, normalized=True),
        },
        "indices": index,
        "material": material,
    }


def stage_profile(length, radius):
    bevel = 0.004
    return [(0, radius - bevel), (bevel, radius), (length - bevel, radius),
            (length, radius - bevel)]


def existing_color(geometry, material):
    name = next(i for i, value in enumerate(geometry.document["materials"]) if value["name"] == material)
    part = next(part for mesh in geometry.meshes for part in mesh["primitives"] if part["material"] == name)
    return name, geometry.values(part["attributes"]["COLOR_0"])[0]


def add_hydraulics(source, output):
    document, blob = read_glb(source)
    geometry = Geometry(document, blob)
    nodes = {node["name"]: node for node in geometry.nodes}
    model = nodes["QuarrySideDump"]
    tub = nodes["Platform_Trailer_Ramp_L"]
    assert np.allclose(matrix(model), np.eye(4))
    assert model["extras"]["NativeRestRampProgress"] == 1
    assert not any(name.startswith(PART_PREFIX) for name in nodes)

    orange = existing_color(geometry, "Reinforcement orange")
    chrome = existing_color(geometry, "Machined zinc and chrome")
    profiles = [
        [shell(geometry, *orange, stage_profile(BARREL_LENGTH - 0.04, 0.103)),
         shell(geometry, *chrome, [(0.46, 0.105), (0.465, 0.112),
                                   (0.497, 0.112), (BARREL_LENGTH, 0.108)])],
        *[[shell(geometry, *chrome, stage_profile(SLEEVE_LENGTH, radius))]
          for radius in (0.076, 0.057, 0.039)],
    ]
    meshes = []
    for stage, primitives in enumerate(profiles):
        meshes.append(len(geometry.meshes))
        geometry.meshes.append({"primitives": primitives, "name": f"Telescoping cylinder stage {stage + 1}"})

    for end, z in enumerate((3.48, -3.94)):
        position = "Front" if end == 0 else "Rear"
        base = matrix(nodes[f"CylinderBase{position}"])[:3, 3]
        top = (matrix(tub) @ matrix(nodes[f"CylinderTop{position}"]))[:3, 3]
        # The companion native module uses these authored chassis-local pins.
        assert np.allclose(base, [0, 1.134, z], atol=1e-6, rtol=0)
        assert np.allclose(top, [0, 1.733, z], atol=1e-6, rtol=0)
        stroke = (top[1] - base[1] - BARREL_LENGTH) / 3.0
        for stage, mesh in enumerate(meshes):
            name = PART_PREFIX + chr(ord("A") + end * 4 + stage)
            y = base[1] if stage == 0 else base[1] + BARREL_LENGTH + stage * stroke - SLEEVE_LENGTH
            assert len(name) == 23
            model["children"].append(len(geometry.nodes))
            geometry.nodes.append({"name": name, "mesh": mesh, "translation": [float(base[0]), float(y), float(base[2])]})
    model["extras"]["HydraulicCylinderMeshes"] = "Two actuators with three moving sleeves each"
    write_glb(output, document, blob)


if __name__ == "__main__":
    parser = ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("output", type=Path)
    arguments = parser.parse_args()
    add_hydraulics(arguments.source, arguments.output)
