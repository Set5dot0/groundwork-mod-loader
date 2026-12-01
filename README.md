# Groundwork Mod Launcher

Paydirt Slots v0.1.5 offers €500, €2,500, and €5,000 bets.

Machine Transport shows the actual placement model and name for Orange Lambo, Paydirt Slots, Ready-Set-Gas Semi and Quarry Side Dump.

Railway Shuttle opens up surveyed road crossings on four bridges. Piers sit outside the road and wider spans use supports on the shoulders. The bridge hitboxes follow the visible support geometry.

Railway Shuttle keeps the driver seated through render gaps and adds native collision for rails, bridge decks and supports on rail maps.

The Machine Dealer shows thumbnails for Orange Lambo, Ready-Set-Gas Semi, Quarry Side Dump, and Paydirt Slots.

Quarry Side Dump v0.1.6 tips to 70° and displays a dirt pile that grows as the bucket fills and shrinks as it empties. The bucket tips independently of the chassis. Your existing Quarry trailer uses the update when you load your save.

Ready-Set-Gas Semi v0.3.4 mounts the three center rear lights on a frame crossbar and secures both ladder posts to the frame, tank, and top catwalk. Existing Ready-Set-Gas trailers use the updated model when you load your save.

A portable Windows x64 launcher for **Groundwork Simulator 0.1.4.8** single-player mods.

[Download v0.2.22](https://github.com/Set5dot0/groundwork-mod-loader/releases/tag/v0.2.22) · [Launcher source](Source/) · [Combined patch source](Composition/)

| Launcher option | Included version | Where to find it |
| --- | --- | --- |
| Menu Map Selector | 0.3.3 | New Game map menu |
| Titan Canyon | 0.36 | New Game map menu |
| Silverpine Reach | 2.4 | New Game map menu, Old Survey Trail |
| Railway Shuttle | 0.2.10 | New Game map menu, MAIN MAP v2 Perimeter Railway (Loading Stops) and two quarry entries |
| Paydirt Slots | 0.1.5 | Machine Dealer, €1,000 |
| Orange Lambo | 0.1.8 campaign | Machine Dealer, €100,000 |
| Ready-Set-Gas Semi | 0.3.4 | Machine Dealer, Ready-Set-Gas Semi |
| Quarry Side Dump | 0.1.6 | Machine Dealer, €34,000 |

The eight toggles work in one installation. Railway Shuttle, Paydirt Slots, Orange Lambo, Ready-Set-Gas Semi and Quarry Side Dump use combined executable patches when selected together. The two custom maps and Railway Shuttle enable Menu Map Selector automatically.

## Run the launcher

Orange Lambo v0.1.8 darkens the cabin glass and lowers both seats by 75 mm. The suspension tuning and 120 km/h forward road speed limit are included.

1. Extract the complete v0.2.22 ZIP. Keep `Mods` and `Tools` beside `Groundwork Mod Launcher.exe`.
2. Close the game, open the launcher and select your Steam installation. Browse to its `game.exe` if detection misses it.
3. Choose mods and click **Play Groundwork**. **Apply** switches the mod files and saves your choices. **Play Vanilla** restores the verified stock executable and removes the managed mod files, with your choices available for next time.
4. Use an appropriate single-player save. Start a new slot for a custom map. Re-enable that map before opening the matching save.

Orange Lambo has a fitted dashboard, cabin trim and a V10 tone that follows speed and throttle. The starter, shifts and tires have separate sounds.

Choose **Leave cabinet** or press **Esc** from the Paydirt Slots panel. The player steps away and stands in front of the cabinet, facing the controls. The normal in-game exit control uses the same placement.

Railway Shuttle includes both quarry maps. Loading Stops builds from either supported MAIN MAP v2 revision, including `7b6952967f08`. An existing verified Loading Stops map remains available to its saves. The two quarry maps are available when the stock map has a different revision. Sound starts automatically when No. 17 loads, including when you launch from Steam after applying Railway Shuttle. Press **0** on the top number row while in the cab to blow the whistle. **Open Save Editor** starts the separate Save Editor v0.1.0.

Ready-Set-Gas Semi is a separate 45-foot, 25,000 L diesel tanker in the Machine Dealer. The stock 4,000 L Fuel Trailer is also available. Back a TT-64, TT-44C or TT-66 up to the kingpin and press **G** to attach. If a previously purchased tanker disappeared, try a save copy that still contains the original trailer record. Fuel Trailers bought with the earlier replacement build return to stock and can lose saved fuel above 4,000 L.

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

Copy `Mods` and `Tools` from an extracted v0.2.22 package beside the executable. The [composition guide](Composition/README.md) covers rebuilding the multi-mod patches from your game installation and the original mod packages. The [railway audio source](RailwayAudio/) covers the automatic sound bridge and sound player.
