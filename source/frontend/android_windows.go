package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

type androidSession struct {
	cmd      *exec.Cmd
	done     chan error
	stderr   bytes.Buffer
	wireless bool
}

func (a *appWindow) androidError(message string) {
	msgBox.Call(a.hwnd, uintptr(unsafe.Pointer(wide(message))), uintptr(unsafe.Pointer(wide("Android"))), 0x30)
}

func (a *appWindow) startAndroid(serial string) {
	if a.android != nil {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		a.androidError(err.Error())
		return
	}
	dir := filepath.Join(filepath.Dir(exe), "runtime", "android")
	args := []string{"--select-usb"}
	if serial != "" {
		args = []string{"--serial", serial}
	}
	args = append(args, "--no-control", "--max-size=1920", "--max-fps=120")
	cmd := exec.Command(filepath.Join(dir, "scrcpy.exe"), args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "ADB="+filepath.Join(dir, "adb.exe"))
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
	cmd.WaitDelay = time.Second
	s := &androidSession{wireless: serial != "", cmd: cmd, done: make(chan error, 1)}
	cmd.Stderr = &s.stderr
	if err = cmd.Start(); err != nil {
		a.androidError(tr("unpack") + "\n" + err.Error())
		return
	}
	a.android = s
	a.updateAndroidButtons()
	go func() { s.done <- cmd.Wait() }()
}

func (a *appWindow) pollAndroid() {
	s := a.android
	if s == nil {
		return
	}
	select {
	case err := <-s.done:
		a.android = nil
		a.updateAndroidButtons()
		if s.wireless {
			a.wifiStatus("ended")
		}
		var status *exec.ExitError
		if err == nil || (errors.As(err, &status) && status.ExitCode() == 2) {
			return
		}
		message := strings.TrimSpace(s.stderr.String())
		lines := strings.Split(message, "\n")
		if len(lines) > 6 {
			lines = lines[len(lines)-6:]
		}
		hint := tr("cable")
		if s.wireless {
			hint = tr("wireless")
		}
		a.androidError(hint + "\n\n" + strings.Join(lines, "\n"))
	default:
	}
}
