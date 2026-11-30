"""Verify packed profile deltas using exact files from the mod archives."""

import argparse
from contextlib import ExitStack
import hashlib
import json
import mmap
from pathlib import Path
from zipfile import ZipFile


def verify(manifest_path, executable, archives, fixture):
    manifest = json.loads(manifest_path.read_text())
    assets = manifest["assets"]
    digest = hashlib.sha256()
    expanded_size = 0
    present = {name: archive for archive in archives for name in archive.namelist()}
    with executable.open("rb") as stream, mmap.mmap(stream.fileno(), 0, access=mmap.ACCESS_READ) as base:
        base_hash = hashlib.sha256(base).hexdigest()
        variant, = (item for item in manifest["variants"] if item["inputSha256"] == base_hash)
        packed = bytes.fromhex(variant["append"])
        assert len(base) == variant["inputSize"]
        cursor = 0
        for edit in variant["changes"]:
            offset = edit["offset"]
            before, after = bytes.fromhex(edit["before"]), bytes.fromhex(edit["after"])
            assert cursor <= offset and len(before) == len(after)
            assert base[offset:offset + len(before)] == before
            digest.update(base[cursor:offset])
            digest.update(after)
            cursor = offset + len(after)
        start = variant["insertOffset"]
        assert cursor <= start
        digest.update(base[cursor:start])
        packed_cursor = 0
        for part in variant["modelParts"]:
            size = part["offsetInPayload"] - expanded_size
            assert 0 <= size <= len(packed) - packed_cursor
            digest.update(packed[packed_cursor:packed_cursor + size])
            packed_cursor += size
            expanded_size += size
            entry = assets[part["assetIndex"]]
            asset_hash = hashlib.sha256()
            with present[entry["assetFile"]].open(entry["assetFile"]) as source:
                for block in iter(lambda: source.read(1024*1024), b""):
                    digest.update(block)
                    asset_hash.update(block)
                    expanded_size += len(block)
            assert asset_hash.hexdigest() == entry["assetSha256"]
        digest.update(packed[packed_cursor:])
        expanded_size += len(packed) - packed_cursor
        digest.update(base[start:])
        assert expanded_size + len(base) == variant["outputSize"]
    recorded = variant["outputSha256"]
    assert digest.hexdigest() == recorded
    if fixture:
        with fixture.open("rb") as expected:
            assert hashlib.file_digest(expected, "sha256").hexdigest() == recorded
    print(f"{manifest_path.name}  {len(assets)} verified assets, {recorded}")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--game-exe", "--selector-exe", required=True, type=Path)
    parser.add_argument("--archive", action="append", required=True, type=Path)
    parser.add_argument("--fixture", type=Path, help="Also match a prebuilt fixture, for one profile.")
    parser.add_argument("manifests", nargs="+", type=Path)
    args = parser.parse_args()
    if args.fixture and len(args.manifests) != 1:
        parser.error("--fixture compares a single profile")
    with ExitStack() as cleanup:
        archives = [cleanup.enter_context(ZipFile(archive)) for archive in args.archive]
        for manifest in args.manifests:
            verify(manifest, args.game_exe, archives, args.fixture)


if __name__ == "__main__":
    main()
