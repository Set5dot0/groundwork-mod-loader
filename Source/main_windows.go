package main

import (
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

const (
	wmDestroy             = 0x0002
	wmClose               = 0x0010
	wmCommand             = 0x0111
	wmSetFont             = 0x0030
	wmStaticColor         = 0x0138
	wmActionComplete      = 0x8001
	wmUpdateCheckComplete = 0x8002

	wsChild        = 0x40000000
	wsVisible      = 0x10000000
	wsTabStop      = 0x00010000
	wsClipChildren = 0x02000000
	wsCaption      = 0x00C00000
	wsSystemMenu   = 0x00080000
	wsMinimizeBox  = 0x00020000

	bmGetCheck    = 0x00F0
	bmSetCheck    = 0x00F1
	bstChecked    = 1
	bsAutoCheck   = 3
	esAutoHScroll = 0x0080
	ssRight       = 0x0002
	ssNoPrefix    = 0x0080
)

const (
	idBrowse = 100 + iota
	idDetect
	idApply
	idPlay
	idVanilla
	idSaveEditor
	idLauncherUpdate
	idFirstMod
)

const launcherWindowClass = "GroundworkModLauncherWindow"
const modRowHeight = 55

const (
	colorBackground = 0x00F7F5F2
	colorTitle      = 0x00292119
	colorBody       = 0x004D4438
	colorError      = 0x002B237E
)

var (
	guiUser32   = syscall.NewLazyDLL("user32.dll")
	guiKernel32 = syscall.NewLazyDLL("kernel32.dll")
	guiGDI32    = syscall.NewLazyDLL("gdi32.dll")
	guiComdlg32 = syscall.NewLazyDLL("comdlg32.dll")
	guiShell32  = syscall.NewLazyDLL("shell32.dll")

	procModuleHandle        = guiKernel32.NewProc("GetModuleHandleW")
	procCreateLauncherMutex = guiKernel32.NewProc("CreateMutexW")
	procCloseLauncherMutex  = guiKernel32.NewProc("CloseHandle")
	procFindLauncherWindow  = guiUser32.NewProc("FindWindowW")
	procForegroundWindow    = guiUser32.NewProc("SetForegroundWindow")
	procDPIAware            = guiUser32.NewProc("SetProcessDPIAware")
	procSystemDPI           = guiUser32.NewProc("GetDpiForSystem")
	procWorkArea            = guiUser32.NewProc("SystemParametersInfoW")
	procAdjustRect          = guiUser32.NewProc("AdjustWindowRectEx")
	procRegisterClass       = guiUser32.NewProc("RegisterClassExW")
	procLoadCursor          = guiUser32.NewProc("LoadCursorW")
	procCreateWindow        = guiUser32.NewProc("CreateWindowExW")
	procShowWindow          = guiUser32.NewProc("ShowWindow")
	procUpdateWindow        = guiUser32.NewProc("UpdateWindow")
	procDefWindow           = guiUser32.NewProc("DefWindowProcW")
	procPostQuit            = guiUser32.NewProc("PostQuitMessage")
	procPostMessage         = guiUser32.NewProc("PostMessageW")
	procGetMessage          = guiUser32.NewProc("GetMessageW")
	procIsDialogMessage     = guiUser32.NewProc("IsDialogMessageW")
	procTranslate           = guiUser32.NewProc("TranslateMessage")
	procDispatch            = guiUser32.NewProc("DispatchMessageW")
	procSendMessage         = guiUser32.NewProc("SendMessageW")
	procSetWindowText       = guiUser32.NewProc("SetWindowTextW")
	procGetWindowTextLen    = guiUser32.NewProc("GetWindowTextLengthW")
	procGetWindowText       = guiUser32.NewProc("GetWindowTextW")
	procEnableWindow        = guiUser32.NewProc("EnableWindow")
	procSetFocus            = guiUser32.NewProc("SetFocus")
	procMessageBox          = guiUser32.NewProc("MessageBoxW")
	procCreateFont          = guiGDI32.NewProc("CreateFontW")
	procCreateBrush         = guiGDI32.NewProc("CreateSolidBrush")
	procDeleteObject        = guiGDI32.NewProc("DeleteObject")
	procSetBackgroundColor  = guiGDI32.NewProc("SetBkColor")
	procSetTextColor        = guiGDI32.NewProc("SetTextColor")
	procGetOpenFileName     = guiComdlg32.NewProc("GetOpenFileNameW")
	procFileDialogError     = guiComdlg32.NewProc("CommDlgExtendedError")
	procShellExecute        = guiShell32.NewProc("ShellExecuteW")

	ui *launcherWindow
)

type winRect struct {
	left, top, right, bottom int32
}

type winMessage struct {
	window  uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	x, y    int32
	private uint32
}

type winClass struct {
	size, style             uint32
	windowProc              uintptr
	classExtra, windowExtra int32
	instance, icon, cursor  uintptr
	background, menu        uintptr
	className               *uint16
	smallIcon               uintptr
}

type openFileName struct {
	size                         uint32
	owner, instance              uintptr
	filter, customFilter         *uint16
	maxCustomFilter, filterIndex uint32
	file                         *uint16
	maxFile                      uint32
	fileTitle                    *uint16
	maxFileTitle                 uint32
	initialDirectory, title      *uint16
	flags                        uint32
	fileOffset, fileExtension    uint16
	defaultExtension             *uint16
	customData, hook             uintptr
	templateName                 *uint16
	reserved                     uintptr
	reservedFlags, extendedFlags uint32
}

type launcherWindow struct {
	launcher                      *Launcher
	instance, window, background  uintptr
	path, status, heading         uintptr
	updateButton, updateStatus    uintptr
	bodyFont, titleFont, semibold uintptr
	actionControls                []uintptr
	modControls                   []uintptr
	dpi                           int
	busy, failed                  bool
	results                       chan launcherResult
	checkingForUpdate             bool
	updateTag                     string
	updateResults                 chan launcherUpdateResult
}

type launcherResult struct {
	message string
	err     error
	warning error
}

type launcherUpdateResult struct {
	tag    string
	err    error
	manual bool
}

func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	mutexName := utf16Pointer(`Local\SetAName.GroundworkModLauncher`)
	mutex, _, lastErr := procCreateLauncherMutex.Call(0, 0, uintptr(unsafe.Pointer(mutexName)))
	if mutex == 0 {
		showLauncherError(0, fmt.Errorf("could not start the launcher: %w", lastErr))
		return
	}
	defer procCloseLauncherMutex.Call(mutex)
	if lastErr == syscall.ERROR_ALREADY_EXISTS {
		class := utf16Pointer(launcherWindowClass)
		existing, _, _ := procFindLauncherWindow.Call(uintptr(unsafe.Pointer(class)), 0)
		if existing != 0 {
			procShowWindow.Call(existing, 9)
			procForegroundWindow.Call(existing)
		}
		return
	}

	launcher, err := OpenLauncher()
	if err != nil {
		showLauncherError(0, err)
		return
	}

	window := &launcherWindow{
		launcher:      launcher,
		dpi:           96,
		results:       make(chan launcherResult, 1),
		updateResults: make(chan launcherUpdateResult, 1),
	}
	ui = window
	if err := window.open(); err != nil {
		showLauncherError(window.window, err)
	}
}

