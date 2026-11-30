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

ORIGINAL = "2651a16bac519ed5c8d9838aec82a4d8dc225f092bdadbe17349aa9702e9975d"
SELECTOR = "a38bdcc1677db822acac7c1df755462deae5b0e696f056eb261fd738465b6a2b"
# Published image digest, train_sound_camera VA, telemetry RVA.
PROFILES = {
    "rail-only": ("9051c056735a0122b1f3a048da12d3a6e47e0cb582fcbf6656fa53a7ff771823",
                  0x14CED60A0, 483942688),
    "rail-slots": ("5d6dab330236223ebc8be33c67eebb12eeea6828d86b9946b42d6e820a7162bc",
                   0x14CED6800, 485163296),
    "rail-coupe": ("a8cee281c96485c474d10c163e859bc94cc15df4342c978ca20c700b944c4792",
                   0x14CED7760, 490455328),
    "rail-slots-coupe": ("c177ef5c21bc7927a5686692c17c0b5b51dbe60b5c22a9320c06e12cc3dbaa85",
                         0x14CED7760, 491675936),
}

TANKER_PROFILES = ("rail-tanker", "rail-slots-tanker", "rail-coupe-tanker", "rail-slots-coupe-tanker")

IAT = {
    "railway_audio_iat_module_name": (0x1497E2BA8, b"GetModuleFileNameW"),
    "railway_audio_iat_current_pid": (0x1497E2A08, b"GetCurrentProcessId"),
    "railway_audio_iat_create_process": (0x1497E28B0, b"CreateProcessW"),
    "railway_audio_iat_close_handle": (0x1497E2BF0, b"CloseHandle"),
}
READ = 1 << 20


def verify_imports(base):
    """Verify the exact existing Win64 imports used by the extension."""
    pe = PE(base)
    entries = dict(IAT.values())
    import_rva = struct.unpack_from("<I", base, pe.optional + 112 + 8)[0]
    descriptor = pe.offset(pe.base + import_rva)
    while True:
        original, _, _, _, first = struct.unpack_from("<IIIII", base, descriptor)
        if not first:
            break
        offset = pe.offset(pe.base + (original or first))
        index = 0
        while True:
            item = struct.unpack_from("<Q", base, offset + index * 8)[0]
            if not item:
                break
            slot = pe.base + first + index * 8
            if slot in entries:
                assert not (item >> 63)
                name = pe.offset(pe.base + item) + 2
                assert base[name:base.find(b"\0", name)] == entries.pop(slot)
            index += 1
        descriptor += 20
    assert not entries, entries


def compile_hook(camera, flags, code, bss, temp):
    sources = temp / "railway_sound_start.o"
    script = temp / "railway_sound_start.ld"
    elf = temp / "railway_sound_start.elf"
    binary = temp / "railway_sound_start.bin"
    symbols = {key: value for key, (value, _) in IAT.items()}
    symbols.update(train_sound_camera=camera, railway_audio_telemetry_flags=flags)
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


def pe_checksum(chunks):
    # Input header already has the checksum field cleared.
    carry = b""
    size = total = 0
    for chunk in chunks:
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
    total = (total & 0xffff) + (total >> 16)
    total = (total & 0xffff) + (total >> 16)
    return (total & 0xffff) + size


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


def verify(parent, delta, expected, telemetry):
    assert delta["inputSha256"] == expected and delta["soundRVA"] == telemetry
    replay = content_hash(patched_chunks(parent.chunks(), delta))
    assert replay == (delta["outputSha256"], delta["outputSize"])
    reversed_image = patched_chunks(patched_chunks(parent.chunks(), delta), delta, True)
    assert content_hash(reversed_image) == (delta["inputSha256"], delta["inputSize"])
    print(f'{delta["kind"]}: exact forward and reverse SHA-256 verified', flush=True)


