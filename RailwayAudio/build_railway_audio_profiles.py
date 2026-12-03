"""Build reversible automatic-audio transitions for published Railway profiles."""

import argparse
import hashlib
import json
import mmap
import struct
import subprocess
import sys
from contextlib import ExitStack
from pathlib import Path
from tempfile import TemporaryDirectory
from zipfile import ZipFile

HERE = Path(__file__).resolve().parent
for root in (HERE.parent / "Composition", HERE.parent / "launcher-v020" / "Composition"):
    if (root / "pe_tools.py").is_file():
        sys.path.insert(0, str(root))
        break
from pe_tools import PE, align, assert_no_relocations

ORIGINAL_HASHES = {
    "0.1.4.8": "c16d7b048c2492c731de1aa2f9dfa5c05ec05dbfb58a4da1aab1987f1b050d7c",
    "0.1.4.9": "fcfa2160087e56490b6d25553e582ececd445643162ff97a459db5e82e75d8de",
}
LEGACY_SELECTOR = "ed4c446a5f5f693cf8eee1de0b8922fa73d0b1a2a235ea565a9927bbffc7f9d7"
BASE_PROFILES = ("rail-only", "rail-slots", "rail-coupe", "rail-slots-coupe")

TANKER_PROFILES = ("rail-tanker", "rail-slots-tanker", "rail-coupe-tanker", "rail-slots-coupe-tanker")

IAT_IMPORTS = {
    b"CreateMutexA": "railway_audio_iat_create_mutex",
    b"GetLastError": "railway_audio_iat_last_error",
    b"GetModuleFileNameW": "railway_audio_iat_module_name",
    b"GetCurrentProcessId": "railway_audio_iat_current_pid",
    b"CreateProcessW": "railway_audio_iat_create_process",
    b"CloseHandle": "railway_audio_iat_close_handle",
    b"WaitForSingleObject": "railway_audio_iat_wait_for_process",
}
READ = 1 << 20


def audio_imports(base):
    """Resolve the extension's existing Win64 imports in the supplied executable."""
    pe = PE(base)
    imports = {}
    import_rva, import_size = struct.unpack_from("<II", base, pe.optional + 112 + 8)
    descriptor = pe.offset(pe.base + import_rva)
    for offset in range(descriptor, descriptor + import_size - 19, 20):
        original, _, _, library_rva, first = struct.unpack_from("<IIIII", base, offset)
        if not first:
            break
        library = pe.offset(pe.base + library_rva)
        if base[library:base.find(b"\0", library)].lower() != b"kernel32.dll":
            continue
        lookup = pe.offset(pe.base + (original or first))
        index = 0
        while True:
            item = struct.unpack_from("<Q", base, lookup + index * 8)[0]
            if not item:
                break
            slot = pe.base + first + index * 8
            if not item >> 63:
                name = pe.offset(pe.base + item) + 2
                symbol = IAT_IMPORTS.get(base[name:base.find(b"\0", name)])
                if symbol is not None:
                    if symbol in imports:
                        raise ValueError(f"Ambiguous Railway audio import: {symbol}.")
                    pe.offset(slot)
                    imports[symbol] = slot
            index += 1
    missing = set(IAT_IMPORTS.values()) - imports.keys()
    if missing:
        raise ValueError("Missing Railway audio imports: " + ", ".join(sorted(missing)))
    return imports