func (window *launcherWindow) open() error {
	if procDPIAware.Find() == nil {
		procDPIAware.Call()
	}
	if procSystemDPI.Find() == nil {
		dpi, _, _ := procSystemDPI.Call()
		if dpi > 0 {
			window.dpi = int(dpi)
		}
	}
	window.instance, _, _ = procModuleHandle.Call(0)
	window.background, _, _ = procCreateBrush.Call(colorBackground)
	defer procDeleteObject.Call(window.background)

	cursor, _, _ := procLoadCursor.Call(0, 32512)
	name := utf16Pointer(launcherWindowClass)
	class := winClass{
		windowProc: syscall.NewCallback(windowProc), instance: window.instance,
		cursor: cursor, background: window.background, className: name,
	}
	class.size = uint32(unsafe.Sizeof(class))
	atom, _, err := procRegisterClass.Call(uintptr(unsafe.Pointer(&class)))
	runtime.KeepAlive(name)
	if atom == 0 {
		return fmt.Errorf("could not register the launcher window: %w", err)
	}

	const style = wsCaption | wsSystemMenu | wsMinimizeBox | wsClipChildren
	const clientWidth = 708
	clientHeight := 276 + modRowHeight*len(window.launcher.Mods)
	var work winRect
	workFound, _, _ := procWorkArea.Call(0x0030, 0, uintptr(unsafe.Pointer(&work)), 0)
	if workFound != 0 {
		widthDPI := int(work.right-work.left-24) * 96 / clientWidth
		heightDPI := int(work.bottom-work.top-44) * 96 / clientHeight
		window.dpi = max(60, min(window.dpi, widthDPI, heightDPI))
	}
	frame := winRect{right: int32(window.pixel(clientWidth)), bottom: int32(window.pixel(clientHeight))}
	procAdjustRect.Call(uintptr(unsafe.Pointer(&frame)), style, 0, 0)
	width := int(frame.right - frame.left)
	height := int(frame.bottom - frame.top)
	x := int(work.left) + (int(work.right-work.left)-width)/2
	y := int(work.top) + (int(work.bottom-work.top)-height)/2
	if x < int(work.left) {
		x = int(work.left)
	}
	if y < int(work.top) {
		y = int(work.top)
	}
	title := utf16Pointer("Groundwork Mod Launcher v" + launcherVersion)
	window.window, _, err = procCreateWindow.Call(
		0, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(title)), style,
		uintptr(x), uintptr(y), uintptr(width), uintptr(height), 0, 0, window.instance, 0,
	)
	runtime.KeepAlive(name)
	runtime.KeepAlive(title)
	if window.window == 0 {
		return fmt.Errorf("could not open the launcher window: %w", err)
	}

	window.titleFont = window.font(29, 650)
	window.bodyFont = window.font(15, 400)
	window.semibold = window.font(15, 600)
	defer procDeleteObject.Call(window.titleFont)
	defer procDeleteObject.Call(window.bodyFont)
	defer procDeleteObject.Call(window.semibold)
	window.layout()
	procShowWindow.Call(window.window, 5)
	procUpdateWindow.Call(window.window)
	procSetFocus.Call(window.path)
	window.startUpdateCheck(false)

	var message winMessage
	for {
		result, _, err := procGetMessage.Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0)
		switch int32(result) {
		case -1:
			return fmt.Errorf("launcher window stopped responding: %w", err)
		case 0:
			return nil
		}
		handled, _, _ := procIsDialogMessage.Call(window.window, uintptr(unsafe.Pointer(&message)))
		if handled == 0 {
			procTranslate.Call(uintptr(unsafe.Pointer(&message)))
			procDispatch.Call(uintptr(unsafe.Pointer(&message)))
		}
	}
}