def extend(name, parent, expected, camera, telemetry):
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
        target, code, bss_size = compile_hook(camera, flags, code_va, bss_va, Path(work))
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
    new_data_size = bss_va + bss_size - pe.base - data_rva
    assert align(data_rva + new_data_size, pe.section_align) <= code_va - pe.base
    edit_header(section_headers, pe.section(".rasa", len(code), code_va, len(padded_code),
                                           insertion, 0x60000020))
    edit_header(data_header + 8, struct.pack("<I", new_data_size))
    edit_header(pe.header + 6, struct.pack("<H", pe.n_sections + 1))
    initialized_code_size, _, uninitialized_size = struct.unpack_from("<III", header, pe.optional + 4)
    edit_header(pe.optional + 4, struct.pack("<I", initialized_code_size + len(padded_code)))
    edit_header(pe.optional + 12, struct.pack("<I", uninitialized_size + align(bss_size, pe.raw_align)))
    edit_header(pe.optional + 56, struct.pack("<I", align(code_va + len(code) - pe.base, pe.section_align)))
    edit_header(old_auth, struct.pack("<I", insertion + len(padded_code)))

    # In each published image, both direct calls to the camera sound publisher
    # precede the first embedded model. Validate the exact opcode and rel32.
    for back in (0x3D2, 0x3B3):
        call = camera - back
        original_rel32 = struct.pack("<i", camera - (call + 6))
        new_rel32 = struct.pack("<i", target - (call + 6))
        offset = pe.offset(call)
        index = offset - parent.insert
        assert 0 < index and index + 6 <= parent.parts[0]["offsetInPayload"]
        before = b"\x67\xe8" + original_rel32
        after = b"\x67\xe8" + new_rel32
        assert tail[index:index + 6] == before
        tail[index:index + 6] = after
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
    parser.add_argument("--railway", type=Path, required=True)
    parser.add_argument("--paydirt", type=Path, required=True)
    parser.add_argument("--coupe", type=Path, required=True)
    parser.add_argument("--compatibility", type=Path, required=True)
    parser.add_argument("--tanker", type=Path, help="Include this verified Ready-Set-Gas archive.")
    parser.add_argument("--tanker-symbols", type=Path, help="Linked symbol reports for the four tanker Railway profiles.")
    action = parser.add_mutually_exclusive_group(required=True)
    action.add_argument("--output", type=Path, help="Build the audio transitions.")
    action.add_argument("--verify", type=Path, help="Verify forward and reverse patch replay.")
    args = parser.parse_args()
    assert sys.byteorder == "little"
    if bool(args.tanker) != bool(args.tanker_symbols):
        parser.error("--tanker and --tanker-symbols go together")
    with ExitStack() as stack:
        stock = stack.enter_context(args.original.open("rb"))
        menu = stack.enter_context(args.selector.open("rb"))
        original = stack.enter_context(mmap.mmap(stock.fileno(), 0, access=mmap.ACCESS_READ))
        selector = stack.enter_context(mmap.mmap(menu.fileno(), 0, access=mmap.ACCESS_READ))
        assert hashlib.sha256(original).hexdigest() == ORIGINAL
        assert hashlib.sha256(selector).hexdigest() == SELECTOR
        verify_imports(original)
        railway, paydirt, coupe = (
            stack.enter_context(ZipFile(path)) for path in (args.railway, args.paydirt, args.coupe)
        )
        profiles = dict(PROFILES)
        archives = [railway, paydirt, coupe]
        if args.tanker:
            archives.append(stack.enter_context(ZipFile(args.tanker)))
            for name in TANKER_PROFILES:
                package = json.loads((args.compatibility / f"{name}.json").read_bytes())
                native = json.loads((args.tanker_symbols / f"{name}.json").read_bytes())
                variant, = (item for item in package["variants"] if item["inputSha256"] == SELECTOR)
                profiles[name] = (
                    variant["outputSha256"], native["train_sound_camera"],
                    native["train_sound_telemetry"] - 0x140000000,
                )
        bundles = {name: archive for archive in archives for name in archive.namelist()}
        existing = {}
        if args.verify:
            document = json.loads(args.verify.read_bytes())
            existing = {item["kind"]: item for item in document["variants"]}
            assert len(existing) == len(document["variants"]) and existing.keys() == profiles.keys()
        result = []
        for name, (expected, camera, telemetry) in profiles.items():
            if name == "rail-only":
                package = json.loads(railway.read("Rail_Patch_Data.json"))
                base = original
            else:
                package = json.loads((args.compatibility / (name + ".json")).read_bytes())
                base = selector
            variant = package["variants"][0]
            assert variant["inputSha256"] == (ORIGINAL if name == "rail-only" else SELECTOR)
            parent = PublishedImage(base, package, variant, bundles)
            if args.verify:
                verify(parent, existing[name], expected, telemetry)
            else:
                result.append(extend(name, parent, expected, camera, telemetry))
    if args.output:
        args.output.write_text(json.dumps({"gameVersion": "0.1.4.7", "variants": result}, indent=2) + "\n")


if __name__ == "__main__":
    main()
