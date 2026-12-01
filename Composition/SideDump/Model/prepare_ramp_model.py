"""Build a separate left-tip prototype from the native Quarry model."""

import argparse
import copy
import hashlib
import json
import math
from pathlib import Path

import numpy as np

from prepare_native_model import Geometry, matrix, read_glb, write_glb


RAMP_ALIAS = "Platform_Trailer_Ramp_L"
MAX_DEGREES = 70
MAX_ANGLE = math.radians(MAX_DEGREES)
HIDDEN_ACTUATORS = {f"Hydraulic{part}{end}" for part in ("Barrel", "Rod") for end in ("Front", "Rear")}


def rotation(y, x=0):
    """Return Ry(y)·Rx(x) as a glTF quaternion in xyzw order."""
    sy, cy = math.sin(y / 2), math.cos(y / 2)
    sx, cx = math.sin(x / 2), math.cos(x / 2)
    return [cy * sx, sy * cx, -sy * sx, cy * cx]


def prepare(source, output, report, closed_progress):
    document, data = read_glb(source)
    geometry = Geometry(document, data)
    indices = {node["name"]: i for i, node in enumerate(geometry.nodes)}
    root = geometry.nodes[indices["QuarrySideDump"]]
    tub_index = indices["TipTub"]
    tub = geometry.nodes[tub_index]
    assert np.allclose(matrix(root), np.eye(4)) and np.allclose(matrix(tub), np.eye(4))
    hinge = geometry.nodes[indices["PivotLeft"]]["translation"]
    yaw = -math.pi / 2 if closed_progress == 1 else math.pi / 2
    rest = matrix({"rotation": rotation(yaw), "translation": hinge})
    to_hinge = np.linalg.inv(rest)
    expected_bounds = geometry.node_bounds(tub_index)
    parts = []
    max_rest_difference = 0.0

    # Publish the complete tub as one named mesh, including the rolled tarp.
    # This avoids relying on native pose updates propagating to mesh children.
    def bake(index, parent):
        nonlocal max_rest_difference
        node = geometry.nodes[index]
        original = parent @ matrix(node)
        if "mesh" in node:
            local = to_hinge @ original
            for primitive in geometry.meshes[node["mesh"]]["primitives"]:
                part = copy.deepcopy(primitive)
                attrs = part["attributes"]
                position = geometry.values(attrs["POSITION"])
                normal = geometry.values(attrs["NORMAL"])
                transformed = position @ local[:3, :3].T + local[:3, 3]
                normals = normal @ np.linalg.inv(local[:3, :3])
                normals /= np.linalg.norm(normals, axis=1, keepdims=True)
                attrs["POSITION"] = geometry.append(transformed, "VEC3", 5126, bounds=True)
                attrs["NORMAL"] = geometry.append(normals, "VEC3", 5126)
                parts.append(part)
                expected = position @ original[:3, :3].T + original[:3, 3]
                restored = geometry.values(attrs["POSITION"]) @ rest[:3, :3].T + hinge
                max_rest_difference = max(max_rest_difference, float(np.max(np.abs(restored - expected))))
        for child in node.get("children", []):
            bake(child, original)

    bake(tub_index, np.eye(4))
    for child in tub["children"]:
        node = geometry.nodes[child]
        original = matrix(node)
        rebased = to_hinge @ original
        for key in ("translation", "rotation", "scale", "children"):
            node.pop(key, None)
        assert "mesh" not in node
        node["matrix"] = rebased.ravel(order="F").tolist()

    # The stock ramp pose only animates the tub. Keep both mount pairs in the
    # rig and suppress the cylinders so a stationary rod can't float below it.
    assert HIDDEN_ACTUATORS <= {geometry.nodes[index]["name"] for index in root["children"]}
    root["children"] = [index for index in root["children"] if geometry.nodes[index]["name"] not in HIDDEN_ACTUATORS]
    root["extras"].update({
        "TipTubNode": RAMP_ALIAS, "TipSide": "Left", "TipMaximumDegrees": MAX_DEGREES,
        "NativeRestRampProgress": closed_progress, "HydraulicCylinderMeshes": "Omitted for ramp prototype",
    })
    authored_rotation = rotation(yaw, -MAX_ANGLE * (1 - closed_progress))
    tub.update(name=RAMP_ALIAS, mesh=len(geometry.meshes), translation=hinge, rotation=authored_rotation)
    geometry.meshes.append({"name": RAMP_ALIAS, "primitives": parts})

    def bounds(progress):
        tub["rotation"] = rotation(yaw, MAX_ANGLE * (closed_progress - progress))
        return geometry.node_bounds(tub_index)

    resting_bounds = bounds(closed_progress)
    tipped_bounds = bounds(1 - closed_progress)
    tub["rotation"] = authored_rotation
    assert max_rest_difference < 1e-6 and np.allclose(resting_bounds, expected_bounds, atol=1e-6, rtol=0)
    assert tipped_bounds[1][1] > resting_bounds[1][1] and tipped_bounds[0][0] < resting_bounds[0][0]

    output.parent.mkdir(parents=True, exist_ok=True)
    write_glb(output, document, geometry.repack())
    report.write_text(json.dumps({
        "model": output.name,
        "sha256": hashlib.sha256(output.read_bytes()).hexdigest(),
        "sourceSha256": hashlib.sha256(source.read_bytes()).hexdigest(),
        "alias": RAMP_ALIAS, "hinge": hinge,
        "nativeRestProgress": closed_progress, "nativeTippedProgress": 1 - closed_progress,
        "requiredNativeSweepDegrees": MAX_DEGREES, "expectedAxis": "+Z",
        "rotationGLTF": authored_rotation,
        "restTubAABB": resting_bounds, "tippedTubAABB": tipped_bounds,
        "maxRestVertexDifferenceMeters": max_rest_difference,
        "hiddenActuatorMeshes": sorted(HIDDEN_ACTUATORS),
    }, indent=2) + "\n")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("output", type=Path)
    parser.add_argument("report", type=Path)
    parser.add_argument("--closed-progress", type=int, choices=(0, 1), default=1)
    options = parser.parse_args()
    prepare(options.source, options.output, options.report, options.closed_progress)
