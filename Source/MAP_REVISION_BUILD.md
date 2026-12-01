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

For the targeted Go tests, compile the bundled `source/main-map-installer`
package for the host OS. Set `RAILWAY_HOST_HELPER` to that executable,
`RAILWAY_OLD_STOCK` and `RAILWAY_NEW_STOCK` to the surveyed stock archives, and
`RAILWAY_OLD_OUTPUT` and `RAILWAY_NEW_OUTPUT` to their generated Loading Stops
archives. Run `go test -run 'TestExactStockRevisionBuilds|TestExistingMapSurvivesStockUpgrade|TestUnknownAndTamperedMaps' -count=1` from this folder.
Set `RAILWAY_MODS` when the tested package keeps its Mods folder elsewhere.
