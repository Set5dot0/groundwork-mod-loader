# Combined profile source

Groundwork Mod Launcher builds native profiles for Groundwork Simulator 0.1.4.8 on Windows x64. Each profile includes the selected models, dealer rows, Machine Transport previews and native behavior. Quarry Hopper and Quarry Side Dump can run alongside Railway Shuttle v0.2.11, Paydirt Slots v0.1.17, Orange Lambo v0.1.27 and Ready-Set-Gas Semi v0.3.19. Titan Canyon uses the Menu Map Selector executable.

## Build the 45 mixed Quarry profiles

Run these commands in Bash from the release's `Composition` directory on x86-64 Linux or WSL. Use Python 3.11 or later, GCC and GNU binutils. Keep the release's `Mods` folder next to `Composition`. Supply your own original game executable and a second copy with Menu Map Selector v0.3.4 applied.

```bash
mods=../Mods
stock=/path/to/original/game.exe
selector=/path/to/selector/game.exe
build=build-quarry
mkdir -p "$build/inputs/paydirt" "$build/inputs/coupe"
unzip -qo "$mods/paydirt.zip" -d "$build/inputs/paydirt"
unzip -qo "$mods/coupe.zip" -d "$build/inputs/coupe"

mapfile -t names < <(python3 -B -c 'from build_profile_deltas import MIXED_QUARRY_PROFILES; print(*MIXED_QUARRY_PROFILES, sep="\n")')
profile_args=()
for name in "${names[@]}"
do
    profile_args+=(--profile "$name")
done
python3 -B build_profile_deltas.py \
    --stock-exe "$stock" --selector-exe "$selector" \
    --railway-zip "$mods/railway.zip" --tanker-zip "$mods/tanker.zip" \
    --slots "$build/inputs/paydirt" --coupe "$build/inputs/coupe" \
    --output "$build/profiles" --symbols "$build/symbols" "${profile_args[@]}"
```

The 45 names combine each of the 15 nonempty subsets of `rail`, `slots`, `coupe` and `tanker` with `hopper`, `dump` or `hopper-dump`. For example, `--profile slots-tanker-hopper` builds those three products. The 24 Railway profiles require the selector. The other 21 profiles each have an original-game variant and a selector variant, for 66 executable hashes in total. For a build with only Quarry trailers, see [Quarry model and standalone build instructions](Hopper/BUILD.md).

The compiler verifies each embedded asset and the original bytes at every modified game entry point. It records the changes and model digests in reversible deltas. Use `--staging /path/to/scratch` to choose a temporary filesystem and `--railway-assets /path/to/extracted/railway` to reuse previously extracted Railway assets.

## Verify and package

The released `hopper.zip` supplies the two updated Quarry GLBs. The other native model assets come from their respective mod packages. Verify all selector variants and all 21 stock variants with the same inputs the launcher will use.

```bash
assets=(--archive "$mods/railway.zip" --archive "$mods/paydirt.zip"
        --archive "$mods/coupe.zip" --archive "$mods/tanker.zip" --archive "$mods/hopper.zip")
python3 -B verify_profile_deltas.py --game-exe "$selector" "${assets[@]}" "$build"/profiles/*.json

stock_profiles=()
for name in "${names[@]}"
do
    if [[ $name != rail-* ]]
    then
        stock_profiles+=("$build/profiles/$name.json")
    fi
done
python3 -B verify_profile_deltas.py --game-exe "$stock" "${assets[@]}" "${stock_profiles[@]}"
```

Build and replay the automatic Railway audio transitions using the same 24 Railway symbol reports. Then pack the 45 native manifests and the audio manifest together.

```bash
audio_args=(--original "$stock" --selector "$selector"
            --railway "$mods/railway.zip" --paydirt "$mods/paydirt.zip"
            --coupe "$mods/coupe.zip" --tanker "$mods/tanker.zip" --quarry-trailers "$mods/hopper.zip"
            --compatibility "$build/profiles" --symbols "$build/symbols")
python3 -B ../RailwayAudio/build_railway_audio_profiles.py "${audio_args[@]}" --output "$build/railway-audio.json"
python3 -B ../RailwayAudio/build_railway_audio_profiles.py "${audio_args[@]}" --verify "$build/railway-audio.json"
python3 -B Hopper/pack_combinations.py --profiles "$build/profiles" --audio "$build/railway-audio.json" \
    --mods "$mods" --output "$mods/quarry-combinations.zip"
```

The packer checks the assets for each profile against the release's mod ZIPs and confirms that each audio transition uses its matching Railway executable. Set `quarryCombinationsChecksum` in `Source/quarry_matrix_checksum.go` to the printed archive SHA-256 before compiling the launcher. Original mod packages and compatibility manifests also provide recovery for existing installations.

## Shared game behavior

`CombinedDealer` handles the quarry purchase and saved trailer identities. `SharedTrailers` routes tanker and quarry delivery, rendering and player collision. `DealerThumbnails` and `Transport` provide dealer artwork and Machine Transport previews for the enabled products. `DealerResale` matches Orange Lambo and Paydirt purchases to their showroom rows. With both enabled, their hitch visuals use a shared native entry point. The tanker keeps its own fuel capacity and fifth-wheel rig. Railway combinations keep Shift+F6 and Shift+F7 for Paydirt's panel when Paydirt is enabled.

Profiles that contain other mods alone can still be built with the corresponding names, such as `--profile rail-slots-coupe-tanker`. The original assets and module inputs for those products come from their public mod archives. [Railway audio build instructions](../RailwayAudio/README.md)