func (window *launcherWindow) pixel(value int) int {
	return value * window.dpi / 96
}

func (window *launcherWindow) font(size, weight int) uintptr {
	family := utf16Pointer("Segoe UI")
	handle, _, _ := procCreateFont.Call(
		uintptr(-window.pixel(size)), 0, 0, 0, uintptr(weight), 0, 0, 0,
		1, 0, 0, 5, 0, uintptr(unsafe.Pointer(family)),
	)
	runtime.KeepAlive(family)
	return handle
}

func (window *launcherWindow) control(className, caption string, style, extended uintptr, id, x, y, w, h int, font uintptr) uintptr {
	name := utf16Pointer(className)
	text := utf16Pointer(caption)
	control, _, _ := procCreateWindow.Call(
		extended, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(text)), wsChild|wsVisible|style,
		uintptr(window.pixel(x)), uintptr(window.pixel(y)), uintptr(window.pixel(w)), uintptr(window.pixel(h)),
		window.window, uintptr(id), window.instance, 0,
	)
	runtime.KeepAlive(name)
	runtime.KeepAlive(text)
	if font != 0 {
		procSendMessage.Call(control, wmSetFont, font, 1)
	}
	return control
}

func (window *launcherWindow) label(text string, x, y, w, h int, font uintptr) uintptr {
	return window.control("STATIC", text, ssNoPrefix, 0, 0, x, y, w, h, font)
}

