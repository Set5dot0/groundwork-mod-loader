"""Cut the lower left Quarry tub wall and mount the traveling discharge gate."""

from argparse import ArgumentParser
from hashlib import file_digest
from pathlib import Path
import re

import numpy as np

from add_hydraulic_cylinders import existing_color
from prepare_native_model import Geometry, matrix, read_glb, write_glb


HATCH_NAME = "Quarry_Side_Slide_Hatch"
WALLS = (
    ("Quarry yellow powder coat", (-0.78, 1.83), (-1.10, 2.37)),
    ("Steel liner", (-0.734, 1.881), (-1.041, 2.399)),
)


def settings(path):
    source = path.read_text(encoding="utf-8")
    names = ("CENTER_Y", "CENTER_Z", "HALF_HEIGHT", "HALF_WIDTH", "TRAVEL_Z")
    values = []
    for key in names:
        match = re.search(rf"^#define QUARRY_HATCH_{key} \(?(-?[\d.]+)f\)?$", source, re.MULTILINE)
        if match is None:
            raise ValueError(f"Missing Quarry hatch dimension {key}")
        values.append(float(match[1]))
    return values


def side_point(wall, y, z, outset=0.0):
    _, (x0, y0), (x1, y1) = wall
    return np.array([x0 + (y - y0) * (x1 - x0) / (y1 - y0) - outset, y, z])


def panel(wall, y, z, outset=0.0):
    return [side_point(wall, h, longitudinal, outset)
            for h, longitudinal in ((y[0], z[0]), (y[1], z[0]), (y[1], z[1]), (y[0], z[1]))]


def primitive(geometry, material, faces, to_local):
    index, color = material
    vertices, normals, triangles = [], [], []
    for corners, direction in faces:
        a, b, c, d = corners
        normal = np.cross(b - a, c - a)
        if np.dot(normal, direction) < 0.0:
            corners = (a, d, c, b)
            normal = -normal
        normal /= np.linalg.norm(normal)
        start = len(vertices)
        vertices.extend(corners)
        normals.extend([normal] * 4)
        triangles.extend(start + i for i in (0, 1, 2, 0, 2, 3))
    vertices = np.array(vertices) @ to_local[:3, :3].T + to_local[:3, 3]
    normals = np.array(normals) @ to_local[:3, :3].T
    indices = geometry.append(triangles, "SCALAR", 5123)
    geometry.views[geometry.accessors[indices]["bufferView"]]["target"] = 34963
    return {"indices": indices, "material": index, "attributes": {
        "POSITION": geometry.append(vertices, "VEC3", 5126, bounds=True),
        "NORMAL": geometry.append(normals, "VEC3", 5126),
        "COLOR_0": geometry.append(np.tile(color, (len(vertices), 1)), "VEC4", 5123, normalized=True),
    }}


def cut_wall(geometry, tub, tub_parts, wall, opening_y, opening_z, normal_x):
    material = existing_color(geometry, wall[0])
    _, (_, low_y), (_, high_y) = wall
    for part in tub_parts:
        if part["material"] != material[0]:
            continue
        vertices = geometry.values(part["attributes"]["POSITION"]) @ tub[:3, :3].T + tub[:3, 3]
        triangles = geometry.values(part["indices"]).reshape(-1, 3)
        points = vertices[triangles]
        valid_y = np.isclose(points[:, :, 1], low_y, atol=1e-5) | np.isclose(points[:, :, 1], high_y, atol=1e-5)
        wall_faces = np.all((points[:, :, 0] < -0.6) & valid_y, axis=1) & (np.ptp(points[:, :, 2], axis=1) > 8.0)
        if not wall_faces.any():
            continue
        if np.count_nonzero(wall_faces) != 2:
            raise ValueError(f"Expected two triangles in the lower left {wall[0]} wall")
        z0, z1 = float(points[wall_faces, :, 2].min()), float(points[wall_faces, :, 2].max())
        index = geometry.append(triangles[~wall_faces].ravel(), "SCALAR", 5123)
        geometry.views[geometry.accessors[index]["bufferView"]]["target"] = 34963
        part["indices"] = index
        break
    else:
        raise ValueError(f"Could not find the lower left {wall[0]} wall")

    y0, y1 = opening_y
    a, b = opening_z
    faces = ((panel(wall, band_y, band_z), (normal_x, 0, 0)) for band_y, band_z in (
        ((low_y, y0), (z0, z1)), ((y1, high_y), (z0, z1)),
        ((y0, y1), (z0, a)), ((y0, y1), (b, z1)),
    ))
    return primitive(geometry, material, faces, np.linalg.inv(tub))


