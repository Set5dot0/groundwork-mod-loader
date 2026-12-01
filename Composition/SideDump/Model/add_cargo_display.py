"""Prepare an optional display mesh for the Quarry Side Dump's moving tub.

Run beside the model build tools or put their folder on PYTHONPATH.
The native controller must expose this child only when cargo is present
and scale it in bed space. Its default transform conceals the mesh.
"""
import argparse
from hashlib import file_digest
from pathlib import Path

import numpy as np

from prepare_native_model import Geometry, matrix, read_glb, write_glb

ASSET = "f609fd9e9fdc843ff0b578785c7827561f8bed68494ea18227ff5045148635ee"
NODE_NAME = "Platform_Trailer_Ramp_R"
RAMP = "Platform_Trailer_Ramp_L"
LINER_HEIGHTS = np.array([0.0, 0.142, 0.660, 1.329])
LINER_WIDTHS = np.array([0.492, 0.734, 1.041, 1.185])
ORIGIN = (-0.10, 0.149, -1.05)
HALF_LENGTH = 4.62
LOWER_WIDTH = LINER_WIDTHS[0] - 0.027
ROOF_RESOLUTION = (43, 17)


def shape():
    length_points, cross_points = ROOF_RESOLUTION
    longitudinal = np.linspace(-HALF_LENGTH, HALF_LENGTH, length_points)
    across = np.linspace(-1, 1, cross_points)
    edge_y = 1.210 - 0.087 * (longitudinal / HALF_LENGTH)**6
    edge_y += 0.022 * np.sin(longitudinal * 3.26)
    edge_width = np.interp(edge_y, LINER_HEIGHTS, LINER_WIDTHS) - 0.027
    top_y = edge_y[:, None] + (1 - across**2)[None, :] * (
        0.058 + 0.033 * np.sin(2.37 * longitudinal[:, None] + 3.2 * across[None, :])
        + 0.017 * np.cos(5.2 * longitudinal[:, None] - 7.4 * across[None, :])
        + 0.010 * np.sin(11.2 * longitudinal[:, None] + 11.1 * across[None, :])
    )
    top_y = np.minimum(top_y, LINER_HEIGHTS[-1] - 0.024)
    roof = np.column_stack((
        np.repeat(longitudinal, cross_points),
        top_y.ravel(),
        (-edge_width[:, None] * across[None, :]).ravel(),
    )).tolist()
    vertices, faces = list(roof), []

    def add_grid(rows, cols, at, reverse=False):
        for row in range(rows - 1):
            for col in range(cols - 1):
                a, b, c, d = at(row, col), at(row, col + 1), at(row + 1, col), at(row + 1, col + 1)
                tris = [(a, c, b), (b, c, d)]
                faces.extend([tuple(reversed(t)) for t in tris] if reverse else tris)

    add_grid(length_points, cross_points, lambda row, col: row * cross_points + col)
    side_grids = []
    for sign, edge_column in ((1, 0), (-1, cross_points - 1)):
        side = [[row * cross_points + edge_column for row in range(length_points)]]
        for height in (0.660, 0.142, 0.0):
            first = len(vertices)
            side.append(list(range(first, first + length_points)))
            half_width = float(np.interp(height, LINER_HEIGHTS, LINER_WIDTHS) - 0.027)
            vertices.extend((z, height, sign * half_width) for z in longitudinal)
        add_grid(len(side), length_points, lambda row, col: side[row][col], reverse=sign < 0)
        side_grids.append(side)

    end_grids = []
    for cross in (0, length_points - 1):
        end = [[cross * cross_points + col for col in range(cross_points)]]
        for level, height in enumerate((0.660, 0.142, 0.0), 1):
            half_width = float(np.interp(height, LINER_HEIGHTS, LINER_WIDTHS) - 0.027)
            start = len(vertices)
            vertices.extend((longitudinal[cross], height, -p * half_width) for p in across[1:-1])
            end.append([side_grids[0][level][cross], *range(start, len(vertices)), side_grids[1][level][cross]])
        add_grid(len(end), cross_points, lambda row, col: end[row][col], reverse=cross == 0)
        end_grids.append(end)

    bottom = [end_grids[0][-1]]
    for row in range(1, length_points - 1):
        start = len(vertices)
        vertices.extend((longitudinal[row], 0., -s * LOWER_WIDTH) for s in across[1:-1])
        bottom.append([side_grids[0][-1][row], *range(start, len(vertices)), side_grids[1][-1][row]])
    bottom.append(end_grids[1][-1])
    add_grid(length_points, cross_points, lambda row, col: bottom[row][col], reverse=True)

    p = np.asarray(vertices)
    i = np.asarray(faces)
    a, b, c = p[i[:, 0]], p[i[:, 1]], p[i[:, 2]]
    normal_faces = np.cross(b - a, c - a)
    volume = abs(float(np.sum(a * np.cross(b, c))) / 6)
    assert 20 < volume < 23.5, volume
    assert (abs(p[:, 2]) + 0.018 <= np.interp(p[:, 1], LINER_HEIGHTS, LINER_WIDTHS)).all()
    assert np.all(np.linalg.norm(normal_faces, axis=1) > 1e-7)
    normal = np.zeros_like(p)
    for vertex_ids in i.transpose():
        np.add.at(normal, vertex_ids, normal_faces)
    normal /= np.linalg.norm(normal, axis=1, keepdims=True)

    luminance = (
        0.88 + 0.12 * np.sin(p[:, 0] * 11 + p[:, 2] * 31)
        + 0.11 * np.sin(p[:, 0] * 18 - p[:, 2] * 47)
        + 0.07 * np.cos(p[:, 0] * 6.4 - p[:, 2] * 8.9)
    )
    color = np.column_stack((luminance[:, None] * np.array([0.187, 0.105, 0.056]), np.ones(len(p))))
    print(f"{len(p)} vertices, {len(i)} triangles, {volume:.2f} m^3 shape")
    return p, i.flatten(), normal, np.rint(color * 65535)


