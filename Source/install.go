package main

import (
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const installDirName = ".groundwork-mod-launcher"

const (
	legacySilverpineMapName = "assets/maps/Silverpine_Reach_v2.4.groundwork-simulator-map"
	legacySilverpineMapHash = "5dedddec09f1ccd10412ef7b2535df5aba9e5a3239dc3bc31cab4dd9c9e48e9a"
	silverpineMapName       = "assets/maps/Silverpine_Reach_v2.6.groundwork-simulator-map"
	silverpineMapHash       = "6cb21466d1d99c33c3ebb30179cad97c4037d07f007c89c225ec6a4c47895022"
)

type fileChange struct {
	Name         string `json:"name"`
	Before       string `json:"before"`
	After        string `json:"after"`
	CommunityMap bool   `json:"communityMap,omitempty"`
	data         []byte
	source       string
}

type installation struct {
	root           string
	dataDir        string
	catalog        modCatalog
	community      []communityMod
	communityStage string
}

func (launcher *Launcher) apply(selected []string) error {
	return launcher.withInstallation(func(install *installation) error {
		_, err := install.applySelection(selected)
		return err
	})
}

func (launcher *Launcher) withInstallation(action func(*installation) error) error {
	root, err := validGameDir(launcher.GameDir)
	if err != nil {
		return err
	}
	install := installation{
		root: root, dataDir: filepath.Join(root, installDirName), catalog: launcher.catalog, community: launcher.community,
	}
	if err := os.MkdirAll(install.dataDir, 0700); err != nil {
		return fmt.Errorf("write access is needed in the game folder: %w", err)
	}
	unlock, err := lockInstall(filepath.Join(install.dataDir, "lock"))
	if err != nil {
		return fmt.Errorf("lock the game folder for changes: %w", err)
	}
	defer unlock()
	return action(&install)
}

func (install *installation) applySelection(selected []string) (string, error) {
	if err := ensureGameClosed(install.root); err != nil {
		return "", err
	}
	install.cleanOrphanTransactions()
	if err := install.recover(); err != nil {
		return "", fmt.Errorf("recover the previous mod change: %w", err)
	}
	key, err := install.catalog.profileFor(selected)
	if err != nil {
		return "", err
	}
	if slices.ContainsFunc(selected, func(id string) bool { return strings.HasPrefix(id, communityPackIDPrefix) }) {
		install.communityStage, err = os.MkdirTemp(install.dataDir, "stage-")
		if err != nil {
			return "", fmt.Errorf("prepare community worksites: %w", err)
		}
		defer os.RemoveAll(install.communityStage)
	}
	changes, err := install.plan(key, selected)
	if err != nil {
		return "", err
	}
	desired := install.catalog.profiles[key]
	if len(changes) == 0 {
		return desired, install.checkTransactionExecutable(desired)
	}
	return desired, install.execute(changes)
}

func (install *installation) plan(key profile, selected []string) ([]fileChange, error) {
	var changes []fileChange
	active, err := currentHash(install.destination("game.exe"))
	if err != nil {
		return nil, err
	}
	if previousGameHashes[active] {
		return nil, fmt.Errorf("Steam still has an earlier game.exe. Update Groundwork Simulator to %s and apply again", gameVersion)
	}
	if !install.catalog.knows(active) {
		return nil, fmt.Errorf("the selected game.exe is unsupported. Apply mods to the original Groundwork Simulator %s executable or a recognized mod profile", gameVersion)
	}
	desired := install.catalog.profiles[key]
	ownership, beforeOwnership, err := install.loadOwnership()
	if err != nil {
		return nil, err
	}
	if owned := ownership.Owned[silverpineMapName]; owned != "" {
		// Withdraw the released map only when the launcher installed this copy.
		if existing, err := currentHash(install.destination(silverpineMapName)); err == nil && existing == silverpineMapHash && owned == existing {
			changes = append(changes, fileChange{Name: silverpineMapName, Before: existing})
		}
		delete(ownership.Owned, silverpineMapName)
	}
	retired, err := install.retireRailwayMaps(ownership.Owned)
	if err != nil {
		return nil, err
	}
	changes = append(changes, retired...)
	standalone := map[string]standaloneCompanions{
		coupeID: install.standaloneCompanions(coupeID, "Orange_Road_Coupe/", "SetAName.OrangeRoadCoupe.Campaign"),
		slotsID: install.standaloneCompanions(slotsID, "Paydirt_Slots/", "SetAName.PaydirtSlots"),
	}
	files := install.catalog.files
	earthwork := railwayMapByName(railwayEarthworkMapName)
	if key.railway {
		generated, err := earthwork.prepare(install.catalog, install.root)
		if err != nil {
			return nil, fmt.Errorf("prepare Earthwork: %w", err)
		}
		if generated.name == "" {
			return nil, errors.New("Railway Shuttle needs a supported MAIN MAP v2 map to build Earthwork")
		}
		refined, err := refineEarthwork(generated)
		if err != nil {
			return nil, fmt.Errorf("update Earthwork: %w", err)
		}
		if refined.hash != generated.hash {
			existing, err := currentHash(install.destination(earthwork.name))
			if err != nil {
				return nil, err
			}
			if existing == generated.hash {
				backup, err := install.retainPreviousEarthwork(generated)
				if err != nil {
					return nil, err
				}
				if backup.Name != "" {
					changes = append(changes, backup)
				}
				// Accept an exact previous release even when it was originally
				// copied into the game without a launcher ownership record.
				ownership.Owned[earthwork.name] = existing
			}
		}
		files = append(slices.Clone(files), refined)
	} else if owned := ownership.Owned[earthwork.name]; owned != "" {
		if existing, err := earthwork.fileHash(install.destination(earthwork.name)); err == nil && existing == owned {
			changes = append(changes, fileChange{Name: earthwork.name, Before: existing})
		}
		delete(ownership.Owned, earthwork.name)
	}
	for _, file := range files {
		want := slices.Contains(selected, file.modID)
		mapFile := managedMapPath(file.name)
		owned := ownership.Owned[file.name]
		protected := standalone[file.modID].protects(file.name)
		if !want && ((mapFile && owned == "") || protected) {
			continue
		}
		before, err := currentHash(install.destination(file.name))
		if err != nil {
			return nil, err
		}
		if mapFile && before != owned {
			delete(ownership.Owned, file.name)
			owned = ""
			if !want {
				continue
			}
		}
		if before != "" && protected && before != file.hash {
			return nil, fmt.Errorf("a standalone mod installation uses %s. Update or remove it before changing this file", file.name)
		}
		if before != "" && before != owned && !managedFileMatches(file, before) {
			if want {
				if file.name == railwayAudioDir+"RailwaySound.json" {
					change, err := updateRailwayAudioConfig(install.destination(file.name), file, before)
					if err != nil {
						return nil, err
					}
					if change.Before != change.After {
						changes = append(changes, change)
					}
					continue
				}
				return nil, fmt.Errorf("a different file already uses %s. Move or rename it before enabling this mod", file.name)
			}
			continue
		}
		var after string
		if want {
			after = file.hash
		}
		if before != after {
			changes = append(changes, fileChange{Name: file.name, Before: before, After: after, data: file.data})
			if mapFile {
				if want {
					ownership.Owned[file.name] = after
				} else {
					delete(ownership.Owned, file.name)
				}
			}
		}
	}
	communityChanges, err := install.planCommunityFiles(selected, files, ownership.CommunityMaps)
	if err != nil {
		return nil, err
	}
	changes = append(changes, communityChanges...)
	receipt, err := install.protectTankerStandaloneReceipt(desired)
	if err != nil {
		return nil, err
	}
	if receipt.Name != "" {
		changes = append(changes, receipt)
	}
	state, err := ownership.change(beforeOwnership, desired, key)
	if err != nil {
		return nil, err
	}
	// Even a file-only change must commit against the executable it was
	// planned for. Steam can replace it without taking the launcher lock.
	if active != desired || len(changes) != 0 || state.Before != state.After {
		changes = append(changes, fileChange{Name: "game.exe", Before: active, After: desired})
	}
	if state.Before != state.After {
		changes = append(changes, state)
	}
	return changes, nil
}

func (install installation) destination(name string) string {
	return filepath.Join(install.root, filepath.FromSlash(name))
}

func (install installation) cleanOrphanTransactions() {
	entries, err := os.ReadDir(install.dataDir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		suffix, generated := strings.CutPrefix(entry.Name(), "stage-")
		if !generated {
			suffix, generated = strings.CutPrefix(entry.Name(), "complete-")
		}
		if _, err := strconv.ParseUint(suffix, 10, 32); generated && err == nil {
			// Retry on the next Apply if a file is still open.
			os.RemoveAll(filepath.Join(install.dataDir, entry.Name()))
		}
	}
}

func (install installation) recover() error {
	pending := filepath.Join(install.dataDir, "pending")
	var changes []fileChange
	if err := readJSON(filepath.Join(pending, "changes.json"), &changes); err != nil {
		if _, statErr := os.Stat(pending); errors.Is(statErr, os.ErrNotExist) {
			return nil
		}
		return err
	}
	for index, change := range changes {
		// Version 0.1.0 stored these map names without a directory.
		if name := "assets/maps/" + change.Name; slices.Contains(retiredRailwayMapNames[:], name) {
			change.Name = name
			changes[index] = change
		}
		for _, file := range install.catalog.files {
			if file.name == "assets/maps/"+change.Name {
				change.Name = file.name
				changes[index] = change
				break
			}
		}
		if change.Name == "game.exe" && (previousGameHashes[change.Before] || previousGameHashes[change.After]) {
			active, err := currentHash(install.destination(change.Name))
			if err != nil {
				return err
			}
			if active != stockHash {
				return fmt.Errorf("the pending transaction belongs to the previous game build. Update Groundwork Simulator to %s or recover with the previous launcher", gameVersion)
			}
		}
		if !install.validChange(change) {
			return fmt.Errorf("invalid file in saved mod transaction")
		}
	}
	gameIndex := slices.IndexFunc(changes, func(change fileChange) bool { return change.Name == "game.exe" })
	if gameIndex >= 0 {
		// An unrecognized executable requires resolving the conflict before
		// rolling back files that may be needed by that executable.
		if err := install.put(pending, gameIndex, changes[gameIndex], true); err != nil {
			return err
		}
	}
	ownershipIndex := -1
	var conflicts error
	for i := len(changes) - 1; i >= 0; i-- {
		change := changes[i]
		if i == gameIndex {
			continue
		}
		if change.Name == ownershipName {
			ownershipIndex = i
			continue
		}
		err := install.restoreTransactionFile(pending, i, change)
		if err != nil {
			conflicts = errors.Join(conflicts, err)
		}
	}
	if conflicts != nil {
		// Keep the ownership record and any unused snapshots with the
		// pending journal so recovery can safely retry.
		return conflicts
	}
	if ownershipIndex >= 0 {
		if err := install.put(pending, ownershipIndex, changes[ownershipIndex], true); err != nil {
			return err
		}
	}
	return finishTransaction(pending)
}

func (install installation) restoreTransactionFile(pending string, index int, change fileChange) error {
	if validRetiredRailwayBackup(change) {
		// Remove an archive created by the transaction only after the exact
		// original is back at its visible path.
		name := "assets/maps/" + filepath.Base(change.Name)
		hash, err := currentHash(install.destination(name))
		if err != nil || hash != change.After {
			return err
		}
	}
	return install.put(pending, index, change, true)
}

func (install installation) validChange(change fileChange) bool {
	if !isSafeManagedPath(change.Name) {
		return false
	}
	if change.CommunityMap {
		return communityMapPath(change.Name) && change.Before != change.After &&
			validDigestOrEmpty(change.Before) && validDigestOrEmpty(change.After)
	}
	if change.Name == "game.exe" {
		return install.knowsTransactionExecutable(change.Before) && install.knowsTransactionExecutable(change.After)
	}
	if change.Name == tankerReceiptPath {
		return change.Before != "" && change.After != "" && validDigestOrEmpty(change.Before) && validDigestOrEmpty(change.After)
	}
	if railwayMapByName(change.Name) != nil || slices.Contains(retiredRailwayMapNames[:], change.Name) || change.Name == silverpineMapName || change.Name == ownershipName || change.Name == railwayAudioDir+"RailwaySound.json" {
		return validDigestOrEmpty(change.Before) && validDigestOrEmpty(change.After)
	}
	if validRetiredRailwayBackup(change) {
		return true
	}
	// Older launchers could include this map in an interrupted transaction.
	if change.Name == legacySilverpineMapName {
		return (change.Before == "" || change.Before == legacySilverpineMapHash) &&
			(change.After == "" || change.After == legacySilverpineMapHash)
	}
	for _, file := range install.catalog.files {
		if change.Name == file.name {
			if managedMapPath(file.name) {
				return validDigestOrEmpty(change.Before) && validDigestOrEmpty(change.After)
			}
			return (change.Before == "" || managedFileMatches(file, change.Before)) &&
				(change.After == "" || managedFileMatches(file, change.After))
		}
	}
	return false
}

func (install installation) knowsTransactionExecutable(hash string) bool {
	return install.catalog.knows(hash) || previousGameHashes[hash]
}

func validDigestOrEmpty(hash string) bool {
	decoded, err := hex.DecodeString(hash)
	return hash == "" || (err == nil && len(decoded) == 32)
}

func (install installation) execute(changes []fileChange) error {
	staged, err := os.MkdirTemp(install.dataDir, "stage-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staged)
	for i, change := range changes {
		if err := install.prepare(staged, i, change); err != nil {
			return fmt.Errorf("prepare %s: %w", change.Name, err)
		}
	}
	if err := writeJSON(filepath.Join(staged, "changes.json"), &changes); err != nil {
		return err
	}
	if err := ensureGameClosed(install.root); err != nil {
		return err
	}
	gameIndex := slices.IndexFunc(changes, func(change fileChange) bool { return change.Name == "game.exe" })
	if gameIndex >= 0 && changes[gameIndex].Before == changes[gameIndex].After {
		if err := install.checkTransactionExecutable(changes[gameIndex].Before); err != nil {
			return err
		}
	}
	pending := filepath.Join(install.dataDir, "pending")
	if err := os.Rename(staged, pending); err != nil {
		return err
	}
	for i, change := range changes {
		if i == gameIndex && change.Before == change.After {
			continue
		}
		if err := install.put(pending, i, change, false); err != nil {
			rollback := install.recover()
			return errors.Join(fmt.Errorf("change %s: %w", change.Name, err), rollback)
		}
	}
	if gameIndex >= 0 {
		if err := install.checkTransactionExecutable(changes[gameIndex].After); err != nil {
			return errors.Join(err, install.recover())
		}
	}
	return finishTransaction(pending)
}

func (install installation) checkTransactionExecutable(expected string) error {
	active, err := currentHash(install.destination("game.exe"))
	if err != nil {
		return err
	}
	if active != expected {
		return errors.New("game.exe changed outside the launcher")
	}
	return nil
}

func finishTransaction(pending string) error {
	finished, err := os.MkdirTemp(filepath.Dir(pending), "complete-")
	if err != nil {
		return err
	}
	if err := os.Rename(pending, filepath.Join(finished, "transaction")); err != nil {
		os.Remove(finished)
		return err
	}
	os.RemoveAll(finished)
	return nil
}

func (install installation) prepare(staged string, index int, change fileChange) error {
	if change.Name == "game.exe" && change.Before == change.After {
		return nil
	}
	target := install.destination(change.Name)
	if change.Before != "" {
		before := changeBlob(staged, index, true)
		// Replacements use a new file. A same-volume link keeps the prior
		// bytes available for rollback without duplicating the executable.
		if err := os.Link(target, before); err != nil {
			if err := copyFile(target, before); err != nil {
				return err
			}
		}
		if err := verifyFile(before, change.Before); err != nil {
			return err
		}
	}
	if change.After == "" {
		return nil
	}
	after := changeBlob(staged, index, false)
	if change.Name == "game.exe" {
		return install.buildExecutable(change, changeBlob(staged, index, true), after)
	}
	if change.source != "" {
		return copyFile(change.source, after)
	}
	if change.data != nil {
		return placeFile(after, func(output *os.File) error {
			_, err := output.Write(change.data)
			return err
		})
	}
	for _, file := range install.catalog.files {
		if file.name == change.Name {
			return placeFile(after, func(output *os.File) error {
				_, err := output.Write(file.data)
				return err
			})
		}
	}
	return fmt.Errorf("missing managed file")
}

func (install installation) buildExecutable(change fileChange, before, after string) error {
	stock := filepath.Join(install.dataDir, "original-"+gameVersion+".exe.bak")
	backupHash, err := currentHash(stock)
	if err != nil {
		return fmt.Errorf("verify the launcher backup: %w", err)
	}
	if backupHash != stockHash {
		baseFile, baseHash := before, change.Before
		if slices.Contains(install.catalog.olderRailway, baseHash) {
			manual := filepath.Join(install.root, "game.exe.before-railway-shuttle-"+gameVersion+".bak")
			if hash, err := currentHash(manual); err == nil && (hash == stockHash || hash == menuHash) {
				baseFile, baseHash = manual, hash
			}
		}
		if expected := install.catalog.olderTanker[baseHash]; expected != "" {
			manual := filepath.Join(install.root, "Ready_Set_Gas", "game.before-ready-set-gas.bak")
			if hash, err := currentHash(manual); err == nil && hash == expected {
				baseFile, baseHash = manual, hash
			}
		}
		rebuilt := after + ".stock"
		if err := install.catalog.restoreStock(baseFile, rebuilt, baseHash); err != nil {
			return fmt.Errorf("rebuild the launcher backup from a verified executable: %w", err)
		}
		if err := verifyFile(rebuilt, stockHash); err != nil {
			return err
		}
		if backupHash != "" {
			archive, err := os.MkdirTemp(install.dataDir, "invalid-original-")
			if err != nil {
				return err
			}
			retained := filepath.Join(archive, filepath.Base(stock))
			if err := os.Link(stock, retained); err != nil {
				if err := copyFile(stock, retained); err != nil {
					os.RemoveAll(archive)
					return fmt.Errorf("retain the damaged launcher backup: %w", err)
				}
			}
			if err := verifyFile(retained, backupHash); err != nil {
				os.RemoveAll(archive)
				return fmt.Errorf("retain the damaged launcher backup: %w", err)
			}
		}
		if err := moveReplace(rebuilt, stock); err != nil {
			return err
		}
	}
	return install.catalog.realize(stock, after, change.After)
}

func managedFileMatches(file managedFile, hash string) bool {
	if file.modID == coupeID && slices.Contains(earlierCoupeAudioFiles[file.name], hash) {
		return true
	}
	if file.modID == railID && hash != "" &&
		(earlierRailwayWAVFiles[file.name] == hash ||
			(file.name == railwayAudioDir+"RailwaySounds/steam_idle.wav" && hash == launcherV0265RailwaySteamIdleSHA)) {
		return true
	}
	if file.name == railwayAudioDir+"RailwaySound.json" &&
		(earlierTankerRailwayConfigs[hash] || hash == launcherV0210RailwayAudioConfigSHA ||
			hash == launcherV0211RailwayAudioConfigSHA || hash == launcherV0212RailwayAudioConfigSHA ||
			hash == launcherV0214RailwayAudioConfigSHA || hash == launcherV0215RailwayAudioConfigSHA ||
			hash == launcherV0216RailwayAudioConfigSHA ||
			hash == launcherV0217RailwayAudioConfigSHA || hash == launcherV0218RailwayAudioConfigSHA || hash == launcherV0219RailwayAudioConfigSHA || hash == launcherV0220RailwayAudioConfigSHA || hash == launcherV0221RailwayAudioConfigSHA || hash == launcherV0222RailwayAudioConfigSHA || hash == launcherV0223RailwayAudioConfigSHA || hash == launcherLamboV0214RailwayAudioConfigSHA ||
			hash == launcherV0226RailwayAudioConfigSHA || hash == launcherV0228RailwayAudioConfigSHA || hash == launcherV0229RailwayAudioConfigSHA || hash == launcherV0230RailwayAudioConfigSHA || hash == launcherV0231RailwayAudioConfigSHA || hash == launcherV0232RailwayAudioConfigSHA || hash == launcherV0233RailwayAudioConfigSHA || hash == launcherV0234RailwayAudioConfigSHA || hash == launcherV0235RailwayAudioConfigSHA || hash == launcherV0236RailwayAudioConfigSHA || hash == launcherV0237RailwayAudioConfigSHA || hash == launcherV0238RailwayAudioConfigSHA || hash == launcherV0239RailwayAudioConfigSHA || hash == launcherV0240RailwayAudioConfigSHA || hash == launcherV0241RailwayAudioConfigSHA || hash == launcherV0242RailwayAudioConfigSHA || hash == launcherV0244RailwayAudioConfigSHA || hash == launcherV0245RailwayAudioConfigSHA || hash == launcherV0247RailwayAudioConfigSHA || hash == launcherV0248RailwayAudioConfigSHA || hash == launcherV0249RailwayAudioConfigSHA || hash == launcherV0250RailwayAudioConfigSHA || hash == launcherV0252RailwayAudioConfigSHA || hash == launcherV0251RailwayAudioConfigSHA || hash == launcherV0246RailwayAudioConfigSHA || hash == launcherV0243RailwayAudioConfigSHA ||
			hash == "43d845d38ab18cf4aa4beff6e94b0202ee5891f75a08c43d78f9590c8947ee5f" || hash == "f82210c575db7bf31b2e89b0deda9351b8788390e34da423db60c994a229b610") {
		return true
	}
	return hash == file.hash ||
		(file.name == railwayAudioWorkerPath && (hash == launcherV0277RailwayAudioWorkerSHA || hash == launcherV0256RailwayAudioWorkerSHA ||
			hash == launcherV0258RailwayAudioWorkerSHA || hash == launcherV0259RailwayAudioWorkerSHA ||
			hash == launcherV0260RailwayAudioWorkerSHA || hash == launcherV0268RailwayAudioWorkerSHA)) ||
		(file.name == "Paydirt_Slots/PaydirtSlots.exe" && (hash == launcherV0211PaydirtPanelSHA || hash == launcherV0221PaydirtPanelSHA || hash == launcherV0233PaydirtPanelSHA || hash == launcherV0234PaydirtPanelSHA || hash == "bdc8e5fd41f4f1ab74e1a65b3dd168ca401c4ae38cc09f2a90beeb39195d84fb")) ||
		(file.name == railwayAudioDir+"RailwaySound.json" &&
			(hash == "cd02b6420a13d26f0cab3842665de3f4e79e186fd4f3df0c1cfe8ea9758b2c18" ||
				hash == "b35baa437c37e17bf93f62c9afe4843b052ac94736b594c905ee2bda57df149f" ||
				hash == "930749cda01dc09c700a05d270bc360dd0a91b9fd383f871468a9970a9ee8495" ||
				hash == "b6b1a3fbfb7c7d667e04a8382af9ac8f832935f8c35b7d4817748e812d4c1639" ||
				hash == quarryV025AudioConfigSHA || hash == previousGameRailwayAudioConfigSHA256 ||
				hash == previous075RailwayAudioConfigSHA256 || hash == steam0149AudioConfigSHA256 ||
				hash == launcherV0279RailwayAudioConfigSHA || hash == launcherV0277RailwayAudioConfigSHA))
}

func changeBlob(stage string, index int, before bool) string {
	state := "after-"
	if before {
		state = "before-"
	}
	return filepath.Join(stage, state+strconv.Itoa(index))
}

func verifyFile(path, expected string) error {
	hash, err := fileDigest(path)
	if err != nil {
		return err
	}
	if hash != expected {
		return fmt.Errorf("integrity check failed for %s", filepath.Base(path))
	}
	return nil
}

func (install installation) put(stage string, index int, change fileChange, rollback bool) error {
	expected, desired := change.Before, change.After
	if rollback {
		expected, desired = desired, expected
	}
	path := install.destination(change.Name)
	if change.Name == "game.exe" && rollback {
		superseded, err := install.recoverExecutableSwap(stage, index, change)
		if err != nil || superseded {
			return err
		}
	}
	active, err := currentHash(path)
	if err != nil {
		return err
	}
	if active == desired {
		return nil
	}
	// Steam may restore verified stock while a launcher transaction is pending.
	if rollback && change.Name == "game.exe" && active == stockHash {
		return nil
	}
	if active != expected {
		return fmt.Errorf("%s changed outside the launcher", change.Name)
	}
	if desired == "" {
		return os.Remove(path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	blob := changeBlob(stage, index, rollback)
	if err := verifyFile(blob, desired); err != nil {
		return err
	}
	if change.Name == "game.exe" {
		return install.commitExecutable(stage, index, blob, expected, desired, rollback, replaceExecutableRetaining)
	}
	// A rollback of a retired map restores the exact earlier file, which may
	// have been generated by a launcher with a different set of map revisions.
	restoringRetiredMap := rollback && change.After == "" && slices.Contains(retiredRailwayMapNames[:], change.Name)
	if spec := railwayMapByName(change.Name); spec != nil && !restoringRetiredMap {
		if hash, err := spec.fileHash(blob); err != nil || hash != desired {
			return fmt.Errorf("verify the staged railway map: %v", err)
		}
	}
	return moveReplace(blob, path)
}
