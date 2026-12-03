package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"unsafe"
)

const (
	appManifest = "appmanifest_5306540.acf"
	steamFolder = "Groundwork Simulator"
)

var (
	kernel32          = syscall.NewLazyDLL("kernel32.dll")
	moveFileEx        = kernel32.NewProc("MoveFileExW")
	replaceFileW      = kernel32.NewProc("ReplaceFileW")
	createSnapshot    = kernel32.NewProc("CreateToolhelp32Snapshot")
	processFirst      = kernel32.NewProc("Process32FirstW")
	processNext       = kernel32.NewProc("Process32NextW")
	processImage      = kernel32.NewProc("QueryFullProcessImageNameW")
	libraryPathLine   = regexp.MustCompile(`(?mi)^\s*"path"\s+"([^"\r\n]+)"`)
	installFolderLine = regexp.MustCompile(`(?mi)^\s*"installdir"\s+"([^"\r\n]+)"`)
)

func moveReplace(source, destination string) error {
	const replaceExistingAndWriteThrough = 1 | 8
	return moveWindowsFile(source, destination, replaceExistingAndWriteThrough)
}

func moveNoReplace(source, destination string) error {
	const writeThrough = 8
	return moveWindowsFile(source, destination, writeThrough)
}

func moveWindowsFile(source, destination string, flags uintptr) error {
	from, err := syscall.UTF16PtrFromString(source)
	if err != nil {
		return err
	}
	to, err := syscall.UTF16PtrFromString(destination)
	if err != nil {
		return err
	}
	ok, _, err := moveFileEx.Call(uintptr(unsafe.Pointer(from)), uintptr(unsafe.Pointer(to)), flags)
	if ok == 0 {
		return &os.LinkError{Op: "replace", Old: source, New: destination, Err: err}
	}
	return nil
}

func replaceExecutableRetaining(source, destination, displaced string) error {
	replacement, err := syscall.UTF16PtrFromString(source)
	if err != nil {
		return err
	}
	target, err := syscall.UTF16PtrFromString(destination)
	if err != nil {
		return err
	}
	backup, err := syscall.UTF16PtrFromString(displaced)
	if err != nil {
		return err
	}
	ok, _, callErr := replaceFileW.Call(
		uintptr(unsafe.Pointer(target)), uintptr(unsafe.Pointer(replacement)),
		uintptr(unsafe.Pointer(backup)), 0, 0, 0,
	)
	if ok == 0 {
		return &os.LinkError{Op: "replace with backup", Old: source, New: destination, Err: callErr}
	}
	return nil
}

func lockInstall(path string) (func(), error) {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	handle, err := syscall.CreateFile(name, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil,
		syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, err
	}
	return func() { syscall.CloseHandle(handle) }, nil
}

type processEntry struct {
	size           uint32
	usage          uint32
	pid            uint32
	defaultHeap    uintptr
	moduleID       uint32
	threadCount    uint32
	parentPID      uint32
	basePriority   int32
	flags          uint32
	executableName [260]uint16
}

func ensureGameClosed(dir string) error {
	running, err := gameProcessPresent(dir, true)
	if err != nil {
		return err
	}
	if running {
		return fmt.Errorf("close Groundwork Simulator before changing mods or launching it again")
	}
	return nil
}

func gameProcessPresent(dir string, unknownIsRunning bool) (bool, error) {
	const processSnapshot = 2
	handle, _, err := createSnapshot.Call(processSnapshot, 0)
	if syscall.Handle(handle) == syscall.InvalidHandle {
		return false, fmt.Errorf("check whether Groundwork is open: %w", err)
	}
	defer syscall.CloseHandle(syscall.Handle(handle))
	entry := processEntry{size: uint32(unsafe.Sizeof(processEntry{}))}
	executable := filepath.Join(dir, "game.exe")
	for proc := processFirst; ; proc = processNext {
		ok, _, scanErr := proc.Call(handle, uintptr(unsafe.Pointer(&entry)))
		if ok == 0 {
			if errno, ok := scanErr.(syscall.Errno); ok && errno == 18 {
				return false, nil
			}
			return false, fmt.Errorf("check whether Groundwork is open: %w", scanErr)
		}
		if !strings.EqualFold(syscall.UTF16ToString(entry.executableName[:]), "game.exe") {
			continue
		}
		image, imageErr := getProcessImage(entry.pid)
		const processExited = syscall.Errno(87)
		if imageErr == processExited {
			continue
		}
		if imageErr != nil {
			if unknownIsRunning {
				return true, nil
			}
			continue
		}
		if strings.EqualFold(filepath.Clean(image), executable) {
			return true, nil
		}
	}
}

