"""Load the verified Ready-Set-Gas Semi v0.3.19 sources and model for composition."""

from hashlib import file_digest
import json
from pathlib import PurePosixPath
import runpy
import shutil
from zipfile import ZipFile

ARCHIVE_SHA256 = {
    "f9b65955316dbb87cfd24db7b8c6c84c4d459ea5a5c0dfda0f240eafe4c1015b",
    "7f6b98982a6e3c88f7a0b67987fc66dc88cfc77f1a8949dd4817772fceddadd2",
    "0bf46ce8c5cffb05c716ac23f4642c1e8878c03b14b32c475bbf1e3c2073dd09",
    "c4668ff5887f749a60059e01dcb08a7ccede2c92204e9189ce5a693e6418478f",
    "b85ac2d1e0b1f26bc6f11050ffaf15d7b7d231ab873cf88126975b8af4901212",
    "6f61db1cf001477a70ec26a9919cadba8ec291dc8a3f54067b89c65d19b9d497",
    "98fa5501397e1a2b9f7e2db2aeff8a7cca3e87f805f4b3f828d91fc8bd4cd669",
    "716ac7ac407f0bec7f4e02f09878155965b6dcf09a3ce054fd983da6fabeb5b6",
    "c73b2e3da0f88eb8486b995c5085a402a23b03dd300a04413d825dff6d1e3050",
    "b604b2f80860095866842eea93e5f2c562837e077296ab2bbe9875b2dbec9bc9",
    "14fe1d52b846ab410c99ce29ac0813a60b63919a23ea23d826aca7f64cf50f82",
    "8cf48d837ba6a3397644df8d25967e6c6a0424c99c0896c17ab93312e50cd933",
    "2c97ce09f8f976aadb1b073762b0f8f6a21e8619c47a97977ee5358e7c2f725e",
    "eca49c2e7e92d0998af09f8216754a262fc3dddd6758dc53c613cfeee5b928f3",
    "c0f63f8cb44054e2fb4f1c68ecbbf8310ea43cfe1876faa6513ac1034a53a1e3",
    "d078073766b327e5aaa90528367f01a16d2c2644f8f766d58749c1b49c7a0f8a",
}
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
        if file_digest(stream, "sha256").hexdigest() not in ARCHIVE_SHA256:
            raise ValueError("Expected the verified Ready-Set-Gas Semi v0.3.19 archive.")
    unpacked = work / "tanker"
    unpacked.mkdir()

    with ZipFile(archive_path) as archive:
        manifest = json.loads(archive.read(MANIFEST))
        asset, = (entry for entry in manifest["assets"] if entry["assetPath"] == NATIVE_ASSET)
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
