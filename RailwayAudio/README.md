# Automatic Railway Sound

The four railway profiles call the audio bridge from the existing native train telemetry publisher. The bridge launches the windowless sound player once per game process when No. 17 is active. The player attaches to that process, validates the executable and reads the train's movement and camera data. It mutes stale or inactive telemetry and exits when the game closes.

## Build the patch profiles

Use Python 3, GCC and GNU binutils on x86-64 Linux or WSL. From the repository root with the release's `Mods` folder in place, pass your own stock 0.1.4.7 executable and a copy patched with Menu Map Selector v0.3.2.

```sh
python3 RailwayAudio/build_railway_audio_profiles.py \
  --original /path/to/stock/game.exe \
  --selector /path/to/selector/game.exe \
  --railway Mods/railway.zip --paydirt Mods/paydirt.zip --coupe Mods/coupe.zip \
  --compatibility Mods/Compatibility --output Mods/RailwayAudio/profiles.json
```

The sound player uses the existing Railway WAVs. Build it with a .NET Framework C# compiler using the two C# files in this folder.

```powershell
csc /target:winexe /platform:x64 /optimize+ /reference:System.Runtime.Serialization.dll /reference:System.Xml.dll /out:Mods/RailwayAudio/RailwaySound.exe RailwayAudio/RailwaySound.cs RailwayAudio/RailwaySoundEntry.cs
```

If you rebuild either file, set its SHA-256 in the launcher's `Source/railway_audio_checksums.go` before compiling.
