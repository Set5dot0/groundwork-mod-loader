"""Install shared trampolines only when both distinct fuel and dump trailers are selected."""

import json
from pathlib import Path

SOURCE = Path(__file__).resolve().parent / "SharedTrailers"
TANKER_SITES = {0x1444642B6, 0x144464525, 0x144B89A00, 0x144C3750F, 0x147503A1A, 0x147503A92}
LAMP_SITES = {
    0x1444643A4, 0x143BFBE7D, 0x143E48B20, 0x143E48E75, 0x143FE7FC3,
}
DUMP_SITES = {0x1444642B6, 0x144464525, 0x144B89A00, 0x144C3750F, 0x147503A1A, 0x147503A8F}


def address(hook):
    value = hook["address"]
    return int(value, 0) if isinstance(value, str) else value


def filter_modules(modules, expected, output, combined_role):
    seen = set()
    for index, module in enumerate(modules):
        contents = json.loads(module.read_text(encoding="utf-8"))
        hooks = contents.get("hooks", [])
        remove = {address(hook) for hook in hooks if address(hook) in expected}
        if not remove:
            yield module
            continue
        if seen & remove:
            raise ValueError("Several trailer modules contain the same shared native hook.")
        seen |= remove
        contents["hooks"] = [hook for hook in hooks if address(hook) not in remove]
        contents["sources"] = [str((module.parent / path).resolve(strict=True))
                               for path in contents.get("sources", [])]
        if combined_role == "tanker" and remove & LAMP_SITES:
            source, = (Path(path) for path in contents["sources"]
                       if Path(path).name == "rsg_trailer_render.S")
            updated = output / source.name
            code = source.read_text(encoding="utf-8")
            jump = "jmp rsg_render_lamp_map_continue"
            if code.count(jump) != 1:
                raise ValueError("Expected the Ready-Set-Gas lamp map continuation.")
            updated.write_text(code.replace(jump, "jmp quarry_extend_tanker_lamp_map"),
                               encoding="utf-8")
            contents["sources"] = [str(updated) if path == str(source) else path
                                   for path in contents["sources"]]
        if combined_role == "quarry" and any(Path(path).name == "quarry_lamps.S"
                                             for path in contents["sources"]):
            source, = (Path(path) for path in contents["sources"]
                       if Path(path).name == "quarry_lamps.S")
            updated = output / source.name
            updated.write_text("#define QUARRY_WITH_TANKER 1\n" +
                               source.read_text(encoding="utf-8"), encoding="utf-8")
            contents["sources"] = [str(updated) if path == str(source) else path
                                   for path in contents["sources"]]
        for asset in contents.get("assets", []):
            asset["sourcePath"] = str((module.parent / asset.get("sourcePath", asset["assetFile"])).resolve(strict=True))
        filtered = output / f"{index}-{module.name}"
        filtered.write_text(json.dumps(contents), encoding="utf-8")
        yield filtered
    if seen != expected:
        raise ValueError(f"Missing expected shared trailer hooks: {sorted(expected - seen)}")


def compose_distinct_trailers(tanker, dump_modules, work):
    target = work / "distinct-trailer-composition"
    target.mkdir(exist_ok=True)
    return [*filter_modules([tanker], TANKER_SITES | LAMP_SITES, target, "tanker"),
            *filter_modules(dump_modules, DUMP_SITES, target, "quarry"),
            SOURCE / "purchase/purchase.json", SOURCE / "render/render.json"]
