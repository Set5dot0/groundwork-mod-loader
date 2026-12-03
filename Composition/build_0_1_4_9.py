"""Rebuild Groundwork 0.1.4.9 launcher profiles from the v0.2.74 mod archives."""

import argparse
from hashlib import file_digest
import json
from pathlib import Path
import shutil
from tempfile import TemporaryDirectory
from zipfile import ZipFile

from build_profile_deltas import PROFILE_NAMES, build_delta, profile_modules, write_manifest
from rail.prepare_rail import prepare as prepare_railway
from tanker import prepare_tanker

SOURCE = Path(__file__).resolve().parent
PORT = SOURCE / "groundwork_0_1_4_9"
BASE_ASSET_ARCHIVES = {
    "paydirt": "708746271d7af389b22cdee08e97de1749c881146a1b7debf70857944d72d05b",
    "coupe": "354a41357bc96d8965aa1dabca36fe522df1a19f4e88850803769ad7db4b734c",
}


def module_descriptors(modules, work, sites, suspension):
    result = []
    for index, path in enumerate(modules):
        descriptor = json.loads(path.read_text())
        if "sources" in descriptor:
            descriptor["sources"] = [str((path.parent / item).resolve(strict=True)) for item in descriptor["sources"]]
        for asset in descriptor.get("assets", ()):
            asset["sourcePath"] = str((path.parent / asset["sourcePath"]).resolve(strict=True))
        if descriptor.get("verifiedTarget") != "0.1.4.9":
            extra = suspension if path.name in ("vehicles.json", "suspension.json") else {}
            for name, address in descriptor.get("symbols", {}).items():
                if name not in extra.get("symbols", {}):
                    descriptor["symbols"][name] = sites["addresses"][f"{address:#x}"]
            for group, signature in (("hooks", "original"), ("edits", "before")):
                for item in descriptor.get(group, ()):
                    key = f"{item['address']:#x}:{item[signature]}"
                    item["address"], item[signature] = sites[group][key]
            for item in descriptor.get("references", ()):
                for field in ("address", "originalTarget"):
                    item[field] = sites["addresses"][f"{item[field]:#x}"]
            if extra:
                descriptor["hooks"].extend(extra["hooks"])
                descriptor["symbols"].update(extra["symbols"])
        target = work / f"{index:02d}-{path.name}"
        write_manifest(target, descriptor)
        result.append(target)
    return result


def prepare_inputs(mods, work):
    for product, expected in BASE_ASSET_ARCHIVES.items():
        item = mods / f"{product}.zip"
        with item.open("rb") as stream:
            if file_digest(stream, "sha256").hexdigest() != expected:
                raise ValueError(f"Use the original v0.2.74 {item.name} as the source input.")
        with ZipFile(item) as archive:
            archive.extractall(work / product)
        shutil.copytree(PORT / product, work / product, dirs_exist_ok=True)
    rail = work / "rail"
    prepare_railway(mods / "railway.zip", rail, None)
    shutil.copytree(PORT / "rail", rail / "src", dirs_exist_ok=True)
    tanker = prepare_tanker(mods / "tanker.zip", work)
    shutil.copytree(PORT / "tanker", work / "tanker", dirs_exist_ok=True)
    return work / "paydirt", work / "coupe", rail / "rail_modules.json", tanker


def compile_profile(name, args, inputs, sites, suspension, work):
    modules = profile_modules(name, *inputs, work)
    modules = module_descriptors(modules, work, sites, suspension)
    selector = args.output / f"{name}.json"
    build_delta(args.selector_exe, modules, args.staging, selector, symbols_path=args.symbols / f"{name}.json")
    if name != "rail" and "rail" in name.split("-"):
        return
    stock = work / "stock.json"
    build_delta(args.stock_exe, modules, args.staging, stock, input_kind="original",
                symbols_path=args.symbols / f"{name}-stock.json")
    first, second = [json.loads(path.read_text()) for path in (stock, selector)]
    if first["assets"] != second["assets"]:
        raise ValueError(f"Assets differ across variants for {name}.")
    second["variants"] = first["variants"] + second["variants"]
    write_manifest(selector, second)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    for field in ("stock-exe", "selector-exe", "baseline-mods", "output", "symbols"):
        parser.add_argument(f"--{field}", type=Path, required=True)
    choices = tuple(name for name in PROFILE_NAMES if name != "dump")
    parser.add_argument("--profile", choices=choices, action="append")
    parser.add_argument("--staging", type=Path)
    args = parser.parse_args()
    args.output.mkdir(parents=True, exist_ok=True)
    args.symbols.mkdir(parents=True, exist_ok=True)
    sites, suspension = [json.loads((PORT / name).read_text()) for name in ("sites.json", "extra-suspension.json")]
    with TemporaryDirectory(prefix="groundwork-inputs-", dir=args.staging) as temp:
        inputs = prepare_inputs(args.baseline_mods.resolve(), Path(temp))
        for name in dict.fromkeys(args.profile or choices):
            with TemporaryDirectory(prefix=f"groundwork-{name}-", dir=args.staging) as work:
                compile_profile(name, args, inputs, sites, suspension, Path(work))


if __name__ == "__main__":
    main()
