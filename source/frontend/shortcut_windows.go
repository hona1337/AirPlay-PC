package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

// The executable path is passed as data so spaces and shell characters in it
// survive unchanged. SpecialFolders follows redirected desktops, including OneDrive.
const shortcutScript = `$ErrorActionPreference = 'Stop'
$shell = New-Object -ComObject WScript.Shell
$desktop = $shell.SpecialFolders.Item('Desktop')
if (!$desktop -or !(Test-Path -LiteralPath $desktop -PathType Container)) { throw 'Desktop unavailable' }
$exe = $env:AIRPLAY_SHORTCUT_TARGET
$link = $shell.CreateShortcut([IO.Path]::Combine($desktop, 'AirPlay PC.lnk'))
$link.TargetPath = $exe
$link.Arguments = ''
$link.WorkingDirectory = [IO.Path]::GetDirectoryName($exe)
$link.IconLocation = $exe + ',0'
$link.Save()
if ($shell.CreateShortcut($link.FullName).TargetPath -ne $exe) { throw 'Shortcut target mismatch' }`

func (a *appWindow) desktopShortcut() {
	exe, err := os.Executable()
	if err == nil {
		ps := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
		cmd := exec.Command(ps, "-NoProfile", "-NonInteractive", "-Command", shortcutScript)
		cmd.Env = append(os.Environ(), "AIRPLAY_SHORTCUT_TARGET="+exe)
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
		err = cmd.Run()
	}
	message := tr("made")
	icon := uintptr(0x40)
	if err != nil {
		message = tr("shortcutError")
		icon = 0x30
	}
	msgBox.Call(a.hwnd, uintptr(unsafe.Pointer(wide(message))), uintptr(unsafe.Pointer(wide(tr("desktop")))), icon)
}
