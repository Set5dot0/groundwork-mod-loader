package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

const (
	tankerReceiptPath = "Ready_Set_Gas/install.json"
	tankerBackupPath  = "Ready_Set_Gas/game.before-ready-set-gas.bak"
)

// protectTankerStandaloneReceipt marks a verified standalone receipt when an
// older remover could mistake the launcher-owned executable for its own.
func (install installation) protectTankerStandaloneReceipt(desired string) (fileChange, error) {
	if desired == "" || (desired != install.catalog.profiles[profile{tanker: true}] &&
		desired != install.catalog.profiles[profile{menu: true, tanker: true}]) {
		return fileChange{}, nil
	}
	input := install.catalog.patches[desired].inputHash
	if input == "" {
		return fileChange{}, nil
	}

	support, err := os.Lstat(install.destination("Ready_Set_Gas"))
	if errors.Is(err, os.ErrNotExist) {
		return fileChange{}, nil
	}
	if err != nil {
		return fileChange{}, fmt.Errorf("check standalone Ready-Set-Gas folder: %w", err)
	}
	if !support.IsDir() {
		return fileChange{}, nil
	}
	path := install.destination(tankerReceiptPath)
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return fileChange{}, nil
	}
	if err != nil {
		return fileChange{}, fmt.Errorf("check standalone Ready-Set-Gas install record: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fileChange{}, nil
	}

	contents, err := os.ReadFile(path)
	if err != nil {
		return fileChange{}, fmt.Errorf("read standalone Ready-Set-Gas install record: %w", err)
	}
	var receipt struct {
		Product      string `json:"product"`
		Format       int    `json:"format"`
		InputSHA256  string `json:"inputSha256"`
		OutputSHA256 string `json:"outputSha256"`
	}
	if json.Unmarshal(contents, &receipt) != nil || receipt.Product != "SetAName.ReadySetGas" ||
		receipt.Format != 1 || receipt.InputSHA256 != input ||
		(receipt.OutputSHA256 != desired && install.catalog.olderTanker[receipt.OutputSHA256] != input) {
		return fileChange{}, nil
	}

	backup := install.destination(tankerBackupPath)
	info, err = os.Lstat(backup)
	if errors.Is(err, os.ErrNotExist) {
		return fileChange{}, nil
	}
	if err != nil {
		return fileChange{}, fmt.Errorf("check standalone Ready-Set-Gas backup: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fileChange{}, nil
	}
	backupHash, err := currentHash(backup)
	if err != nil {
		return fileChange{}, fmt.Errorf("verify standalone Ready-Set-Gas backup: %w", err)
	}
	if backupHash != input {
		return fileChange{}, nil
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(contents, &fields); err != nil {
		return fileChange{}, err
	}
	fields["format"] = json.RawMessage("2")
	data, err := json.MarshalIndent(fields, "", "  ")
	if err != nil {
		return fileChange{}, err
	}
	return fileChange{Name: tankerReceiptPath, Before: digest(contents), After: digest(data), data: data}, nil
}
