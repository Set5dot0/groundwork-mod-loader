# Quarry Side Dump composition

These modules target the exact Windows Groundwork Simulator 0.1.4.8 executable. Quarry Side Dump has its own Machine Dealer listing and saved identity alongside the stock Platform Trailer.

The launcher compiler links the shared asset reader and then applies the modules in this order.

1. `quarry_rig.json` adds the model, controls, collision, and model selection for the Quarry trailer.
2. `quarry_purchase.json` adds the purchase path and distinct saved identity.
3. `quarry_side_dump_capture.json` registers a native cargo bed per trailer and lets the stock parcel solver capture material.
4. `quarry_discharge.json` releases cargo through the native world parcel system while the tub is tipped.
5. `quarry_store.json` adds the separate dealer listing and artwork.

Copy this directory to a build directory and extract `Quarry_Side_Dump.glb` and `Quarry_Side_Dump_Store_Card.png` from `Mods/sidedump.zip` beside the JSON files. Pass the five JSON files with repeated `--dump-module` options as shown in the [composition guide](../README.md).
