package main

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed recovery/previous-launcher.json.gz
var previousLauncherData []byte

// registerPreviousLauncher lets an exact superseded executable reverse to
// stock using its byte ranges, without its old GLB or companion files.
func (catalog modCatalog) registerPreviousLauncher() error {
	stream, err := gzip.NewReader(bytes.NewReader(previousLauncherData))
	if err != nil {
		return fmt.Errorf("read previous launcher profiles: %w", err)
	}
	defer stream.Close()
	var manifest nativeManifest
	if err := json.NewDecoder(stream).Decode(&manifest); err != nil {
		return fmt.Errorf("decode previous launcher profiles: %w", err)
	}
	if manifest.GameVersion != gameVersion || len(manifest.Variants) == 0 {
		return fmt.Errorf("previous launcher profiles failed the integrity check")
	}
	for _, variant := range manifest.Variants {
		patch, err := nativePatchLayout(variant)
		if err != nil {
			return err
		}
		if !catalog.knows(patch.inputHash) || patch.outputHash == "" || !validDigestOrEmpty(patch.outputHash) ||
			patch.outputSize <= patch.inputSize || patch.insertAt < 0 || patch.insertAt > patch.inputSize || len(patch.edits) == 0 {
			return fmt.Errorf("invalid previous launcher profile %s", patch.outputHash)
		}
		if _, known := catalog.patches[patch.outputHash]; !known {
			catalog.patches[patch.outputHash] = patch
		}
	}
	return nil
}
