# Groundwork Mod Launcher

A portable Windows x64 launcher for **Groundwork Simulator 0.1.4.8** single-player mods.

[GitHub releases](https://github.com/Set5dot0/groundwork-mod-loader/releases) · [Launcher source](Source/) · [Combined patch source](Composition/)

| Launcher option | Included version | Where to find it |
| --- | --- | --- |
| Menu Map Selector | 0.3.3 | New Game map menu |
| Titan Canyon | 0.36 | New Game map menu |
| Silverpine Reach | 2.4 | New Game map menu, Old Survey Trail |
| Railway Shuttle | 0.2.8 | New Game map menu, MAIN MAP v2 Perimeter Railway (Loading Stops) and two quarry entries |
| Paydirt Slots | 0.1.2 | Machine Dealer, €1,000 |
| Orange Lambo | 0.1.2 campaign | Machine Dealer, €100,000 |
| Ready-Set-Gas Semi | 0.3.0 | Machine Dealer, Ready-Set-Gas Semi |
| Quarry Side Dump | 0.1.2 | Machine Dealer, €34,000 |

The eight toggles work in one installation. Railway Shuttle, Paydirt Slots, Orange Lambo, Ready-Set-Gas Semi and Quarry Side Dump use combined executable patches when selected together. The two custom maps and Railway Shuttle enable Menu Map Selector automatically.

## Run the launcher

1. Extract the complete v0.2.8 ZIP. Keep `Mods` and `Tools` beside `Groundwork Mod Launcher.exe`.
2. Close the game, open the launcher and select your Steam installation. Browse to its `game.exe` if detection misses it.
3. Choose mods and click **Play Groundwork**. **Apply** switches the mod files and saves your choices. **Play Vanilla** restores the verified stock executable and removes the managed mod files, with your choices available for next time.
4. Use an appropriate single-player save. Start a new slot for a custom map. Re-enable that map before opening the matching save.

Railway Shuttle includes both quarry maps. It builds Loading Stops from either verified MAIN MAP v2 revision, including the revised map with hash beginning `7b6952967f08`. Existing verified Loading Stops maps are retained for current saves. Other stock-map revisions retain the two quarry maps as a fallback. Sound starts automatically when No. 17 loads, including when you launch from Steam after applying Railway Shuttle. Press **0** on the top number row while in the cab to blow the whistle. **Open Save Editor** starts the separate Save Editor v0.1.0.

Ready-Set-Gas Semi is a separate 45-foot, 25,000 L diesel tanker in the Machine Dealer. The stock 4,000 L Fuel Trailer is also available. Back a TT-64, TT-44C or TT-66 up to the kingpin and press **G** to attach. Fuel Trailers bought with the earlier replacement build return to stock and can lose saved fuel above 4,000 L.

Buy Quarry Side Dump from its own Machine Dealer listing alongside the original Platform Trailer. Hitch it to a compatible semi tractor. The trailer holds up to 22 m³ of loose material. Stop and engage the parking brake before using **Trailer loading toggle** to tip the bed to the left.

Trailers bought through the v0.2.5 Platform Trailer listing keep their Platform identities in existing saves. Unload those trailers in v0.2.5 before upgrading to recover any stored material.

The release ZIP also includes Model Spawner v0.3 and Sandbox Controls v0.1 in `Extras/Legacy`, with their original instructions for the supported **0.1.3.3** builds.

Supported patches are pinned to exact 0.1.4.8 game files. If Steam replaces them in an update, a new game build needs its own mod patches. Clear earlier `--map` and `--no-menu` Steam launch options.

## Build from source

With Go 1.24 or newer on Windows x64, run these commands from the repository root.

```powershell
cd Source
go build -trimpath -buildvcs=false -ldflags "-s -w -H windowsgui" -o "../Groundwork Mod Launcher.exe" .
```

Copy `Mods` and `Tools` from an extracted v0.2.8 package beside the executable. The [composition guide](Composition/README.md) covers rebuilding the multi-mod patches from your game installation and the original mod packages. The [railway audio source](RailwayAudio/) covers the automatic sound bridge and sound player.
