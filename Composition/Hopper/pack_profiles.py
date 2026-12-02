"""Collect the launcher manifests and their verified model assets."""

import argparse
import hashlib
import json
from pathlib import Path
from tempfile import TemporaryDirectory
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo


MANIFESTS = {
    "hopper": "Quarry_Hopper_Patch.json",
    "factory-dump": "Quarry_Side_Dump_Factory_Patch.json",
    "hopper-dump": "Quarry_Both_Trailers_Patch.json",
}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--profiles", required=True, type=Path)
    parser.add_argument("--assets", required=True, type=Path)
    parser.add_argument("--output", required=True, type=Path)
    args = parser.parse_args()
    files = {}
    asset_hashes = {}
    for profile, member in MANIFESTS.items():
        manifest = args.profiles / f"{profile}.json"
        files[member] = manifest
        for entry in json.loads(manifest.read_bytes())["assets"]:
            filename = entry["assetFile"]
            if Path(filename).name != filename or filename in {"", ".", "..", *MANIFESTS.values()}:
                raise ValueError(f"Invalid asset filename {filename!r}")
            asset = args.assets / profile / filename
            digest = hashlib.sha256(asset.read_bytes()).hexdigest()
            if digest != entry["assetSha256"]:
                raise ValueError(f"{profile}/{filename} failed its manifest checksum")
            if asset_hashes.setdefault(filename, digest) != digest:
                raise ValueError(f"Profiles disagree on the contents of {filename}")
            files[filename] = asset

    args.output.parent.mkdir(parents=True, exist_ok=True)
    with TemporaryDirectory(dir=args.output.parent) as tmp:
        packed = Path(tmp) / "hopper.zip"
        with ZipFile(packed, "w") as output:
            for name, file in sorted(files.items()):
                info = ZipInfo(name, (2026, 12, 2, 0, 0, 0))
                info.compress_type = ZIP_DEFLATED
                output.writestr(info, file.read_bytes(), compresslevel=6)
        packed.replace(args.output)
    print(hashlib.sha256(args.output.read_bytes()).hexdigest(), args.output)


if __name__ == "__main__":
    main()
