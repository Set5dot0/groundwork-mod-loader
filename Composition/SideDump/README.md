# Quarry Side Dump composition

These modules target the exact Windows Groundwork Simulator 0.1.4.8 executable. The trailer uses the native Platform dealer slot, fifth wheel and save identity.

The launcher compiler links the shared asset reader and then applies the modules in this order.

1. `quarry_side_dump_foundation.json` adds the model, six-wheel geometry, visual tilt, collision, controls and spawn defaults.
2. `quarry_side_dump_capture.json` registers a separate native cargo bed per trailer and lets the stock parcel solver capture material.
3. `quarry_discharge.json` releases cargo through the native world parcel system while the tub is tipped.

Copy this directory to a build directory and extract `Quarry_Side_Dump.glb` from `Mods/sidedump.zip` beside the JSON files. The model manifest verifies the original asset hash. Pass the three JSON files with repeated `--dump-module` options to `Composition/build_profile_deltas.py`. Use `--profile dump` for the two standalone variants or add `-dump` to an existing combination.