def compile_hook(camera, flags, clock, code, bss, temp, imports):
    sources = temp / "railway_sound_start.o"
    script = temp / "railway_sound_start.ld"
    elf = temp / "railway_sound_start.elf"
    binary = temp / "railway_sound_start.bin"
    symbols = dict(imports)
    symbols.update(train_sound_camera=camera, railway_audio_telemetry_flags=flags, train_clock=clock)
    script.write_text("\n".join(f"{key} = {value:#x};" for key, value in symbols.items()) + f"""
SECTIONS {{
  .audio {code:#x} : {{ *(.text*) *(.rodata*) }}
  .runtime {bss:#x} (NOLOAD) : {{
    railway_audio_bss_begin = .;
    *(.bss*) *(COMMON)
    railway_audio_bss_end = .;
  }}
  /DISCARD/ : {{ *(.note*) *(.comment*) *(.eh_frame*) *(.gnu*) }}
}}
""")
    subprocess.run([
        "gcc", "-O2", "-ffreestanding", "-fpie", "-fvisibility=hidden",
        "-fno-stack-protector", "-fno-asynchronous-unwind-tables", "-mno-red-zone",
        "-mno-stack-arg-probe", "-c", str(HERE / "railway_sound_start.c"), "-o", str(sources),
    ], check=True)
    subprocess.run([
        "ld", "--no-undefined", "--entry=railway_sound_camera_auto", "-T", str(script),
        "-o", str(elf), str(sources),
    ], check=True)
    subprocess.run(["objcopy", "-O", "binary", "--only-section=.audio", str(elf), str(binary)], check=True)
    names = {}
    for line in subprocess.check_output(["nm", "--defined-only", str(elf)], text=True).splitlines():
        items = line.split()
        if len(items) == 3:
            names[items[2]] = int(items[0], 16)
    assert names["railway_audio_bss_begin"] == bss
    assert not subprocess.check_output(["nm", "--undefined-only", str(elf)])
    raw = binary.read_bytes()
    entry = names["railway_sound_camera_auto"]
    assert code <= entry < code + len(raw)
    assert 65536 <= names["railway_audio_bss_end"] - bss <= 70000
    return entry, raw, names["railway_audio_bss_end"] - bss


class PublishedImage:
    def __init__(self, base, package, variant, bundles):
        self.base = base
        self.variant = variant
        self.insert = variant["insertOffset"]
        self.edits = sorted(
            (x["offset"], bytes.fromhex(x["before"]), bytes.fromhex(x["after"]))
            for x in variant["changes"]
        )
        self.bundles = bundles
        self.parts = sorted(variant["modelParts"], key=lambda x: x["offsetInPayload"])
        self.assets = package["assets"]
        if "append" in variant:
            self.tail = bytes.fromhex(variant["append"])
        else:
            self.tail = bundles[variant["appendFile"]].read(variant["appendFile"])
            assert hashlib.sha256(self.tail).hexdigest() == variant["appendSha256"]
        self.header = hdr = bytearray(base[:1024])
        for pos, old, new in self.edits:
            assert base[pos:pos + len(old)] == old
            if pos < len(hdr):
                assert pos + len(new) <= len(hdr)
                hdr[pos:pos + len(new)] = new
        assert variant["inputSize"] == len(base)

    def chunks(self, hdr=None, tail=None, suffix_insert=b""):
        hdr = self.header if hdr is None else hdr
        tail = self.tail if tail is None else tail
        yield hdr
        cursor = len(hdr)
        for pos, old, new in self.edits:
            if pos < cursor:
                assert pos + len(old) <= cursor
                continue
            yield from self.original_chunks(cursor, pos)
            yield new
            cursor = pos + len(old)
        yield from self.original_chunks(cursor, self.insert)
        written = 0
        packed = 0
        for part in self.parts:
            want = part["offsetInPayload"] - written
            assert want >= 0 and packed + want <= len(tail)
            yield tail[packed:packed + want]
            packed += want
            asset = self.assets[part["assetIndex"]]["assetFile"]
            with self.bundles[asset].open(asset) as source:
                while chunk := source.read(READ):
                    want += len(chunk)
                    yield chunk
            written += want
        yield tail[packed:]
        yield suffix_insert
        yield from self.original_chunks(self.insert, len(self.base))

    def original_chunks(self, start, end):
        for pos in range(start, end, READ):
            yield self.base[pos:min(pos + READ, end)]


def content_hash(chunks):
    checksum = hashlib.sha256()
    size = 0
    for chunk in chunks:
        checksum.update(chunk)
        size += len(chunk)
    return checksum.hexdigest(), size


def pe_checksum(chunks, checksum_offset=None):
    # Builds pass an already-cleared header. Verification can clear the exact
    # checksum bytes while streaming the installed output without copying it.
    carry = b""
    size = total = 0
    for chunk in chunks:
        if checksum_offset is not None and size < checksum_offset + 4 and size + len(chunk) > checksum_offset:
            chunk = bytearray(chunk)
            begin = max(0, checksum_offset - size)
            end = min(len(chunk), checksum_offset + 4 - size)
            chunk[begin:end] = bytes(end - begin)
        size += len(chunk)
        if carry and chunk:
            total += int.from_bytes(carry + bytes(chunk[:1]), "little")
            carry = b""
            chunk = chunk[1:]
        last = len(chunk) & ~1
        total += sum(memoryview(chunk)[:last].cast("H"))
        if last != len(chunk):
            carry = bytes(chunk[-1:])
    total += int.from_bytes(carry, "little")
    while total >> 16:
        total = (total & 0xffff) + (total >> 16)
    return total + size


