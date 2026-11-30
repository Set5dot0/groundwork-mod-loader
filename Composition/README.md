# Combined profile source

The profile builder uses the 0.1.4.7 Menu Map Selector v0.3.2 executable
as the base for the four combinations of Railway Shuttle v0.2.6, Paydirt
Slots v0.1.0 and Orange Road Coupe Campaign. It checks the SHA-256 of
the base and each embedded model, checks the original bytes at each hook
and generates a reversible delta. The delta references the existing mod
ZIP assets by filename and SHA-256.

Use Python 3.11 or newer, GCC and GNU binutils on x86-64 Linux or WSL.
Extract Paydirt Slots and Orange Road Coupe to separate folders. The
builder reads the Railway Shuttle ZIP directly. Supply a copy of your
own Groundwork Simulator 0.1.4.7 game.exe with Menu Map Selector v0.3.2
already applied.

```sh
python3 -B build_profile_deltas.py \
  --selector-exe /path/to/selector/game.exe \
  --stock-exe /path/to/stock/game.exe \
  --railway-zip /path/to/railway.zip \
  --slots /path/to/extracted/slots \
  --coupe /path/to/extracted/coupe \
  --output profiles \
  --profile rail-slots --profile rail-coupe \
  --profile slots-coupe --profile rail-slots-coupe
```

The builder uses temporary space for model compilation. Pass
`--railway-assets /path/to/extracted/railway` to reuse existing model
files after verification.
`--stock-exe` adds a second Slots+Coupe variant for a stock installation.

The single-product profiles come from the original mod packages.
The `dealer` and `vehicles` sources implement shared shop entries,
purchases, delivery, and two products using distinct save identities.
The shared reader resolves both product model paths and Railway
assets. Railway reserves Shift+F6 and Shift+F7 for Paydirt's panel in
combined builds.

Reconstruct and verify the output hashes without writing game files.

```sh
python3 -B verify_profile_deltas.py \
  --selector-exe /path/to/selector/game.exe \
  --archive /path/to/railway.zip \
  --archive /path/to/slots.zip \
  --archive /path/to/coupe.zip \
  profiles/*.json
```