func (window *launcherWindow) button(text string, id, x, y, w, h int) uintptr {
	control := window.control("BUTTON", text, wsTabStop, 0, id, x, y, w, h, window.bodyFont)
	window.actionControls = append(window.actionControls, control)
	return control
}

func (window *launcherWindow) layout() {
	window.heading = window.label("Groundwork Mod Launcher", 30, 24, 420, 40, window.titleFont)
	window.updateButton = window.control("BUTTON", "Check for Updates", wsTabStop, 0, idLauncherUpdate, 518, 26, 160, 29, window.bodyFont)
	window.updateStatus = window.control("STATIC", "", ssNoPrefix|ssRight, 0, 0, 450, 58, 228, 20, window.semibold)
	window.label("Groundwork Simulator installation", 31, 79, 647, 24, window.semibold)

	gameDir := window.launcher.GameDir
	if gameDir == "" {
		gameDir = window.launcher.DetectGameDir()
	}
	window.path = window.control("EDIT", gameDir, wsTabStop|esAutoHScroll, 0x0200, 0, 30, 109, 396, 27, window.bodyFont)
	window.actionControls = append(window.actionControls, window.path)
	window.button("Browse…", idBrowse, 438, 108, 100, 29)
	window.button("Detect Steam", idDetect, 550, 108, 128, 29)
	window.label("Mods", 31, 161, 52, 22, window.semibold)
	window.label("Groundwork Simulator "+gameVersion+" • Apply changes with the game closed.", 83, 161, 558, 22, window.bodyFont)

	selected := make(map[string]bool, len(window.launcher.Selected))
	for _, id := range window.launcher.Selected {
		selected[id] = true
	}
	for i, mod := range window.launcher.Mods {
		y := 190 + i*modRowHeight
		caption := mod.Name
		if mod.Version != "" {
			version := strings.TrimLeft(mod.Version, "vV")
			if version != "" && version[0] >= '0' && version[0] <= '9' {
				caption += "  v" + version
			} else {
				caption += "  (" + mod.Version + ")"
			}
		}
		if !mod.Available {
			caption += "  (package unavailable)"
		}
		checkbox := window.control("BUTTON", caption, wsTabStop|bsAutoCheck, 0, idFirstMod+i, 32, y, 645, 23, window.semibold)
		window.modControls = append(window.modControls, checkbox)
		window.setChecked(i, mod.Available && selected[mod.ID])
		if !mod.Available {
			procEnableWindow.Call(checkbox, 0)
		}
		window.label(mod.Description, 52, y+24, 626, 30, window.bodyFont)
	}

	footer := 197 + modRowHeight*len(window.launcher.Mods)
	window.status = window.label("", 31, footer, 647, 22, window.bodyFont)
	window.button("Open Save Editor", idSaveEditor, 30, footer+32, 148, 33)
	window.button("Apply", idApply, 336, footer+32, 62, 33)
	window.button("Play Vanilla", idVanilla, 406, footer+32, 110, 33)
	window.button("Play Groundwork", idPlay, 524, footer+32, 154, 33)
	if gameDir == "" {
		window.showStatus("Browse for game.exe or detect the Steam installation.", false)
	}
}

