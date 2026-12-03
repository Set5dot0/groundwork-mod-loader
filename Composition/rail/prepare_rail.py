"""Prepare the Railway sources and verified assets for the joint fixture."""

import argparse
import hashlib
import importlib.util
import json
from pathlib import Path
import shutil
from zipfile import ZipFile


ARCHIVE_SHA256 = {
    "594bf16a882208327b7891472305a4c623263c8432f94d1fb41c09f8edfb5b5e",
    "fa3ad2c69c993fcdf587e2b3e75e33b95a843c4929ba6e4391b8cbe52c868e4a",
    "c505ad91111623e45e548da8c4f70ee7a03c85326220eafc44d3a978fe5da656",
    "de187c2892c5c8d08f5fa3b4726bf76ce3313aea2bb530791bc4125a371bb75e",
    "1606ef149717c63d561e83e0f94eb999087e704222a991bd0f4b31d8fe86e5ee",
    "e992deaeb85ebc431fca2bb3fd25e17f380dd7fcef23b0b9b294b2eef7e711e4",
    "9a1b3c8a43a428733ad5d19dba7ab7c711c9a07d00339d8b08bc934d4f76f1eb",
    "c7cff103c8c9ffddb1842e16af138a7509d9445f26dc7c103f1e074f67981a7c",
    "667d7fdbc77aae03202f96a274dc27679e9d32b6595ce98ae70316a597fd6113",
    "e97a14ce0e0c842c06e4ceb9c068794641a9e9a338f006e00552827d82389655",
    "a902fa6574e8eea56ed0fc8834bf7232748e385e14c06f066f8ee56710bf48ff",
    "62d041bda88433bdb73595d2446a88012b040ec6e8c5839230a03ee4d789f95a",
    "24676df6cbbb576688bc0bec0777e2b2b377566a66ea15eea74ab7bdc744f572",
    "948df8a37f37b98a13c979a3b7d2b520f168c973dbe658ffe0a283c76815479a",
    "6a56a93e7ac718dc9d756af8349de81a3d675b71c521caa4e98e7af410640f63",
}
RAIL_SOURCE = "source/0.1.4.8/"
RUNTIME = (
    "train_live_hook.S", "train_samples.S", "train_motion.S", "train_drive.c",
    "train_loop.c", "train_loop_samples.S", "train_mountain_samples.S",
    "train_perimeter_samples.S", "main_map_identity.S", "train_caboose_material.S",
    "train_freight.c", "train_input.c", "train_input.S", "train_camera.c",
    "train_camera.S", "train_sound.c", "train_collision.c", "train_collision.S",
    "train_caboose.c", "train_ride.c", "train_asset.S", "train_track.c", "train_track.S",
)
OPTIONAL_RUNTIME = ("train_checkpoint.c", "train_grass.c", "train_grass.S")
ROLE_FILES = (
    "mountain_asset_roles.json", "perimeter_asset_roles.json",
    "freight_asset_roles.json",
)


def sha256(path):
    with path.open("rb") as handle:
        return hashlib.file_digest(handle, "sha256").hexdigest()


def write_member(archive, member, target):
    with archive.open(member) as source, target.open("wb") as output:
        shutil.copyfileobj(source, output)


def railway_model_roles(source):
    spec = importlib.util.spec_from_file_location("rail_model_roles", source / "link_freight.py")
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module.model_roles(*(source / path for path in ROLE_FILES))


def write_marker_source(path, markers):
    mask = sum(1 << ordinal for ordinal in markers)
    lines = [
        '.section .train_models,"a",@progbits',
        ".p2align 3",
        ".global train_marker_models, train_marker_mask",
        "train_marker_mask:",
        f" .quad {mask & ((1 << 64) - 1):#x}, {mask >> 64:#x}",
        "train_marker_models:",
        " .byte " + ", ".join(str(markers.get(ordinal, 255)) for ordinal in range(128)),
        '.section .note.GNU-stack,"",@progbits',
    ]
    path.write_text("\n".join(lines) + "\n")


def take_asset(archive, asset, extracted_assets, work):
    name = asset["assetFile"]
    supplied = extracted_assets / name if extracted_assets else None
    if supplied and supplied.is_file():
        path = supplied
    else:
        path = work / "assets" / name
        path.parent.mkdir(parents=True, exist_ok=True)
        if not path.is_file():
            write_member(archive, name, path)
    if sha256(path) != asset["assetSha256"]:
        raise ValueError(f"Railway asset {name} differs from the packaged Railway manifest.")
    return dict(asset, sourcePath=str(path.resolve()))


def prepare(archive_path, work, extracted_assets):
    if sha256(archive_path) not in ARCHIVE_SHA256:
        raise ValueError("Expected a verified Groundwork Railway Shuttle archive.")
    source = work / "src"
    source.mkdir(parents=True, exist_ok=True)
    with ZipFile(archive_path) as archive:
        runtime = RUNTIME + tuple(name for name in OPTIONAL_RUNTIME
                                  if RAIL_SOURCE + name in archive.NameToInfo)
        required = set(runtime) | {
            "link_freight.py", "railway_hooks.json", "test_train_drive.c",
        }
        required.update(
            Path(name).name for name in archive.namelist()
            if name.startswith(RAIL_SOURCE) and name.endswith(".h")
        )
        for name in required:
            write_member(archive, RAIL_SOURCE + name, source / name)
        for name in ROLE_FILES:
            write_member(archive, name, source / name)
        manifest = json.loads(archive.read("Rail_Patch_Data.json"))
        assets = [take_asset(archive, asset, extracted_assets, work) for asset in manifest["assets"]]

    roles, markers = railway_model_roles(source)
    if roles != [(asset["assetFile"], asset["assetPath"]) for asset in assets]:
        raise ValueError("Asset order does not match the Railway marker table.")
    write_marker_source(source / "rail_marker_tables.S", markers)
    config = json.loads((source / "railway_hooks.json").read_text())
    reader = [hook for hook in config["hooks"] if hook["symbol"] == "train_reader"]
    if len(reader) != 1:
        raise ValueError("Expected a single shared Railway asset-reader hook.")

    bundle = {
        "gameVersion": manifest["gameVersion"],
        "baseSha256": config["original_sha256"],
        "menuSelectorSha256": next(
            item["inputSha256"] for item in manifest["variants"] if item["kind"] == "menu-selector"
        ),
        "sources": [f"src/{name}" for name in (*runtime, "rail_marker_tables.S")],
        "hooks": [hook for hook in config["hooks"] if hook["symbol"] != "train_reader"],
        "symbols": {
            name: address for name, address in config["symbols"].items()
            if not name.startswith("train_reader_")
        },
        "assets": assets,
    }
    (work / "rail_modules.json").write_text(json.dumps(bundle, indent=2) + "\n")
    print(f"Verified {len(assets)} Railway assets and prepared {len(bundle['hooks'])} Railway hooks.")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--archive", type=Path, required=True)
    parser.add_argument("--work", type=Path, required=True)
    parser.add_argument("--assets", type=Path)
    args = parser.parse_args()
    prepare(args.archive, args.work, args.assets)
