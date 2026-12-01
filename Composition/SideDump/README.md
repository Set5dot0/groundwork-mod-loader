# Quarry Side Dump composition

These modules target the exact Windows Groundwork Simulator 0.1.4.8 executable. Quarry Side Dump has its own Machine Dealer listing and saved identity alongside the stock Platform Trailer.

The launcher compiler links the shared asset reader and then applies the modules in this order.

1. `quarry_rig.json` adds the model, controls, collision, and model selection for the Quarry trailer.
2. `quarry_purchase.json` adds the purchase path and distinct saved identity.
3. `quarry_side_dump_capture.json` registers a native cargo bed per trailer and lets the stock parcel solver capture material.
4. `quarry_discharge.json` releases cargo through the native world parcel system while the tub is tipped.
5. `quarry_fill.json` shows a dirt pile in the tub and animates it using the trailer's captured cargo volume.
6. `quarry_store.json` adds the separate dealer listing and artwork.

Copy this directory to a build directory and extract `Quarry_Side_Dump.glb` and `Quarry_Side_Dump_Store_Card.png` from `Mods/sidedump.zip` beside the JSON files. Pass the six JSON files with repeated `--dump-module` options as shown in the [composition guide](../README.md).

Quarry v0.1.4 fits stock fifth-wheel clearances and binds its own light layout. The model can be rebuilt with the original authoring and conversion scripts in `Model/`.

Quarry v0.1.5 bolts the left hinge pins to two chassis crossmembers. Saddles
welded to the tub carry the left hinge sleeves and rest on rubber pads on the
right in the transport position. During a tip, the side walls, floor and end
plates follow the hinge while the chassis retains its transport height.

Quarry v0.1.6 tips the tub to 70°. The discharge threshold remains 31.32°,
and the release point follows the left edge of the tub. The visible pile
rises as material is captured and falls as the trailer empties.

To reproduce the v0.1.6 model, start with `Quarry_Side_Dump.glb` from v0.1.5.
Run `Model/add_cargo_display.py` with the v0.1.5 file and a new output path.
Then run `Model/set_tip_metadata.py` with that output and the path for the
final GLB. Both scripts take the source path followed by the output path.

In v0.1.7, the pads sit at the wheel contact plane with the trailer
unhitched. The native landing-leg node raises the pads by 0.42 m on hitch.
Run `Model/set_landing_legs.py` on the v0.1.6 GLB to update its leg geometry.

In v0.1.8, the chassis collider follows the frame rails and crossmembers.
All four red rear lenses respond to the tail and brake lights. The white
lenses turn on when the attached tractor selects reverse. Two telescoping
hydraulic cylinders follow the bed through its full tilt.

Run `Model/add_hydraulic_cylinders.py` with the v0.1.7 GLB and an output path
to build the v0.1.8 model.