func windowProc(handle, message, wParam, lParam uintptr) uintptr {
	if ui != nil {
		switch message {
		case wmCommand:
			if wParam>>16&0xffff == 0 {
				ui.command(int(wParam & 0xffff))
				return 0
			}
		case wmActionComplete:
			select {
			case result := <-ui.results:
				ui.finishAction(result)
			default:
			}
			return 0
		case wmUpdateCheckComplete:
			select {
			case result := <-ui.updateResults:
				ui.finishUpdateCheck(result)
			default:
			}
			return 0
		case wmStaticColor:
			color := uintptr(colorBody)
			switch {
			case lParam == ui.heading:
				color = colorTitle
			case lParam == ui.status && ui.failed:
				color = colorError
			}
			procSetBackgroundColor.Call(wParam, colorBackground)
			procSetTextColor.Call(wParam, color)
			return ui.background
		case wmClose:
			if ui.busy {
				ui.showStatus("Wait for the current operation to finish before closing.", false)
				return 0
			}
		case wmDestroy:
			procPostQuit.Call(0)
			return 0
		}
	}
	result, _, _ := procDefWindow.Call(handle, message, wParam, lParam)
	return result
}

func (window *launcherWindow) command(id int) {
	if id == idLauncherUpdate {
		if window.updateTag == "" {
			window.startUpdateCheck(true)
		} else {
			window.openUpdateRelease()
		}
		return
	}
	if window.busy {
		return
	}
	switch id {
	case idBrowse:
		window.browse()
	case idDetect:
		path := window.launcher.DetectGameDir()
		if path == "" {
			window.showStatus("Steam installation not detected. Browse for game.exe.", true)
			return
		}
		setControlText(window.path, path)
		window.showStatus("Steam installation detected.", false)
	case idApply, idPlay, idVanilla, idSaveEditor:
		window.startAction(id)
	default:
		index := id - idFirstMod
		if index >= 0 && index < len(window.modControls) {
			window.toggleMod(index)
		}
	}
}

func (window *launcherWindow) startUpdateCheck(manual bool) {
	if window.checkingForUpdate {
		return
	}
	window.checkingForUpdate = true
	procEnableWindow.Call(window.updateButton, 0)
	setControlText(window.updateButton, "Checking…")
	setControlText(window.updateStatus, "")
	go func() {
		client := &http.Client{Timeout: 6 * time.Second}
		tag, err := checkLauncherUpdate(client, launcherReleaseEndpoint, launcherVersion)
		window.updateResults <- launcherUpdateResult{tag: tag, err: err, manual: manual}
		procPostMessage.Call(window.window, wmUpdateCheckComplete, 0, 0)
	}()
}

func (window *launcherWindow) finishUpdateCheck(result launcherUpdateResult) {
	window.checkingForUpdate = false
	window.updateTag = result.tag
	button := "Check for Updates"
	status := ""
	switch {
	case result.tag != "":
		button = "View Release"
		status = "Launcher v" + strings.TrimPrefix(result.tag, "v") + " available"
	case result.manual && result.err != nil:
		status = "Couldn’t check for updates."
	case result.manual:
		status = "Your launcher is up to date."
	}
	setControlText(window.updateButton, button)
	setControlText(window.updateStatus, status)
	procEnableWindow.Call(window.updateButton, 1)
}

func (window *launcherWindow) openUpdateRelease() {
	releaseURL := launcherReleasesURL + "/tag/" + window.updateTag
	verb := utf16Pointer("open")
	url := utf16Pointer(releaseURL)
	result, _, _ := procShellExecute.Call(window.window, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(url)), 0, 0, 1)
	runtime.KeepAlive(verb)
	runtime.KeepAlive(url)
	if result <= 32 {
		showLauncherError(window.window, fmt.Errorf("could not open the release page.\n\n%s", releaseURL))
	}
}

