package main

import (
	"context"
	"errors"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

type wifiResult struct {
	pair    bool
	address string
	err     error
}
type wifiPage struct {
	qr                                                 qrPage
	pairAddr, code, connectAddr, pair, connect, status uintptr
	result                                             chan wifiResult
	cancel                                             context.CancelFunc
}

var pairingCode = regexp.MustCompile("^[0-9]{6}$")

func (a *appWindow) setupWifi() {
	home := a.homeControls
	a.homeControls = nil
	w := &a.wifi
	a.label("Android \u00b7 Wi-Fi", a.title, a.page, 26, 17, 235, 48)
	name, _ := guide()
	a.control("BUTTON", "?  "+name, 0, wsTabStop, idHelp, a.small, 270, 25, 112, 32)
	w.qr.button = a.control("BUTTON", "@qrTitle", 0, wsTabStop, idQR, a.font, 392, 20, 277, 42)
	a.control("BUTTON", "@back", 0, wsTabStop, idBack, a.small, 685, 25, 108, 32)
	a.panel(a.card, 26, 85, 768, 76)
	a.label("@debug", a.strong, a.card, 47, 94, 686, 31)
	a.label("@network", a.small, a.card, 48, 130, 680, 23)
	a.panel(a.sheet, 26, 174, 768, 156)
	a.label("@pairing", a.strong, a.sheet, 48, 185, 310, 31)
	a.label("@selectPair", a.small, a.sub, 48, 219, 680, 24)
	a.label("@address", a.small, a.sub, 48, 251, 310, 20)
	a.label("@digits", a.small, a.sub, 385, 251, 125, 20)
	w.pairAddr = a.control("EDIT", "", 0, esAutoHScroll|wsTabStop, 0, a.font, 48, 275, 320, 35)
	w.code = a.control("EDIT", "", 0, wsTabStop|0x20|0x2000, 0, a.font, 385, 275, 135, 35)
	send.Call(w.code, emSetLimit, 6, 0)
	w.pair = a.control("BUTTON", "@pair", 0, wsTabStop, idPair, a.font, 534, 275, 200, 35)
	a.panel(a.sheet, 26, 342, 768, 126)
	a.label("@mirror", a.strong, a.sheet, 48, 352, 310, 30)
	a.label("@port", a.small, a.sub, 48, 387, 680, 21)
	w.connectAddr = a.control("EDIT", "", 0, esAutoHScroll|wsTabStop, 0, a.font, 48, 415, 320, 35)
	w.connect = a.control("BUTTON", "@connect", 0, wsTabStop, idConnect, a.font, 385, 415, 349, 35)
	w.status = a.label("@pairedTip", a.small, a.muted, 28, 481, 727, 45)
	a.wifiControls = a.homeControls
	a.homeControls = home
	a.setupQR()
	a.showWifi(false)
}

func (a *appWindow) showWifi(on bool) {
	hide, show := a.wifiControls, a.homeControls
	focus := a.start
	if on {
		hide, show = a.homeControls, a.wifiControls
		focus = a.wifi.pairAddr
	}
	proc := user.NewProc("ShowWindow")
	for _, c := range hide {
		proc.Call(c, 0)
	}
	for _, c := range show {
		proc.Call(c, 5)
	}
	user.NewProc("RedrawWindow").Call(a.hwnd, 0, 0, 0x0085) // erase and invalidate all children
	user.NewProc("SetFocus").Call(focus)
}

func readInput(h uintptr) string {
	var value [256]uint16
	user.NewProc("GetWindowTextW").Call(h, uintptr(unsafe.Pointer(&value[0])), uintptr(len(value)))
	return strings.TrimSpace(syscall.UTF16ToString(value[:]))
}

func (a *appWindow) wifiStatus(text string) {
	bindings[a.wifi.status] = binding{text, "STATIC", a.small, 727}
	setText.Call(a.wifi.status, uintptr(unsafe.Pointer(wide(tr(text)))))
}
func (a *appWindow) updateAndroidButtons() {
	var enabled uintptr
	if a.wifi.result == nil && a.wifi.qr.result == nil && a.android == nil {
		enabled = 1
	}
	for _, h := range []uintptr{a.androidButton, a.wifi.qr.button, a.wifi.pair, a.wifi.connect} {
		enable.Call(h, enabled)
	}
}

func (a *appWindow) wifiAction(pair bool) {
	w := &a.wifi
	if w.result != nil || w.qr.result != nil || a.android != nil {
		return
	}
	addr := readInput(w.connectAddr)
	if pair {
		addr = readInput(w.pairAddr)
	}
	endpoint, err := netip.ParseAddrPort(addr)
	if err != nil || endpoint.Port() == 0 {
		a.wifiStatus("invalidAddr")
		return
	}
	code := ""
	if pair {
		code = readInput(w.code)
		if !pairingCode.MatchString(code) {
			a.wifiStatus("invalidCode")
			return
		}
	}
	exe, err := os.Executable()
	if err != nil {
		a.androidError(err.Error())
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	result := make(chan wifiResult, 1)
	w.cancel, w.result = cancel, result
	a.updateAndroidButtons()
	a.wifiStatus("connecting")
	go func() {
		adb := filepath.Join(filepath.Dir(exe), "runtime", "android", "adb.exe")
		action, success := "connect", "connected to "
		if pair {
			action, success = "pair", "successfully paired to "
		}
		cmd := exec.CommandContext(ctx, adb, action, addr)
		cmd.Dir = filepath.Dir(adb)
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
		cmd.WaitDelay = time.Second
		if pair {
			cmd.Stdin = strings.NewReader(code + "\n")
		}
		output, err := cmd.CombinedOutput()
		msg := strings.ToLower(string(output))
		if err != nil || !strings.Contains(msg, success) {
			err = errors.New(strings.TrimSpace(string(output)))
		}
		result <- wifiResult{pair, addr, err}
	}()
}
func (a *appWindow) pollWifi() {
	w := &a.wifi
	select {
	case r := <-w.result:
		w.cancel()
		w.cancel = nil
		w.result = nil
		a.updateAndroidButtons()
		if r.err != nil {
			a.wifiStatus("failure")
			a.androidError(tr("check") + "\n" + r.err.Error())
			return
		}
		if r.pair {
			setText.Call(w.code, uintptr(unsafe.Pointer(wide(""))))
			a.wifiStatus("success")
			return
		}
		a.wifiStatus("opened")
		a.startAndroid(r.address)
	default:
	}
}
