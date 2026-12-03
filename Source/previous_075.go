package main

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed recovery/previous-075.json.gz
var previous075Data []byte

const previous075RailwayAudioConfigSHA256 = "390fa623910113114c5f242bc7b1873d430fef0b351bb9b7a90d691c03b98c57"

// Keep inverse patch layouts for v0.2.75 game files that used Orange Lambo.
// The current profiles never select these layouts for a forward install.
func (catalog modCatalog) registerPrevious075() error {
	stream, err := gzip.NewReader(bytes.NewReader(previous075Data))
	if err != nil {
		return fmt.Errorf("read v0.2.75 recovery profiles: %w", err)
	}
	defer stream.Close()
	var manifest nativeManifest
	if err := json.NewDecoder(stream).Decode(&manifest); err != nil {
		return fmt.Errorf("decode v0.2.75 recovery profiles: %w", err)
	}
	if manifest.GameVersion != gameVersion || len(manifest.Variants) != 64 {
		return fmt.Errorf("v0.2.75 recovery profiles failed the integrity check")
	}
	for _, variant := range manifest.Variants {
		patch, err := nativePatchLayout(variant)
		if err != nil {
			return err
		}
		parentSize := catalog.patches[patch.inputHash].outputSize
		if patch.inputHash == stockHash {
			parentSize = catalog.patches[menuHash].inputSize
		}
		if parentSize != patch.inputSize || patch.inputSize <= 0 || patch.outputSize <= patch.inputSize ||
			patch.insertAt <= 0 || patch.insertAt > patch.inputSize || len(patch.edits) == 0 ||
			patch.outputHash == "" || !validDigestOrEmpty(patch.outputHash) {
			return fmt.Errorf("invalid v0.2.75 recovery profile %.12s", patch.outputHash)
		}
		if _, known := catalog.patches[patch.outputHash]; !known {
			catalog.patches[patch.outputHash] = patch
		}
	}
	return nil
}
