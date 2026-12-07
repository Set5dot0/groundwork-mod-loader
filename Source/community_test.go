package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeCommunityFixture(t *testing.T, name string, entries ...[2]string) {
	t.Helper()
	file, err := os.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(file)
	for _, entry := range entries {
		member, err := writer.Create(entry[0])
		if err != nil {
			t.Fatal(err)
		}
		if _, err := member.Write([]byte(entry[1])); err != nil {
			t.Fatal(err)
		}
	}
	if err := errors.Join(writer.Close(), file.Close()); err != nil {
		t.Fatal(err)
	}
}

func writeCommunityMapFixture(t *testing.T, path, slug, name string) {
	t.Helper()
	project := `{"id":"original","slug":"` + slug + `","name":"` + name + `","entities":[{"id":"existing-house","assetId":"shed"}],"spawns":[{"id":"existing-item","kind":"item","prototypeId":"mobile-trommel"},{"id":"existing-pickup","kind":"vehicle","prototypeId":"old-pickup"}],"seed":9007199254740993}`
	terrain := "terrain fixture"
	content := sha256.New()
	content.Write([]byte(project))
	content.Write([]byte(terrain))
	hash := hex.EncodeToString(content.Sum(nil))
	manifest := `{"format":"groundwork-simulator-map","formatVersion":1,"name":"` + name + `","slug":"` + slug + `","dimensions":{"originX":-50,"originZ":-50,"widthM":100,"lengthM":100},"contentHash":"` + hash + `","counts":{"entities":1,"spawns":2}}`
	writeCommunityFixture(t, path, [2]string{"manifest.json", manifest}, [2]string{"project.json", project}, [2]string{"terrain/runtime-height.f32", terrain})
}

func communityTestLauncher(t *testing.T) (Launcher, installation) {
	t.Helper()
	install := retirementFixture(t, map[string]string{})
	executable := install.catalog.profiles[profile{}]
	install.catalog.profiles[profile{menu: true}] = executable
	install.catalog.profiles[profile{slots: true}] = executable
	install.catalog.profiles[profile{menu: true, slots: true}] = executable
	launcher := Launcher{
		GameDir: install.root, catalog: install.catalog,
		settingsPath: filepath.Join(t.TempDir(), "profile", "settings.json"),
	}
	return launcher, install
}

