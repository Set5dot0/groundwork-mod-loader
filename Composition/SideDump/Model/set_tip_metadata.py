"""Update the maximum Quarry tip angle tag without rewriting existing GLB chunks."""

import argparse
import hashlib
import json
from pathlib import Path
import re
import struct


def update(source):
    magic, version, total, json_size, chunk = struct.unpack_from("<4sIII4s", source)
    if (magic, version, total, chunk) != (b"glTF", 2, len(source), b"JSON"):
        raise ValueError("Expected a complete GLB 2.0 file")
    end = 20 + json_size
    metadata = source[20:end]
    document = json.loads(metadata)
    root, = (node for node in document["nodes"] if node.get("name") == "QuarrySideDump")
    extras = root["extras"]
    if extras["TipMaximumDegrees"] != 54:
        raise ValueError("Expected the original Quarry tip metadata")
    replaced, count = re.subn(rb'("TipMaximumDegrees"\s*:\s*)54(?=\s*[,}])', rb"\g<1>70", metadata)
    if count != 1 or len(replaced) != json_size:
        raise ValueError("Expected one two-digit tip value in the original JSON chunk")
    extras["TipMaximumDegrees"] = 70
    if json.loads(replaced) != document:
        raise ValueError("Unexpected extra changes in the GLB metadata")
    return source[:20] + replaced + source[end:]


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    if args.source.resolve() == args.output.resolve():
        parser.error("use a separate output file")
    result = update(args.source.read_bytes())
    args.output.write_bytes(result)
    print(hashlib.sha256(result).hexdigest(), args.output)


if __name__ == "__main__":
    main()
