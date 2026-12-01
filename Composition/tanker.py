"""Load the verified Ready-Set-Gas Semi v0.3.0 sources and model for composition."""

from hashlib import file_digest
import json
from pathlib import PurePosixPath
import runpy
import shutil
from zipfile import ZipFile

ARCHIVE_SHA256 = "80b495273923e6de1794c387ae38e8973aad3cfdc94604c9b4060505baa771b1"
MANIFEST = "Ready_Set_Gas_Patch.json"
SOURCE_ORDER = "Source/modules.json"
NATIVE_ASSET = "models/ready-set-gas-semi.glb"


def relative_path(name):
    path = PurePosixPath(name)
    if not path.parts or path.is_absolute() or any(part == ".." or "\\" in part or ":" in part for part in path.parts):
        raise ValueError(f"Invalid tanker archive path: {name}")
    return path


def prepare_tanker(archive_path, work):
    with archive_path.open("rb") as stream:
        if file_digest(stream, "sha256").hexdigest() != ARCHIVE_SHA256:
            raise ValueError("Expected the verified Ready-Set-Gas Semi v0.3.0 archive.")
    unpacked = work / "tanker"
    unpacked.mkdir()

    with ZipFile(archive_path) as archive:
        manifest = json.loads(archive.read(MANIFEST))
        asset, = manifest["assets"]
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
            if entry.is_dir() or not (entry.filename.startswith("Source/") or entry.filename == str(file_name)):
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
    return standalone["prepare_modules"](modules, model, work)
