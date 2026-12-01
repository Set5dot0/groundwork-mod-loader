"""Fit the original Quarry body to the stock Platform fifth wheel and axles."""
from argparse import ArgumentParser
from hashlib import sha256
import json
from pathlib import Path
import subprocess
from tempfile import TemporaryDirectory

import numpy as np

from prepare_native_model import Geometry, WHEELS, read_glb, write_glb, prepare as prepare_native
from prepare_ramp_model import prepare as prepare_ramp


def adapt_source(original):
    edits = (
        ("AXLES = (-2.45, -3.68, -4.91)", "AXLES = (-1.493, -2.772, -4.039)\nSTOCK_RADIUS = 0.399"),
        ('rig["Length_m"] = 10.52', 'rig["Length_m"] = 11.37'),
        ('parent_object("Kingpin", rig, (0, 1.20, 4.04))', 'parent_object("Kingpin", rig, (0, 1.228, 5.278))'),
        ('    box("Main chassis rail", (x, 1.22, -0.13), (0.19, 0.36, 10.26), chassis, frame, 0.034)\n'
         '    box("Welded rail cap", (x, 1.405, -0.13), (0.245, 0.038, 10.26), chassis, steel)',
         '    box("Rear chassis rail", (x, 1.22, -1.63), (0.19, 0.36, 7.26), chassis, frame, 0.034)\n'
         '    box("Rear welded rail cap", (x, 1.405, -1.63), (0.245, 0.038, 7.26), chassis, steel)\n'
         '    beam("Raised neck step", (x, 1.28, 1.72), (x, 1.565, 2.22), 0.19, 0.17, chassis, frame)\n'
         '    box("Raised neck rail", (x, 1.565, 4.045), (0.20, 0.16, 3.66), chassis, frame, 0.016)\n'
         '    box("Raised neck cap", (x, 1.651, 4.045), (0.245, 0.032, 3.66), chassis, steel)'),
        ('(side * 1.02, 1.17, -3.71),\n        (0.60, 0.085, 3.52)',
         '(side * 1.02, 1.02, -2.77),\n        (0.56, 0.085, 3.39)'),
        ('    height = 1.37', '    height = 1.565 if z >= 2.0 else 1.37'),
        ('    frame_top = 1.46', '    frame_top = 1.625 if z >= 2.0 else 1.43'),
        ('    box("Fabricated crossmember", (x, height, z), (width, 0.18, depth), chassis, frame)',
         '    box("Fabricated crossmember", (x, height, z), (width, 0.12, depth), chassis, frame)\n'
         'box("Nose crossmember", (0, 1.565, 5.76), (1.67, 0.16, 0.24), chassis, frame)\n'
         'box("Reinforced fifth-wheel mount", (0, 1.401, 5.278), (1.33, 0.219, 0.86), chassis, frame)'),
        ('(0, 1.23, 4.04), (1.57, 0.061, 1.45)', '(0, 1.2585, 5.278), (1.57, 0.061, 1.18)'),
        ('(0, 1.20, 4.04), (0, 1.052, 4.04)', '(0, 1.228, 5.278), (0, 1.08, 5.278)'),
        ('(0, 1.056, 4.04), (0, 1.02, 4.04)', '(0, 1.084, 5.278), (0, 1.048, 5.278)'),
        ('(0, 1.697, 4.981)', '(0, 1.537, 5.761)'),
        ('(x, 1.71, 5.0), (x, 1.71, 5.118)', '(x, 1.55, 5.78), (x, 1.55, 5.898)'),
        ('(-1.01, RADIUS, z), (1.01, RADIUS, z)', '(-1.01, STOCK_RADIUS, z), (1.01, STOCK_RADIUS, z)'),
        ('(side * 1.05, RADIUS, z)', '(side * 1.058, STOCK_RADIUS, z)'),
        ('(side * 0.57, 0.78, z)', '(side * 0.57, 0.64, z)'),
        ('(side * 0.58, 0.61, z)', '(side * 0.58, 0.455, z)'),
    )
    for before, after in edits:
        if original.count(before) != 1:
            raise ValueError(f"Unexpected authoring source for {before}")
        original = original.replace(before, after)

    marker = 'for node in [o for o in scene.objects if o.type == "EMPTY"]:'
    wheel_adjustment = """\
# Resize tread and hardware around their existing wheel-local rotation axes.
bpy.context.view_layer.update()
radial_scale = STOCK_RADIUS / RADIUS
warp = Matrix.Diagonal((0.78, radial_scale, radial_scale, 1.0))
for wheel in [o for o in scene.objects if o.name.startswith("Platform_Trailer_Wheels_")]:
    for child in wheel.children:
        local = child.matrix_basis.copy()
        child.data.transform(local.inverted() @ warp @ local)

"""
    if original.count(marker) != 1:
        raise ValueError("Unexpected original model cleanup block")
    return original.replace(marker, wheel_adjustment + marker)


