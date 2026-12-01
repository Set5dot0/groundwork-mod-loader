package main

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"fmt"
)

const quarryV025AudioConfigSHA = "2071946b302d2fe4145d016070b83c5f4e1c180e4bed4528330ed0c468acffc8"

//go:embed recovery/quarry-0.1.1.json.gz
var quarryRecoveryData []byte

// registerQuarryRecovery recognizes v0.2.5 Quarry Side Dump executables,
// including their railway sound layers, so any of them can restore stock.
func (catalog modCatalog) registerQuarryRecovery() error {
	stream, err := gzip.NewReader(bytes.NewReader(quarryRecoveryData))
	if err != nil {
		return fmt.Errorf("read previous Quarry Side Dump profiles: %w", err)
	}
	defer stream.Close()
	var document struct {
		nativeManifest
		RailwayAudioConfigSHA256 string
	}
	if err := json.NewDecoder(stream).Decode(&document); err != nil {
		return fmt.Errorf("decode previous Quarry Side Dump profiles: %w", err)
	}
	if document.GameVersion != gameVersion || len(document.Variants) != 32 ||
		document.RailwayAudioConfigSHA256 != quarryV025AudioConfigSHA {
		return fmt.Errorf("previous Quarry Side Dump profiles failed the integrity check")
	}
	for _, variant := range document.Variants {
		patch, err := nativePatchLayout(variant)
		if err != nil {
			return err
		}
		if !catalog.knows(patch.inputHash) || patch.outputHash == "" ||
			!validDigestOrEmpty(patch.outputHash) || patch.outputSize <= patch.inputSize ||
			patch.insertAt < 0 || patch.insertAt > patch.inputSize || len(patch.edits) == 0 {
			return fmt.Errorf("invalid previous Quarry Side Dump profile %s", patch.outputHash)
		}
		if !catalog.knows(patch.outputHash) {
			catalog.patches[patch.outputHash] = patch
		}
	}
	return nil
}
