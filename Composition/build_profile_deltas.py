"""Build published patch deltas without writing a new game executable."""

import argparse
import hashlib
from itertools import combinations
import json
import mmap
from pathlib import Path
import shutil
import struct
from tempfile import TemporaryDirectory

from build_combination import (
    IMAGE_BASE, SECTION_LAYOUT, amalgamate_modules, compile_payload,
)
from pe_tools import PE, align, assert_no_relocations, sha256

ORIGINAL_SHA256 = "fcfa2160087e56490b6d25553e582ececd445643162ff97a459db5e82e75d8de"
SELECTOR_SHA256 = "14ce3d3c09f6dd950fc586790c458f5ad70b9878a96ef2e945d5d54ec5c75a9d"
from rail.prepare_rail import prepare
from tanker import prepare_tanker
from share_trailers import compose_distinct_trailers

SOURCE = Path(__file__).resolve().parent
BASE_PROFILE_NAMES = (
    "rail-slots", "rail-coupe", "slots-coupe", "rail-slots-coupe",
    "rail-tanker", "slots-tanker", "coupe-tanker", "rail-slots-tanker",
    "rail-coupe-tanker", "slots-coupe-tanker", "rail-slots-coupe-tanker",
)
OTHER_NATIVE_MODS = ("rail", "slots", "coupe", "tanker")
QUARRY_TRAILER_PROFILES = ("hopper", "factory-dump", "hopper-dump")
MIXED_QUARRY_PROFILES = tuple(
    "-".join((*mods, suffix))
    for count in range(1, len(OTHER_NATIVE_MODS) + 1)
    for mods in combinations(OTHER_NATIVE_MODS, count)
    for suffix in ("hopper", "dump", "hopper-dump")
)
PROFILE_NAMES = ("rail", "slots", "coupe", "tanker", "dump", *QUARRY_TRAILER_PROFILES,
                 *BASE_PROFILE_NAMES, *MIXED_QUARRY_PROFILES)
BASE_WORD_SUMS = {}


def stream_image(base, edits, start, payload):
    cursor = 0
    for offset, replacement in sorted(edits.items()):
        yield base[cursor:offset]
        yield replacement
        cursor = offset + len(replacement)
    yield base[cursor:start]
    yield payload
    yield base[start:]


def image_checksum(base_hash, base, edits, start, payload):
    # Payloads start and end on a PE file-alignment boundary. The original
    # bytes retain their alternating low/high word positions around it.
    assert (start | len(base) | len(payload)) & 1 == 0
    if base_hash not in BASE_WORD_SUMS:
        BASE_WORD_SUMS[base_hash] = sum(base.cast("H"))
    total = BASE_WORD_SUMS[base_hash] + sum(memoryview(payload).cast("H"))
    for offset, replacement in edits.items():
        previous = base[offset:offset + len(replacement)]
        low = offset & 1
        high = 1 - low
        total += sum(replacement[low::2]) - sum(previous[low::2])
        total += (sum(replacement[high::2]) - sum(previous[high::2])) << 8
    while total >> 16:
        total = (total & 0xffff) + (total >> 16)
    return total + len(base) + len(payload)


def write_manifest(path, manifest):
    pending = path.with_suffix(path.suffix + ".building")
    pending.write_text(json.dumps(manifest, separators=(",", ":")) + "\n")
    pending.replace(path)


def generate_payload(pe, start, sections):
    payload = bytearray()
    section_table = bytearray()
    sizes = []
    address = pe.base + pe.image_size
    body_address = None
    body_offset = None
    for name, attributes in SECTION_LAYOUT:
        contents = sections.pop(name)
        size = align(len(contents), pe.raw_align)
        if name == ".cptbody":
            body_address, body_offset = address, len(payload)
        section_table.extend(pe.section(
            name, len(contents), address, size, start + len(payload), attributes,
        ))
        payload.extend(contents)
        payload.extend(bytes(size - len(contents)))
        sizes.append(size)
        address = align(address + len(contents), pe.section_align)
    return payload, section_table, sizes, address, body_address, body_offset


