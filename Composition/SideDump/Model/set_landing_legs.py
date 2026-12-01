"""Fit the existing Quarry landing pads and shafts to the trailer's ground plane."""

import argparse
from pathlib import Path

import numpy as np

from prepare_native_model import Geometry, read_glb, write_glb


def replace_values(geometry, index, values):
    accessor = geometry.accessors[index]
    view = geometry.views[accessor["bufferView"]]
    assert accessor["componentType"] == 5126 and accessor["type"] == "VEC3"
    assert accessor["count"] == len(values)
    offset = view.get("byteOffset", 0) + accessor.get("byteOffset", 0)
    target = np.ndarray(values.shape, "<f4", geometry.blob, offset,
                        (view.get("byteStride", 12), 4))
    target[:] = values
    if "min" in accessor:
        accessor["min"] = target.min(axis=0).tolist()
        accessor["max"] = target.max(axis=0).tolist()


def fit_landing_gear(source, output):
    document, blob = read_glb(source)
    geometry = Geometry(document, blob)
    leg, = (node for node in geometry.nodes if node["name"] == "Platform_Trailer_Landing_Leg")
    assert not any(key in leg for key in ("translation", "rotation", "scale", "matrix"))
    parts = sorted(geometry.meshes[leg["mesh"]]["primitives"],
                   key=lambda part: geometry.accessors[part["attributes"]["POSITION"]]["max"][1])
    assert len(parts) == 2
    for part, (bottom, top) in zip(parts, ((0.0, 0.045), (0.042, 0.805))):
        positions = geometry.values(part["attributes"]["POSITION"])
        normals = geometry.values(part["attributes"]["NORMAL"])
        low, high = positions[:, 1].min(), positions[:, 1].max()
        scale = (top - bottom) / (high - low)
        positions[:, 1] = (positions[:, 1] - low) * scale + bottom
        normals[:, 1] /= scale
        normals /= np.linalg.norm(normals, axis=1, keepdims=True)
        replace_values(geometry, part["attributes"]["POSITION"], positions)
        replace_values(geometry, part["attributes"]["NORMAL"], normals)
    write_glb(output, document, blob)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    fit_landing_gear(args.source, args.output)
