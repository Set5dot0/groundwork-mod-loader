"""Adapt the original Quarry Side Dump GLB to the 0.1.4.8 Platform render rig."""

import argparse
import copy
import hashlib
import json
from pathlib import Path
import struct

import numpy as np


WHEELS = tuple(f"Platform_Trailer_Wheels_{position}" for position in ("FL", "FR", "ML", "MR", "RL", "RR"))
ARRAY_TYPES = {5126: "<f4", 5125: "<u4", 5123: "<u2", 5121: "u1"}
COMPONENTS = {"SCALAR": 1, "VEC2": 2, "VEC3": 3, "VEC4": 4}


def read_glb(path):
    data = path.read_bytes()
    magic, version, size, length, kind = struct.unpack_from("<4sIII4s", data)
    assert (magic, version, size, kind) == (b"glTF", 2, len(data), b"JSON")
    document = json.loads(data[20:20 + length])
    tail = 20 + length
    size, kind = struct.unpack_from("<I4s", data, tail)
    assert kind == b"BIN\x00" and size + tail + 8 == len(data)
    assert len(document["buffers"]) == 1
    return document, bytearray(data[tail + 8:])


def write_glb(path, document, data):
    data.extend(b"\x00" * (-len(data) % 4))
    document["buffers"][0]["byteLength"] = len(data)
    text = json.dumps(document, ensure_ascii=False, separators=(",", ":")).encode()
    text += b" " * (-len(text) % 4)
    size = 12 + 8 + len(text) + 8 + len(data)
    with path.open("wb") as stream:
        stream.write(struct.pack("<4sIII4s", b"glTF", 2, size, len(text), b"JSON"))
        stream.write(text)
        stream.write(struct.pack("<I4s", len(data), b"BIN\x00"))
        stream.write(data)


def matrix(node):
    if "matrix" in node:
        return np.array(node["matrix"]).reshape(4, 4, order="F")
    x, y, z, w = node.get("rotation", (0, 0, 0, 1))
    m = np.eye(4)
    m[:3, :3] = np.array([
        [1 - 2 * (y*y + z*z), 2 * (x*y - w*z), 2 * (x*z + w*y)],
        [2 * (x*y + w*z), 1 - 2 * (x*x + z*z), 2 * (y*z - w*x)],
        [2 * (x*z - w*y), 2 * (y*z + w*x), 1 - 2 * (x*x + y*y)],
    ]) @ np.diag(node.get("scale", (1, 1, 1)))
    m[:3, 3] = node.get("translation", (0, 0, 0))
    return m


