"""Assemble the Quarry Hopper and Side Dump profiles for Groundwork 0.1.4.8."""
import hashlib
import json
from pathlib import Path
import shutil
import struct

SOURCE = Path(__file__).resolve().parent
HOPPER = SOURCE / "Hopper"
DONOR = SOURCE / "SideDump"
MODEL_NAME = "Quarry_Hopper.glb"


def replace_once(text, before, after):
    if text.count(before) != 1:
        raise ValueError(f"Unexpected platform trailer source: {before[:80]!r}")
    return text.replace(before, after, 1)


def replace_between(text, first, following, replacement):
    start = text.index(first)
    end = text.index(following, start)
    return text[:start] + replacement + text[end:]


PAIR = SOURCE / "QuarryPair"


def update_manifest(path, sources=None, symbols=None):
    module = json.loads(path.read_text())
    if sources is not None:
        module["sources"] = sources
    module.setdefault("symbols", {}).update(symbols or {})
    path.write_text(json.dumps(module, indent=2) + "\n")


def write_variant(work, kind, role, src, renames):
    filename = f"{kind}/{role}.c"
    macros = "".join(f"#define {old} {new}\n" for old, new in renames.items())
    (work / filename).write_text(macros + src.read_text())
    return filename


def stage_hopper_runtime(temporary, hopper=True, dump=False, with_tanker=False):
    """One set of native hooks serves all enabled, independently owned trailers."""
    work = temporary / "HopperRuntime"
    work.mkdir(parents=True, exist_ok=True)
    for path in DONOR.iterdir():
        if path.suffix in {".S", ".c", ".json", ".h", ".inc"}:
            shutil.copyfile(path, work / path.name)
    for kind in ("hopper", "sidedump"):
        (work / kind).mkdir(exist_ok=True)
        for header in ("quarry_hatch.h", "quarry_tip.h", "quarry_capacity.h"):
            shutil.copyfile(DONOR / header, work / kind / header)
    for header in ("hopper_geometry.h", "hopper_fill_level.h"):
        shutil.copyfile(HOPPER / header, work / "hopper" / header)
    shutil.copyfile(HOPPER / "hopper_geometry.h", work / "hopper_geometry.h")
    path = work / "hopper/quarry_capacity.h"
    capacity = path.read_text().replace("CAPACITY_M3 50", "CAPACITY_M3 42").replace('"50 m', '"42 m')
    path.write_text(capacity.replace("(-4.77f)", "(-4.97f)").replace("LENGTH 9.34f", "LENGTH 10.14f"))
    (work / "quarry_enabled.h").write_text(
        f"#define QUARRY_ENABLE_HOPPER {int(hopper)}\n#define QUARRY_ENABLE_DUMP {int(dump)}\n")
    for filename in ("quarry_identity.S", "quarry_actuators.S", "quarry_fill.S", "rig_dispatch.c", "cargo_material.c"):
        shutil.copyfile(PAIR / filename, work / filename)

    collision_sources, actuator_sources, fill_sources = [], [], []
    for kind, source, prefix in (("hopper", HOPPER, "hopper"), ("sidedump", DONOR, "quarry")):
        names = {f"quarry_{name}": f"{kind}_{name}" for name in
                 ("layout_boxes", "world_support", "local_support")}
        if kind == "hopper":
            names["quarry_tub_total_radians"] = "hopper_tub_total_radians"
        collision_sources.append(write_variant(work, kind, "collision", source / f"{prefix}_collision.c", names))
        actuator_sources.append(write_variant(work, kind, "actuators", source / f"{prefix}_actuators.c",
                                              {"quarry_actuator_transform": f"{kind}_actuator_transform"}))
        fill_sources.append(write_variant(work, kind, "fill", source / f"{prefix}_fill.c",
                                          {"quarry_fill_pose": f"{kind}_native_fill_pose"}))

    rig = work / "quarry_rig.json"
    srcs = [s for s in json.loads(rig.read_text())["sources"] if s not in ("quarry_collision.c", "quarry_actuators.c")]
    update_manifest(rig, srcs + collision_sources + actuator_sources + ["rig_dispatch.c"],
                    {"quarry_cargo_prepare_ramp": 0x143f67b90})
    update_manifest(work / "quarry_fill.json", ["quarry_fill.S", "cargo_material.c", *fill_sources])

    path = work / "quarry_model.S"
    model = replace_between(path.read_text(), "quarry_model_spawn_sync:", ".Lstock_path:",
                            (PAIR / "model_dispatch.inc").read_text())
    model = replace_between(model, "quarry_ramp_angle:", "# Native trailer speed",
                            (PAIR / "ramp_angle.inc").read_text() + "\n")
    if with_tanker:
        model = "#define QUARRY_WITH_TANKER 1\n" + model
    path.write_text(replace_once(model, ".Lquarry_model:", '.Lhopper_model:\n    .ascii "models/quarry-hopper.glb"\n.Lhopper_end:\n.Lquarry_model:'))
    # Both models share the exact running-light, brake and reverse-lens layout.
    path = work / "quarry_lamps.S"
    lamps = replace_between(path.read_text(), "#ifdef QUARRY_WITH_TANKER", "    cmp bl, 1",
                            "    cmp BYTE PTR [rbp + 0x16c], 1\n    jb .Lpresentation_stock\n"
                            "    cmp BYTE PTR [rbp + 0x16c], 2\n    ja .Lpresentation_stock\n")
    if with_tanker:
        lamps = replace_once(lamps, "[rbp + 0x16c], 2", "[rbp + 0x16c], 3")
        lamps = replace_once(lamps, "[rbp + 0x16c], 1", "[rbp + 0x16c], 2")
    path.write_text(lamps)

    shutil.copyfile(HOPPER / "hopper_capture.c", work / "hopper/capture.c")
    side_shape = (DONOR / "quarry_capture.c").read_text().split("WIN HIDDEN void quarry_capture_candidate(")[0]
    side_shape += (PAIR / "side_receiver.inc").read_text()
    (work / "sidedump/receiver.c").write_text(side_shape)
    update_manifest(work / "quarry_side_dump_capture.json",
                    ["hopper/capture.c", "sidedump/receiver.c", "quarry_capture.S"])

    path = work / "quarry_discharge.c"
    discharge = replace_once(path.read_text(), '#include "quarry_hatch.h"',
                             '#include "quarry_hatch.h"\n#include "hopper_geometry.h"')
    discharge = replace_once(discharge, "extern NATIVE int quarry_side_dump_instance(",
                             "extern NATIVE int quarry_trailer_kind(const Byte *);\nextern NATIVE int quarry_side_dump_instance(")
    discharge = replace_once(discharge, "if (tip < QUARRY_HATCH_OPEN_ANGLE_END)",
                             "const int kind = quarry_trailer_kind(trailer);\n"
                             "        if (!kind || (kind == 1 ? hopper_travel(progress) < 0.24f : tip < QUARRY_HATCH_OPEN_ANGLE_END))")
    start = discharge.index("        /* Anchor the stream")
    end = discharge.index("        if (emit_cell(", start)
    side_flow = discharge[start:end].replace("const Vec3 exit =", "exit =").replace("const Vec3 velocity =", "velocity =")
    hopper_flow = (HOPPER / "hopper_flow.inc").read_text().replace("const Vec3 exit =", "exit =").replace(
        "const Vec3 velocity =", "velocity =").replace("const float rate =", "rate =")
    from textwrap import indent
    discharge = (discharge[:start] + "        Vec3 exit, velocity;\n        float rate = 2.6f;\n        if (kind == 1) {\n"
                 + indent(hopper_flow, "    ") + "        } else {\n" + indent(side_flow, "    ") + "        }\n" + discharge[end:])
    path.write_text(replace_once(discharge, "cell, 2.6f * dt", "cell, rate * dt"))
    return work


