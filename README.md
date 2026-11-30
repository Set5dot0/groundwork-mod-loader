# Groundwork Mod Launcher

A portable Windows x64 launcher for **Groundwork Simulator 0.1.4.7** single-player mods.

[Download the v0.2.3 update ZIP](https://github.com/Set5dot0/groundwork-mod-loader/raw/refs/heads/main/Downloads/Groundwork_Mod_Launcher_Update_v0.2.3.zip) · [Launcher source](Source/) · [Combined patch source](Composition/)

| Launcher option | Included version | Where to find it |
| --- | --- | --- |
| Menu Map Selector | 0.3.2 | New Game map menu |
| Titan Canyon | 0.36 | New Game map menu |
| Silverpine Reach | 2.4 | New Game map menu, Old Survey Trail |
| Railway Shuttle | 0.2.6 | New Game map menu, MAIN MAP v2 Perimeter Railway (Loading Stops) and two quarry entries |
| Paydirt Slots | 0.1.0 | Machine Dealer, €1,000 |
| Orange Lambo | Campaign edition | Machine Dealer, €100,000 |
| Ready-Set-Gas Semi | 0.2.0 | Machine Dealer, Fuel Trailer |

The seven toggles work in one installation. Railway Shuttle, Paydirt Slots, Orange Lambo and Ready-Set-Gas Semi use verified combined executable patches when selected together. The two custom maps and Railway Shuttle enable Menu Map Selector automatically.

## Run the launcher

1. Extract the complete v0.2.3 package, or close the launcher and game and extract the update ZIP into your existing v0.2.1 or v0.2.2 launcher folder. Allow it to replace matching files. If upgrading from v0.2.1, extract the [Orange Lambo package](Downloads/Orange_Lambo_Update_for_v0.2.1.zip) there as well. Keep `Mods` and `Tools` beside `Groundwork Mod Launcher.exe`.
2. Close the game, open the launcher and select your Steam installation. Browse to its `game.exe` if detection misses it.
3. Choose mods and click **Play Groundwork**. **Apply** switches the mod files and saves your choices. **Play Vanilla** restores the verified stock executable and removes the managed mod files, with your choices available for next time.
4. Use an appropriate single-player save. Start a new slot for a custom map. Re-enable that map before opening the matching save.

Railway Shuttle builds its Loading Stops map from the stock MAIN MAP v2 in your installation. Sound starts automatically when No. 17 loads, including when you launch from Steam after applying Railway Shuttle. Press **0** on the top number row while in the cab to blow the whistle. **Open Save Editor** starts the separate Save Editor v0.1.0.

Ready-Set-Gas Semi replaces the Fuel Trailer with a 25,000 L diesel tanker. Back a TT-64, TT-44C or TT-66 up to the kingpin and press **G** to attach. The launcher can switch from the standalone v0.1.0 build when its original backup is still present or from the verified standalone v0.2.0 installation.

The release ZIP also includes Model Spawner v0.3 and Sandbox Controls v0.1 in `Extras/Legacy`, with their original instructions for the supported **0.1.3.3** builds.

Supported patches are pinned to exact 0.1.4.7 game files. If Steam replaces them in an update, a new game build needs its own mod patches. Use a clean original MAIN MAP v2 file for Railway. Clear earlier `--map` and `--no-menu` Steam launch options.

## Build from source

With Go 1.24 or newer on Windows x64, run these commands from the repository root.

```powershell
cd Source
go build -trimpath -buildvcs=false -ldflags "-s -w -H windowsgui" -o "../Groundwork Mod Launcher.exe" .
```

Copy `Mods` and `Tools` from an updated v0.2.3 launcher folder beside the executable. The [composition guide](Composition/README.md) covers rebuilding the multi-mod patches from your game installation and the original mod packages. The [railway audio source](RailwayAudio/) covers the automatic sound bridge and sound player.
