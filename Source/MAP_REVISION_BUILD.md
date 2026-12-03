# MAIN MAP v2 Railway revisions

Railway Shuttle v0.2.10 builds the Loading Stops route using the exact stock
map archive in the game installation. The launcher retains either verified
installed Loading Stops map before consulting the stock revision, so earlier
saves keep their original map.

| Stock SHA-256 prefix | Delta inside `Mods/railway.zip` |
| --- | --- |
| `3e19701655bd` | `Main_Perimeter_Loading_Stops_Map_Delta.json` |
| `7b6952967f08` | `Map_Deltas/7b6952967f08/Main_Perimeter_Loading_Stops_Map_Delta.json` |

The launcher verifies the packaged builder and both deltas. It copies stock
terrain to a temporary build folder and verifies the generated map before
installation. Both bundled quarry maps remain available if the stock map uses
a different revision.

Railway Shuttle v0.2.20 also builds **MAIN MAP v2 - Perimeter Railway (Low
Track)** for the `3e19701655bd` stock map. This map has a separate identity and
uses `Main_Perimeter_Loading_Stops_Low_Track_Map_Delta.json` to feather the
terrain near the perimeter railroad. Open it with a new save. The original
Loading Stops map is retained for its existing saves.

For the targeted Go tests, compile the bundled `source/main-map-installer`
package for the host OS. Set `RAILWAY_HOST_HELPER` to that executable,
`RAILWAY_OLD_STOCK` and `RAILWAY_NEW_STOCK` to the surveyed stock archives, and
`RAILWAY_OLD_OUTPUT` and `RAILWAY_NEW_OUTPUT` to their generated Loading Stops
archives. Run `go test -run 'TestExactStockRevisionBuilds|TestExistingMapSurvivesStockUpgrade|TestUnknownAndTamperedMaps' -count=1` from this folder.
Set `RAILWAY_MODS` when the tested package keeps its Mods folder elsewhere.

Railway Shuttle v0.2.23 builds **MAIN MAP v2 - Perimeter Railway
(Earthwork)** for both verified stock revisions. The map builder applies
the pinned Earthwork delta to each revision’s own project and uses its
native height and grass rasters. Earthwork has its own map identity so
existing Loading Stops and Low Track saves can still load their original
maps. Start a new slot to play Earthwork.

Launcher v0.2.70 installs Earthwork and archives launcher-owned copies of
the four older railway maps. The older revisions documented above are
retained for verification and transaction recovery.

Launcher v0.2.71 applies a pinned per-survey Earthwork overlay to both
newly built and existing verified Earthwork maps. Run
`Composition/earthwork_terrain_update.py` to package the replacement
terrain layers, compensated entity elevations, and their content hashes.
The original native mod assets and map-builder packages remain usable.
The launcher preserves the prior authored Earthwork map before replacing it.

Launcher v0.2.72 also recognizes the v0.2.71 map on either survey. This
upgrade replaces the high-resolution surface material and package digest.
The terrain layers used by existing v0.2.71 saves keep their exact bytes.

Launcher v0.2.73 also recognizes both v0.2.72 maps. It updates the base
and runtime surface and grass layers as well as the fine material raster.
The stock terrain sampler resolves custom turf paint to dirt on bare
ground. The narrow exposed shoulder uses stock light-soil material 4,
and the outer shoulder uses feathered turf density. The loader may
reject older slots with the revised surface baseline. The prior map
is retained for those slots.

Launcher v0.2.74 recognizes both v0.2.73 maps. The full perimeter
update applies stock light soil along eligible dry shoulders, feathers
turf farther out, and regrades steep outer banks. The overlay recipe
uses the two verified v0.2.73 maps and includes all cumulative Earthwork
member replacements, so the launcher can still install it on a fresh
map from the original builder or upgrade an installed Earthwork map.