func TestCommunityMapApplyAndRestore(t *testing.T) {
	launcher, install := communityTestLauncher(t)
	source := filepath.Join(t.TempDir(), "Practice Yard.groundwork-simulator-map")
	writeCommunityMapFixture(t, source, "practice-yard", "Practice Yard")
	mod, err := launcher.importCommunityMod(source)
	if err != nil {
		t.Fatal(err)
	}
	loadout := []string{slotsID, mod.id}
	profile, err := launcher.catalog.profileFor(loadout)
	if err != nil || !profile.slots || !profile.menu {
		t.Fatalf("community map did not enable the menu alongside Paydirt: %+v %v", profile, err)
	}
	if err := launcher.Apply(loadout); err != nil {
		t.Fatal(err)
	}
	mapName := "assets/maps/" + filepath.Base(source)
	original, err := fileDigest(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := verifyFile(install.destination(mapName), original); err != nil {
		t.Fatal(err)
	}
	state, _, err := install.loadOwnership()
	if err != nil || state.CommunityMaps[mapName] != original || !state.UsesPaydirt {
		t.Fatalf("community and built-in selection not recorded: %+v %v", state, err)
	}
	mods, err := readCommunityLibrary(launcher.communityDirectory())
	if err != nil || len(mods) != 1 || mods[0].id != mod.id || mods[0].name != "Practice Yard" {
		t.Fatalf("could not reopen the imported library: %+v %v", mods, err)
	}

	// Reapplying after a Steam file disappears recreates the installed copy.
	if err := os.Remove(install.destination(mapName)); err != nil {
		t.Fatal(err)
	}
	if err := launcher.Apply(loadout); err != nil {
		t.Fatal(err)
	}
	if err := verifyFile(install.destination(mapName), original); err != nil {
		t.Fatal(err)
	}
	if err := launcher.apply(nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(install.destination(mapName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("launcher-owned map should be removed when restoring stock: %v", err)
	}
	for _, file := range []string{source, mod.file} {
		if err := verifyFile(file, original); err != nil {
			t.Fatal(err)
		}
	}
}

func TestCommunityMapPreservesManualCopies(t *testing.T) {
	launcher, install := communityTestLauncher(t)
	source := filepath.Join(t.TempDir(), "custom.groundwork-simulator-map")
	writeCommunityMapFixture(t, source, "custom-yard", "Custom Yard")
	mod, err := launcher.importCommunityMod(source)
	if err != nil {
		t.Fatal(err)
	}
	target := "assets/maps/custom.groundwork-simulator-map"
	manual := []byte("somebody else's map")
	putTestMap(t, install, target, manual)
	if err := launcher.Apply([]string{mod.id}); err == nil || !strings.Contains(err.Error(), "already uses") {
		t.Fatalf("expected a filename conflict, got %v", err)
	}
	if err := verifyFile(install.destination(target), digest(manual)); err != nil {
		t.Fatal(err)
	}
	if err := copyFile(source, install.destination(target)); err != nil {
		t.Fatal(err)
	}
	if err := launcher.Apply([]string{mod.id}); err != nil {
		t.Fatal(err)
	}
	if err := launcher.apply(nil); err != nil {
		t.Fatal(err)
	}
	current, err := fileDigest(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := verifyFile(install.destination(target), current); err != nil {
		t.Fatal("the identical manually installed map was removed:", err)
	}

	if err := os.Remove(install.destination(target)); err != nil {
		t.Fatal(err)
	}
	if err := launcher.Apply([]string{mod.id}); err != nil {
		t.Fatal(err)
	}
	putTestMap(t, install, target, manual)
	if err := launcher.apply(nil); err != nil {
		t.Fatal(err)
	}
	if err := verifyFile(install.destination(target), digest(manual)); err != nil {
		t.Fatal("a map replaced outside the launcher was removed:", err)
	}
}

func TestCommunityPlacementPacksShareWorksite(t *testing.T) {
	launcher, install := communityTestLauncher(t)
	stock := install.destination(stockMapPath)
	if err := os.MkdirAll(filepath.Dir(stock), 0755); err != nil {
		t.Fatal(err)
	}
	writeCommunityMapFixture(t, stock, "main-map-v2", "MAIN MAP v2")
	stockHash, err := fileDigest(stock)
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(t.TempDir(), "yard.groundwork-simulator-map")
	writeCommunityMapFixture(t, base, "yard", "Test Yard")
	mapMod, err := launcher.importCommunityMod(base)
	if err != nil {
		t.Fatal(err)
	}
	mods := []string{slotsID, mapMod.id}
	packs := []struct{ id, category, asset string }{
		{"test-shed", "Prefabs", "shed"},
		{"test-trommel", "Production Facilities", "mobile-trommel"},
	}
	for _, pack := range packs {
		file := filepath.Join(t.TempDir(), "download.gwsmod")
		manifest := `{"format":"groundwork-mod","version":1,"mod_id":"` + pack.id + `","name":"` + pack.id + `","category":"` + pack.category + `","target_map":"yard","placements":[{"asset_id":"` + pack.asset + `","position":[10,0,10]}]}`
		writeCommunityFixture(t, file, [2]string{"manifest.json", manifest})
		mod, err := launcher.importCommunityMod(file)
		if err != nil {
			t.Fatal(err)
		}
		mods = append(mods, mod.id)
	}
	if err := launcher.Apply(mods); err != nil {
		t.Fatal(err)
	}
	variants, err := filepath.Glob(filepath.Join(filepath.Dir(stock), communityWorksitePrefix+"*"))
	if err != nil || len(variants) != 1 {
		t.Fatalf("expected one patched worksite for two packs, got %v %v", variants, err)
	}
	worksite, err := zip.OpenReader(variants[0])
	if err != nil {
		t.Fatal(err)
	}
	defer worksite.Close()
	meta, _, err := readCommunityMapManifest(&worksite.Reader, true)
	if err != nil || meta.Name != "Test Yard (Community Mods)" {
		t.Fatalf("invalid worksite manifest: %+v %v", meta, err)
	}
	project, err := readCommunityProject(&worksite.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if len(project.entities) != 2 || project.entities[1]["assetId"] != "shed" ||
		len(project.spawns) != 3 || project.spawns[2]["prototypeId"] != "mobile-trommel" ||
		string(project.meta["seed"]) != "9007199254740993" {
		t.Fatal("the generated variant did not preserve the original project and add both placements")
	}
	if err := worksite.Close(); err != nil {
		t.Fatal(err)
	}
	if err := verifyFile(stock, stockHash); err != nil {
		t.Fatal("stock data changed:", err)
	}
	first, err := fileDigest(variants[0])
	if err != nil {
		t.Fatal(err)
	}
	if err := launcher.Apply([]string{mods[3], mods[2], mods[1], mods[0]}); err != nil {
		t.Fatal(err)
	}
	if err := verifyFile(variants[0], first); err != nil {
		t.Fatal("enabling the same mods in another order changed the worksite:", err)
	}
	if err := launcher.apply(nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(variants[0]); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("generated map was left in the game folder: %v", err)
	}
}

func TestCommunityMapTransactionRecoversWithoutLibrary(t *testing.T) {
	launcher, install := communityTestLauncher(t)
	source := filepath.Join(t.TempDir(), "worksite.groundwork-simulator-map")
	writeCommunityMapFixture(t, source, "worksite", "Worksite")
	mod, err := launcher.importCommunityMod(source)
	if err != nil {
		t.Fatal(err)
	}
	install.community = launcher.community
	changes, err := install.plan(profile{menu: true}, []string{mod.id})
	if err != nil {
		t.Fatal(err)
	}
	pending := writePendingTestTransaction(t, install, changes)
	for i, change := range changes {
		if change.CommunityMap {
			if err := install.put(pending, i, change, false); err != nil {
				t.Fatal(err)
			}
		}
	}
	install.community = nil
	if err := os.Remove(mod.file); err != nil {
		t.Fatal(err)
	}
	if err := install.recover(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(install.destination("assets/maps/worksite.groundwork-simulator-map")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("an interrupted community map copy was not undone: %v", err)
	}
}

func TestCommunityRejectsUnsupportedImports(t *testing.T) {
	launcher, _ := communityTestLauncher(t)
	bad := filepath.Join(t.TempDir(), "vehicle.gwsmod")
	manifest, err := json.Marshal(map[string]any{"format": "groundwork-mod", "version": 1, "category": "Vehicles"})
	if err != nil {
		t.Fatal(err)
	}
	writeCommunityFixture(t, bad, [2]string{"manifest.json", string(manifest)})
	if _, err := launcher.importCommunityMod(bad); err == nil || !strings.Contains(err.Error(), "placement pack") {
		t.Fatalf("unsupported pack should give a clear error, got %v", err)
	}
	for _, filename := range []string{"CON.groundwork-simulator-map", "MAIN-MAP.groundwork-simulator-map", "../map.groundwork-simulator-map"} {
		if communityMapPath("assets/maps/" + filename) {
			t.Fatalf("reserved or nonlocal filename was accepted: %s", filename)
		}
	}
	entries, err := os.ReadDir(launcher.communityDirectory())
	if err != nil || len(entries) != 0 {
		t.Fatalf("a failed import left files in the library: %v %v", entries, err)
	}
}