func getProcessImage(pid uint32) (string, error) {
	const queryLimitedInformation = 0x1000
	handle, err := syscall.OpenProcess(queryLimitedInformation, false, pid)
	if err != nil {
		return "", err
	}
	defer syscall.CloseHandle(handle)
	name := make([]uint16, 32768)
	size := uint32(len(name))
	ok, _, err := processImage.Call(uintptr(handle), 0, uintptr(unsafe.Pointer(&name[0])), uintptr(unsafe.Pointer(&size)))
	if ok == 0 {
		return "", err
	}
	return syscall.UTF16ToString(name[:size]), nil
}

func registrySteamPath() string {
	keyName, _ := syscall.UTF16PtrFromString(`Software\Valve\Steam`)
	var key syscall.Handle
	if err := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, keyName, 0, syscall.KEY_QUERY_VALUE, &key); err != nil {
		return ""
	}
	defer syscall.RegCloseKey(key)
	value, _ := syscall.UTF16PtrFromString("SteamPath")
	var buf [32768]uint16
	size := uint32(unsafe.Sizeof(buf))
	var dataType uint32
	if err := syscall.RegQueryValueEx(key, value, nil, &dataType, (*byte)(unsafe.Pointer(&buf[0])), &size); err != nil {
		return ""
	}
	return filepath.FromSlash(syscall.UTF16ToString(buf[:]))
}

type steamInstallation struct {
	client   string
	gamePath string
}

func findSteamInstallations() []steamInstallation {
	roots := []string{registrySteamPath()}
	for _, variable := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		if base := os.Getenv(variable); base != "" {
			roots = append(roots, filepath.Join(base, "Steam"))
		}
	}
	var installations []steamInstallation
	visited := make(map[string]bool)
	for _, root := range roots {
		if root == "" || visited[strings.ToLower(root)] {
			continue
		}
		visited[strings.ToLower(root)] = true
		client := filepath.Join(root, "steam.exe")
		if _, err := os.Stat(client); err != nil {
			continue
		}
		libraries := []string{root}
		if data, err := os.ReadFile(filepath.Join(root, "steamapps", "libraryfolders.vdf")); err == nil {
			for _, matches := range libraryPathLine.FindAllStringSubmatch(string(data), -1) {
				libraries = append(libraries, strings.ReplaceAll(matches[1], `\\`, `\`))
			}
		}
		for _, library := range libraries {
			apps := filepath.Join(library, "steamapps")
			manifest, err := os.ReadFile(filepath.Join(apps, appManifest))
			if err != nil {
				continue
			}
			folder := steamFolder
			if matches := installFolderLine.FindStringSubmatch(string(manifest)); len(matches) == 2 {
				folder = matches[1]
			}
			if path, err := validGameDir(filepath.Join(apps, "common", folder)); err == nil {
				installations = append(installations, steamInstallation{client: client, gamePath: path})
			}
		}
	}
	return installations
}

func (launcher *Launcher) DetectGameDir() string {
	if installations := findSteamInstallations(); len(installations) > 0 {
		return installations[0].gamePath
	}
	return ""
}

func findSteamApp(dir string) string {
	for _, install := range findSteamInstallations() {
		if strings.EqualFold(install.gamePath, dir) {
			return install.client
		}
	}
	return ""
}