def guide_faces(y, z, inset, outset):
    inner = panel(WALLS[0], y, z, inset)
    outer = panel(WALLS[0], y, z, outset)
    return [
        (outer, (-1, 0, 0)), (inner, (1, 0, 0)),
        *(([inner[a], inner[b], outer[b], outer[a]], direction)
          for a, b, direction in ((0, 1, (0, 0, -1)), (1, 2, (0, 1, 0)),
                                  (2, 3, (0, 0, 1)), (3, 0, (0, -1, 0)))),
    ]


def add_hatch(source, output, config):
    with source.open("rb") as stream:
        digest = file_digest(stream, "sha256").hexdigest()
    if digest != "ca28acaff5770ce206dd0611f57881dc7a7e95b5a6ae12b1640ea38b93662342":
        raise ValueError(f"Expected the original v0.1.21 Quarry model, found {digest}")
    document, blob = read_glb(source)
    geometry = Geometry(document, blob)
    nodes = {node["name"]: node for node in geometry.nodes}
    root = nodes["QuarrySideDump"]
    tub_node = nodes["Platform_Trailer_Ramp_L"]
    tub = matrix(tub_node)
    to_tub = np.linalg.inv(tub)
    parts = geometry.meshes[tub_node["mesh"]]["primitives"]
    y, z, half_height, half_width, travel = settings(config)
    opening_y = (y - half_height, y + half_height)
    opening_z = (z - half_width, z + half_width)
    parts += [cut_wall(geometry, tub, parts, wall, opening_y, opening_z, direction)
              for wall, direction in zip(WALLS, (-1, 1), strict=True)]

    steel = existing_color(geometry, "Steel liner")
    graphite = existing_color(geometry, "Graphite chassis")
    orange = existing_color(geometry, "Reinforcement orange")
    zinc = existing_color(geometry, "Machined zinc and chrome")
    outer, inner = [panel(wall, opening_y, opening_z) for wall in WALLS]
    jambs = [([outer[a], outer[b], inner[b], inner[a]], direction)
             for a, b, direction in ((0, 1, (0, 0, 1)), (1, 2, (0, -1, 0)),
                                     (2, 3, (0, 0, -1)), (3, 0, (0, 1, 0)))]
    parts.append(primitive(geometry, steel, jambs, to_tub))

    # The guides move with the tub. Their channel is open at the gate's swept face.
    guide_z = (opening_z[0] - 0.062, opening_z[1] + travel + 0.052)
    guide_y = ((opening_y[0] - 0.054, opening_y[0] - 0.029),
               (opening_y[1] + 0.029, opening_y[1] + 0.054))
    rails = [face for band in guide_y for face in guide_faces(band, guide_z, -0.026, 0.088)]
    parts.append(primitive(geometry, graphite, rails, to_tub))

    # The hatch is a root sibling like the native Quarry's moving actuator parts.
    pivot = side_point(WALLS[0], y, z)
    to_gate = np.eye(4)
    to_gate[:3, 3] = -pivot
    door_y = (opening_y[0] - 0.023, opening_y[1] + 0.023)
    door_z = (opening_z[0] - 0.026, opening_z[1] + 0.026)
    exterior = guide_faces(door_y, door_z, 0.014, 0.042)
    ribs = [face for h in (y - 0.088, y + 0.088)
            for face in guide_faces((h - 0.014, h + 0.014), (z - 0.318, z + 0.318), 0.042, 0.066)]
    catch = guide_faces((y - 0.041, y + 0.041), (z + 0.238, z + 0.302), 0.042, 0.088)
    mesh = len(geometry.meshes)
    geometry.meshes.append({"name": HATCH_NAME, "primitives": [
        primitive(geometry, orange, exterior, to_gate),
        primitive(geometry, graphite, ribs, to_gate),
        primitive(geometry, zinc, catch, to_gate),
    ]})
    root["children"].append(len(geometry.nodes))
    geometry.nodes.append({"name": HATCH_NAME, "mesh": mesh, "translation": pivot.tolist()})
    root["extras"]["LeftDischargeHatch"] = {"center": pivot.tolist(), "travel_m": travel}
    write_glb(output, document, blob)


if __name__ == "__main__":
    parser = ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("output", type=Path)
    parser.add_argument("--config", type=Path, default=Path(__file__).resolve().parents[1] / "quarry_hatch.h")
    options = parser.parse_args()
    add_hatch(options.source, options.output, options.config)
