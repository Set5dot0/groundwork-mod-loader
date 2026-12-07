package main

import (
	"errors"
	"os"
	"runtime"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

const (
	idCommunityList = 200 + iota
	idCommunityImport
	idCommunityToggle
	idCommunityRemove
)

const (
	communityPanelHeight = 126
	lbAddString          = 0x0180
	lbResetContent       = 0x0184
	lbSetCurSel          = 0x0186
	lbGetCurSel          = 0x0188
	lbnSelectionChange   = 1
)

func (window *launcherWindow) layoutCommunity(y int) {
	window.label("Community Mods", 31, y, 260, 22, window.semibold)
	window.communityList = window.control("LISTBOX", "", wsTabStop|0x00200000|0x0101, 0x0200,
		idCommunityList, 30, y+25, 498, 91, window.bodyFont)
	window.actionControls = append(window.actionControls, window.communityList)
	window.button("Import mod…", idCommunityImport, 540, y+25, 138, 27)
	window.communityToggle = window.button("Enable", idCommunityToggle, 540, y+57, 138, 27)
	window.communityRemove = window.button("Remove…", idCommunityRemove, 540, y+89, 138, 27)
	window.communitySelected = make(map[string]bool)
	for _, id := range window.launcher.Selected {
		if isCommunityModID(id) {
			window.communitySelected[id] = true
		}
	}
	window.refreshCommunity("")
}

func (window *launcherWindow) refreshCommunity(focus string) {
	procSendMessage.Call(window.communityList, lbResetContent, 0, 0)
	for i, mod := range window.launcher.community {
		status := "Disabled"
		if window.communitySelected[mod.id] {
			status = "Enabled"
		}
		if mod.problem != "" {
			status = "Unavailable"
		}
		text := utf16Pointer("[" + status + "]  " + mod.name)
		procSendMessage.Call(window.communityList, lbAddString, 0, uintptr(unsafe.Pointer(text)))
		runtime.KeepAlive(text)
		if mod.id == focus {
			procSendMessage.Call(window.communityList, lbSetCurSel, uintptr(i), 0)
		}
	}
	window.updateCommunityButtons()
}

func (window *launcherWindow) selectedCommunityMod() (communityMod, bool) {
	value, _, _ := procSendMessage.Call(window.communityList, lbGetCurSel, 0, 0)
	index := int(int32(value))
	if index < 0 || index >= len(window.launcher.community) {
		return communityMod{}, false
	}
	return window.launcher.community[index], true
}

func (window *launcherWindow) updateCommunityButtons() {
	if window.communityList == 0 || window.busy {
		return
	}
	mod, ok := window.selectedCommunityMod()
	toggle, remove := uintptr(0), uintptr(0)
	caption := "Enable"
	if ok {
		remove = 1
		if window.communitySelected[mod.id] {
			caption, toggle = "Disable", 1
		} else if mod.problem == "" {
			toggle = 1
		}
	}
	setControlText(window.communityToggle, caption)
	procEnableWindow.Call(window.communityToggle, toggle)
	procEnableWindow.Call(window.communityRemove, remove)
}

func (window *launcherWindow) communitySelectionChanged() {
	window.updateCommunityButtons()
	if mod, ok := window.selectedCommunityMod(); ok && mod.problem != "" {
		window.showStatus(mod.problem, true)
	}
}

func (window *launcherWindow) toggleCommunity() {
	mod, ok := window.selectedCommunityMod()
	if !ok {
		return
	}
	if window.communitySelected[mod.id] {
		delete(window.communitySelected, mod.id)
	} else if mod.problem == "" {
		window.communitySelected[mod.id] = true
	}
	window.refreshCommunity(mod.id)
	window.showStatus("Community mod selection ready to apply.", false)
}

func (window *launcherWindow) removeCommunity() {
	mod, ok := window.selectedCommunityMod()
	if !ok {
		return
	}
	title := utf16Pointer("Remove community mod")
	description := utf16Pointer("Remove " + mod.name + " from this launcher's library? Apply afterward to update the game.")
	reply, _, _ := procMessageBox.Call(window.window, uintptr(unsafe.Pointer(description)), uintptr(unsafe.Pointer(title)), 0x124)
	runtime.KeepAlive(description)
	runtime.KeepAlive(title)
	if reply != 6 {
		return
	}
	if err := os.Remove(mod.file); err != nil && !errors.Is(err, os.ErrNotExist) {
		showLauncherError(window.window, err)
		return
	}
	delete(window.communitySelected, mod.id)
	for i, candidate := range window.launcher.community {
		if candidate.id == mod.id {
			window.launcher.community = append(window.launcher.community[:i], window.launcher.community[i+1:]...)
			break
		}
	}
	window.refreshCommunity("")
	window.showStatus("Removed from the library. Apply to update the game.", false)
}

func (window *launcherWindow) importCommunity() {
	const filters = "Groundwork mods and maps\x00*.gwsmod;*.groundwork-simulator-map\x00Groundwork maps\x00*.groundwork-simulator-map\x00Placement packs\x00*.gwsmod\x00\x00"
	path, ok := window.pickFile("Import a Groundwork community mod", filters, "")
	if !ok {
		return
	}
	window.setBusy(true)
	window.showStatus("Checking and importing the community mod…", false)
	go func() {
		mod, err := window.launcher.importCommunityMod(path)
		result := launcherResult{message: "Community mod imported. Apply to enable it in Groundwork.", communityID: mod.id}
		if err != nil {
			result.message, result.err = "Could not import the community mod.", err
		}
		window.results <- result
		procPostMessage.Call(window.window, wmActionComplete, 0, 0)
	}()
}

func (window *launcherWindow) pickFile(title, pattern, initialDirectory string) (string, bool) {
	filter := utf16.Encode([]rune(pattern))
	file := make([]uint16, 32768)
	dialog := openFileName{
		owner: window.window, filter: &filter[0], filterIndex: 1, file: &file[0],
		maxFile: uint32(len(file)), title: utf16Pointer(title),
		flags: 0x00080000 | 0x00001000 | 0x00000800 | 0x00000008 | 0x00000004 | 0x02000000,
	}
	if initialDirectory != "" {
		dialog.initialDirectory = utf16Pointer(initialDirectory)
	}
	dialog.size = uint32(unsafe.Sizeof(dialog))
	chosen, _, _ := procGetOpenFileName.Call(uintptr(unsafe.Pointer(&dialog)))
	runtime.KeepAlive(dialog)
	if chosen == 0 {
		code, _, _ := procFileDialogError.Call()
		if code != 0 {
			window.showStatus("Could not open the file picker.", true)
		}
		return "", false
	}
	return syscall.UTF16ToString(file), true
}

func (window *launcherWindow) collectCommunitySelection(selected []string) []string {
	for _, mod := range window.launcher.community {
		if window.communitySelected[mod.id] {
			selected = append(selected, mod.id)
		}
	}
	return selected
}
