# Combined profile source

Build the current Quarry Hopper and Quarry Side Dump using the [Quarry trailer build instructions](Hopper/BUILD.md). The `hopper`, `factory-dump`, and `hopper-dump` profiles build the current trailers for stock and Menu Map Selector game executables. The legacy Side Dump combinations below use `--profile dump` and its combinations.

The profile builder composes Railway Shuttle v0.2.11, Paydirt Slots v0.1.17,
Orange Lambo v0.1.27, Ready-Set-Gas Semi v0.3.19 and Quarry Side Dump v0.1.22
for Groundwork Simulator 0.1.4.8.
It checks the hash of the base executable and each embedded model, checks
the original bytes at each hook and generates a reversible delta. Each delta
references the existing mod ZIP assets by filename and SHA-256.

Use Python 3.11 or newer, GCC and GNU binutils on x86-64 Linux or WSL.
Extract Paydirt Slots and Orange Lambo to separate folders. The builder reads
the Railway Shuttle and Ready-Set-Gas Semi ZIPs directly. Railway profiles
use a copy of your Groundwork Simulator 0.1.4.8 game.exe with Menu Map
Selector v0.3.4 applied. Pass `--stock-exe` to include a stock variant in
each profile without Railway.

```sh
python3 -B build_profile_deltas.py \
  --selector-exe /path/to/selector/game.exe \
  --stock-exe /path/to/stock/game.exe \
  --railway-zip /path/to/railway.zip \
  --slots /path/to/extracted/slots \
  --coupe /path/to/extracted/coupe \
  --tanker-zip /path/to/tanker.zip \
  --output profiles \
  --symbols symbols \
  --profile rail-slots --profile rail-coupe \
  --profile slots-coupe --profile rail-slots-coupe \
  --profile slots-tanker --profile coupe-tanker \
  --profile slots-coupe-tanker --profile rail-tanker \
  --profile rail-slots-tanker --profile rail-coupe-tanker \
  --profile rail-slots-coupe-tanker
```

The builder uses temporary space for model compilation. Pass `--staging` to
use another filesystem or `--railway-assets /path/to/extracted/railway` to
reuse existing model files after verification. The automatic Railway Sound
builder reads the `--symbols` output for new Railway combinations.

DealerResale matches saved Orange Lambo and Paydirt identities to their showroom rows for the normal sale flow.

The single-product profiles come from the original mod packages.
The `dealer` and `vehicles` sources implement shared shop entries,
purchases, delivery, and two products using distinct save identities.
The shared reader resolves all model paths. The Lambo exhaust and caliper modules run whenever a profile includes Orange Lambo. When Paydirt Slots and Orange Lambo are enabled together, their hitch visuals share one native entry point. The tanker module supplies its
capacity, semi-trailer rig, fifth-wheel and fuel quote changes. Railway
reserves Shift+F6 and Shift+F7 for Paydirt's panel in combined builds.

For Quarry Side Dump, copy the `Composition/SideDump` source folder to a
build directory. Extract `Quarry_Side_Dump.glb` from `Mods/sidedump.zip` beside the
module JSON files. Pass the modules in this order.

1. `--dump-module /path/to/SideDump/quarry_rig.json`
2. `--dump-module /path/to/SideDump/quarry_purchase.json`
3. `--dump-module /path/to/SideDump/quarry_side_dump_capture.json`
4. `--dump-module /path/to/SideDump/quarry_discharge.json`
5. `--dump-module /path/to/SideDump/quarry_fill.json`
6. `--dump-module /path/to/SideDump/quarry_store.json`

Append `-dump` to a combination to include Quarry Side Dump. Use
`--profile dump` to build its standalone stock and selector variants.

With both distinct trailers selected, the builder uses `SharedTrailers/`
for the native delivery and rendering entry points shared by both mods.
Single-trailer profiles use the individual module hooks. Both trailers use the player collision source in `SharedTrailers/collision/`.

Reconstruct and verify the output hashes without writing game files.

```sh
python3 -B verify_profile_deltas.py \
  --selector-exe /path/to/selector/game.exe \
  --archive /path/to/railway.zip \
  --archive /path/to/slots.zip \
  --archive /path/to/coupe.zip \
  --archive /path/to/tanker.zip \
  --archive /path/to/sidedump.zip \
  profiles/*.json
```

DealerThumbnails draws the bundled mod artwork through the game’s native UI geometry in the list and details pane. Each profile includes thumbnails for its enabled products. Use `--profile slots`, `--profile coupe`, `--profile tanker` or `--profile dump` for the single-product profiles.

The shared Machine Transport preview source is in `Transport/`.
Each profile includes the identity matchers for its enabled vehicle mods.