func (window *launcherWindow) browse() {
	filter := utf16.Encode([]rune("Groundwork Simulator (game.exe)\x00game.exe\x00\x00"))
	file := make([]uint16, 32768)
	dialog := openFileName{
		owner: window.window, filter: &filter[0], filterIndex: 1, file: &file[0],
		maxFile: uint32(len(file)), title: utf16Pointer("Choose Groundwork Simulator's game.exe"),
		initialDirectory: utf16Pointer(gameDirectory(controlText(window.path))),
		flags:            0x00080000 | 0x00001000 | 0x00000800 | 0x00000008 | 0x00000004 | 0x02000000,
	}
	dialog.size = uint32(unsafe.Sizeof(dialog))
	chosen, _, _ := procGetOpenFileName.Call(uintptr(unsafe.Pointer(&dialog)))
	runtime.KeepAlive(dialog)
	if chosen == 0 {
		code, _, _ := procFileDialogError.Call()
		if code != 0 {
			window.showStatus("Could not open the file picker. Enter the game folder manually.", true)
		}
		return
	}
	path := syscall.UTF16ToString(file)
	if !strings.EqualFold(filepath.Base(path), "game.exe") {
		window.showStatus("Choose the game's file named game.exe.", true)
		return
	}
	setControlText(window.path, filepath.Dir(path))
	window.showStatus("Game folder selected.", false)
}

func gameDirectory(path string) string {
	path = strings.Trim(strings.TrimSpace(path), `"`)
	if strings.EqualFold(filepath.Base(path), "game.exe") {
		return filepath.Dir(path)
	}
	return path
}

func (window *launcherWindow) toggleMod(index int) {
	byID := make(map[string]int, len(window.launcher.Mods))
	for i, mod := range window.launcher.Mods {
		byID[mod.ID] = i
	}
	mod := window.launcher.Mods[index]
	if window.checked(index) {
		needed := make(map[int]bool)
		if missing := window.collectDependencies(index, byID, needed); missing != "" {
			window.setChecked(index, false)
			window.showStatus(mod.Name+" requires "+missing+".", true)
			return
		}
		for dependency := range needed {
			window.setChecked(dependency, true)
		}
		window.showStatus("Selection ready to apply.", false)
		return
	}

	for i, candidate := range window.launcher.Mods {
		if !window.checked(i) {
			continue
		}
		needed := make(map[int]bool)
		window.collectDependencies(i, byID, needed)
		if needed[index] && candidate.ID != mod.ID {
			window.setChecked(i, false)
		}
	}
	window.showStatus("Selection ready to apply.", false)
}

func (window *launcherWindow) collectDependencies(index int, byID map[string]int, needed map[int]bool) string {
	if needed[index] {
		return ""
	}
	needed[index] = true
	mod := window.launcher.Mods[index]
	for _, id := range mod.Requires {
		dep, exists := byID[id]
		if !exists {
			return id
		}
		if !window.launcher.Mods[dep].Available {
			return window.launcher.Mods[dep].Name
		}
		if missing := window.collectDependencies(dep, byID, needed); missing != "" {
			return missing
		}
	}
	return ""
}

func (window *launcherWindow) checked(index int) bool {
	value, _, _ := procSendMessage.Call(window.modControls[index], bmGetCheck, 0, 0)
	return value == bstChecked
}

func (window *launcherWindow) setChecked(index int, checked bool) {
	value := uintptr(0)
	if checked {
		value = bstChecked
	}
	procSendMessage.Call(window.modControls[index], bmSetCheck, value, 0)
}

func (window *launcherWindow) startAction(action int) {
	path := gameDirectory(controlText(window.path))
	if action != idSaveEditor && path == "" {
		window.showStatus("Choose the Groundwork Simulator installation first.", true)
		procSetFocus.Call(window.path)
		return
	}
	var selected []string
	if action == idApply || action == idPlay {
		for i, mod := range window.launcher.Mods {
			if mod.Available && window.checked(i) {
				selected = append(selected, mod.ID)
			}
		}
	}
	window.setBusy(true)
	switch action {
	case idSaveEditor:
		window.showStatus("Opening the save editor…", false)
	case idVanilla:
		window.showStatus("Preparing a vanilla launch…", false)
	default:
		window.showStatus("Applying mod selection…", false)
	}
	go func() {
		window.results <- window.runAction(action, path, selected)
		procPostMessage.Call(window.window, wmActionComplete, 0, 0)
	}()
}

