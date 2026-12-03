package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func executableSwapFixture(t *testing.T) (installation, string, fileChange) {
	t.Helper()
	install := retirementFixture(t, map[string]string{})
	previous, err := currentHash(install.destination("game.exe"))
	if err != nil {
		t.Fatal(err)
	}
	pending := filepath.Join(install.dataDir, "pending")
	candidate := []byte("launcher-selected executable")
	putTestMap(t, install, installDirName+"/pending/after-0", candidate)
	if err := os.Link(install.destination("game.exe"), changeBlob(pending, 0, true)); err != nil {
		t.Fatal(err)
	}
	change := fileChange{Name: "game.exe", Before: previous, After: digest(candidate)}
	install.catalog.patches[change.After] = binaryPatch{}
	if err := writeJSON(filepath.Join(pending, "changes.json"), []fileChange{change}); err != nil {
		t.Fatal(err)
	}
	return install, pending, change
}

func TestExecutableSwapPreservesConcurrentSteamUpdate(t *testing.T) {
	for _, rollback := range []bool{false, true} {
		name := "apply"
		if rollback {
			name = "rollback"
		}
		t.Run(name, func(t *testing.T) {
			install, pending, change := executableSwapFixture(t)
			if rollback {
				if err := install.put(pending, 0, change, false); err != nil {
					t.Fatal(err)
				}
			}
			expected, desired := change.Before, change.After
			if rollback {
				expected, desired = desired, expected
			}
			external := []byte("Steam replacement immediately before commit")
			err := install.commitExecutable(pending, 0, changeBlob(pending, 0, rollback), expected, desired, rollback,
				func(candidate, active, displaced string) error {
					if err := placeFile(active, func(file *os.File) error {
						_, err := file.Write(external)
						return err
					}); err != nil {
						return err
					}
					return replaceExecutableRetaining(candidate, active, displaced)
				})
			if err == nil || !strings.Contains(err.Error(), "changed outside the launcher") {
				t.Fatalf("expected an explicit Steam replacement conflict, got %v", err)
			}
			if err := verifyFile(install.destination("game.exe"), digest(external)); err != nil {
				t.Fatal(err)
			}
			if err := install.recover(); err != nil {
				t.Fatalf("recover pending changes after supersession: %v", err)
			}
			if err := verifyFile(install.destination("game.exe"), digest(external)); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(pending); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("expected finished recovery, got %v", err)
			}
		})
	}
}

func TestInterruptedExecutableSwapRecoversWhenGamePathIsMissing(t *testing.T) {
	install, pending, change := executableSwapFixture(t)
	displaced := displacedExecutable(pending, 0, false)
	active := install.destination("game.exe")
	if err := moveNoReplace(active, displaced); err != nil {
		t.Fatal(err)
	}
	if !pendingExecutableSwap(install.root) {
		t.Fatal("missing executable path did not expose the pending swap")
	}
	if err := install.recover(); err != nil {
		t.Fatal(err)
	}
	if err := verifyFile(active, change.Before); err != nil {
		t.Fatal(err)
	}
}

func TestInterruptedExecutableConflictKeepsBothSteamBuilds(t *testing.T) {
	for _, newestAtTarget := range []bool{false, true} {
		name := "second update moved aside before interruption"
		if newestAtTarget {
			name = "second update already at active path"
		}
		t.Run(name, func(t *testing.T) {
			install, pending, _ := executableSwapFixture(t)
			first, second := []byte("first Steam build"), []byte("latest Steam build")
			active := install.destination("game.exe")
			displaced := displacedExecutable(pending, 0, false)
			if err := os.WriteFile(displaced, first, 0600); err != nil {
				t.Fatal(err)
			}
			if newestAtTarget {
				if err := os.WriteFile(active, second, 0600); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := os.WriteFile(displaced+".restoring", second, 0600); err != nil {
					t.Fatal(err)
				}
				if err := os.Remove(active); err != nil {
					t.Fatal(err)
				}
			}
			if err := install.recover(); err != nil {
				t.Fatal(err)
			}
			if err := verifyFile(active, digest(second)); err != nil {
				t.Fatal(err)
			}
			archives, err := filepath.Glob(filepath.Join(install.dataDir, "external-executable-*", "game.exe"))
			if err != nil || len(archives) != 1 {
				t.Fatalf("expected one retained external build, got %v, %v", archives, err)
			}
			if err := verifyFile(archives[0], digest(first)); err != nil {
				t.Fatal(err)
			}
		})
	}
}
