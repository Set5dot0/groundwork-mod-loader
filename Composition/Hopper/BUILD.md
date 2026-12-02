# Quarry trailer profiles

The Quarry models and runtime target Groundwork Simulator 0.1.4.8 on Windows x64. Run the commands below from the bundled `Composition` directory on x86-64 Linux or WSL. Native builds use Python 3.11 or later, GCC and GNU binutils. Regenerating model geometry and textures also requires NumPy, Pillow and SciPy.

The release includes the tested Hopper at `Hopper/Quarry_Hopper.glb` and Side Dump at `SideDump/Model/Quarry_Side_Dump.glb`. A source checkout can use the identical model files from `Mods/hopper.zip` in the release. Their SHA-256 digests are listed below.

| Model | SHA-256 |
| --- | --- |
| Quarry Hopper | `eb6f1199997edf13ed56d3319ac4027e9feab5c161134d7aed4207cbae51d8ea` |
| Quarry Side Dump | `0e598442ed714569d92238c818fbe674e251a5b0647dd97907918531f6168eac` |

To regenerate the models, extract the original Side Dump donor from `Mods/sidedump.zip`, build the marked Hopper and add the material-specific load surfaces to both trailers.

```sh
unzip -p ../Mods/sidedump.zip Quarry_Side_Dump.glb > /tmp/Quarry_Side_Dump.glb
python3 Hopper/build_hopper_model.py /tmp/Quarry_Side_Dump.glb /tmp/Quarry_Hopper_geometry.glb
python3 Hopper/texture_hopper.py /tmp/Quarry_Hopper_geometry.glb /tmp/Quarry_Hopper_textured.glb
python3 Hopper/mark_hopper.py /tmp/Quarry_Hopper_textured.glb /tmp/Quarry_Hopper_marked.glb
python3 QuarryCargo/build_cargo_models.py /tmp/Quarry_Hopper_marked.glb /tmp/Quarry_Side_Dump.glb \
    Hopper/Quarry_Hopper.glb SideDump/Model/Quarry_Side_Dump.glb
```

The texture pass generates and embeds the finish maps as PNG images, which the game can decode. The marking pass uses the plate and decal artwork in Hopper/Markings.

The dealer preview uses the baked artwork in HopperDealer/hopper_rectangles.inc. If you replace the transparent store render, regenerate the rectangles with the following command.

```sh
python3 HopperDealer/prepare_hopper_art.py Hopper/Quarry_Hopper_Store_Card.png
```

Build the three trailer selections from an original game executable and a copy with Menu Map Selector v0.3.4 installed. They produce six native executable variants. A mixed profile such as `tanker-hopper-dump` also includes the other selected products. The [combined profile instructions](../README.md) cover all 45 mixed selections and their separate package.

```sh
for profile in hopper factory-dump hopper-dump
do
    python3 -B build_profile_deltas.py --profile "$profile" --output profiles --asset-output assets \
        --stock-exe /path/to/original/game.exe \
        --selector-exe /path/to/selector/game.exe
done
python3 -B Hopper/pack_profiles.py --profiles profiles --assets assets --output ../Mods/hopper.zip
```

The standalone packer verifies the model files, writes each shared asset once and prints the checksum for `Source/hopper_checksum.go`. The 45 mixed profiles use these same assets. Finish their package and set `Source/quarry_matrix_checksum.go` as described in the combined profile instructions before building and testing the launcher. Go 1.24 or newer is required.

```sh
cd ../Source
HOPPER_TEST_STOCK=/path/to/original/game.exe HOPPER_TEST_MODS=../Mods HOPPER_TEST_V010=/path/to/0.1.0/Mods/hopper.zip HOPPER_TEST_V011=/path/to/0.1.1/Mods/hopper.zip HOPPER_TEST_V012=/path/to/0.1.2/Mods/hopper.zip HOPPER_TEST_V013=/path/to/0.1.3/Mods/hopper.zip HOPPER_TEST_V014=/path/to/0.1.4/Mods/hopper.zip go test -run TestHopper
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags '-s -w -H=windowsgui' -o '../Groundwork Mod Launcher.exe' .
```

## Combinations with the other public mods

Build a manifest for each nonempty subset of `rail`, `slots`, `coupe`, and `tanker`, in that order, followed by `dump`, `hopper`, or `hopper-dump`. For example, the all-mods profile is `rail-slots-coupe-tanker-hopper-dump`. Use the corresponding published archives and prepared Slots and Coupe sources described in the [composition guide](../README.md). Pass `--symbols symbols` for the Railway Sound build. Railway profiles use the selector image. For each other combination, pass both the stock and selector executables to build both variants.

Use the [Railway Sound builder](../../RailwayAudio/README.md) with `--quarry-trailers ../Mods/hopper.zip` to produce `railway-audio.json` for these 24 Railway profiles. Package that manifest with all 45 combination manifests from the Composition directory.

```sh
python3 Hopper/pack_combinations.py --profiles profiles --audio railway-audio.json \
    --mods ../Mods --output ../Mods/quarry-combinations.zip
```

Set `Source/quarry_matrix_checksum.go` to the resulting SHA-256 and rebuild the launcher. The new archive contains the executable deltas. It obtains the game models from the public mod ZIPs already in the Mods folder.