def patched_chunks(chunks, delta, reverse=False):
    """Replay the published patch using only its byte edit and insert records."""
    source = iter(chunks)
    pending = b""

    def read(count):
        nonlocal pending
        while count:
            if not pending:
                pending = next(source)
                continue
            size = min(count, len(pending))
            yield pending[:size]
            pending = pending[size:]
            count -= size

    cursor = 0
    for entry in delta["changes"]:
        pos = entry["offset"]
        before = bytes.fromhex(entry["after" if reverse else "before"])
        after = bytes.fromhex(entry["before" if reverse else "after"])
        assert cursor <= pos and len(before) == len(after)
        yield from read(pos - cursor)
        assert b"".join(read(len(before))) == before
        yield after
        cursor = pos + len(before)

    assert cursor <= delta["insertOffset"]
    yield from read(delta["insertOffset"] - cursor)
    payload = bytes.fromhex(delta["append"])
    if reverse:
        assert b"".join(read(len(payload))) == payload
    else:
        yield payload
    yield pending
    yield from source


def assert_image_sections_adjacent(pe):
    """Reject loader-invalid image gaps, including virtual-only BSS tails."""
    previous_end = align(pe.header_size, pe.section_align)
    for virtual, rva, raw_size, _ in pe.sections.values():
        assert rva == previous_end, "image sections must be adjacent"
        previous_end = align(rva + max(virtual, raw_size), pe.section_align)
    assert previous_end == pe.image_size
    assert pe.table + pe.n_sections * 40 <= pe.header_size


def publisher_branches(parent, native):
    """Identify the publisher branches by decoding instructions in each linked caller."""
    pe = PE(parent.header)
    camera = native["train_sound_camera"]
    hits = []
    with TemporaryDirectory(prefix="railway-audio-callers-") as directory:
        for caller, count in (("train_camera_finish", 2), ("train_contact_end", 1)):
            start = native[caller]
            section_size, rva, raw_size, raw = next(values for values in pe.sections.values()
                if pe.base + values[1] <= start < pe.base + values[1] + values[0])
            va = pe.base + rva
            end = min([va + min(section_size, raw_size)] +
                      [value for value in native.values() if isinstance(value, int) and start < value < va + section_size])
            offset = raw + start - va - parent.insert
            limit = offset + end - start
            assert 0 <= offset < limit <= parent.parts[0]["offsetInPayload"], caller
            path = Path(directory) / (caller + ".bin")
            path.write_bytes(parent.tail[offset:limit])
            listing = subprocess.check_output(["objdump", "-D", "-w", "-b", "binary", "-m", "i386:x86-64",
                                               f"--adjust-vma={start}", str(path)], text=True)
            found = []
            for line in listing.splitlines():
                parts = line.strip().split("\t")
                if len(parts) != 3 or not parts[0].endswith(":"):
                    continue
                address = int(parts[0][:-1], 16)
                instruction = bytes.fromhex(parts[1])
                if instruction[:-4] not in (b"\xe8", b"\xe9", b"\x67\xe8", b"\x67\xe9"):
                    continue
                target = address + len(instruction) + int.from_bytes(instruction[-4:], "little", signed=True)
                if target == camera:
                    assert any(op in parts[2] for op in ("call", "jmp"))
                    found.append((parent.insert + offset + address - start, address, instruction))
            assert len(found) == count, (caller, count, found)
            hits.extend(found)
    return hits


