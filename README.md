# Groundwork Mod Launcher v0.2.32

A portable launcher for **Groundwork Simulator 0.1.4.8 on Windows x64**. Use it to install and combine mods for single-player saves.

[Download the full v0.2.32 ZIP](https://github.com/Set5dot0/groundwork-mod-loader/releases/download/v0.2.32-r1/Groundwork_Mod_Launcher_v0.2.32.zip) · [Release notes](https://github.com/Set5dot0/groundwork-mod-loader/releases/tag/v0.2.32-r1)

## Install and play

1. Close Groundwork Simulator. Extract the entire ZIP to a folder and keep `Mods` and `Tools` beside `Groundwork Mod Launcher.exe`.
2. Open the launcher. Click **Detect Steam** or browse to `game.exe` in the game’s Steam installation.
3. Choose the mods you want and click **Play Groundwork**. To launch from Steam, click **Apply** first.
4. Start a new single-player slot for a custom map. Enable the matching map and mods before reopening a modded save.

**Play Vanilla** restores the verified original `game.exe`, removes the managed mod files, and starts the game. **Open Save Editor** opens the bundled Groundwork Save Editor v0.1.0.

Clear earlier `--map` or `--no-menu` options in Steam before launching. This bundle supports the verified Windows 0.1.4.8 game build. Later game executables need matching patches.

## Included mods

| Mod | Version | Where to find it |
| --- | --- | --- |
| Menu Map Selector | v0.3.4 | Custom maps in **New Game** |
| Titan Canyon | v0.36 | **New Game**, Titan Canyon |
| Silverpine Reach | v2.6 | **New Game**, Silverpine Reach v2.6 — The Old Survey Trail |
| Railway Shuttle | v0.2.11 | **New Game**, MAIN MAP v2 – Perimeter Railway (Loading Stops) or one of the two quarry maps |
| Paydirt Slots | v0.1.7 | **Machine Dealer**, Paydirt Slot Machine, €1,000 |
| Orange Lambo | v0.1.13 | **Machine Dealer**, Orange Lambo, €1,000,000 |
| Ready-Set-Gas Semi | v0.3.6 | **Machine Dealer**, Ready-Set-Gas Semi, €35,000 |
| Quarry Side Dump | v0.1.8 | **Machine Dealer**, Quarry Side Dump, €34,000 |

The eight mods can run together. Titan Canyon, Silverpine Reach, and Railway Shuttle enable Menu Map Selector automatically.

## What’s in v0.2.32

The playable packages include asset terms for SetAName’s original work. The Ready-Set-Gas tanker uses the bundled game-ready model. [Asset license](ASSET_LICENSE.txt)

- **Menu Map Selector.** The standalone installer can restore from the launcher’s verified stock backup. Existing saves use the map’s installed filename.
- **Silverpine Reach.** The launcher installs only v2.6. The four former gravel pads have rounded slopes and blended grass and rock. Three road stretches have muddy ruts and washouts. The fuel and delivery bays remain level.
- **Paydirt Slots.** Bet €500, €2,500, or €5,000. Aim at the cabinet to see **Play Slots**, then press **E**. **Leave cabinet** or **Esc** places you in front of the cabinet, facing it. The standalone installer preserves files shared with the launcher.
- **Dealer and Machine Transport.** Orange Lambo, Paydirt Slots, Ready-Set-Gas Semi, and Quarry Side Dump have their own dealer thumbnails and show their own names and placement previews in Machine Transport.
- **Orange Lambo.** The dealer price is €1,000,000 and the listed weight is 1,950 kg. Stronger service braking targets a 25% reduction in stopping time from the same speed. The lights line up with the lamp housings. Closed mesh surfaces cover visible gaps in the rear vents and around the taillights. Stronger window tint, seats lowered by 75 mm, firmer suspension, and a 120 km/h forward speed limit. The V10 sound follows throttle and speed.
- **Railway Shuttle.** Speed changes ramp smoothly. The driver exits onto the deck at bridge crossings and stays seated through rendering gaps. Rails, bridge decks, and supports have collision. The bridges and their hitboxes allow more road clearance at West Road, South Meadows, West Highline, and West Slope. Sound starts automatically when No. 17 loads. Press **0** on the top keyboard row while in the cab to blow the whistle.
- **Ready-Set-Gas Semi.** The 45-foot tanker holds 25,000 L of diesel. The three middle rear markers keep marker brightness when braking. A frame crossbar supports them, and the ladder posts mount to the frame, tank, and catwalk. Back a TT-64, TT-44C, or TT-66 to the kingpin and press **G** to hitch.
- **Quarry Side Dump.** The inner rear lights work with the tail and brake controls. The reverse lights follow the attached tractor’s gear. Hydraulic cylinders follow the tub, and frame collisions follow the chassis. The 22 m³ bed rests on the chassis, tips independently up to 70°, and shows its dirt load as it fills and empties. Hitch to a compatible semi tractor. Stop, engage the parking brake, and use **Trailer loading toggle** to tip to the left.

Launcher updates keep your Railway Sound volume, whistle key, and custom audio directory. Disabling a mod keeps pre-existing maps and support files used by the standalone Orange Lambo and Paydirt installers.

The landing feet on both semi-trailers extend to wheel level when parked and retract when hitched.

## Existing saves

Silverpine Reach saves made on v2.4 still use that map file. The launcher leaves existing v2.4 copies in the game folder for those saves. Choose v2.6 under **New Game** for the updated terrain.

The launcher keeps existing verified Loading Stops maps available to their saves and can build the route from either supported revision of MAIN MAP v2. Its two quarry maps are also available.

Existing trailers bought under the separate Ready-Set-Gas Semi and Quarry Side Dump listings use the updated models when you load their saves. If a previously purchased tanker disappeared, try a save copy that still contains the trailer.

Fuel Trailers bought in the earlier Ready-Set-Gas replacement build load as stock Fuel Trailers and can lose fuel above 4,000 L. Quarry trailers bought through the v0.2.5 Platform Trailer listing keep that identity. If upgrading directly from that build, unload those trailers in v0.2.5 to recover their stored material.

## Build from source

The v0.2.32-r1 GitHub tag contains the source for the v0.2.32 Windows build. With Go 1.24 or newer on Windows x64, run these commands from the repository checkout or the release’s source archive.

```powershell
cd Source
go build -trimpath -buildvcs=false -ldflags "-s -w -H windowsgui" -o "../Groundwork Mod Launcher.exe" .
```

Extract `Mods` and `Tools` from the named Windows ZIP and keep them beside the executable. See the [composition guide](Composition/README.md) and [Railway Sound source](RailwayAudio/).

Model Spawner v0.3 and Sandbox Controls v0.1 are included in `Extras/Legacy` with their original instructions for supported 0.1.3.3 builds.