def remove_bundled_assets(payload, body_address, body_offset, symbols, assets):
    stored = bytearray()
    models = []
    cursor = 0
    table = symbols["quarry_asset_table"]
    assert symbols["quarry_asset_table_end"] - table == len(assets)*32
    for index, asset in enumerate(assets):
        address = table + index*32
        record = body_offset + address - body_address
        name_rel, name_len, data_rel, data_len = struct.unpack_from("<qQqQ", payload, record)
        name = record + name_rel
        assert payload[name:name + name_len].decode("ascii") == asset["assetPath"]
        offset = record + data_rel
        assert offset == body_offset + symbols[f"combined_asset_{index}"] - body_address
        assert cursor <= offset <= len(payload) - data_len
        assert sha256(memoryview(payload)[offset:offset+data_len]) == asset["assetSha256"]
        stored.extend(payload[cursor:offset])
        cursor = offset + data_len
        models.append({"assetIndex": index, "offsetInPayload": offset})
    stored.extend(payload[cursor:])
    return stored.hex(), models


def build_delta(base_path, module_paths, staging, output, input_kind="menu-selector", symbols_path=None):
    base_hash, base_sections = {
        "original": (ORIGINAL_SHA256, 6),
        "menu-selector": (SELECTOR_SHA256, 8),
    }[input_kind]
    hooks, sources, symbols, assets = amalgamate_modules(module_paths)
    with base_path.open("rb") as stream, mmap.mmap(stream.fileno(), 0, access=mmap.ACCESS_READ) as mapped:
        if sha256(mapped) != base_hash:
            raise ValueError(f"Expected the exact Windows 0.1.4.9 {input_kind} executable.")
        base = memoryview(mapped)
        pe = PE(base)
        assert (pe.n_sections, pe.base, pe.section_align, pe.raw_align) == (base_sections, IMAGE_BASE, 4096, 512)
        with TemporaryDirectory(prefix="groundwork-profile-", dir=staging) as directory:
            names, sections = compile_payload(pe.base + pe.image_size, sources, symbols, assets, Path(directory))

        cert_directory = pe.optional + 112 + 4*8
        insert_at, cert_length = struct.unpack_from("<II", base, cert_directory)
        assert insert_at + cert_length == len(base)
        assert insert_at == max(raw + size for _, _, size, raw in pe.sections.values())
        payload, table, sizes, address, body_address, body_offset = generate_payload(pe, insert_at, sections)
        edits = {}

        def edit(offset, data):
            assert 0 <= offset <= insert_at - len(data)
            assert all(offset + len(data) <= at or offset >= at + len(value) for at, value in edits.items())
            edits[offset] = data

        for hook in hooks:
            address_at = hook["address"]
            at = pe.offset(address_at)
            before = bytes.fromhex(hook["original"])
            assert len(before) >= 5 and base[at:at + len(before)] == before, hook["symbol"]
            method = hook.get("transfer", "jump")
            if method == "call":
                assert before[0] == 0xe8 and len(before) == 5
                opcode = b"\xe8"
            elif method in ("jump", "jmp"):
                opcode = b"\xe9"
            else:
                raise ValueError(f"Unknown hook transfer {method}.")
            branch = opcode + struct.pack("<i", names[hook["symbol"]] - address_at - 5)
            edit(at, branch.ljust(len(before), b"\x90"))

        for module_path in module_paths:
            module = json.loads(module_path.read_text())
            for change in module.get("edits", ()):
                at = pe.offset(change["address"])
                before, after = (bytes.fromhex(change[field]) for field in ("before", "after"))
                if len(before) != len(after) or base[at:at + len(before)] != before:
                    raise ValueError(f"Unexpected original bytes at {change['address']:#x}.")
                edit(at, after)
            for reference in module.get("references", ()):
                address_at = reference["address"]
                at = pe.offset(address_at)
                before = struct.pack("<i", reference["originalTarget"] - address_at - 4)
                if base[at:at + len(before)] != before:
                    raise ValueError(f"Unexpected original RIP-relative reference at {address_at:#x}.")
                edit(at, struct.pack("<i", names[reference["symbol"]] - address_at - 4))

        table_end = pe.table + pe.n_sections * 40
        assert table_end + len(table) <= pe.header_size
        assert not any(base[table_end:table_end + len(table)])
        edit(table_end, table)
        edit(pe.header + 6, struct.pack("<H", pe.n_sections + len(SECTION_LAYOUT)))
        for relative, increment in ((4, sizes[0]), (8, sum(sizes[1:]))):
            field = pe.optional + relative
            old, = struct.unpack_from("<I", base, field)
            edit(field, struct.pack("<I", old + increment))
        edit(pe.optional + 56, struct.pack("<I", address - pe.base))
        edit(cert_directory, struct.pack("<I", insert_at + len(payload)))
        checksum = pe.optional + 64
        edit(checksum, b"\0"*4)
        assert_no_relocations(pe, [(offset, len(data)) for offset, data in edits.items()])
        edits[checksum] = struct.pack("<I", image_checksum(base_hash, base, edits, insert_at, payload))

        target_hash = hashlib.sha256()
        for chunk in stream_image(base, edits, insert_at, payload):
            target_hash.update(chunk)
        del chunk, pe
        append, parts = remove_bundled_assets(payload, body_address, body_offset, names, assets)
        changes = [
            {"offset": offset, "before": base[offset:offset + len(value)].hex(), "after": value.hex()}
            for offset, value in sorted(edits.items())
            if base[offset:offset + len(value)] != value
        ]
        target_size = len(base) + len(payload)
        base_size = len(base)
        base.release()

    manifest = {
        "gameVersion": "0.1.4.9",
        "assets": [{key: asset[key] for key in ("assetFile", "assetPath", "assetSha256")} for asset in assets],
        "variants": [{
            "kind": input_kind, "inputSha256": base_hash, "inputSize": base_size,
            "outputSha256": target_hash.hexdigest(), "outputSize": target_size, "insertOffset": insert_at,
            "changes": changes, "append": append, "modelParts": parts,
        }],
    }
    write_manifest(output, manifest)
    if symbols_path:
        symbols_path.write_text(json.dumps(names, indent=2) + "\n")
    print(f"{output.name}  {len(hooks)} hooks, {len(assets)} assets, {output.stat().st_size} bytes")
    print(f"Reconstructed game.exe  {target_size} bytes, SHA-256 {target_hash.hexdigest()}", flush=True)