func (window *launcherWindow) runAction(action int, path string, selected []string) launcherResult {
	if action == idSaveEditor {
		if err := window.launcher.OpenSaveEditor(); err != nil {
			return launcherResult{message: "Could not open the save editor.", err: err}
		}
		return launcherResult{message: "Save editor launch requested."}
	}
	if !strings.EqualFold(filepath.Clean(path), filepath.Clean(window.launcher.GameDir)) || window.launcher.GameDir == "" {
		if err := window.launcher.SetGameDir(path); err != nil {
			return launcherResult{message: "Could not use this game folder.", err: err}
		}
	}
	if action == idVanilla {
		if err := window.launcher.PlayVanilla(); err != nil {
			return launcherResult{message: "Could not launch in vanilla mode.", err: err}
		}
		return launcherResult{message: "Vanilla launch requested."}
	}
	if action == idPlay {
		outcome, err := window.launcher.playSelection(selected, true)
		if err != nil && !outcome.applied {
			return launcherResult{message: "Could not apply the mod selection.", err: err}
		}
		if err != nil {
			return launcherResult{message: "Mods applied. The game could not be launched.", err: err, warning: outcome.preferences}
		}
		if outcome.sound != nil {
			err = fmt.Errorf("Railway Sound could not start: %w", outcome.sound)
		}
		return launcherResult{message: "Mods applied. Groundwork launch requested.", err: err, warning: outcome.preferences}
	}
	var settingsWarning *selectionSaveError
	if err := window.launcher.Apply(selected); err != nil && !errors.As(err, &settingsWarning) {
		return launcherResult{message: "Could not apply the mod selection.", err: err}
	}
	var warning error
	if settingsWarning != nil {
		warning = settingsWarning
	}
	soundErr := window.launcher.startRailwaySoundWatcher()
	status := "Mod selection applied."
	if slices.Contains(selected, railID) {
		status = "Earthwork terrain v" + launcherVersion + " applied."
	}
	if soundErr != nil {
		return launcherResult{message: status, err: fmt.Errorf("Railway Sound could not start: %w", soundErr), warning: warning}
	}
	return launcherResult{message: status, warning: warning}
}

func (window *launcherWindow) finishAction(result launcherResult) {
	window.setBusy(false)
	window.showStatus(result.message, result.err != nil)
	if result.err != nil {
		showLauncherError(window.window, result.err)
	}
	if result.warning != nil {
		showLauncherMessage(window.window, result.warning, 0x30)
	}
}

func (window *launcherWindow) setBusy(busy bool) {
	window.busy = busy
	buttonState := uintptr(1)
	if busy {
		buttonState = 0
	}
	for _, control := range window.actionControls {
		procEnableWindow.Call(control, buttonState)
	}
	for i, control := range window.modControls {
		if window.launcher.Mods[i].Available {
			procEnableWindow.Call(control, buttonState)
		}
	}
}

func (window *launcherWindow) showStatus(message string, failed bool) {
	window.failed = failed
	setControlText(window.status, message)
}

func setControlText(control uintptr, text string) {
	value := utf16Pointer(text)
	procSetWindowText.Call(control, uintptr(unsafe.Pointer(value)))
	runtime.KeepAlive(value)
}

func controlText(control uintptr) string {
	length, _, _ := procGetWindowTextLen.Call(control)
	buffer := make([]uint16, length+1)
	procGetWindowText.Call(control, uintptr(unsafe.Pointer(&buffer[0])), uintptr(len(buffer)))
	return syscall.UTF16ToString(buffer)
}

func showLauncherError(window uintptr, err error) {
	showLauncherMessage(window, err, 0x10)
}

func showLauncherMessage(window uintptr, err error, icon uintptr) {
	message := utf16Pointer(err.Error())
	title := utf16Pointer("Groundwork Mod Launcher")
	procMessageBox.Call(window, uintptr(unsafe.Pointer(message)), uintptr(unsafe.Pointer(title)), icon)
	runtime.KeepAlive(message)
	runtime.KeepAlive(title)
}

func utf16Pointer(value string) *uint16 {
	pointer, _ := syscall.UTF16PtrFromString(strings.ReplaceAll(value, "\x00", ""))
	return pointer
}
