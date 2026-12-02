# Quarry trailer profiles

The model and runtime modules are built for Groundwork Simulator 0.1.4.8, Windows x64. Run the following from the bundled Composition directory on x86-64 Linux with Python 3, NumPy, Pillow, SciPy, GCC and GNU binutils.

The release ZIP includes the built models in `Hopper/Quarry_Hopper.glb` and `SideDump/Model/Quarry_Side_Dump.glb`. For a source checkout, copy those files from the ZIP or regenerate them. To regenerate the models, start with the public Side Dump included in this launcher. Build and mark the original hopper, then add material-specific load surfaces to both models.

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

Build the three trailer profiles from your local original game executable and a copy with Menu Map Selector v0.3.4 installed.

```sh
for profile in hopper factory-dump hopper-dump
do
    python3 build_profile_deltas.py --profile "$profile" --output profiles --asset-output assets \
        --stock-exe /path/to/original/game.exe \
        --selector-exe /path/to/selector/game.exe
done
python3 Hopper/pack_profiles.py --profiles profiles --assets assets --output ../Mods/hopper.zip
```

The packer verifies the model files, writes each shared asset once, and prints the checksum of the resulting archive. Update `Source/hopper_checksum.go` with that SHA-256 and rebuild the launcher.

```sh
cd ../Source
HOPPER_TEST_STOCK=/path/to/original/game.exe HOPPER_TEST_MODS=../Mods HOPPER_TEST_V010=/path/to/0.1.0/Mods/hopper.zip HOPPER_TEST_V011=/path/to/0.1.1/Mods/hopper.zip HOPPER_TEST_V012=/path/to/0.1.2/Mods/hopper.zip HOPPER_TEST_V013=/path/to/0.1.3/Mods/hopper.zip HOPPER_TEST_V014=/path/to/0.1.4/Mods/hopper.zip go test -run TestHopper
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags '-s -w -H=windowsgui' -o '../Groundwork Mod Launcher.exe' .
```
