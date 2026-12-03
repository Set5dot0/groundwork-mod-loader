# Groundwork Mod Launcher v0.2.74

A portable launcher for **Groundwork Simulator 0.1.4.8 on Windows x64**. Use it to install and combine mods for single-player saves.

[Download the full v0.2.74 ZIP](https://github.com/Set5dot0/groundwork-mod-loader/releases/download/v0.2.74/Groundwork_Mod_Launcher_v0.2.74.zip) · [Release notes](https://github.com/Set5dot0/groundwork-mod-loader/releases/tag/v0.2.74)

Quarry Hopper and Quarry Side Dump can both buy and sell loads at the Material Factory. Both show different cargo textures for dirt, gravel, rocks, and coarse rocks. With the tractor’s parking brake released, you can tow it while the bottom gate moves.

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
| Railway Shuttle (WIP) | v0.2.23 | **New Game**, MAIN MAP v2 - Perimeter Railway (Earthwork) |
| Paydirt Slots | v0.1.17 | **Machine Dealer**, Paydirt Slot Machine, €1,000 |
| Orange Lambo | v0.1.27 | **Machine Dealer**, Orange Lambo, €1,000,000 |
| Ready-Set-Gas Semi | v0.3.19 | **Machine Dealer**, Ready-Set-Gas Semi, €35,000 |
| Quarry Side Dump | v0.1.23 | **Machine Dealer**, Quarry Side Dump, €34,000 |
| Quarry Hopper | v0.1.5 | **Machine Dealer**, Quarry Hopper, €36,000 |

Select any combination of the included mods. Quarry Hopper and Quarry Side Dump keep their Material Factory and cargo texture features when combined with other vehicles or Railway Shuttle. Titan Canyon and Railway Shuttle enable Menu Map Selector automatically.

## Included changes

The playable packages include asset terms for SetAName’s original work. The Ready-Set-Gas tanker uses the bundled game-ready model. [Asset license](ASSET_LICENSE.txt)

- **Menu Map Selector.** The standalone installer can restore from the launcher’s verified stock backup. Existing saves use the map’s installed filename.
- **Silverpine Reach.** The map is temporarily unavailable in the launcher.
- **Paydirt Slots.** Bet €500, €2,500, or €5,000. Aim at the cabinet to see **Play Slots**, then press **E**. The hitbox follows the cabinet. Press **E** once to exit and step back in front of the machine. With a custom keyboard binding, use **Enter Machine**. The standalone installer preserves files shared with the launcher.
- **Dealer and Machine Transport.** Orange Lambo, Paydirt Slots, Ready-Set-Gas Semi, Quarry Side Dump, and Quarry Hopper have separate listings, names, and thumbnails. Machine Transport uses their own placement previews.
- **Orange Lambo.** The dealer price is €1,000,000 and the listed weight is 1,950 kg. Stronger service braking targets a 25% reduction in stopping time from the same speed. The lights line up with the lamp housings. All four calipers follow suspension travel. The front calipers also follow steering, and the rotors spin independently. Closed mesh surfaces cover visible gaps in the rear vents and around the taillights. Aim at the car for **Enter Lambo**. The refueling prompt calls the car **Lambo**. Rear preload targets about 20 mm more ride height at rest. Front and rear spring rates are 15% higher than in the previous version. It has tinted windows, seats lowered by 75 mm, and a 120 km/h forward speed limit. Exhaust smoke starts at the tailpipes. The V10 sound follows throttle and speed.
- **Railway Shuttle.** Press **E** to board or exit No. 17. Use **W** and **S** to drive, **B** for the parking brake, and **0** for the whistle. Board the stopped caboose at either rear corner and walk through the door. Earthwork blends exposed shoulders into the map's native golden soil and fills dry bridge approaches beneath the sleepers. Outdoors, steady steam hiss and coasting air fade between 4 and 14 metres from the locomotive. Save after moving the train to record its position for the next load.
- **Ready-Set-Gas Semi.** The 45-foot tanker holds 25,000 L of diesel. The three middle rear markers keep marker brightness when braking. A frame crossbar supports them, and the ladder posts mount to the frame, tank, and catwalk. Collision follows the tanker body, including the shell, frame, and service hardware. The front air and electrical sockets are mounted to the frame. Park by a fuel yard pump and use its normal refuel prompt to fill the tanker. To fuel nearby equipment on foot, stand at the rearward valve position on either side. The landing gear sits 0.80 m farther back for tractor clearance. Back a TT-64, TT-44C, or TT-66 to the kingpin and press **G** to hitch. To refuel from the cab, drive a diesel machine beside either side of the tanker and press **A** at the refuel prompt.
- **Quarry Side Dump.** Rectangular rear lamps fit the working tail, brake, turn, and reverse lights. The hydraulic cylinders follow the tub through its 70° tip range with clearance under the floor. Frame collisions follow the chassis. The 50 m³ bed rests on the chassis and tips independently up to 70°. A hatch halfway along the left wall slides forward as the tub tips, and material falls through the opening. The visible load recedes as the bed empties and clears at zero load. The cargo and its material type survive saving and reloading. The tires are 1.02 m in diameter. The rear collision follows the Quarry body for players and machinery. The invisible rear ramp is removed. Back a compatible semi tractor under the kingpin and press **G** to hitch. Stop, engage the parking brake, and use **Trailer loading toggle** to tip to the left.

- **Quarry Hopper.** The 42 m³ bed funnels material through a flat sliding gate underneath. Use **Trailer loading toggle** to open or close the gate. With the parking brake released, the tractor can tow the hopper during the entire gate movement. Mixed loads show the texture of the largest material group.

Launcher updates keep your Railway Sound volume, whistle key, and custom audio directory. Disabling a mod keeps pre-existing maps and support files used by the standalone Orange Lambo and Paydirt installers.

The tanker and side dump check the player’s path against their body hitboxes while walking and sprinting. The side dump leaves the fifth-wheel approach clear for vehicle collision checks.


## Existing saves

Silverpine Reach saves still need the map they were created with. The launcher removes v2.6 copies installed by the launcher and preserves saved games and manually installed maps.

Start a new save on **MAIN MAP v2 - Perimeter Railway (Earthwork)**. The launcher builds Earthwork for either verified stock map revision. On Apply, it moves launcher-installed Loading Stops, Low Track, Flat Railway Freight and Quarry Track maps to `.groundwork-mod-launcher/retired-railway-maps` inside the game folder. Each older save needs its original map. To play it, copy its archived map file back to `assets/maps`.

The v0.2.71 bridge fill changes the authored terrain used by the game's save compatibility check. Start a fresh Earthwork slot when upgrading from a build before the bridge fill. To reopen an older slot, close the game, restore its original map from `.groundwork-mod-launcher/previous-earthwork` to `assets/maps`, and launch the game through Steam. Clicking Apply reinstalls the current Earthwork map.

The v0.2.74 update uses native light soil on eligible dry shoulders around the perimeter railway, blends turf beyond the ballast, and smooths steep dry outer banks. It changes the authored terrain baseline, so start a fresh Earthwork slot. The launcher backs up the exact previous Earthwork map under `.groundwork-mod-launcher/previous-earthwork` for older slots.

Previously purchased Ready-Set-Gas Semi, Quarry Side Dump, and Quarry Hopper trailers keep their saved identities. If a previously purchased tanker disappeared, try a save copy that still contains the trailer.

Fuel Trailers bought in the earlier Ready-Set-Gas replacement build load as stock Fuel Trailers and can lose fuel above 4,000 L. Quarry trailers bought through the v0.2.5 Platform Trailer listing keep that identity. If upgrading directly from that build, unload those trailers in v0.2.5 to recover their stored material.

## Build from source

With Go 1.24 or newer on Windows x64, run the following from the repository root.

```powershell
cd Source
go build -trimpath -buildvcs=false -ldflags "-s -w -H windowsgui" -o "../Groundwork Mod Launcher.exe" .
```

Copy `Mods` and `Tools` from the full v0.2.74 release ZIP beside the executable. See the [launcher source](Source/), [combined patch build guide](Composition/README.md), and [railway audio source](RailwayAudio/).