def module_order(path):
    return [path / name for name in json.loads((path / "module_order.json").read_text())]


def shared_hitch_modules(coupe, slots, temporary):
    coupe_path = coupe / "Source/visuals.json"
    paydirt_path = slots / "Source/Cabinet/paydirt_hitch.json"
    coupe_visuals, paydirt_hitch = (json.loads(path.read_text()) for path in (coupe_path, paydirt_path))
    coupe_entry, = (hook for hook in coupe_visuals["hooks"] if hook["symbol"] == "coupe_hitch_visuals")
    paydirt_entry, = (hook for hook in paydirt_hitch["hooks"] if hook["symbol"] == "paydirt_hitch_visual")
    if (coupe_entry["address"], coupe_entry["original"]) != (paydirt_entry["address"], paydirt_entry["original"]):
        raise ValueError("The coupe and Paydirt hitch render sites differ.")
    paydirt_hitch["hooks"].remove(paydirt_entry)
    del coupe_visuals["symbols"]["coupe_hitch_visuals_stock"]
    for path, module in ((coupe_path, coupe_visuals), (paydirt_path, paydirt_hitch)):
        module["sources"] = [str(path.parent / source) for source in module["sources"]]
    coupe_visuals["sources"].append(str(SOURCE / "vehicles/coupe_paydirt_hitch.S"))
    combined = []
    for name, module in (("shared-coupe-visuals", coupe_visuals), ("shared-paydirt-hitch", paydirt_hitch)):
        path = temporary / (name + ".json")
        path.write_text(json.dumps(module))
        combined.append(path)
    return combined


