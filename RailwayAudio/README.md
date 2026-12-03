# Automatic Railway Sound

Outdoors, steady steam and coasting air use a separate 4–14 m fade from the chimney. The cab retains its local steam mix.

The railway profiles call the audio bridge from the walking telemetry path and both camera paths. The bridge starts the windowless sound player when No. 17 is active. While the train is active, it checks the player every two seconds and retries after a failed launch or an unexpected exit. The player attaches to that process, validates the executable and reads the train's movement and camera data. It mutes stale or inactive telemetry and exits when the game closes.

## Build the patch profiles

Use Python 3, GCC and GNU binutils on x86-64 Linux or WSL. From the repository root with the release's `Mods` folder in place, pass your own stock 0.1.4.8 executable and a copy patched with Menu Map Selector v0.3.4. Generate the 15 Railway combinations first using `Composition/build_profile_deltas.py`, with `--symbols` set to the directory passed below. Save the selector-based Railway linker symbol report in that directory as `rail-only.json`.

```sh
python3 RailwayAudio/build_railway_audio_profiles.py \
  --original /path/to/stock/game.exe \
  --selector /path/to/selector/game.exe \
  --railway Mods/railway.zip --paydirt Mods/paydirt.zip --coupe Mods/coupe.zip \
  --tanker Mods/tanker.zip --side-dump Mods/sidedump.zip \
  --symbols /path/to/profile/symbols \
  --compatibility Mods/Compatibility --output Mods/RailwayAudio/profiles.json
```

Pass `--verify Mods/RailwayAudio/profiles.json` in place of `--output` to
reconstruct all 16 patched executables and verify that the patches reverse.
Verification checks that all three telemetry calls reach the same audio bridge,
checks the PE checksum and requires adjacent image sections.
The preceding writable section includes the sound player's reserved state up to
the first byte of the added audio code section.

The updated Quarry trailers have 24 additional Railway profiles. Generate their main manifests and linker symbols with `Composition/build_profile_deltas.py`, then build the audio manifest from the release archives.

```sh
python3 RailwayAudio/build_railway_audio_profiles.py \
  --original /path/to/stock/game.exe --selector /path/to/selector/game.exe \
  --railway Mods/railway.zip --paydirt Mods/paydirt.zip --coupe Mods/coupe.zip \
  --tanker Mods/tanker.zip --quarry-trailers Mods/hopper.zip \
  --compatibility /path/to/profiles --symbols /path/to/symbols \
  --output railway-audio.json
```

Run the command again with `--verify railway-audio.json` to check all 24 outputs and restore their original hashes. The verified manifest belongs at the root of `Mods/quarry-combinations.zip`.

Use `--side-dump` for the original Side Dump profiles or `--quarry-trailers` for the updated trailer profiles. Include `--tanker` to build the corresponding combinations with Ready-Set-Gas. Repeat `--profile NAME` to build a subset, for example `--profile rail-hopper --profile rail-hopper-dump`. Pass the same profile options when verifying a subset manifest.

The sound player uses the existing Railway WAVs. Build it with a .NET Framework C# compiler using the two C# files in this folder.

```powershell
csc /target:winexe /platform:x64 /optimize+ /reference:System.Runtime.Serialization.dll /reference:System.Xml.dll /out:Mods/RailwayAudio/RailwaySound.exe RailwayAudio/RailwaySound.cs RailwayAudio/RailwaySoundEntry.cs
```

If you rebuild the companion executable or the original `Mods/RailwayAudio/profiles.json`, update its SHA-256 in `Source/railway_audio_checksums.go`. If you rebuild `Mods/quarry-combinations.zip`, update `Source/quarry_matrix_checksum.go` with the new archive checksum before compiling the launcher.
