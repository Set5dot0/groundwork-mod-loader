"""Fit the Quarry manufacturer plate and bottom-gate decal to the fixed hopper sheet."""
from pathlib import Path
import argparse
import json
import struct

import numpy as np

from build_hopper_model import GLB

MARKINGS = Path(__file__).resolve().parent / "Markings"


def decal_material(model, filename, name, metallic):
    document = model.doc
    encoded = (MARKINGS / filename).read_bytes()
    model.bin.extend(bytes(-len(model.bin) % 4))
    offset = len(model.bin)
    model.bin.extend(encoded)
    view = len(document["bufferViews"])
    document["bufferViews"].append({"buffer": 0, "byteOffset": offset, "byteLength": len(encoded)})
    image = len(document.setdefault("images", []))
    document["images"].append({"name": name, "bufferView": view, "mimeType": "image/png"})
    texture = len(document.setdefault("textures", []))
    document["textures"].append({"source": image})
    material = len(document["materials"])
    document["materials"].append({"name": name, "pbrMetallicRoughness": {
        "baseColorTexture": {"index": texture}, "metallicFactor": metallic, "roughnessFactor": 0.58}})
    return material


def panel(model, primitives, material, center, right, up, width, height):
    right = np.array(right, dtype=float)
    up = np.array(up, dtype=float)
    up /= np.linalg.norm(up)
    normal = np.cross(right, up)
    center = np.array(center) + normal * 0.0018
    # The first corner is lower left as seen from outside the trailer.
    corners = [center + horiz * width * right / 2 + vert * height * up / 2
               for horiz, vert in [(-1,-1), (1,-1), (1,1), (-1,1)]]
    primitives.append(model.primitive(material, corners, [normal]*4, [0,1,2, 0,2,3],
                                      np.ones((4,4)), [(0,1), (1,1), (1,0), (0,0)]))


def mark_hopper(source, output):
    model = GLB(source)
    document = model.doc
    chassis = next(node for node in document["nodes"] if node["name"] == "Platform_Trailer")
    primitives = document["meshes"][chassis["mesh"]]["primitives"]
    side_slope = 0.05 / 1.17
    rear_slope = -0.02 / 1.17
    side_y, rear_y = 3.05, 2.63
    panel(model, primitives, decal_material(model, "plate.png", "Quarry QH-42 build plate", 0.24),
          (1.215 + (side_y-2.28)*side_slope, side_y, 3.64), (0,0,-1),
          (side_slope,1,0), .405, .253125)
    panel(model, primitives, decal_material(model, "gate.png", "Slide gate operating decal", 0.02),
          (-.69, rear_y, -4.998 + (rear_y-2.28)*rear_slope), (-1,0,0),
          (0,1,rear_slope), .327, .204375)
    model.bin.extend(bytes(-len(model.bin) % 4))
    document["buffers"][0]["byteLength"] = len(model.bin)
    metadata = json.dumps(document, separators=(",", ":"), ensure_ascii=False).encode("utf-8")
    metadata += b" " * (-len(metadata) % 4)
    size = 28 + len(metadata) + len(model.bin)
    output.write_bytes(struct.pack("<4sIII4s", b"glTF",2,size,len(metadata),b"JSON") + metadata +
                       struct.pack("<I4s",len(model.bin),b"BIN\0") + model.bin)


if __name__ == "__main__":
    args = argparse.ArgumentParser(description=__doc__)
    args.add_argument("source", type=Path)
    args.add_argument("output", type=Path)
    paths = args.parse_args()
    mark_hopper(paths.source, paths.output)