def shared_entry_prompt(coupe, slots, work):
    module = json.loads((coupe / "Source/entry_prompt.json").read_text())
    cabinet = json.loads((slots / "Source/Cabinet/entry_prompt.json").read_text())
    for field in ("address", "original"):
        if [h[field] for h in module["hooks"]] != [h[field] for h in cabinet["hooks"]]:
            raise ValueError("The coupe and Paydirt entry prompts use different HUD sites.")
    source, = module["sources"]
    wrapper = work / "shared_entry_prompt.S"
    wrapper.write_text(".set ENTRY_PROMPT_PAYDIRT, 1\n.include "
                       + json.dumps(str((coupe / "Source" / source).resolve())) + "\n")
    module["sources"] = [str(wrapper.resolve())]
    descriptor = work / "shared_entry_prompt.json"
    descriptor.write_text(json.dumps(module))
    return descriptor


def product_assets(slots, coupe):
    combined = []
    products = (
        (coupe, "Campaign_Patch_Data.json", {
            "Orange_Road_Coupe_PU44.glb": "models/map/quarry/orange-road-coupe-pu44.glb",
        }),
        (slots, "Paydirt_Patch_Data.json", {
            "Paydirt_Cabinet_Groundwork.glb": "models/map/quarry/paydirt-cabinet.glb",
        }),
    )
    for directory, manifest_name, asset_paths in products:
        if directory is None:
            continue
        manifest = json.loads((directory / manifest_name).read_text())
        for item in manifest["assets"]:
            name = item["assetFile"]
            if asset_paths.pop(name, None) != item["assetPath"]:
                raise ValueError(f"Unexpected asset {name!r} in {manifest_name}.")
            combined.append((directory / name, item["assetPath"], item["assetSha256"]))
        if asset_paths:
            raise ValueError(f"Missing native assets in {manifest_name}.")
    return {
        "assets": [
            {"assetFile": path.name, "assetPath": key, "assetSha256": expected, "sourcePath": str(path)}
            for path, key, expected in combined
        ]
    }


def prepare_transport_preview(selection, work):
    folder = SOURCE / "Transport"
    descriptor = json.loads((folder / "transport_preview.json").read_text())
    config = work / "transport_profile.c"
    flags = "".join(f"#define TRANSPORT_{mod.upper()} {int(mod in selection)}\n"
                    for mod in ("slots", "coupe", "tanker", "dump"))
    config.write_text(flags + f"#include {json.dumps(str(folder / 'transport_preview.c'))}\n")
    descriptor["sources"] = [str(folder / "transport_preview.S"), str(config)]
    manifest = work / "transport_preview.json"
    manifest.write_text(json.dumps(descriptor))
    return manifest


def prepare_dealer_thumbnails(selection, work):
    folder = SOURCE / "DealerThumbnails"
    descriptor = json.loads((folder / "dealer_thumbnails.json").read_text())
    config = work / "dealer_thumbnail_profile.c"
    flags = "".join(f"#define DEALER_{mod.upper()} {int(mod in selection)}\n"
                    for mod in ("slots", "coupe", "tanker", "dump"))
    config.write_text(flags + f"#include {json.dumps(str(folder / 'dealer_thumbnails.c'))}\n")
    titles = work / "dealer_title_profile.S"
    titles.write_text(flags + f"#include {json.dumps(str(folder / 'dealer_titles.S'))}\n")
    descriptor["sources"] = [str(folder / "dealer_thumbnails.S"), str(config), str(titles)]
    manifest = work / "dealer_thumbnails.json"
    manifest.write_text(json.dumps(descriptor))
    return manifest


