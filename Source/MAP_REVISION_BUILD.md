Groundwork Mod Launcher v0.2.8 MAIN MAP v2 compatibility

The launcher embeds Railway Shuttle v0.2.8 and preserves its native patches,
models, sound files and existing railway identities.

Loading Stops now selects a pinned delta for either stock MAIN MAP archive:

| Stock SHA-256 prefix | Delta path inside Mods/railway.zip |
|---|---|
| 3e19701655bd | Main_Perimeter_Loading_Stops_Map_Delta.json |
| 7b6952967f08 | Map_Deltas/7b6952967f08/Main_Perimeter_Loading_Stops_Map_Delta.json |

Both source hashes, delta hashes, result manifest hashes, content hashes,
member names and member sizes are pinned in railway_map.go. A generated
result must match its selected revision. Already installed verified results
from either revision are retained before selecting a new source, preserving
their exact bytes for existing saves. Unknown source revisions retain the
two independent quarry maps. The original stock map is read and copied to a
temporary build folder, never edited.

Build with Go 1.24 or newer:

    GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags "-s -w -H windowsgui" -o "../Groundwork Mod Launcher.exe" .

The targeted Go tests use the actual map-builder source compiled for the host
OS. Set RAILWAY_OLD_STOCK, RAILWAY_NEW_STOCK, RAILWAY_OLD_OUTPUT,
RAILWAY_NEW_OUTPUT and RAILWAY_HOST_HELPER to the exact fixture paths, then
run go test -count=1 -v ./.... The Windows helper's pinned bytes and both
bundled deltas are verified before the test substitutes the host executable.
The test cases cover both builds, stock immutability, existing-map retention,
unknown-source fallback, altered helper/delta rejection and preservation of
a different map occupying the destination. These tests do not run the
Windows GUI or claim live Steam gameplay verification.