class Geometry:
    def __init__(self, document, blob):
        self.document = document
        self.blob = blob
        self.nodes = document["nodes"]
        self.meshes = document["meshes"]
        self.accessors = document["accessors"]
        self.views = document["bufferViews"]
        self.palette = [m["pbrMetallicRoughness"].get("baseColorFactor", [1, 1, 1, 1]) for m in document["materials"]]
        self.colors = {}

    def values(self, number):
        accessor = self.accessors[number]
        view = self.views[accessor["bufferView"]]
        dtype = np.dtype(ARRAY_TYPES[accessor["componentType"]])
        width = COMPONENTS[accessor["type"]]
        return np.ndarray((accessor["count"], width), dtype, self.blob,
                          view.get("byteOffset", 0) + accessor.get("byteOffset", 0),
                          (view.get("byteStride", width * dtype.itemsize), dtype.itemsize)).copy()

    def append(self, data, kind, component, normalized=False, bounds=False):
        values = np.asarray(data, dtype=ARRAY_TYPES[component])
        self.blob.extend(b"\x00" * (-len(self.blob) % 4))
        index = len(self.views)
        self.views.append({"buffer": 0, "byteOffset": len(self.blob), "byteLength": values.nbytes, "target": 34962})
        self.blob.extend(values.tobytes())
        accessor = {"bufferView": index, "componentType": component, "count": len(values), "type": kind}
        if normalized:
            accessor["normalized"] = True
        if bounds:
            accessor["min"] = values.min(axis=0).tolist()
            accessor["max"] = values.max(axis=0).tolist()
        self.accessors.append(accessor)
        return len(self.accessors) - 1

    def color(self, primitive):
        attributes = primitive["attributes"]
        material = primitive["material"]
        count = self.accessors[attributes["POSITION"]]["count"]
        key = (material, count)
        if key not in self.colors:
            rgba = np.rint(np.array(self.palette[material]) * 65535)
            self.colors[key] = self.append(np.tile(rgba, (count, 1)), "VEC4", 5123, normalized=True)
        attributes["COLOR_0"] = self.colors[key]

    def compact_group(self, group, selected=None):
        """Merge direct meshes under a pivot without moving or rounding that pivot."""
        parent = self.nodes[group]
        children = parent.get("children", [])
        selected = selected if selected is not None else [i for i in children if "mesh" in self.nodes[i]]
        parts = []
        for i in selected:
            node = self.nodes[i]
            transform = matrix(node)
            for primitive in self.meshes[node["mesh"]]["primitives"]:
                part = copy.deepcopy(primitive)
                attrs = part["attributes"]
                if not np.allclose(transform, np.eye(4)):
                    pos = self.values(attrs["POSITION"]) @ transform[:3, :3].T + transform[:3, 3]
                    normals = self.values(attrs["NORMAL"]) @ np.linalg.inv(transform[:3, :3])
                    normals /= np.linalg.norm(normals, axis=1, keepdims=True)
                    attrs["POSITION"] = self.append(pos, "VEC3", 5126, bounds=True)
                    attrs["NORMAL"] = self.append(normals, "VEC3", 5126)
                self.color(part)
                parts.append(part)
        assert parts, parent["name"]
        parent["mesh"] = len(self.meshes)
        self.meshes.append({"primitives": parts, "name": parent["name"]})
        remaining = [i for i in children if i not in selected]
        if remaining:
            parent["children"] = remaining
        else:
            parent.pop("children", None)

    def node_bounds(self, index, exclude=()):
        lower = np.full(3, np.inf)
        upper = np.full(3, -np.inf)

        def scan(i, transform):
            if i in exclude:
                return
            node = self.nodes[i]
            transform = transform @ matrix(node)
            if "mesh" in node:
                for part in self.meshes[node["mesh"]]["primitives"]:
                    p = self.values(part["attributes"]["POSITION"]) @ transform[:3, :3].T + transform[:3, 3]
                    np.minimum(lower, p.min(axis=0), out=lower)
                    np.maximum(upper, p.max(axis=0), out=upper)
            for child in node.get("children", []):
                scan(child, transform)

        scan(index, np.eye(4))
        assert np.isfinite(lower).all()
        return [np.round(lower, 6).tolist(), np.round(upper, 6).tolist()]

    def repack(self):
        doc = self.document
        seen = set()

        def visit(i):
            if i not in seen:
                seen.add(i)
                for child in self.nodes[i].get("children", []):
                    visit(child)

        for scene in doc["scenes"]:
            for node in scene["nodes"]:
                visit(node)
        remap = {index: new for new, index in enumerate(sorted(seen))}
        doc["nodes"] = [self.nodes[index] for index in sorted(seen)]
        for scene in doc["scenes"]:
            scene["nodes"] = [remap[i] for i in scene["nodes"]]
        for node in doc["nodes"]:
            if "children" in node:
                node["children"] = [remap[i] for i in node["children"]]

        meshes = sorted({n["mesh"] for n in doc["nodes"] if "mesh" in n})
        remap = {index: new for new, index in enumerate(meshes)}
        doc["meshes"] = [self.meshes[index] for index in meshes]
        for node in doc["nodes"]:
            if "mesh" in node:
                node["mesh"] = remap[node["mesh"]]

        parts = [part for mesh in doc["meshes"] for part in mesh["primitives"]]
        numbers = sorted({i for part in parts for i in (*part["attributes"].values(), part["indices"])})
        remap = {index: new for new, index in enumerate(numbers)}
        doc["accessors"] = [self.accessors[index] for index in numbers]
        for part in parts:
            part["indices"] = remap[part["indices"]]
            part["attributes"] = {key: remap[value] for key, value in part["attributes"].items()}

        views = sorted({a["bufferView"] for a in doc["accessors"]})
        remap = {index: new for new, index in enumerate(views)}
        compact = bytearray()
        doc["bufferViews"] = []
        for index in views:
            view = dict(self.views[index])
            start = view.get("byteOffset", 0)
            compact.extend(b"\x00" * (-len(compact) % 4))
            view["byteOffset"] = len(compact)
            compact.extend(self.blob[start:start + view["byteLength"]])
            doc["bufferViews"].append(view)
        for accessor in doc["accessors"]:
            accessor["bufferView"] = remap[accessor["bufferView"]]
        return compact


