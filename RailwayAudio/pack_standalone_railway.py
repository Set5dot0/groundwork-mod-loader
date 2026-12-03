"""Update the v0.2.23 archive from verified Railway 0.1.4.9 composition profiles."""

import argparse
import hashlib
import json
import mmap
from pathlib import Path
import shutil
import subprocess
from tempfile import TemporaryDirectory
from zipfile import ZipFile

from build_railway_audio_profiles import ORIGINAL_HASHES, PE
from verify_profile_deltas import verify


GAME_VERSION = "0.1.4.9"
MOD_VERSION = "0.2.24"
BASE_ARCHIVE_SHA256 = "594bf16a882208327b7891472305a4c623263c8432f94d1fb41c09f8edfb5b5e"
DIAGNOSTICS = {
    "detectionsRva": "train_detections",
    "framesRva": "train_frames",
    "genericRva": "train_generic_detections",
    "childFramesRva": "train_child_frames",
    "streamRva": "train_stream_detections",
    "simpleFramesRva": "train_simple_frames",
    "batchRva": "train_batch_skips",
    "collisionsRva": "train_collision_hits",
    "assetRedirectsRva": "train_asset_redirects",
    "trackRedirectsRva": "train_track_redirects",
    "modelReadsRva": "train_reader_polls",
    "boardingRequestsRva": "train_boarding_requests",
    "boardingsRva": "train_boarding_count",
    "nativeInputFramesRva": "train_native_input_frames",
    "cameraFramesRva": "train_camera_frames",
    "soundTelemetryRva": "train_sound_telemetry",
}


def digest(path):
    with path.open("rb") as source:
        return hashlib.file_digest(source, "sha256").hexdigest()


def write_json(path, value):
    path.write_text(json.dumps(value, indent=2) + "\n", encoding="utf-8")


def update_text(archive, directory, name, *replacements):
    content = archive.read(name)
    for before, after in replacements:
        original = before.encode("utf-8")
        if original not in content:
            raise ValueError(f"Expected original text is missing from {name}: {before!r}.")
        content = content.replace(original, after.encode("utf-8"))
    (directory / name).write_bytes(content)


def diagnostics(executable, symbols):
    with executable.open("rb") as source:
        pe = PE(source.read(1024))
    names = json.loads(symbols.read_bytes())
    counters = {field: names[name] - pe.base for field, name in DIAGNOSTICS.items() if name in names}
    if "soundTelemetryRva" not in counters or any(not 0 < rva <= 0x7fff0000 for rva in counters.values()):
        raise ValueError(f"Invalid Railway telemetry symbols in {symbols}.")
    return counters


def stock_with_selector(stock, selector, menu, menu_payload, railway):
    """Compose the two deltas so a fresh standalone install opens the map selector."""
    offset = menu["payload_offset"]
    if railway["insertOffset"] != offset + len(menu_payload):
        raise ValueError("Railway must follow the selector payload.")
    if hashlib.sha256(menu_payload).hexdigest() != menu["payload_sha256"]:
        raise ValueError("The menu-selector payload digest differs from the manifest.")
    menu_changes = [dict(offset=item["offset"], before=item["original"], after=item["patched"])
                    for item in menu["patches"]]
    spans = sorted((item["offset"], item["offset"] + len(bytes.fromhex(item["before"])))
                   for item in menu_changes + railway["changes"])
    merged = []
    for start, end in spans:
        if not 0 <= start < end <= offset:
            raise ValueError("A recipe edits the selector payload or certificate.")
        if merged and start <= merged[-1][1]:
            merged[-1] = merged[-1][0], max(end, merged[-1][1])
        else:
            merged.append((start, end))
    changes = []
    with stock.open("rb") as stock_stream, selector.open("rb") as selector_stream, \
            mmap.mmap(stock_stream.fileno(), 0, access=mmap.ACCESS_READ) as original, \
            mmap.mmap(selector_stream.fileno(), 0, access=mmap.ACCESS_READ) as menu_image:
        for start, end in merged:
            before = original[start:end]
            after = bytearray(menu_image[start:end])
            for edit in railway["changes"]:
                if start <= edit["offset"] < end:
                    local = edit["offset"] - start
                    replacement = bytes.fromhex(edit["after"])
                    after[local:local + len(replacement)] = replacement
            if before != after:
                changes.append(dict(offset=start, before=before.hex(), after=after.hex()))
    return {
        **railway,
        "kind": "original",
        "inputSha256": menu["original_sha256"],
        "inputSize": menu["file_size"],
        "insertOffset": offset,
        "changes": changes,
        "append": menu_payload.hex() + railway["append"],
        "modelParts": [{**part, "offsetInPayload": part["offsetInPayload"] + len(menu_payload)}
                       for part in railway["modelParts"]],
    }


