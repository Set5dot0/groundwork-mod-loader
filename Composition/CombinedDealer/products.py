"""Build dealer rows, purchase identifiers, card art and transport for the selected trailers."""
import json
from pathlib import Path

HERE = Path(__file__).resolve().parent
COMPOSITION = HERE.parent

def dealer_modules(work: Path, hopper: bool, dump: bool, selection=()) -> list[Path]:
    if not (hopper or dump):
        return []
    flags = (f"#define HAS_HOPPER {int(hopper)}\n#define HAS_DUMP {int(dump)}\n"
             f"#define DEALER_HOPPER {int(hopper)}\n#define DEALER_DUMP {int(dump)}\n"
             f"#define TRANSPORT_HOPPER {int(hopper)}\n#define TRANSPORT_DUMP {int(dump)}\n"
             "#define TRANSPORT_QUARRY_PAIR 1\n")
    for product in ("coupe", "slots", "tanker"):
        enabled = int(product in selection)
        flags += f"#define DEALER_{product.upper()} {enabled}\n#define TRANSPORT_{product.upper()} {enabled}\n"
    # Slots alone uses vehicle subtype 2. The shared cabinet/coupe dealer
    # registers the cabinet at 3 so both can keep a distinct purchase row.
    if "slots" in selection:
        flags += f"#define DEALER_SLOTS_SUBTYPE {3 if 'coupe' in selection else 2}\n"
    modules = [
        (COMPOSITION / "SideDump/quarry_store.json", HERE, ["store.c", "store.S"]),
        (COMPOSITION / "SideDump/quarry_purchase.json", HERE, ["purchase.c", "purchase.S"]),
        (COMPOSITION / "HopperDealer/hopper_thumbnails.json", COMPOSITION / "DealerThumbnails",
         ["dealer_thumbnails.S", "dealer_thumbnails.c", "dealer_titles.S"]),
        (COMPOSITION / "HopperDealer/hopper_transport.json", COMPOSITION / "Transport",
         ["transport_preview.S", "transport_preview.c"]),
    ]
    descriptors = []
    for source, directory, files in modules:
        descriptor = json.loads(source.read_text())
        descriptor["sources"] = []
        for filename in files:
            wrapper = work / ("private_" + filename)
            wrapper.write_text(flags + f'#include "{directory / filename}"\n')
            descriptor["sources"].append(wrapper.name)
        target = work / ("private_" + source.name)
        target.write_text(json.dumps(descriptor, indent=2))
        descriptors.append(target)
    return descriptors
