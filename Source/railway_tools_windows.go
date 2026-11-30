package main

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"unicode/utf16"
)

func railwayMapCommand(ctx context.Context, helper, maps, delta string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, helper, "-assets-maps", maps, "-delta", delta)
	const createNoWindow = 0x08000000
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow, HideWindow: true}
	return cmd
}

func (launcher *Launcher) OpenRailwaySound() error {
	executable := filepath.Join(launcher.GameDir, "game.exe")
	hash, err := fileDigest(executable)
	if err != nil {
		return err
	}
	rva, ok := railwaySoundRVA[hash]
	if !ok {
		return fmt.Errorf("enable and apply Railway Shuttle before opening Railway Sound")
	}
	tool := filepath.Join(launcher.bundleDir, "Tools", "Railway Sound")
	source := filepath.Join(tool, "RailwaySound.cs")
	if info, err := os.Stat(source); err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("Railway Sound is missing. Keep the Tools folder beside the launcher")
	}
	windows := os.Getenv("SystemRoot")
	if windows == "" {
		return fmt.Errorf("Windows PowerShell could not be found")
	}
	powershell := filepath.Join(windows, "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
	cmd := exec.Command(powershell, "-NoLogo", "-NoProfile", "-ExecutionPolicy", "Bypass", "-EncodedCommand", encodePowerShell(railwaySoundCommand))
	cmd.Dir = tool
	cmd.Env = append(os.Environ(),
		"GROUNDWORK_RAILWAY_SOUND_DIR="+tool,
		"GROUNDWORK_RAILWAY_SOUND_SHA256="+hash,
		"GROUNDWORK_RAILWAY_SOUND_RVA="+strconv.FormatUint(uint64(rva), 10),
	)
	const createNewConsole = 0x00000010
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNewConsole}
	return startGameCommand(cmd)
}

var railwaySoundRVA = map[string]uint32{
	"9051c056735a0122b1f3a048da12d3a6e47e0cb582fcbf6656fa53a7ff771823": 483942688,
	"5d6dab330236223ebc8be33c67eebb12eeea6828d86b9946b42d6e820a7162bc": 485163296,
	"ae834b31e2933a998fd28273d8afa7280103d6c541c3dae34702bdd7f4d9061b": 490455328,
	"3269cbd4fbbd304f631659142f49ee0eaf72173d699c031fdc9bb213594361be": 491675936,
}

const railwaySoundCommand = `
$ErrorActionPreference = 'Stop'
try {
    $root = $env:GROUNDWORK_RAILWAY_SOUND_DIR
    $config = Get-Content -LiteralPath (Join-Path $root 'RailwaySound.json') -Raw | ConvertFrom-Json
    $volume = 0.85
    if ($null -ne $config.volume) { $volume = [double]$config.volume }
    $folder = 'RailwaySounds'
    if ($config.assets_dir) { $folder = [string]$config.assets_dir }
    $whistle = '0'
    if ($config.whistle_key) { $whistle = ([string]$config.whistle_key).ToUpperInvariant() }
    if ($whistle -cnotmatch '^[0-9A-Z]$') { throw 'Choose one digit or letter for whistle_key.' }
    Add-Type -TypeDefinition (Get-Content -LiteralPath (Join-Path $root 'RailwaySound.cs') -Raw)
    [QuarryRailway.RailwaySound]::Run(
        [string]$env:GROUNDWORK_RAILWAY_SOUND_SHA256,
        [uint32]$env:GROUNDWORK_RAILWAY_SOUND_RVA,
        (Join-Path $root $folder),
        $volume,
        [int][char]$whistle
    )
}
catch {
    [Console]::Error.WriteLine($_.Exception.Message)
    exit 1
}
`

func encodePowerShell(command string) string {
	words := utf16.Encode([]rune(command))
	data := make([]byte, len(words)*2)
	for i, word := range words {
		binary.LittleEndian.PutUint16(data[i*2:], word)
	}
	return base64.StdEncoding.EncodeToString(data)
}