def prepare(archive, directory, profile, stock, selector, menu, menu_payload, symbols):
    old_path = "Rail_Patch_Data.json"
    old_manifest = json.loads(archive.read(old_path))
    manifest = json.loads(profile.read_bytes())
    if manifest["gameVersion"] != GAME_VERSION or old_manifest["gameVersion"] != "0.1.4.8":
        raise ValueError("Expected the published 0.1.4.8 archive and rebuilt 0.1.4.9 profile.")
    if manifest["assets"] != old_manifest["assets"]:
        raise ValueError("The rebuilt manifest references different Railway models.")
    (directory / "Rail_Patch_Data_0.1.4.8.json").write_bytes(archive.read(old_path))
    for key in ("mapTitle", "mapFile", "mapSha256", "companionMap"):
        manifest[key] = old_manifest[key]
    source = [v for v in manifest["variants"] if v["kind"] == "menu-selector"]
    if len(source) != 1 or source[0]["inputSha256"] != menu["patched_sha256"]:
        raise ValueError("Railway requires the rebuilt 0.1.4.9 selector variant.")
    patched = source[0]
    patched["diagnostics"] = diagnostics(selector, symbols / "rail.json")
    manifest["variants"] = [stock_with_selector(stock, selector, menu, menu_payload, patched), patched]
    # Verify both install paths against the exact inputs before moving packed code into ZIP members.
    temporary_profile = directory / "verify-profile.json"
    write_json(temporary_profile, manifest)
    for executable in (stock, selector):
        verify(temporary_profile, executable, [archive], None)
    temporary_profile.unlink()
    for variant in manifest["variants"]:
        kind = variant["kind"]
        tail_name = f"Rail_Patch_Tail_{GAME_VERSION}_{kind}.bin"
        tail = bytes.fromhex(variant.pop("append"))
        (directory / tail_name).write_bytes(tail)
        variant["appendFile"] = tail_name
        variant["appendSha256"] = hashlib.sha256(tail).hexdigest()
    write_json(directory / old_path, manifest)
    sound = json.loads(archive.read("RailwaySound.json"))
    sound_profile = {
        "exe_sha256": patched["outputSha256"],
        "telemetry_rva": patched["diagnostics"]["soundTelemetryRva"],
    }
    sound.update(sound_profile, profiles=[sound_profile])
    write_json(directory / f"RailwaySound_{GAME_VERSION}.json", sound)
    update_text(archive, directory, "Get-RailwayPatchSpecs.ps1",
                ("'Rail_Patch_Data.json', ", "'Rail_Patch_Data.json', 'Rail_Patch_Data_0.1.4.8.json', "))
    update_text(archive, directory, "RailwayPayload.ps1",
                (r"(?:0\.1\.4\.7_)?", r"(?:0\.1\.4\.[79]_)?"))
    update_text(archive, directory, "Install_Main_Railway_Map.ps1",
                ("@('0.1.4.7', '0.1.4.8')", "@('0.1.4.7', '0.1.4.8', '0.1.4.9')"),
                ("$_.gameVersion -eq '0.1.4.8'", "$_.gameVersion -in @('0.1.4.8', '0.1.4.9')"))
    update_text(archive, directory, "Railway_Sound.ps1",
                ("[ValidateSet('0.1.4.7', '0.1.4.8')][string]$GameVersion = '0.1.4.8'",
                 "[ValidateSet('0.1.4.7', '0.1.4.8', '0.1.4.9')][string]$GameVersion = '0.1.4.9'"),
                ("if ($GameVersion -eq '0.1.4.7') { 'RailwaySound_0.1.4.7.json' } else { 'RailwaySound.json' }",
                 "if ($GameVersion -eq '0.1.4.8') { 'RailwaySound.json' } else { \"RailwaySound_$GameVersion.json\" }"))
    update_text(archive, directory, "Railway_Shuttle.ps1", ("v0.2.23", f"v{MOD_VERSION}"))
    update_text(archive, directory, "START_HERE.txt",
                ("v0.2.23", f"v{MOD_VERSION}"),
                ("Groundwork Simulator 0.1.4.8 for Windows x64", "Groundwork Simulator 0.1.4.9 for Windows x64"),
                ("Sound defaults to Windows game build 0.1.4.8. For 0.1.4.7, run",
                 "Sound defaults to Windows game build 0.1.4.9. For older versions, pass the game\r\nbuild, for example"),
                ("Version 0.2.23 changes the No. 17 freight train on game build 0.1.4.8.",
                 f"Version {MOD_VERSION} adds support for game build {GAME_VERSION}."),
                ("On game 0.1.4.8 the installer accepts stock and Menu Map Selector v0.3.4.",
                 "On game 0.1.4.9 the installer accepts stock and the 0.1.4.9 Menu Map Selector.\r\n"
                 "On game 0.1.4.8 the installer accepts stock and Menu Map Selector v0.3.4."))
    update_text(archive, directory, "README.md", ("v0.2.23", f"v{MOD_VERSION}"),
                ("### Standalone installation", "This private test build adds Windows x64 support for Groundwork Simulator 0.1.4.9.\n\n### Standalone installation"))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--archive", type=Path, required=True)
    parser.add_argument("--profile", type=Path, required=True)
    parser.add_argument("--stock", type=Path, required=True)
    parser.add_argument("--selector", type=Path, required=True)
    parser.add_argument("--menu-manifest", type=Path, required=True)
    parser.add_argument("--symbols", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    args = parser.parse_args()
    output = args.output.resolve()
    if output.exists():
        raise FileExistsError(output)
    if digest(args.archive) != BASE_ARCHIVE_SHA256:
        raise ValueError("Expected the v0.2.23 Railway archive from launcher v0.2.74.")
    menu = json.loads(args.menu_manifest.read_bytes())
    if menu["game_build"] != GAME_VERSION or menu["original_sha256"] != ORIGINAL_HASHES[GAME_VERSION]:
        raise ValueError("Expected the rebuilt Groundwork Simulator 0.1.4.9 menu manifest.")
    menu_payload = args.menu_manifest.with_name(menu["payload_file"]).read_bytes()
    with TemporaryDirectory(prefix="groundwork-railway-package-", dir=output.parent) as scratch:
        directory = Path(scratch)
        with ZipFile(args.archive) as archive:
            prepare(archive, directory, args.profile, args.stock, args.selector, menu, menu_payload, args.symbols)
        names = sorted(path.name for path in directory.iterdir())
        pending = directory / output.name
        shutil.copyfile(args.archive, pending)
        subprocess.run(["zip", "-q", "-X", str(pending), *names], cwd=directory, check=True)
        with ZipFile(pending) as archive:
            if len(set(archive.namelist())) != len(archive.namelist()):
                raise ValueError("Duplicate archive member.")
            for name in names:
                if archive.read(name) != (directory / name).read_bytes():
                    raise ValueError(f"Failed to update {name}.")
        pending.replace(output)
    print(f"{digest(output)}  {output}")


if __name__ == "__main__":
    main()