def verify(parent, delta, expected, telemetry, native=None):
    assert delta["inputSha256"] == expected and delta["soundRVA"] == telemetry
    header = bytearray(parent.header)
    for change in delta["changes"]:
        pos = change["offset"]
        if pos < len(header):
            before, after = (bytes.fromhex(change[key]) for key in ("before", "after"))
            assert header[pos:pos + len(before)] == before
            header[pos:pos + len(after)] = after
    assert_image_sections_adjacent(PE(header))
    if native is not None:
        changes = {c["offset"]: c for c in delta["changes"]}
        pe_base = PE(header).base
        section_size, rva, _, _ = PE(header).sections[".rasa"]
        entries = set()
        for offset, address, instruction in publisher_branches(parent, native):
            c = changes[offset]
            after = bytes.fromhex(c["after"])
            assert bytes.fromhex(c["before"]) == instruction and after[:-4] == instruction[:-4]
            target = address + len(instruction) + int.from_bytes(after[-4:], "little", signed=True)
            assert pe_base + rva <= target < pe_base + rva + section_size
            entries.add(target)
        assert len(entries) == 1, "walking and both render branches must reach the same startup bridge"
    replay = content_hash(patched_chunks(parent.chunks(), delta))
    assert replay == (delta["outputSha256"], delta["outputSize"])
    checksum_offset = PE(header).optional + 64
    stored_checksum = struct.unpack_from("<I", header, checksum_offset)[0]
    assert pe_checksum(patched_chunks(parent.chunks(), delta), checksum_offset) == stored_checksum
    reversed_image = patched_chunks(patched_chunks(parent.chunks(), delta), delta, True)
    assert content_hash(reversed_image) == (delta["inputSha256"], delta["inputSize"])
    print(f'{delta["kind"]}: exact forward and reverse SHA-256 verified', flush=True)


