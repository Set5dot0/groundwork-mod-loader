"""Install shared trampolines only when both distinct fuel and dump trailers are selected."""

import json
from pathlib import Path

SOURCE = Path(__file__).resolve().parent / "SharedTrailers"
TANKER_SITES = {0x1444642B6, 0x144464525, 0x144C3750F, 0x147503A1A, 0x147503A92}
DUMP_SITES = {0x1444642B6, 0x144464525, 0x144C3750F, 0x147503A1A, 0x147503A8F}


def address(hook):
    value = hook["address"]
    return int(value, 0) if isinstance(value, str) else value


def filter_modules(modules, expected, output):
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
    return [*filter_modules([tanker], TANKER_SITES, target),
            *filter_modules(dump_modules, DUMP_SITES, target),
            SOURCE / "purchase/purchase.json", SOURCE / "render/render.json"]
