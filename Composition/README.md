# Groundwork Simulator 0.1.4.9 native profiles

The Windows x64 launcher applies each enabled combination to a verified stock executable or the matching Menu Map Selector executable. The native profiles share model assets, dealer rows, Machine Transport previews, and trailer collision and delivery handling where their combinations overlap.

## Rebuild the profiles

Use Python 3.11 or later, GCC, and GNU binutils on x86-64 Linux or WSL. Use the original `Mods` directory from the v0.2.74 launcher for the source archives. The compatibility data in this release pins the exact supported stock and selector executables. The selector must be built for Groundwork Simulator 0.1.4.9 with Menu Map Selector v0.3.5 first. If you cloned this repository, extract the two trailer models from the v0.2.74 assets before building.

```bash
unzip -p /path/to/v0.2.74/Mods/hopper.zip Quarry_Hopper.glb > Hopper/Quarry_Hopper.glb
unzip -p /path/to/v0.2.74/Mods/hopper.zip Quarry_Side_Dump.glb > SideDump/Model/Quarry_Side_Dump.glb
```

```bash
python3 -B build_0_1_4_9.py \
    --stock-exe /path/to/0.1.4.9/game.exe \
    --selector-exe /path/to/selector/game.exe \
    --baseline-mods /path/to/v0.2.74/Mods \
    --output build/profiles --symbols build/symbols
```

Use `--profile tanker-hopper` to build a single selection or repeat `--profile` for several selections. The compiler checks every modified game byte, model digest, relocation overlap, and PE layout. Each manifest stores reversible edits and exact input and output digests. Supply the exact stock map in the game folder when applying Railway Shuttle.

Run `verify_profile_deltas.py` against each manifest and its corresponding stock or selector executable. The archive inputs are `railway.zip`, `paydirt.zip`, `coupe.zip`, `tanker.zip`, and `hopper.zip`. Then build Railway Sound profiles using the new Menu Map Selector manifest and the symbols generated with the native profiles. See [Railway audio build instructions](../RailwayAudio/README.md).

Use your own original game executable with the packaged source archives, profile manifests, and model assets. See [the Quarry model build notes](Hopper/BUILD.md) for editing or recreating the two trailer meshes.
