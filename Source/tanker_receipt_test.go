package main

import (
	"encoding/json"
	"os"
	"testing"
)

func TestProtectVerifiedStandaloneTankerReceipt(t *testing.T) {
	ownedMap := "assets/maps/handoff.groundwork-simulator-map"
	mapHash := digest([]byte("user map"))
	install := retirementFixture(t, map[string]string{ownedMap: mapHash})
	active := install.catalog.profiles[profile{}]
	stock := []byte("verified stock fixture")
	orig := digest(stock)
	key := profile{tanker: true}
	install.catalog.profiles[key] = active
	install.catalog.patches[active] = binaryPatch{inputHash: orig}
	putTestMap(t, install, tankerBackupPath, stock)

	old := map[string]any{
		"product": "SetAName.ReadySetGas", "format": 1, "inputSha256": orig, "outputSha256": active,
		"extra": "keep other recorded information",
	}
	if err := writeJSON(install.destination(tankerReceiptPath), old); err != nil {
		t.Fatal(err)
	}

	changes, err := install.plan(key, []string{tankerID})
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 3 || changes[0].Name != tankerReceiptPath || changes[1].Name != "game.exe" ||
		changes[2].Name != ownershipName || !install.validChange(changes[0]) {
		t.Fatalf("unexpected handoff: %+v", changes)
	}
	if err := install.execute(changes); err != nil {
		t.Fatal(err)
	}

	var receipt map[string]any
	if err := readJSON(install.destination(tankerReceiptPath), &receipt); err != nil {
		t.Fatal(err)
	}
	if receipt["format"] != float64(2) || receipt["inputSha256"] != orig || receipt["outputSha256"] != active ||
		receipt["extra"] != old["extra"] {
		t.Fatalf("unprotected or changed receipt: %+v", receipt)
	}
	ownership, _, err := install.loadOwnership()
	if err != nil || !ownership.UsesTanker || ownership.Owned[ownedMap] != mapHash {
		t.Fatalf("launcher ownership not preserved: %+v, %v", ownership, err)
	}
	if err := verifyFile(install.destination(tankerBackupPath), orig); err != nil {
		t.Fatal(err)
	}
	if err := verifyFile(install.destination("game.exe"), active); err != nil {
		t.Fatal(err)
	}
	repeat, err := install.plan(key, []string{tankerID})
	if err != nil || len(repeat) != 0 {
		t.Fatalf("second handoff should be a no-op: %+v, %v", repeat, err)
	}
}

func TestProtectStandaloneTankerRequiresExactBackupAndVariant(t *testing.T) {
	install := retirementFixture(t, map[string]string{})
	active := install.catalog.profiles[profile{}]
	input := []byte("verified stock fixture")
	orig := digest(input)
	key := profile{tanker: true}
	install.catalog.profiles[key] = active
	install.catalog.patches[active] = binaryPatch{inputHash: orig}
	record := map[string]any{"product": "SetAName.ReadySetGas", "format": 1, "inputSha256": orig, "outputSha256": active}
	putTestMap(t, install, tankerBackupPath, []byte("unverified backup"))
	if err := writeJSON(install.destination(tankerReceiptPath), record); err != nil {
		t.Fatal(err)
	}
	if got, err := install.protectTankerStandaloneReceipt(active); err != nil || got.Name != "" {
		t.Fatalf("unverified backup was adopted: %+v, %v", got, err)
	}
	putTestMap(t, install, tankerBackupPath, input)
	record["outputSha256"] = digest([]byte("another variant"))
	if err := writeJSON(install.destination(tankerReceiptPath), record); err != nil {
		t.Fatal(err)
	}
	if got, err := install.protectTankerStandaloneReceipt(active); err != nil || got.Name != "" {
		t.Fatalf("unverified receipt was adopted: %+v, %v", got, err)
	}
}

func TestPackageStandaloneTankerHandoff(t *testing.T) {
	game := os.Getenv("TANKER_HANDOFF_GAME")
	mods := os.Getenv("TANKER_HANDOFF_MODS")
	if game == "" || mods == "" {
		t.Skip("set exact packaged mods and a temporary game fixture")
	}
	catalog, err := openCatalog(mods)
	if err != nil {
		t.Fatal(err)
	}
	launcher := Launcher{GameDir: game, catalog: catalog}
	if os.Getenv("TANKER_HANDOFF_VANILLA") == "1" {
		if err := launcher.Apply(nil); err != nil {
			t.Fatal(err)
		}
		return
	}
	if err := launcher.Apply([]string{tankerID}); err != nil {
		t.Fatal(err)
	}
	install := installation{root: game}
	var receipt struct {
		Format int `json:"format"`
	}
	// Read the exact on-disk receipt consumed by old and new installers.
	contents, err := os.ReadFile(install.destination(tankerReceiptPath))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(contents, &receipt); err != nil || receipt.Format != 2 {
		t.Fatalf("standalone receipt format = %d: %v", receipt.Format, err)
	}
}