def extend(name, parent, expected, native, imports):
    camera = native["train_sound_camera"]
    telemetry = native["train_sound_telemetry"] - 0x140000000
    clock = native["train_clock"]
    original_hash, original_size = content_hash(parent.chunks())
    assert original_hash == expected == parent.variant["outputSha256"], name
    assert original_size == parent.variant["outputSize"], name
    pe = PE(parent.header)
    assert pe.base == 0x140000000 and pe.raw_align == 512 and pe.section_align == 4096
    flags = pe.base + telemetry + 12
    # The previously published images have room for one additional section
    # header. Extend their final writable section with zero-filled memory.
    data_name, data = list(pe.sections.items())[-1]
    data_size, data_rva, data_raw_size, _ = data
    assert data_name in (".railrw", ".cptdata")
    data_header = pe.table + (pe.n_sections - 1) * 40
    attributes = struct.unpack_from("<I", parent.header, data_header + 36)[0]
    assert attributes & 0xC0000000 == 0xC0000000 and not attributes & 0x20000000
    assert pe.image_size == align(data_rva + max(data_size, data_raw_size), pe.section_align)
    bss_va = pe.base + align(data_rva + max(data_size, data_raw_size), 32)
    # The Windows path buffer dominates BSS. Reserve a fixed aligned span
    # and verify the linked state fits, so the code address stays predictable.
    code_va = pe.base + align(bss_va - pe.base + 70000, pe.section_align)
    with TemporaryDirectory(prefix="railway-audio-native-") as work:
        target, code, bss_size = compile_hook(camera, flags, clock, code_va, bss_va, Path(work), imports)
    assert len(code) <= pe.section_align
    old_auth = pe.optional + 112 + 4 * 8
    insertion, certificate_size = struct.unpack_from("<II", parent.header, old_auth)
    assert insertion == parent.insert + original_size - len(parent.base)
    assert insertion + certificate_size == original_size
    assert insertion % pe.raw_align == 0
    padded_code = code + bytes(align(len(code), pe.raw_align) - len(code))

    header = bytearray(parent.header)
    tail = bytearray(parent.tail)
    changes = []
    header_changes = []

    def edit_header(pos, value):
        before = bytes(header[pos:pos + len(value)])
        if before != value:
            header_changes.append((pos, before, value))
            header[pos:pos + len(value)] = value

    # Add an RX code section and grow the existing RW section's virtual tail.
    section_headers = pe.table + pe.n_sections * 40
    assert section_headers + 40 <= pe.header_size
    assert not any(header[section_headers:section_headers + 40])
    # Windows image sections must be adjacent after SectionAlignment rounding.
    # The fixed code placement reserves 70,000 bytes; declare that full virtual
    # tail so a smaller linked BSS does not leave an unmapped section gap.
    new_data_size = code_va - pe.base - data_rva
    assert bss_va + bss_size <= pe.base + data_rva + new_data_size
    assert align(data_rva + new_data_size, pe.section_align) == code_va - pe.base
    edit_header(section_headers, pe.section(".rasa", len(code), code_va, len(padded_code),
                                           insertion, 0x60000020))
    edit_header(data_header + 8, struct.pack("<I", new_data_size))
    edit_header(pe.header + 6, struct.pack("<H", pe.n_sections + 1))
    initialized_code_size, _, uninitialized_size = struct.unpack_from("<III", header, pe.optional + 4)
    edit_header(pe.optional + 4, struct.pack("<I", initialized_code_size + len(padded_code)))
    edit_header(pe.optional + 12, struct.pack("<I", uninitialized_size + align(new_data_size - max(data_size, data_raw_size), pe.raw_align)))
    edit_header(pe.optional + 56, struct.pack("<I", align(code_va + len(code) - pe.base, pe.section_align)))
    edit_header(old_auth, struct.pack("<I", insertion + len(padded_code)))

    for offset, address, before in publisher_branches(parent, native):
        index = offset - parent.insert
        after = before[:-4] + struct.pack("<i", target - address - len(before))
        assert tail[index:index + len(before)] == before
        tail[index:index + len(before)] = after
        changes.append((offset, before, after))

    # The preserved Authenticode record moves with the certificate directory.
    checksum = pe.optional + 64
    header[checksum:checksum + 4] = bytes(4)
    checksum_value = pe_checksum(parent.chunks(header, tail, padded_code))
    header[checksum:checksum + 4] = parent.header[checksum:checksum + 4]
    edit_header(checksum, struct.pack("<I", checksum_value))
    actual_hash, actual_size = content_hash(parent.chunks(header, tail, padded_code))
    assert original_size + len(padded_code) == actual_size
    after_pe = PE(header)
    assert after_pe.n_sections == pe.n_sections + 1
    assert after_pe.sections[".rasa"] == (len(code), code_va - pe.base, len(padded_code), insertion)
    assert after_pe.sections[data_name] == (new_data_size, *data[1:])
    assert_image_sections_adjacent(after_pe)
    assert_no_relocations(PE(parent.base), [(p, len(old)) for p, old, _ in header_changes + changes])
    changes = sorted(header_changes + changes)
    print(f"{name}: {expected[:12]} → {actual_hash}, {len(padded_code)} appended bytes",
          flush=True)
    return {
        "kind": name, "soundRVA": telemetry,
        "inputSha256": expected, "inputSize": original_size,
        "outputSha256": actual_hash, "outputSize": actual_size,
        "insertOffset": insertion, "append": padded_code.hex(),
        "changes": [{"offset": p, "before": a.hex(), "after": b.hex()} for p, a, b in changes],
    }


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--original", type=Path, required=True)
    parser.add_argument("--selector", type=Path, required=True)
    parser.add_argument("--menu-manifest", type=Path, help="Verified selector build's menu-patch-data.json, required for 0.1.4.9.")
    parser.add_argument("--railway", type=Path, required=True)
    parser.add_argument("--paydirt", type=Path, required=True)
    parser.add_argument("--coupe", type=Path, required=True)
    parser.add_argument("--compatibility", type=Path, required=True)
    parser.add_argument("--tanker", type=Path, help="Include this verified Ready-Set-Gas archive.")
    quarry = parser.add_mutually_exclusive_group()
    quarry.add_argument("--side-dump", type=Path, help="Include the original Quarry Side Dump archive.")
    quarry.add_argument("--quarry-trailers", type=Path, help="Build the updated Hopper and Side Dump combinations using hopper.zip.")
    parser.add_argument("--profile", action="append", help="Process only this profile. May be repeated.")
    parser.add_argument("--rail-only-manifest", type=Path, help="Use a freshly built rail.json in place of the archive's Rail_Patch_Data.json and read the matching symbol report.")
    parser.add_argument("--symbols", type=Path, required=True, help="Linked symbols for each selected profile.")
    action = parser.add_mutually_exclusive_group(required=True)
    action.add_argument("--output", type=Path, help="Build the audio transitions.")
    action.add_argument("--verify", type=Path, help="Verify forward and reverse patch replay.")
    args = parser.parse_args()
    profiles = BASE_PROFILES
    if args.tanker:
        profiles += TANKER_PROFILES
    if args.side_dump:
        profiles += tuple("rail-dump" if name == "rail-only" else name + "-dump" for name in profiles)
    if args.quarry_trailers:
        profiles = tuple(
            ("rail" if name == "rail-only" else name) + "-" + trailer
            for name in profiles
            for trailer in ("hopper", "dump", "hopper-dump")
        )
    if args.profile:
        selected = set(args.profile)
        unknown = selected - set(profiles)
        if unknown:
            parser.error("unknown profiles for this selection: " + ", ".join(sorted(unknown)))
        profiles = tuple(name for name in profiles if name in selected)
    assert sys.byteorder == "little"
    with ExitStack() as stack:
        stock = stack.enter_context(args.original.open("rb"))
        menu = stack.enter_context(args.selector.open("rb"))
        original = stack.enter_context(mmap.mmap(stock.fileno(), 0, access=mmap.ACCESS_READ))
        selector = stack.enter_context(mmap.mmap(menu.fileno(), 0, access=mmap.ACCESS_READ))
        game_version = "0.1.4.8"
        expected_selector = LEGACY_SELECTOR
        if args.menu_manifest:
            menu_data = json.loads(args.menu_manifest.read_bytes())
            game_version = menu_data["game_build"]
            if ORIGINAL_HASHES.get(game_version) != menu_data["original_sha256"]:
                raise ValueError("The selector manifest does not target a supported stock build.")
            if (len(original), len(selector)) != (menu_data["file_size"], menu_data["patched_file_size"]):
                raise ValueError("The executable sizes do not match the selector manifest.")
            expected_selector = menu_data["patched_sha256"]
        if hashlib.sha256(original).hexdigest() != ORIGINAL_HASHES[game_version]:
            raise ValueError(f"Expected the exact stock Windows executable for {game_version}.")
        if hashlib.sha256(selector).hexdigest() != expected_selector:
            raise ValueError(f"The selector executable does not match the {game_version} manifest.")
        imports = audio_imports(original)
        if audio_imports(selector) != imports:
            raise ValueError("The selector changed the Railway audio imports.")
        railway, paydirt, coupe = (
            stack.enter_context(ZipFile(path)) for path in (args.railway, args.paydirt, args.coupe)
        )
        archives = [railway, paydirt, coupe]
        if args.tanker:
            archives.append(stack.enter_context(ZipFile(args.tanker)))
        if args.side_dump:
            archives.append(stack.enter_context(ZipFile(args.side_dump)))
        if args.quarry_trailers:
            archives.insert(0, stack.enter_context(ZipFile(args.quarry_trailers)))
        # The launcher uses the first archive containing each asset.
        bundles = {}
        for archive in archives:
            for member in archive.namelist():
                bundles.setdefault(member, archive)
        existing = {}
        if args.verify:
            document = json.loads(args.verify.read_bytes())
            assert document["gameVersion"] == game_version
            existing = {item["kind"]: item for item in document["variants"]}
            assert len(existing) == len(document["variants"]) and set(existing) == set(profiles)
        result = []
        for name in profiles:
            symbol_name = name
            if name == "rail-only":
                if args.rail_only_manifest:
                    package = json.loads(args.rail_only_manifest.read_bytes())
                    symbol_name = args.rail_only_manifest.stem
                else:
                    package = json.loads(railway.read("Rail_Patch_Data.json"))
            else:
                package = json.loads((args.compatibility / (name + ".json")).read_bytes())
            if package["gameVersion"] != game_version:
                raise ValueError(f"The {name} profile does not target Groundwork Simulator {game_version}.")
            variant, = (item for item in package["variants"] if item["inputSha256"] == expected_selector)
            native = json.loads((args.symbols / f"{symbol_name}.json").read_bytes())
            expected = variant["outputSha256"]
            telemetry = native["train_sound_telemetry"] - 0x140000000
            parent = PublishedImage(selector, package, variant, bundles)
            if args.verify:
                verify(parent, existing[name], expected, telemetry, native)
            else:
                result.append(extend(name, parent, expected, native, imports))
    if args.output:
        args.output.write_text(json.dumps({"gameVersion": game_version, "variants": result}, indent=2) + "\n")


if __name__ == "__main__":
    main()
