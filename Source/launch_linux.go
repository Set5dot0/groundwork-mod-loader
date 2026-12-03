package main

import "os"

func openExecutableForLaunch(path string) (*os.File, error) { return os.Open(path) }

func waitForSteamGame(string) error { return nil }
