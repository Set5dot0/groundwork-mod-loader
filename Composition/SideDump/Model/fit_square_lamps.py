"""Fit the Quarry Side Dump rear lamp model to its existing light emitters."""

import argparse
from pathlib import Path

import numpy as np

from prepare_native_model import Geometry, matrix, read_glb, write_glb


RED = (-1.04, -0.82, 0.82, 1.04)
REVERSE = (-0.59, 0.59)
HEIGHT = 1.08
EMITTER_DEPTH = -5.40

# Width and height of each lens and its surrounding rectangular housing.
# The native reverse emitters explicitly use a 154 mm square.
RED_SIZES = ((0.192, 0.096), (0.208, 0.117))
REVERSE_SIZES = ((0.154, 0.154), (0.176, 0.176))


def remove_round_housings(geometry, part):
    attributes = {name: geometry.values(index) for name, index in part["attributes"].items()}
    triangles = geometry.values(part["indices"]).reshape(-1, 3)
    corners = attributes["POSITION"][triangles]
    removed = np.zeros(len(triangles), dtype=bool)

    # Each old bezel was a cylinder with a 99 mm radius. Its triangles use
    # vertices inside this box and share no vertices with the chassis.
    rear = (corners[:, :, 2] >= -5.3851) & (corners[:, :, 2] <= -5.3399)
    level = abs(corners[:, :, 1] - HEIGHT) < 0.10
    for center in (*RED, *REVERSE):
        inside = (rear & level & (abs(corners[:, :, 0] - center) < 0.10)).all(axis=1)
        if inside.sum() != 284 or np.any(inside & removed):
            raise ValueError(f"Unexpected Quarry lamp housing geometry at X {center}")
        removed |= inside

    source_indices, new_indices = np.unique(triangles[~removed], return_inverse=True)
    if np.intersect1d(triangles[removed], source_indices).size:
        raise ValueError("Lamp housing shares vertices with the chassis")
    return {name: values[source_indices] for name, values in attributes.items()}, new_indices.ravel()


def box_parts(centers, size, depths, color, transform):
    positions, normals, texcoords, indices = [], [], [], []
    half_width, half_height = np.array(size) * 0.5
    # Corners viewed from the rear. The winding gives the front face a -Z normal.
    sides = ((0, 1, 2, 3), (4, 7, 6, 5), (0, 4, 5, 1),
             (1, 5, 6, 2), (2, 6, 7, 3), (3, 7, 4, 0))
    for center in centers:
        corners = np.array([
            (center + x, HEIGHT + y, z)
            for z in depths
            for x, y in ((-half_width, -half_height), (-half_width, half_height),
                         (half_width, half_height), (half_width, -half_height))
        ])
        for face in sides:
            points = corners[list(face)]
            normal = np.cross(points[1] - points[0], points[2] - points[0])
            normal /= np.linalg.norm(normal)
            start = len(positions)
            positions.extend(points)
            normals.extend([normal] * 4)
            texcoords.extend(((0, 0), (0, 1), (1, 1), (1, 0)))
            indices.extend((start, start + 1, start + 2, start, start + 2, start + 3))

    inverse = np.linalg.inv(transform)
    positions = np.array(positions) @ inverse[:3, :3].T + inverse[:3, 3]
    normals = np.array(normals) @ transform[:3, :3]
    normals /= np.linalg.norm(normals, axis=1, keepdims=True)
    return {
        "POSITION": positions,
        "NORMAL": normals,
        "TEXCOORD_0": np.array(texcoords),
        "COLOR_0": np.tile(color, (len(positions), 1)),
    }, np.array(indices)


def with_geometry(geometry, part, attributes, indices):
    item = dict(part)
    item["attributes"] = {}
    if attributes.keys() != part["attributes"].keys() or indices.max() >= 65536:
        raise ValueError("Unexpected Quarry lamp vertex format")
    for name, values in attributes.items():
        original = geometry.accessors[part["attributes"][name]]
        item["attributes"][name] = geometry.append(
            values, original["type"], original["componentType"],
            normalized=original.get("normalized", False), bounds=name == "POSITION",
        )
    item["indices"] = geometry.append(indices, "SCALAR", 5123)
    geometry.views[geometry.accessors[item["indices"]]["bufferView"]]["target"] = 34963
    return item


def fit(source, output):
    doc, binary = read_glb(source)
    geometry = Geometry(doc, binary)
    by_name = {node["name"]: node for node in geometry.nodes}
    chassis = by_name["Platform_Trailer"]
    red_node = by_name["Red3_surface"]
    if red_node not in [geometry.nodes[i] for i in chassis["children"]]:
        raise ValueError("Missing native rear light surface attachment")
    chassis_parts = geometry.meshes[chassis["mesh"]]["primitives"]
    red_parts = geometry.meshes[red_node["mesh"]]["primitives"]
    graphite_pos, = (i for i, p in enumerate(chassis_parts)
                     if doc["materials"][p["material"]]["name"] == "Graphite chassis")
    reverse_pos, = (i for i, p in enumerate(chassis_parts)
                     if doc["materials"][p["material"]]["name"] == "Reverse lamp lens")
    graphite, reverse, red = chassis_parts[graphite_pos], chassis_parts[reverse_pos], red_parts[0]
    if len(red_parts) != 1 or doc["materials"][red["material"]]["name"] != "Red lamp lens":
        raise ValueError("Unexpected red lamp surface")
    if geometry.values(red["indices"]).size != 3408 or geometry.values(reverse["indices"]).size != 1704:
        raise ValueError("Expected v0.1.10 round lens geometry")

    attrs, indices = remove_round_housings(geometry, graphite)
    chassis_parts[graphite_pos] = with_geometry(geometry, graphite, attrs, indices)
    for centers, sizes, lens, node in ((RED, RED_SIZES, red, red_node),
                                         (REVERSE, REVERSE_SIZES, reverse, chassis)):
        lens_size, body_size = sizes
        chassis_parts.append(with_geometry(geometry, graphite, *box_parts(
            centers, body_size, (EMITTER_DEPTH + 0.003, -5.345),
            geometry.values(graphite["attributes"]["COLOR_0"])[0], matrix(chassis),
        )))
        replacement = with_geometry(geometry, lens, *box_parts(
            centers, lens_size, (EMITTER_DEPTH + 0.0015, EMITTER_DEPTH + 0.006),
            geometry.values(lens["attributes"]["COLOR_0"])[0], matrix(node),
        ))
        if node is red_node:
            red_parts[0] = replacement
        else:
            chassis_parts[reverse_pos] = replacement

    write_glb(output, doc, geometry.repack())
    print(f"Fitted {len(RED)} rectangular brake/tail lamps and {len(REVERSE)} square reverse lamps")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    fit(args.source, args.output)