def prepare(source, output, report_path):
    document, blob = read_glb(source)
    geometry = Geometry(document, blob)
    by_name = {node["name"]: i for i, node in enumerate(geometry.nodes)}
    root = by_name["QuarrySideDump"]
    chassis = by_name["Chassis"]
    gear = by_name["LandingGear"]
    tub = by_name["TipTub"]
    assert document["scenes"][0]["nodes"] == [root]
    frame_bounds = geometry.node_bounds(chassis, [gear])
    tub_bounds = geometry.node_bounds(tub)
    base_bounds = geometry.node_bounds(root)

    # Preserve the fixed rear lamp surface as a named body child. The native
    # light table reads this alias separately from the yellow tipping tub.
    rear_lamps = by_name["Chassis Red lamp lens"]
    geometry.nodes[rear_lamps]["name"] = "Red3_surface"
    geometry.nodes[chassis]["name"] = "Platform_Trailer"
    geometry.compact_group(chassis, [i for i in geometry.nodes[chassis]["children"]
                                     if "mesh" in geometry.nodes[i] and i != rear_lamps])
    geometry.nodes[gear]["name"] = "Platform_Trailer_Landing_Leg"
    geometry.compact_group(gear)
    geometry.compact_group(tub)
    for name in WHEELS:
        geometry.compact_group(by_name[name])

    # Keep the lift cylinders connected at the neutral pose. The full rod
    # geometry stays available for a runtime transform when the tub tips.
    for end in ("Front", "Rear"):
        node = geometry.nodes[by_name["HydraulicRod" + end]]
        base = geometry.nodes[by_name["CylinderBase" + end]]["translation"]
        top = geometry.nodes[by_name["CylinderTop" + end]]["translation"]
        node["translation"] = [base[0], base[1] + 0.36, base[2]]
        node["scale"] = [1, (top[1] - node["translation"][1]) / 0.5, 1]

    for node in geometry.nodes:
        if "mesh" in node:
            for part in geometry.meshes[node["mesh"]]["primitives"]:
                geometry.color(part)
    for material in document["materials"]:
        material["pbrMetallicRoughness"]["baseColorFactor"] = [1, 1, 1, 1]
    geometry.nodes[root]["extras"].update({
        "ModelUnits": "meters", "ForwardAxisGLTF": "+Z",
        "NativeModelPath": "models/platform-trailer.glb", "TipTubNode": "TipTub",
    })

    points = {name: np.round(geometry.nodes[by_name[name]]["translation"], 6).tolist() for name in (
        "Kingpin", "PivotLeft", "PivotRight", "DischargeLeft", "DischargeRight", "LoadAnchor", *WHEELS,
    )}
    report = {
        "model": output.name, "sourceSha256": hashlib.sha256(source.read_bytes()).hexdigest(),
        "frameAABB": frame_bounds, "tipTubAABB": tub_bounds, "sourceAABB": base_bounds,
        "nativeRestAABB": geometry.node_bounds(root), "anchors": points,
        "rearLampCenters": [[x, 1.08, -5.398] for x in (-1.04, -0.82, 0.82, 1.04)],
        "sideMarkerCenters": [[x, 1.429, z] for x in (-1.2435, 1.2435) for z in (3.2, .5, -2.04, -4.72)],
    }
    output.parent.mkdir(parents=True, exist_ok=True)
    write_glb(output, document, geometry.repack())
    report["sha256"] = hashlib.sha256(output.read_bytes()).hexdigest()
    report_path.write_text(json.dumps(report, indent=2) + "\n")
    print(f"{output} | {len(document['meshes'])} meshes, {len(WHEELS)} wheel meshes | {report['sha256']}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("output", type=Path)
    parser.add_argument("report", type=Path)
    args = parser.parse_args()
    prepare(args.source, args.output, args.report)


if __name__ == "__main__":
    main()
