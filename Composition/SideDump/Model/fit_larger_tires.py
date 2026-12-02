"""Mount 1.02 m tires on the Quarry Side Dump's existing dual-wheel rims."""
import argparse
from hashlib import sha256
from pathlib import Path

import numpy as np

from prepare_native_model import Geometry, WHEELS, read_glb, write_glb


SOURCE_HASH = "30ddc47f2c55e0d0a8e72c5f1e352d55482a59171159fc4b2407cd4f3c69b55f"
OLD_RADIUS = 0.465
RADIUS = 0.510
HUB_LIFT = RADIUS - OLD_RADIUS
AXLES = np.array([-1.493, -2.772, -4.039])
GUARD_RISE = 0.18


def fit_tire(geometry, part, tread):
    attrs = part["attributes"]
    positions = geometry.values(attrs["POSITION"]).astype(float)
    normals = geometry.values(attrs["NORMAL"]).astype(float)
    radius = np.linalg.norm(positions[:, 1:], axis=1)
    radial = positions[:, 1:] / radius[:, None]
    if tread:
        # Keep the shallow raised tread at its original height above the casing.
        new_radius = radius + HUB_LIFT
        radial_stretch = 1.0
    else:
        # The bead still seats against the same rim. Grow only the sidewall
        # and tread. The taller sidewall keeps the original tire width.
        bead = radius.min()
        assert np.isclose(bead, .25604, atol=.0001)
        radial_stretch = (RADIUS - bead) / (OLD_RADIUS - bead)
        new_radius = bead + radial_stretch * (radius - bead)
    positions[:, 1:] = radial * new_radius[:, None]
    normal_radial = (normals[:, 1:] * radial).sum(axis=1, keepdims=True) * radial
    normal_tangent = normals[:, 1:] - normal_radial
    normals[:, 1:] = normal_radial / radial_stretch + normal_tangent * (radius / new_radius)[:, None]
    normals /= np.linalg.norm(normals, axis=1, keepdims=True)
    attrs["POSITION"] = geometry.append(positions, "VEC3", 5126, bounds=True)
    attrs["NORMAL"] = geometry.append(normals, "VEC3", 5126)


def fit_running_gear(geometry, frame):
    for part in geometry.meshes[frame["mesh"]]["primitives"]:
        attrs = part["attributes"]
        name = geometry.document["materials"][part["material"]]["name"]
        positions = geometry.values(attrs["POSITION"]).astype(float)
        x, y, z = positions.T
        axle_distance = np.abs(z[:, None] - AXLES).min(axis=1)
        if name == "Graphite chassis":
            guard = (abs(x) >= .7399) & (y >= 1.1094) & (y <= 1.1946) & (z >= -4.5311) & (z <= -1.0089)
            if not guard.any():
                continue
            assert guard.sum() == 257
            positions[guard, 1] += GUARD_RISE
            # Keep both ends above the widened front-to-back tread envelope.
            positions[guard, 2] += (z[guard] + 2.77) * (HUB_LIFT / 1.761)
        elif name == "Steel liner":
            shafts_and_lower_arms = (axle_distance < .100) & (y < .59)
            upper_arms = (np.abs(z[:, None] - (AXLES + .42)).min(axis=1) < .085) & (abs(x) < .66) & (y > 1.155) & (y < 1.214)
            if not shafts_and_lower_arms.any():
                continue
            assert shafts_and_lower_arms.sum() > 200 and upper_arms.sum() >= 24
            positions[shafts_and_lower_arms | upper_arms, 1] += HUB_LIFT
        else:
            continue
        attrs["POSITION"] = geometry.append(positions, "VEC3", 5126, bounds=True)


def fit(source, output):
    if sha256(source.read_bytes()).hexdigest() != SOURCE_HASH:
        raise ValueError("Expected the square-lamp Quarry Side Dump model from v0.1.12")
    doc, data = read_glb(source)
    geometry = Geometry(doc, data)
    nodes = {node["name"]: node for node in geometry.nodes}
    for name in WHEELS:
        wheel = nodes[name]
        assert np.isclose(wheel["translation"][1], OLD_RADIUS)
        wheel["translation"][1] = RADIUS
        for part in geometry.meshes[wheel["mesh"]]["primitives"]:
            material = doc["materials"][part["material"]]["name"]
            if material in ("Tire rubber", "Mudflap rubber"):
                fit_tire(geometry, part, tread=material == "Mudflap rubber")
    fit_running_gear(geometry, nodes["Platform_Trailer"])
    extras = nodes["QuarrySideDump"]["extras"]
    extras["VisualWheelRadius_m"] = RADIUS
    extras["NativeWheelRadius_m"] = RADIUS
    extras["Target_capacity_m3"] = 50.0
    write_glb(output, doc, geometry.repack())


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    fit(args.source, args.output)
