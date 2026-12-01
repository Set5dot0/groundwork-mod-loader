"""Load the verified Ready-Set-Gas Semi v0.3.6 sources and model for composition."""

from hashlib import file_digest
import json
from pathlib import PurePosixPath
import runpy
import shutil
from zipfile import ZipFile

ARCHIVE_SHA256 = {
    "eca49c2e7e92d0998af09f8216754a262fc3dddd6758dc53c613cfeee5b928f3",
    "c0f63f8cb44054e2fb4f1c68ecbbf8310ea43cfe1876faa6513ac1034a53a1e3",
    "d078073766b327e5aaa90528367f01a16d2c2644f8f766d58749c1b49c7a0f8a",
}
MANIFEST = "Ready_Set_Gas_Patch.json"
SOURCE_ORDER = "Source/modules.json"
NATIVE_ASSET = "models/ready-set-gas-semi.glb"
CARD_ASSET = "ui/store-cards/ready-set-gas-semi.png"


def relative_path(name):
    path = PurePosixPath(name)
    if not path.parts or path.is_absolute() or any(part == ".." or "\\" in part or ":" in part for part in path.parts):
        raise ValueError(f"Invalid tanker archive path: {name}")
    return path


def prepare_tanker(archive_path, work, card_override=None):
    with archive_path.open("rb") as stream:
        if file_digest(stream, "sha256").hexdigest() not in ARCHIVE_SHA256:
            raise ValueError("Expected the verified Ready-Set-Gas Semi v0.3.6 archive.")
    unpacked = work / "tanker"
    unpacked.mkdir()

    with ZipFile(archive_path) as archive:
        manifest = json.loads(archive.read(MANIFEST))
        asset, = (entry for entry in manifest["assets"] if entry["assetPath"] == NATIVE_ASSET)
        card = next((entry for entry in manifest["assets"] if entry["assetPath"] == CARD_ASSET), None)
        card_name = relative_path(card["assetFile"]) if card else None
        if card_name and (len(card_name.parts) != 1 or card_name.suffix != ".png"):
            raise ValueError("Expected a named Ready-Set-Gas dealer image.")
        file_name = relative_path(asset["assetFile"])
        if len(file_name.parts) != 1 or file_name.suffix != ".glb" or asset["assetPath"] != NATIVE_ASSET:
            raise ValueError("The Ready-Set-Gas model does not have the distinct native asset identity.")
        order = json.loads(archive.read(SOURCE_ORDER))
        if not isinstance(order, list) or not order or any(not isinstance(item, str) for item in order):
            raise ValueError("Expected the ordered list of Ready-Set-Gas source modules.")
        module_paths = [relative_path(item) for item in order]
        if len(set(module_paths)) != len(module_paths) or any(path.suffix != ".json" for path in module_paths):
            raise ValueError("Invalid or duplicate Ready-Set-Gas source module descriptor.")
        for entry in archive.infolist():
            if entry.is_dir() or not (entry.filename.startswith("Source/") or entry.filename in {str(file_name), str(card_name)}):
                continue
            output = unpacked / relative_path(entry.filename)
            output.parent.mkdir(parents=True, exist_ok=True)
            with archive.open(entry) as asset_stream, output.open("xb") as target:
                shutil.copyfileobj(asset_stream, target)

    model = unpacked / file_name
    with model.open("rb") as stream:
        if file_digest(stream, "sha256").hexdigest() != asset["assetSha256"]:
            raise ValueError("Ready-Set-Gas model hash does not match its verified manifest.")
    source = unpacked / "Source"
    modules = [source / file for file in module_paths]
    for module in modules:
        descriptor = json.loads(module.read_text(encoding="utf-8"))
        for name in descriptor.get("sources", []):
            if not (module.parent / name).resolve(strict=True).is_relative_to(source.resolve()):
                raise ValueError(f"Module source resolves outside the Ready-Set-Gas archive: {name}")
    # This compiler is covered by the exact archive checksum above. Using the
    # same normalizer as standalone guarantees an identical module order.
    standalone = runpy.run_path(str(source / "build_tanker.py"))
    module = standalone["prepare_modules"](modules, model, work)
    if card_override is not None:
        image = card_override.resolve(strict=True)
    elif card_name is not None:
        image = unpacked / card_name
    else:
        raise ValueError("Ready-Set-Gas dealer image is missing.")
    with image.open("rb") as stream:
        digest = file_digest(stream, "sha256").hexdigest()
    if card_override is None and digest != card["assetSha256"]:
        raise ValueError("Ready-Set-Gas dealer image does not match the published digest.")
    contents = json.loads(module.read_text())
    contents["assets"].append({
        "assetFile": image.name, "assetPath": CARD_ASSET,
        "assetSha256": digest, "sourcePath": str(image),
    })
    module.write_text(json.dumps(contents, indent=2) + "\n")
    return module