def add_display(source, output):
    with source.open("rb") as handle:
        if file_digest(handle, "sha256").hexdigest() != ASSET:
            raise ValueError("Expected the v0.1.5 Quarry Side Dump GLB")
    model, blob = read_glb(source)
    geometry = Geometry(model, blob)
    root, = [node for node in geometry.nodes if node["name"] == "QuarrySideDump"]
    ramp, = [geometry.nodes[i] for i in root["children"] if geometry.nodes[i]["name"] == RAMP]
    assert np.allclose(matrix(ramp) @ np.array([*ORIGIN, 1.]), [0.0, 1.739, -0.10, 1.], atol=1e-6)

    position, indices, normal, color = shape()
    geometry.append(position, "VEC3", 5126, bounds=True)
    position_id = len(geometry.accessors) - 1
    normal_id = geometry.append(normal, "VEC3", 5126)
    color_id = geometry.append(color, "VEC4", 5123, normalized=True)
    index_id = geometry.append(indices, "SCALAR", 5123)
    geometry.views[geometry.accessors[index_id]["bufferView"]]["target"] = 34963
    material = len(model["materials"])
    model["materials"].append({
        "name": "Quarry cargo soil",
        "pbrMetallicRoughness": {
            "baseColorFactor": [1, 1, 1, 1], "roughnessFactor": 0.95, "metallicFactor": 0.0,
        },
    })
    mesh = len(geometry.meshes)
    geometry.meshes.append({"name": NODE_NAME, "primitives": [{
        "attributes": {"POSITION": position_id, "NORMAL": normal_id, "COLOR_0": color_id},
        "indices": index_id, "material": material,
    }]})
    root["children"].append(len(geometry.nodes))
    geometry.nodes.append({
        "mesh": mesh, "name": NODE_NAME, "translation": ramp["translation"],
        "rotation": ramp["rotation"], "scale": [0.0001, 0.0001, 0.0001],
    })
    write_glb(output, model, blob)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    add_display(args.source, args.output)


if __name__ == "__main__":
    main()
