package main

func (catalog modCatalog) openQuarryCombinations(quarry modArchive, assets []modArchive) error {
	for _, trailer := range []compatibilityFile{
		{"dump", profile{dump: true}},
		{"hopper", profile{hopper: true}},
		{"hopper-dump", profile{hopper: true, dump: true}},
	} {
		for _, combo := range combinationsForTrailer(trailer.file, trailer.key) {
			manifest, err := readNative(quarry, combo.file)
			if err != nil {
				return err
			}
			if err := catalog.addProfiles(manifest, assets, combo.key); err != nil {
				return err
			}
		}
	}
	return nil
}
