"""Package and validate the public launcher’s combined Quarry trailer profiles."""

import argparse
from contextlib import ExitStack
import hashlib
from itertools import combinations
import json
from pathlib import Path
from tempfile import TemporaryDirectory
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo


STOCK = "c16d7b048c2492c731de1aa2f9dfa5c05ec05dbfb58a4da1aab1987f1b050d7c"
SELECTOR = "ed4c446a5f5f693cf8eee1de0b8922fa73d0b1a2a235ea565a9927bbffc7f9d7"
PRODUCTS = ("rail", "slots", "coupe", "tanker")
TRAILERS = ("dump", "hopper", "hopper-dump")
ARCHIVES = ("hopper.zip", "railway.zip", "paydirt.zip", "coupe.zip", "tanker.zip")


def pack(profiles, sound, mods, output):
    members = {}
    rail_parents = set()
    outputs = set()
    with ExitStack() as stack:
        archives = [stack.enter_context(ZipFile(mods / filename)) for filename in ARCHIVES]
        asset_sources = {}
        for archive in archives:
            for member in archive.namelist():
                # Use the same archive priority as the Go launcher.
                asset_sources.setdefault(member, archive)
        digests = {}
        for count in range(1, len(PRODUCTS) + 1):
            for selected in combinations(PRODUCTS, count):
                railway = "rail" in selected
                for trailer in TRAILERS:
                    name = "-".join((*selected, trailer)) + ".json"
                    members[name] = profiles / name
                    doc = json.loads(members[name].read_bytes())
                    variants = doc["variants"]
                    bases = {variant["inputSha256"] for variant in variants}
                    if len(bases) != len(variants) or bases != ({SELECTOR} if railway else {STOCK, SELECTOR}):
                        raise ValueError(f"{name}: missing or unexpected game variant")
                    for variant in variants:
                        target = variant["outputSha256"]
                        if target in outputs:
                            raise ValueError(f"{name}: duplicate game image {target}")
                        outputs.add(target)
                        if railway:
                            rail_parents.add(target)
                    asset_paths = {entry["assetPath"] for entry in doc["assets"]}
                    for suffix, path in (("dump", "models/quarry-side-dump.glb"), ("hopper", "models/quarry-hopper.glb")):
                        if (suffix in trailer.split("-")) != (path in asset_paths):
                            raise ValueError(f"{name}: unexpected Quarry model selection")
                    for entry in doc["assets"]:
                        file = entry["assetFile"]
                        if file not in asset_sources:
                            raise ValueError(f"{name}: missing asset {file}")
                        if file not in digests:
                            with asset_sources[file].open(file) as stream:
                                digests[file] = hashlib.file_digest(stream, "sha256").hexdigest()
                        if digests[file] != entry["assetSha256"]:
                            raise ValueError(f"{name}: wrong asset version for {file}")
    members["railway-audio.json"] = sound
    audio = json.loads(sound.read_bytes())["variants"]
    if {v["inputSha256"] for v in audio} != rail_parents or len(audio) != len(rail_parents):
        raise ValueError("Railway audio manifest does not match the selected railway executables")
    if not all(v["soundRVA"] > 0 for v in audio):
        raise ValueError("Missing railway sound address")
    output.parent.mkdir(exist_ok=True, parents=True)
    with TemporaryDirectory(dir=output.parent) as tmp:
        candidate = Path(tmp) / output.name
        with ZipFile(candidate, "w") as bundle:
            for name, file in sorted(members.items()):
                info = ZipInfo(name, (2026, 12, 2, 12, 0, 0))
                info.compress_type = ZIP_DEFLATED
                bundle.writestr(info, file.read_bytes(), compresslevel=6)
        candidate.replace(output)
    print(hashlib.sha256(output.read_bytes()).hexdigest(), output)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--profiles", type=Path, required=True)
    parser.add_argument("--audio", type=Path, required=True)
    parser.add_argument("--mods", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    pack(args.profiles, args.audio, args.mods, args.output)


if __name__ == "__main__":
    main()
