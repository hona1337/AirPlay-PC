package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	idQR      = 113
	idQRBack  = 114
	idQRImage = 203
)

type qrPage struct {
	controls                  []uintptr
	button, back, image, info uintptr
	bitmap                    [][]bool
	result                    chan qrResult
	paired                    chan struct{}
	cancel                    context.CancelFunc
}

func (a *appWindow) setupQR() {
	q := &a.wifi.qr
	home := a.homeControls
	a.homeControls = nil
	a.label("@qrTitle", a.title, a.page, 26, 17, 625, 48)
	q.back = a.control("BUTTON", "@back", 0, wsTabStop, idQRBack, a.small, 685, 25, 108, 32)
	q.image = a.control("STATIC", "", 0, 0xd, idQRImage, 0, 26, 95, 336, 336)
	a.label("@debug", a.strong, a.page, 393, 100, 400, 60)
	a.label("@network", a.font, a.muted, 393, 167, 400, 62)
	a.label("@qrScan", a.font, a.page, 393, 240, 400, 96)
	a.label("@qrSafety", a.small, a.muted, 393, 345, 400, 84)
	q.info = a.label("@qrWait", a.font, a.page, 26, 455, 766, 60)
	q.controls = a.homeControls
	a.homeControls = home
	for _, h := range q.controls {
		user.NewProc("ShowWindow").Call(h, 0)
	}
}
func (a *appWindow) qrPageVisible(show bool) {
	q := &a.wifi.qr
	hide, reveal, focus := q.controls, a.wifiControls, q.button
	if show {
		hide, reveal, focus = a.wifiControls, q.controls, q.back
	}
	proc := user.NewProc("ShowWindow")
	for _, h := range hide {
		proc.Call(h, 0)
	}
	for _, h := range reveal {
		proc.Call(h, 5)
	}
	user.NewProc("RedrawWindow").Call(a.hwnd, 0, 0, 0x85)
	user.NewProc("SetFocus").Call(focus)
}
func (a *appWindow) startQR() {
	w := &a.wifi
	q := &w.qr
	if q.result != nil || w.result != nil || a.android != nil {
		return
	}
	exe, e := os.Executable()
	if e != nil {
		a.wifiStatus("qrUnavailable")
		return
	}
	adb := filepath.Join(filepath.Dir(exe), "runtime", "android", "adb.exe")
	ticket := newTicket()
	q.bitmap = ticket.matrix()
	if len(q.bitmap) == 0 {
		a.wifiStatus("qrUnavailable")
		return
	}
	result := make(chan qrResult, 1)
	paired := make(chan struct{}, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	q.cancel, q.result, q.paired = cancel, result, paired
	setText.Call(q.info, uintptr(unsafe.Pointer(wide(tr("qrWait")))))
	a.updateAndroidButtons()
	a.qrPageVisible(true)
	go func() {
		run := func(ctx context.Context, stdin string, args ...string) (string, error) {
			limit, stop := context.WithTimeout(ctx, 10*time.Second)
			defer stop()
			cmd := exec.CommandContext(limit, adb, args...)
			cmd.Dir = filepath.Dir(adb)
			cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
			cmd.WaitDelay = time.Second
			if stdin != "" {
				cmd.Stdin = strings.NewReader(stdin)
			}
			b, e := cmd.CombinedOutput()
			return string(b), e
		}
		r := followQR(ctx, ticket, run, paired)
		if ctx.Err() == context.DeadlineExceeded && r.status != "success" {
			r = qrResult{status: "qrTimeout"}
		}
		result <- r
	}()
}
func (a *appWindow) finishQR(r qrResult) {
	q := &a.wifi.qr
	if q.cancel == nil {
		return
	}
	q.cancel()
	q.cancel = nil
	q.result = nil
	q.paired = nil
	q.bitmap = nil
	a.updateAndroidButtons()
	a.qrPageVisible(false)
	if r.serial != "" {
		a.wifiStatus("opened")
		a.startAndroid(r.serial)
	} else if r.status != "" {
		a.wifiStatus(r.status)
	} else {
		a.wifiStatus("pairedTip")
	}
}
func (a *appWindow) pollQR() {
	q := &a.wifi.qr
	select {
	case r := <-q.result:
		a.finishQR(r)
	case <-q.paired:
		q.bitmap = nil
		user.NewProc("InvalidateRect").Call(q.image, 0, 0)
		setText.Call(q.info, uintptr(unsafe.Pointer(wide(tr("connecting")))))
	default:
	}
}
func drawQR(d *drawItem, bits [][]bool, brush uintptr) {
	if len(bits) == 0 {
		// After pairing, replace the QR with a check mark while the phone connects.
		x, y := d.bounds.right/2, d.bounds.bottom/2
		u := min(x, y) / 16
		path := [6]point{{x - 6*u, y}, {x - 5*u, y - u}, {x - 2*u, y + 2*u}, {x + 5*u, y - 5*u}, {x + 6*u, y - 4*u}, {x - 2*u, y + 4*u}}
		tint := color(113, 219, 179)
		gdi.NewProc("SetDCBrushColor").Call(d.dc, tint)
		gdi.NewProc("SetDCPenColor").Call(d.dc, tint)
		gdi.NewProc("Polygon").Call(d.dc, uintptr(unsafe.Pointer(&path[0])), 6)
		return
	}
	dc := d.dc
	gdi.NewProc("SetDCBrushColor").Call(dc, 0xffffff)
	user.NewProc("FillRect").Call(dc, uintptr(unsafe.Pointer(&d.bounds)), brush)
	size := int32(len(bits))
	step := min(d.bounds.right, d.bounds.bottom) / size
	x0 := (d.bounds.right - size*step) / 2
	y0 := (d.bounds.bottom - size*step) / 2
	gdi.NewProc("SetDCBrushColor").Call(dc, 0)
	fill := user.NewProc("FillRect")
	for j, row := range bits {
		for i, on := range row {
			if on {
				x, y := x0+int32(i)*step, y0+int32(j)*step
				r := rect{x, y, x + step, y + step}
				fill.Call(dc, uintptr(unsafe.Pointer(&r)), brush)
			}
		}
	}
}
