package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const communityProjectLimit = 64 << 20

var communityAssetID = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,79}$`)

type communityPlacementPack struct {
	Format      string               `json:"format"`
	Version     int                  `json:"version"`
	ModID       string               `json:"mod_id"`
	Name        string               `json:"name"`
	Category    string               `json:"category"`
	TargetMap   string               `json:"target_map"`
	Placements  []communityPlacement `json:"placements"`
	fingerprint string
}

type communityPlacement struct {
	AssetID  string     `json:"asset_id"`
	Position []*float64 `json:"position"`
	Label    string     `json:"label"`
	Heading  *float64   `json:"heading"`
	Scale    *float64   `json:"scale"`
}

func readCommunityPlacementPack(file string) (*communityPlacementPack, error) {
	archive, err := zip.OpenReader(file)
	if err != nil {
		return nil, fmt.Errorf("open placement pack: %w", err)
	}
	defer archive.Close()
	data, err := archiveMember(&archive.Reader, "manifest.json", 64<<10)
	if err != nil {
		return nil, err
	}
	var pack communityPlacementPack
	if err := json.Unmarshal(data, &pack); err != nil {
		return nil, fmt.Errorf("invalid placement manifest: %w", err)
	}
	if pack.Format != "groundwork-mod" || pack.Version != 1 ||
		(pack.Category != "Items" && pack.Category != "Production Facilities" && pack.Category != "Prefabs") {
		return nil, errors.New("expected a version 1 Items, Production Facilities, or Prefabs placement pack")
	}
	if !communitySlug.MatchString(pack.ModID) || !communitySlug.MatchString(pack.TargetMap) || !communityText(pack.Name, 120) {
		return nil, errors.New("placement packs need a valid mod_id, target_map, and name")
	}
	if len(pack.Placements) == 0 || len(pack.Placements) > 512 {
		return nil, errors.New("a placement pack needs between 1 and 512 placements")
	}
	for i, placement := range pack.Placements {
		if !communityAssetID.MatchString(placement.AssetID) || len(placement.Position) != 3 {
			return nil, fmt.Errorf("placement %d needs an asset_id and [X, Y, Z] position", i+1)
		}
		if slices.ContainsFunc(placement.Position, func(coordinate *float64) bool {
			return coordinate == nil || math.Abs(*coordinate) > math.MaxFloat32
		}) || placement.Heading != nil && math.Abs(*placement.Heading) > math.MaxFloat32 {
			return nil, fmt.Errorf("placement %d has an invalid position or heading", i+1)
		}
		if placement.Label != "" && !communityText(placement.Label, 120) {
			return nil, fmt.Errorf("placement %d has an invalid label", i+1)
		}
		if scale := placement.Scale; scale != nil && (pack.Category != "Prefabs" || *scale <= 0 || *scale > 8) {
			return nil, fmt.Errorf("placement %d: prefab scale must be greater than 0 and at most 8", i+1)
		}
	}
	pack.fingerprint = digest(data)
	return &pack, nil
}

func (install *installation) findCommunityBaseMap(slug string, selected []string, bundled []managedFile) (communityMapFile, error) {
	for _, file := range bundled {
		if !managedMapPath(file.name) || !slices.Contains(selected, file.modID) {
			continue
		}
		reader, err := zip.NewReader(bytes.NewReader(file.data), int64(len(file.data)))
		if err != nil {
			continue
		}
		meta, _, err := readCommunityMapManifest(reader, false)
		if err != nil || meta.Slug != slug {
			continue
		}
		source := filepath.Join(install.communityStage, filepath.Base(file.name))
		if err := os.WriteFile(source, file.data, 0600); err != nil {
			return communityMapFile{}, err
		}
		hash, err := fileDigest(source)
		return communityMapFile{file.name, source, hash}, err
	}

	const mapsDir = "assets/maps"
	entries, err := os.ReadDir(install.destination(mapsDir))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return communityMapFile{}, err
	}
	var match string
	for _, entry := range entries {
		name := entry.Name()
		if !entry.Type().IsRegular() || !strings.HasSuffix(strings.ToLower(name), communityMapExtension) ||
			strings.HasPrefix(strings.ToLower(name), communityWorksitePrefix) {
			continue
		}
		source := install.destination(mapsDir + "/" + name)
		archive, err := zip.OpenReader(source)
		if err != nil {
			continue
		}
		meta, _, err := readCommunityMapManifest(&archive.Reader, false)
		archive.Close()
		if err == nil && meta.Slug == slug {
			if match != "" {
				return communityMapFile{}, fmt.Errorf("more than one installed map uses the target slug %s", slug)
			}
			match = source
		}
	}
	if match == "" {
		return communityMapFile{}, fmt.Errorf("enable or install the target map %s", slug)
	}
	hash, err := fileDigest(match)
	return communityMapFile{mapsDir + "/" + filepath.Base(match), match, hash}, err
}

type communityProject struct {
	meta     map[string]json.RawMessage
	entities []map[string]any
	spawns   []map[string]any
}

func readCommunityProject(archive *zip.Reader) (communityProject, error) {
	var project communityProject
	data, err := archiveMember(archive, "project.json", communityProjectLimit)
	if err != nil {
		return project, err
	}
	if err := json.Unmarshal(data, &project.meta); err != nil || project.meta == nil {
		return project, errors.New("the map project must be a JSON object")
	}
	for name, rows := range map[string]*[]map[string]any{"entities": &project.entities, "spawns": &project.spawns} {
		raw := project.meta[name]
		decoder := json.NewDecoder(bytes.NewReader(raw))
		decoder.UseNumber()
		if err := decoder.Decode(rows); err != nil {
			return project, fmt.Errorf("invalid map project %s: %w", name, err)
		}
	}
	return project, nil
}

func updateCommunityJSON(data map[string]json.RawMessage, changes map[string]any) ([]byte, error) {
	for key, value := range changes {
		encoded, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		data[key] = encoded
	}
	return json.Marshal(data)
}

func (install *installation) buildCommunityWorksite(base communityMapFile, mods []communityMod) (communityMapFile, error) {
	slices.SortFunc(mods, func(a, b communityMod) int { return strings.Compare(a.id, b.id) })
	identity := "groundwork-community-worksite-v1|" + base.hash
	for _, mod := range mods {
		identity += "|" + mod.id + ":" + mod.placements.fingerprint
	}
	fingerprint := digest([]byte(identity))
	slug := communityWorksitePrefix + fingerprint[:16]
	id := "map-" + fingerprint[:8] + "-" + fingerprint[8:12] + "-" + fingerprint[12:16] + "-" + fingerprint[16:20] + "-" + fingerprint[20:32]
	filename := slug + communityMapExtension

	archive, err := zip.OpenReader(base.source)
	if err != nil {
		return communityMapFile{}, err
	}
	defer archive.Close()
	manifest, header, err := readCommunityMapManifest(&archive.Reader, true)
	if err != nil {
		return communityMapFile{}, err
	}
	project, err := readCommunityProject(&archive.Reader)
	if err != nil {
		return communityMapFile{}, err
	}
	prefabs, items := map[string]bool{}, map[string]map[string]any{}
	readTemplates := func(templates communityProject) {
		for _, entity := range templates.entities {
			if id, ok := entity["assetId"].(string); ok {
				prefabs[id] = true
			}
		}
		for _, spawn := range templates.spawns {
			if id, ok := spawn["prototypeId"].(string); ok && spawn["kind"] == "item" {
				if items[id] == nil {
					items[id] = spawn
				}
			}
		}
	}
	readTemplates(project)
	if base.target != stockMapPath {
		stock, err := zip.OpenReader(install.destination(stockMapPath))
		if err != nil {
			return communityMapFile{}, fmt.Errorf("open the stock map for placement templates: %w", err)
		}
		templates, err := readCommunityProject(&stock.Reader)
		stock.Close()
		if err != nil {
			return communityMapFile{}, err
		}
		readTemplates(templates)
	}
	dim := manifest.Dimensions
	if dim.Width <= 0 || dim.Length <= 0 {
		return communityMapFile{}, errors.New("target map has no valid worksite dimensions")
	}
	for _, mod := range mods {
		pack := mod.placements
		for i, row := range pack.Placements {
			pos := []float64{*row.Position[0], *row.Position[1], *row.Position[2]}
			if pos[0] < dim.OriginX || pos[0] > dim.OriginX+dim.Width ||
				pos[2] < dim.OriginZ || pos[2] > dim.OriginZ+dim.Length {
				return communityMapFile{}, fmt.Errorf("%s: placement %d is outside %s", mod.name, i+1, manifest.Name)
			}
			label := row.Label
			if label == "" {
				label = mod.name
			}
			entityID := fmt.Sprintf("%s-%s-%d", slug, pack.ModID, i+1)
			if pack.Category == "Prefabs" {
				if !prefabs[row.AssetID] {
					return communityMapFile{}, fmt.Errorf("%s: unknown prefab %s", mod.name, row.AssetID)
				}
				heading, scale := 0.0, 1.0
				if row.Heading != nil {
					heading = *row.Heading
				}
				if row.Scale != nil {
					scale = *row.Scale
				}
				project.entities = append(project.entities, map[string]any{
					"id": entityID, "assetId": row.AssetID, "label": label, "position": pos,
					"heading": heading, "rotation": []float64{0, heading, 0}, "scale": scale, "tags": []string{},
				})
				continue
			}
			template := items[row.AssetID]
			isFacility := row.AssetID == "mobile-trommel" || row.AssetID == "small-conveyor"
			if template == nil || isFacility != (pack.Category == "Production Facilities") {
				return communityMapFile{}, fmt.Errorf("%s: unsupported %s prototype %s", mod.name, pack.Category, row.AssetID)
			}
			spawn := make(map[string]any, len(template))
			for k, v := range template {
				spawn[k] = v
			}
			spawn["id"], spawn["label"], spawn["position"] = entityID, label, pos
			if row.Heading != nil {
				spawn["heading"] = *row.Heading
				spawn["rotation"] = []float64{0, *row.Heading, 0}
			}
			project.spawns = append(project.spawns, spawn)
		}
	}

	name := manifest.Name + " (Community Mods)"
	projectData, err := updateCommunityJSON(project.meta, map[string]any{
		"id": id, "slug": slug, "name": name, "entities": project.entities, "spawns": project.spawns,
	})
	if err != nil {
		return communityMapFile{}, err
	}
	hash := sha256.New()
	for _, entry := range archive.File {
		switch entry.Name {
		case "manifest.json":
		case "project.json":
			hash.Write(projectData)
		default:
			if !entry.FileInfo().IsDir() {
				if err := copyMapMember(hash, entry); err != nil {
					return communityMapFile{}, err
				}
			}
		}
	}
	var metadata map[string]json.RawMessage
	if err := json.Unmarshal(header, &metadata); err != nil {
		return communityMapFile{}, err
	}
	counts := map[string]int{}
	if raw := metadata["counts"]; len(raw) > 0 {
		if err := json.Unmarshal(raw, &counts); err != nil || counts == nil {
			return communityMapFile{}, errors.New("invalid map manifest counts")
		}
	}
	counts["entities"], counts["spawns"] = len(project.entities), len(project.spawns)
	manifestData, err := updateCommunityJSON(metadata, map[string]any{
		"id": id, "slug": slug, "name": name, "counts": counts, "contentHash": hex.EncodeToString(hash.Sum(nil)),
	})
	if err != nil {
		return communityMapFile{}, err
	}

	destination := filepath.Join(install.communityStage, filename)
	if err := placeFile(destination, func(file *os.File) error {
		output := zip.NewWriter(file)
		for _, input := range archive.File {
			var data []byte
			switch input.Name {
			case "manifest.json":
				data = manifestData
			case "project.json":
				data = projectData
			default:
				if err := output.Copy(input); err != nil {
					return err
				}
				continue
			}
			member, err := output.Create(input.Name)
			if err != nil {
				return err
			}
			if _, err := member.Write(data); err != nil {
				return err
			}
		}
		return output.Close()
	}); err != nil {
		return communityMapFile{}, err
	}
	if err := verifyFile(base.source, base.hash); err != nil {
		return communityMapFile{}, fmt.Errorf("the base map changed while building %s: %w", name, err)
	}
	checksum, err := fileDigest(destination)
	return communityMapFile{"assets/maps/" + filename, destination, checksum}, err
}
