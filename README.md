# Groundwork Mod Launcher v0.2.80

Download the complete [v0.2.80 release ZIP](https://github.com/Set5dot0/groundwork-mod-loader/releases/tag/v0.2.80).

A portable launcher for **Groundwork Simulator 0.1.4.10 on Windows x64**. Use it to install and combine mods for single-player saves.

Use launcher v0.2.76 with Groundwork Simulator 0.1.4.9. For Groundwork Simulator 0.1.4.8, use the [v0.2.74 launcher release](https://github.com/Set5dot0/groundwork-mod-loader/releases/tag/v0.2.74).

Updated for Groundwork 0.1.4.10. The Orange Lambo uses the correct front and rear tire radii for grip and braking, with front-wheel steering. Windows gameplay verification is pending.

Quarry Hopper and Quarry Side Dump can both buy and sell loads at the Material Factory. Both show different cargo textures for dirt, gravel, rocks, and coarse rocks. With the tractor’s parking brake released, you can tow it while the bottom gate moves.

## Install and play

1. Close Groundwork Simulator. Extract the entire ZIP into a new folder and keep `Mods` and `Tools` beside `Groundwork Mod Launcher.exe`.
2. Open the launcher. Click **Detect Steam** or browse to `game.exe` in the game’s Steam installation.
3. Choose the mods you want and click **Play Groundwork**. To launch from Steam, click **Apply** first. The launcher installs the selected files automatically.
4. Start a new single-player slot for a custom map. Enable the matching map and mods before reopening a modded save.

**Play Vanilla** restores the verified original `game.exe`, removes the managed mod files, and starts the game. **Open Save Editor** opens the bundled Groundwork Save Editor v0.1.2.

Clear earlier `--map` or `--no-menu` options in Steam before launching. If Steam updated your installation to 0.1.4.10 while mods were installed, open this launcher and click **Apply** again.

Allow about 3 GB of free space on the game drive while applying large Railway combinations. The launcher stages the patched executable and keeps a copy of the stock executable for restoration.

## Community mods preview

Build the preview launcher from this branch and keep the v0.2.80 `Mods` and `Tools` folders beside it. Use **Community Mods → Import mod…** to import a native `.groundwork-simulator-map` file or a `.gwsmod` placement pack. Select the community and bundled mods you want, then click **Apply** and start Groundwork from Steam.

The launcher enables Menu Map Selector automatically. Imported maps appear under **New Game**. When you enable placement packs, choose the map named **(Community Mods)** in **New Game**. Start a fresh save for that worksite. The launcher builds a separate map file for each set of placements and keeps the original map and save files. Re-enable the same map and package versions to resume a save made on a community worksite.

Use **Disable** or **Remove…**, then **Apply**, to remove the launcher-installed copy from the game. **Play Vanilla** also removes launcher-owned community maps. Your imported files stay in the launcher library until you remove them. The launcher preserves independently installed copies when their filenames conflict.

### Author a placement pack

Put a `manifest.json` at the root of a ZIP and give the ZIP the `.gwsmod` extension. Use a permanent `mod_id`, the native map manifest's `slug` as `target_map`, and coordinates in game units as `[X, Y, Z]`. MAIN MAP v2 uses the slug `main-map-v2`. Supported categories are `Items`, `Production Facilities`, and `Prefabs`, using prototypes and prefabs from Groundwork. A pack can place existing objects, while custom vehicles, scripts, and executable patches require their own game integration.

```json
{
  "format": "groundwork-mod",
  "version": 1,
  "mod_id": "main-map-workshop",
  "name": "Main Map Workshop",
  "category": "Production Facilities",
  "target_map": "main-map-v2",
  "placements": [
    {
      "asset_id": "mobile-trommel",
      "position": [-208, 0, 54],
      "label": "Workshop Trommel"
    }
  ]
}
```

The placement schema is compatible with the published Starter Wash Table, Starter Trommel, and Starter Site Cabin examples. [Placement format and examples](https://github.com/DA-AshleyJ/groundwork-mod-launcher/blob/launcher-preview-9/MOD-AUTHORING.md#items-production-facilities-and-prefabs)

## Included mods

| Mod | Version | Where to find it |
| --- | --- | --- |
| Menu Map Selector | v0.3.6 | Custom maps in **New Game** |
| Titan Canyon | v0.36 | **New Game**, Titan Canyon |
| Railway Shuttle (WIP) | v0.2.23 | **New Game**, MAIN MAP v2 - Perimeter Railway (Earthwork) |
| Paydirt Slots | v0.1.17 | **Machine Dealer**, Paydirt Slot Machine, €1,000 |
| Orange Lambo | v0.1.27 | **Machine Dealer**, Orange Lambo, €1,000,000 |
| Ready-Set-Gas Semi | v0.3.19 | **Machine Dealer**, Ready-Set-Gas Semi, €35,000 |
| Quarry Side Dump | v0.1.23 | **Machine Dealer**, Quarry Side Dump, €34,000 |
| Quarry Hopper | v0.1.5 | **Machine Dealer**, Quarry Hopper, €36,000 |

Select any combination of the included mods. Quarry Hopper and Quarry Side Dump keep their Material Factory and cargo texture features when combined with other vehicles or Railway Shuttle. Titan Canyon and Railway Shuttle enable Menu Map Selector automatically.

## Included changes

The playable packages include asset terms for SetAName’s original work. [Asset license](ASSET_LICENSE.txt)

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


## Existing saves


Start a new save on **MAIN MAP v2 - Perimeter Railway (Earthwork)**. The launcher builds Earthwork for either verified stock map revision. On Apply, it moves launcher-installed Loading Stops, Low Track, Flat Railway Freight and Quarry Track maps to `.groundwork-mod-launcher/retired-railway-maps` inside the game folder. Each older save needs its original map. To play it, copy its archived map file back to `assets/maps`.

The v0.2.74 update uses native light soil on eligible dry shoulders around the perimeter railway, blends turf beyond the ballast, and smooths steep dry outer banks. It changes the authored terrain baseline, so start a fresh Earthwork slot. The launcher backs up the exact previous Earthwork map under `.groundwork-mod-launcher/previous-earthwork` for older slots.

## Build from source

With Go 1.24 or newer on Windows x64, run the following from the matching launcher source revision in the [GitHub repository](https://github.com/Set5dot0/groundwork-mod-loader).

```powershell
cd Source
go build -trimpath -buildvcs=false -ldflags "-s -w -H windowsgui" -o "../Groundwork Mod Launcher.exe" .
```

Keep the `Mods` and `Tools` folders from the matching release beside the executable you build.


WHAT CHANGED IN 0.2.78

Improved recovery after Steam Verify, interrupted changes, and a damaged game backup. Railway Shuttle is unavailable if its sound helper is missing or damaged. Other mods and Play Vanilla remain available. Invalid optional Railway Sound samples fall back to bundled audio behavior. The Save Editor shows player coordinates before large machine lists and can export a verified earlier commit from affected saves. Updated Lambo lighting normals, Paydirt cabinet mesh, and the visible middle driver on No. 17.

## Changes in v0.2.79

Fixed a timing issue that could overwrite a Steam replacement of game.exe during Apply. The launcher checks the executable again when starting Groundwork. The standalone installers clear stale launcher ownership after Steam Verify. The Save Editor can recover a verified earlier save point when recent world data is damaged. Use the current Ready-Set-Gas Remove command when switching between standalone and launcher installs.

## Changes in v0.2.80

Fixed a crash when the Quarry Hopper or Quarry Side Dump starts unloading material in Groundwork Simulator 0.1.4.10. Existing trailers can be used in their current saves.