def verify_game_texture_formats(glb: bytes) -> None:
    """The 0.1.4.8 player's glTF loader rejects embedded JPEGs before spawning the scene."""
    json_size, = struct.unpack_from("<I", glb, 12)
    document = json.loads(glb[20:20 + json_size])
    binary_start = 28 + json_size
    for image in document.get("images", []):
        mime = image.get("mimeType")
        name = image.get("name", "unnamed texture")
        if mime == "image/jpeg":
            raise ValueError(f"{name}: Groundwork Simulator 0.1.4.8 cannot load JPEG textures")
        if "bufferView" in image:
            view = document["bufferViews"][image["bufferView"]]
            start = binary_start + view.get("byteOffset", 0)
            if glb.startswith(b"\xff\xd8\xff", start):
                raise ValueError(f"{name}: embedded JPEG bytes in the hopper model")
            if mime == "image/png" and not glb.startswith(b"\x89PNG\r\n\x1a\n", start):
                raise ValueError(f"{name}: texture declared as PNG has an invalid signature")


def trailer_modules(temporary: Path, hopper: bool, dump: bool, selection=(), include_reader=True) -> list[Path]:
    from CombinedDealer.products import dealer_modules

    with_tanker = "tanker" in selection
    work = stage_hopper_runtime(temporary, hopper, dump, with_tanker)
    assets = []
    for enabled, key, model in ((hopper, "quarry-hopper", HOPPER / MODEL_NAME),
                                (dump, "quarry-side-dump", DONOR / "Model/Quarry_Side_Dump.glb")):
        if enabled:
            blob = model.read_bytes()
            verify_game_texture_formats(blob)
            assets.append({"assetPath": f"models/{key}.glb", "assetFile": model.name,
                           "sourcePath": str(model), "assetSha256": hashlib.sha256(blob).hexdigest()})
    rig = work / "quarry_rig.json"
    descriptor = json.loads(rig.read_text())
    descriptor["assets"] = assets
    rig.write_text(json.dumps(descriptor, indent=2) + "\n")
    factory = SOURCE / "HopperFactory"
    drive = [SOURCE / "HopperDrive/drive.json"] if hopper else []
    reader = [SOURCE / "reader.json"] if include_reader else []
    # Ready-Set-Gas already supplies the identical shared player/vehicle contact module.
    collision = [] if with_tanker else [SOURCE / "SharedTrailers/collision/player_collision.json"]
    return [*reader, rig, work / "quarry_side_dump_capture.json",
            work / "quarry_discharge.json", work / "quarry_fill.json",
            factory / "load_quote.json", factory / "load_fulfill.json", factory / "load_ui.json",
            *collision, *drive, *dealer_modules(work, hopper, dump, selection)]


def hopper_modules(temporary: Path) -> list[Path]:
    return trailer_modules(temporary, True, False)


def combined_trailer_modules(temporary: Path) -> list[Path]:
    return trailer_modules(temporary, True, True)


def dump_factory_modules(temporary: Path) -> list[Path]:
    return trailer_modules(temporary, False, True)