def prepare_dealer_resale(selection, work):
    folder = SOURCE / "DealerResale"
    descriptor = json.loads((folder / "dealer_resale.json").read_text())
    profile = work / "dealer_resale_profile.S"
    flags = "".join(f"#define RESALE_{mod.upper()} {int(mod in selection)}\n"
                    for mod in ("slots", "coupe"))
    profile.write_text(flags + f"#include {json.dumps(str(folder / 'dealer_resale.S'))}\n")
    descriptor["sources"] = [str(profile)]
    manifest = work / "dealer_resale.json"
    manifest.write_text(json.dumps(descriptor))
    return manifest


def profile_modules(name, slots, coupe, rail, tanker, temporary, dump_modules=()):
    if name in QUARRY_TRAILER_PROFILES:
        from hopper import combined_trailer_modules, dump_factory_modules, hopper_modules
        builders = {"hopper": hopper_modules, "factory-dump": dump_factory_modules, "hopper-dump": combined_trailer_modules}
        return builders[name](temporary)
    selection = name.split("-")
    use_rail, use_slots, use_coupe, use_tanker = (
        entry in selection for entry in ("rail", "slots", "coupe", "tanker")
    )
    use_dump = "dump" in selection
    use_hopper = "hopper" in selection
    use_quarry = use_hopper or use_dump
    for selected, input_path in (
        (use_rail, rail), (use_slots, slots), (use_coupe, coupe), (use_tanker, tanker),
    ):
        if selected and not input_path:
            raise ValueError(f"Inputs are missing for profile {name}.")
    if name == "rail":
        return [SOURCE/"reader.json", rail]
    modules = [rail] if use_rail else []
    if (use_tanker or use_quarry) and not (use_slots or use_coupe):
        modules.insert(0, SOURCE/"reader.json")
    if use_slots and use_coupe:
        modules.insert(0, SOURCE/"reader.json")
        economy = SOURCE/"economy" if use_rail else slots/"Source/Economy"
        modules += [
            SOURCE/"dealer/dealer.json", SOURCE/"dealer/dealer_pending_vehicle.json",
            SOURCE/"vehicles/vehicles.json",
            *shared_hitch_modules(coupe, slots, temporary),
            coupe/"Source/calipers.json",
            coupe/"Source/driver_seat.json", coupe/"Source/road_powertrain.json",
            coupe/"Source/lights.json", coupe/"Source/exhaust.json", coupe/"Source/fuel_prompt.json",
            slots/"Source/Cabinet/exit.json", slots/"Source/Cabinet/cabinet_collision.json",
            slots/"Source/Cabinet/interaction_bounds.json", shared_entry_prompt(coupe, slots, temporary),
            slots/"Source/Bridge/bridge.json",
            economy/"paydirt_economy.json",
        ]
    elif use_slots:
        cabinet = slots/"Source/Cabinet"
        modules += [
            *module_order(cabinet), cabinet/"seat.json", slots/"Source/Bridge/bridge.json",
            slots/"Source/Economy/paydirt_economy.json",
        ]
    elif use_coupe:
        modules += module_order(coupe/"Source")
    assets = temporary/"products.json"
    assets.write_text(json.dumps(product_assets(slots if use_slots else None, coupe if use_coupe else None)))
    modules.append(assets)
    if use_quarry:
        from hopper import trailer_modules
        if name == "dump" and dump_modules:
            modules.extend(dump_modules)
            modules.append(SOURCE / "SharedTrailers/collision/player_collision.json")
        else:
            quarry = trailer_modules(temporary, use_hopper, use_dump, selection, include_reader=False)
            if use_tanker:
                modules.extend(compose_distinct_trailers(tanker, quarry, temporary))
            else:
                modules.extend(quarry)
    elif use_tanker:
        modules.append(tanker)
    if use_coupe or use_slots:
        modules.append(prepare_dealer_resale(selection, temporary))
    if not use_quarry or (name == "dump" and dump_modules):
        modules.append(prepare_dealer_thumbnails(selection, temporary))
        modules.append(prepare_transport_preview(selection, temporary))
    return modules


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--selector-exe", type=Path)
    parser.add_argument("--stock-exe", type=Path, help="Build non-Railway variants without the selector.")
    parser.add_argument("--symbols", type=Path, help="Directory for linked symbol reports.")
    parser.add_argument("--railway-zip", type=Path)
    parser.add_argument("--railway-assets", type=Path)
    parser.add_argument("--railway-manifest", type=Path, help="Reuse a previously prepared Railway module manifest.")
    parser.add_argument("--slots", type=Path)
    parser.add_argument("--coupe", type=Path)
    parser.add_argument("--tanker-zip", type=Path, help="Ready-Set-Gas Semi v0.3.19 archive.")
    parser.add_argument("--dump-module", type=Path, action="append", help="Quarry Side Dump module JSON, with sources and model relative to the JSON.")
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--asset-output", type=Path, help="Copy the referenced assets into a directory per profile for packaging.")
    parser.add_argument("--staging", type=Path)
    parser.add_argument("--profile", action="append", choices=PROFILE_NAMES, required=True)
    args = parser.parse_args()
    if not args.selector_exe and (not args.stock_exe or any("rail" in name.split("-") for name in args.profile)):
        parser.error("--selector-exe is required for Railway profiles")
    output = args.output.resolve()
    output.mkdir(parents=True, exist_ok=True)
    if args.symbols:
        args.symbols.mkdir(parents=True, exist_ok=True)
    def report(name):
        return args.symbols/f"{name}.json" if args.symbols else None
    slots = args.slots.resolve() if args.slots else None
    coupe = args.coupe.resolve() if args.coupe else None
    dump_modules = [path.resolve(strict=True) for path in args.dump_module or ()]
    with TemporaryDirectory(prefix="groundwork-deltas-", dir=args.staging) as path:
        work = Path(path)
        rail = args.railway_manifest.resolve() if args.railway_manifest else None
        if args.railway_zip and rail is None:
            prepare(args.railway_zip.resolve(), work/"rail", args.railway_assets)
            rail = work/"rail/rail_modules.json"
        tanker = prepare_tanker(args.tanker_zip.resolve(), work) if args.tanker_zip else None
        for profile in args.profile:
            modules = profile_modules(profile, slots, coupe, rail, tanker, work, dump_modules)
            if args.asset_output:
                directory = args.asset_output / profile
                directory.mkdir(parents=True, exist_ok=True)
                for asset in amalgamate_modules(modules)[3]:
                    filename = asset["assetFile"]
                    if Path(filename).name != filename or filename in {"", ".", ".."}:
                        raise ValueError(f"Invalid asset filename {filename!r}")
                    shutil.copyfile(asset["sourcePath"], directory / filename)
            selected_output = output/f"{profile}.json"
            if args.selector_exe:
                build_delta(
                    args.selector_exe, modules, args.staging, selected_output,
                    symbols_path=report(profile),
                )
            if args.stock_exe and (profile == "rail" or "rail" not in profile.split("-")):
                stock_name = profile + "-stock"
                stock_output = work/f"{stock_name}.json" if args.selector_exe else selected_output
                build_delta(
                    args.stock_exe, modules, args.staging, stock_output,
                    input_kind="original", symbols_path=report(stock_name),
                )
                if args.selector_exe:
                    selected = json.loads(selected_output.read_text())
                    stock = json.loads(stock_output.read_text())
                    assert selected["assets"] == stock["assets"]
                    selected["variants"] = stock["variants"] + selected["variants"]
                    write_manifest(selected_output, selected)


if __name__ == "__main__":
    main()