def build(author_source, output, report):
    with TemporaryDirectory(prefix="quarry-stock-anchors-", dir=output.parent) as directory:
        work = Path(directory)
        script = work / "Source/build_model.py"
        script.parent.mkdir()
        script.write_text(adapt_source(author_source.read_text()))
        subprocess.run(["blender", "--background", "--factory-startup", "--threads", "4", "--python-exit-code", "1",
                        "--python", script], check=True)
        stock_fit, closed_tilt = work / "stock-fit.glb", work / "stock-fit-tipped.glb"
        native_report, ramp_report = work / "native.json", work / "ramp.json"
        prepare_native(work / "Test_Yard/Quarry_Side_Dump.glb", stock_fit, native_report)
        prepare_ramp(stock_fit, closed_tilt, ramp_report, 1)
        expected = json.loads(native_report.read_text())
        for name, z in zip(WHEELS, (-1.493, -1.493, -2.772, -2.772, -4.039, -4.039)):
            x = 1.058 if name.endswith("L") else -1.058
            if expected["anchors"][name] != [x, 0.399, z]:
                raise ValueError(f"Native wheel center mismatch for {name}")
        if expected["anchors"]["Kingpin"] != [0.0, 1.228, 5.278]:
            raise ValueError("Native fifth-wheel center mismatch")

        document, data = read_glb(closed_tilt)
        geometry = Geometry(document, data)
        nodes = {node["name"]: index for index, node in enumerate(geometry.nodes)}
        model = geometry.nodes[nodes["QuarrySideDump"]]
        model["extras"]["NativeModelPath"] = "models/quarry-side-dump.glb"
        model["extras"]["NativeWheelRadius_m"] = 0.399
        for name in WHEELS:
            lower, upper = geometry.node_bounds(nodes[name])
            if abs(lower[1]) > 0.002 or not 0.797 < upper[1] < 0.801:
                raise ValueError(f"Native wheel radius mismatch for {name}")
        boxes = json.loads(ramp_report.read_text())
        if not np.allclose(boxes["hinge"], [-1.05, 1.59, 0], atol=1e-6):
            raise ValueError("Independent model must preserve the native side hinge")
        write_glb(output, document, data)
        expected.update({"model": output.name, "sha256": sha256(output.read_bytes()).hexdigest(),
                         "restTubAABB": boxes["restTubAABB"], "tippedTubAABB": boxes["tippedTubAABB"]})
        report.write_text(json.dumps(expected, indent=2) + "\n")
        print(f'{output} SHA-256 {expected["sha256"]}')


def main():
    parser = ArgumentParser(description=__doc__)
    parser.add_argument("--author-source", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--report", type=Path, required=True)
    args = parser.parse_args()
    args.output.parent.mkdir(parents=True, exist_ok=True)
    build(args.author_source, args.output, args.report)


if __name__ == "__main__":
    main()
