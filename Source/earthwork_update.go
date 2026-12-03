package main

import (
	"archive/zip"
	"bytes"
	"embed"
	"fmt"
	"io"
	"path"
)

//go:embed earthwork/*.zip
var earthworkUpdates embed.FS

const previousEarthworkDir = installDirName + "/previous-earthwork/"

var earthworkV071Revisions = [...]railwayMapRevision{
	{
		contentHash:  "837f83d8c7a74fe7d96a88d0520295e13ba1f31b5c097cb0aacb66ef8750b53f",
		metaHash:     "ae660637e7ad9164190889b459c4a4c0b650501699dd92c330f5f66e57285972",
		manifestSize: 1590,
		projectSize:  16691228,
	},
	{
		contentHash:  "ba6a1a5e920ae4a26e46253d4ec8b6f77b85a24afb84d261f2bf1b7b0746db99",
		metaHash:     "2490048a66cb33dbcea48302c2d29a58b87f8b7e3bf2e8763cb176cf566af26a",
		manifestSize: 1618,
		projectSize:  16691552,
	},
}

var earthworkV072Revisions = [...]railwayMapRevision{
	{contentHash: "83b93266ed2f1435b28f31942bce1e23516c66cb106c1c420d96d4ac0d422a4c", metaHash: "bad50cfad30376ef4ae48dcb81c66baf02aac3a96a98b4e808b6022624ea123d", manifestSize: 1590, projectSize: 16691228},
	{contentHash: "ee24d6fb7cf84e26b101d148c54f1783496beb0b97cbb99a46a838c5fd068eff", metaHash: "48ff3e12cd1b76fada784c2829c04d9034d8be6a5d5010a0ff60a7ea8347eef9", manifestSize: 1618, projectSize: 16691552},
}

var earthworkV073Revisions = [...]railwayMapRevision{
	{
		contentHash:  "4aea0f1c9511273cf01bc3eeb724a93d48612439bb5b65dac092f3a3ab17e671",
		metaHash:     "a1d3f45a8ea1862dcc7d2a05a3d2dcebfd2606b2c2320535b45d5feb7eeb1dbc",
		manifestSize: 1590,
		projectSize:  16691228,
	},
	{
		contentHash:  "e8079032f4b69a1b913cb60a330ded978df1205a3c78b1d841bf900510c4ca06",
		metaHash:     "18b5e69f43705c5ec4af8ab9962060aaefdb25dc77e1c83cf6249aa1e6199687",
		manifestSize: 1618,
		projectSize:  16691552,
	},
}

func previousEarthworkBackup(hash string) string {
	return previousEarthworkDir + hash + "/" + path.Base(railwayEarthworkMapName)
}

// Refine either exact Earthwork survey without resampling a different stock
// map. The builder still produces the original base on a clean installation.
func refineEarthwork(file managedFile) (managedFile, error) {
	original, err := zip.NewReader(bytes.NewReader(file.data), int64(len(file.data)))
	if err != nil {
		return managedFile{}, err
	}
	for index, previous := range railwayEarthworkRevisions {
		if file.hash == previous.archiveHash {
			return applyEarthworkUpdate(file, original, index)
		}
	}
	// The map and its manifest have already been validated by prepare.
	manifest, err := readZipEntry(original.File[0], 4096)
	if err != nil {
		return managedFile{}, err
	}
	manifestHash := digest(manifest)
	for index, previous := range railwayEarthworkRevisions {
		if manifestHash == previous.metaHash || manifestHash == earthworkV071Revisions[index].metaHash ||
			manifestHash == earthworkV072Revisions[index].metaHash || manifestHash == earthworkV073Revisions[index].metaHash {
			return applyEarthworkUpdate(file, original, index)
		}
	}
	return file, nil
}

func readZipEntry(file *zip.File, limit uint64) ([]byte, error) {
	if file.UncompressedSize64 > limit {
		return nil, fmt.Errorf("unexpected size for %s", file.Name)
	}
	stream, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer stream.Close()
	return io.ReadAll(io.LimitReader(stream, int64(limit)+1))
}

func applyEarthworkUpdate(file managedFile, original *zip.Reader, index int) (managedFile, error) {
	old := railwayEarthworkRevisions[index]
	name := "earthwork/" + old.stockHash[:12] + ".zip"
	data, err := earthworkUpdates.ReadFile(name)
	if err != nil {
		return managedFile{}, err
	}
	if digest(data) != earthworkUpdateChecksums[index] {
		return managedFile{}, fmt.Errorf("Earthwork terrain update failed verification: %s", name)
	}
	patch, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return managedFile{}, err
	}
	replacements := make(map[string]*zip.File, len(patch.File))
	for _, member := range patch.File {
		if replacements[member.Name] != nil {
			return managedFile{}, fmt.Errorf("duplicate Earthwork update member %s", member.Name)
		}
		replacements[member.Name] = member
	}
	var updated bytes.Buffer
	writer := zip.NewWriter(&updated)
	for _, member := range original.File {
		if replacement := replacements[member.Name]; replacement != nil {
			delete(replacements, member.Name)
			member = replacement
		}
		if err := writer.Copy(member); err != nil {
			return managedFile{}, err
		}
	}
	if err := writer.Close(); err != nil {
		return managedFile{}, err
	}
	if len(replacements) != 0 {
		return managedFile{}, fmt.Errorf("the Earthwork update contains an unknown map member")
	}
	spec := railwayMapByName(railwayEarthworkMapName)
	if err := spec.verify(bytes.NewReader(updated.Bytes()), int64(updated.Len()), &refinedEarthworkRevisions[index]); err != nil {
		return managedFile{}, err
	}
	file.data = updated.Bytes()
	file.hash = digest(file.data)
	return file, nil
}

func (install installation) retainPreviousEarthwork(file managedFile) (fileChange, error) {
	name := previousEarthworkBackup(file.hash)
	hash, err := currentHash(install.destination(name))
	if err != nil || hash == file.hash {
		return fileChange{}, err
	}
	if hash != "" {
		return fileChange{}, fmt.Errorf("the previous Earthwork backup has changed: %s", name)
	}
	return fileChange{Name: name, After: file.hash, data: file.data}, nil
}
