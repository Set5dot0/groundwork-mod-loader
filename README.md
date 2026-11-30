# Groundwork Mod Launcher

A Windows x64 launcher for Groundwork Simulator 0.1.4.7. Version 0.1.0 lets you enable Menu Map Selector v0.3.2, Titan Canyon v0.36, and Railway Shuttle v0.1.8 from one window.

[Download v0.1.0](https://github.com/Set5dot0/groundwork-mod-loader/releases/tag/v0.1.0) · [Browse the launcher source](Source/)

## Run the launcher

Extract the release ZIP and keep the `Mods/` folder beside `Groundwork Mod Launcher.exe`. Open the launcher, select your Groundwork installation, and choose the mods you want to enable.

## Build from source

On Windows x64 with Go 1.24 or newer, run these commands from the repository root.

```powershell
cd Source
go build -trimpath -buildvcs=false -ldflags "-s -w -H windowsgui" -o "../Groundwork Mod Launcher.exe" .
```

Copy the `Mods/` folder from the v0.1.0 release ZIP next to the executable to use the bundled mods. The launcher uses the Go standard library.
