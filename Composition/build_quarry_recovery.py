"""Extract the v0.2.5 executable reversal metadata for launcher upgrades."""

from argparse import ArgumentParser
from gzip import compress
from hashlib import file_digest, sha256
from io import BytesIO
import json
from pathlib import Path
from zipfile import ZipFile

RELEASE_SHA256 = "533b356cdb04cbc1dc2796e5c878a86a99509fbe0321b20b9bb10a51e4cfb047"
LAYOUT_FIELDS = ("inputSha256", "outputSha256", "inputSize", "outputSize", "insertOffset", "changes")


def extract(release):
    with release.open("rb") as stream:
        if file_digest(stream, "sha256").hexdigest() != RELEASE_SHA256:
            raise ValueError("Use the original v0.2.5 release ZIP")
    with ZipFile(release) as launcher:
        standalone = launcher.read("Mods/sidedump.zip")
        with ZipFile(BytesIO(standalone)) as mod:
            native = json.loads(mod.read("Quarry_Side_Dump_Patch.json"))["variants"]
        for path in sorted(launcher.namelist()):
            if path.startswith("Mods/Compatibility/") and path.endswith("-dump.json"):
                native.extend(json.loads(launcher.read(path))["variants"])
        audio = json.loads(launcher.read("Mods/RailwayAudio/profiles.json"))["variants"]
    native_hashes = {variant["outputSha256"] for variant in native}
    previous_audio = [variant for variant in audio if variant["inputSha256"] in native_hashes]
    if len(native) != 24 or len(native_hashes) != 24 or len(previous_audio) != 8:
        raise ValueError("Incomplete v0.2.5 Quarry profiles")

    config = {
        "volume": 0.85,
        "whistle_key": "0",
        "profiles": dict(sorted((variant["outputSha256"], variant["soundRVA"]) for variant in audio)),
    }
    return {
        "gameVersion": "0.1.4.8",
        "railwayAudioConfigSha256": sha256(json.dumps(config, indent=2).encode()).hexdigest(),
        "variants": [
            {key: variant[key] for key in LAYOUT_FIELDS if key in variant}
            for variant in native + previous_audio
        ],
    }


def main():
    parser = ArgumentParser(description=__doc__)
    parser.add_argument("release", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    result = extract(args.release)
    args.output.parent.mkdir(parents=True, exist_ok=True)
    document = (json.dumps(result, separators=(",", ":")) + "\n").encode()
    args.output.write_bytes(compress(document, mtime=0))
    print(f"Recovered {len(result['variants'])} executable layouts and the v0.2.5 audio config checksum")


if __name__ == "__main__":
    main()
