package main

import (
	"unsafe"
)

// DRAWITEMSTRUCT uses the native Win64 alignment before HWND.
type drawItem struct {
	kind, id, item, action, state uint32
	window, dc                    uintptr
	bounds                        rect
	data                          uintptr
}

const heroArtID = 201

func (a *appWindow) rounded(handle uintptr, w, h, r int32) {
	region, _, _ := gdi.NewProc("CreateRoundRectRgn").Call(0, 0, a.scaled(w)+1, a.scaled(h)+1, a.scaled(r), a.scaled(r))
	if region != 0 {
		ok, _, _ := user.NewProc("SetWindowRgn").Call(handle, region, 1)
		if ok == 0 {
			gdi.NewProc("DeleteObject").Call(region)
		}
	}
}

const statusDotID = 202

var buttons = map[uintptr]bool{}

func (a *appWindow) rule(x, y, w, h int32) { a.label("", 0, a.accent, x, y, w, h) }
func (a *appWindow) trackHover() {
	var pos point
	user.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&pos)))
	h, _, _ := user.NewProc("WindowFromPoint").Call(*(*uintptr)(unsafe.Pointer(&pos)))
	if !buttons[h] {
		h = 0
	}
	if a.hover == h {
		return
	}
	for _, b := range []uintptr{h, a.hover} {
		if b != 0 {
			user.NewProc("InvalidateRect").Call(b, 0, 0)
		}
	}
	a.hover = h
	a.idleHint()
}
func (a *appWindow) picture(dc uintptr, name string, bg uintptr, x, y, w, h int32) {
	p := artwork(name, bg)
	head := [10]int32{40, int32(p.w), -int32(p.h), 32<<16 | 1}
	gdi.NewProc("SetStretchBltMode").Call(dc, 4)
	gdi.NewProc("SetBrushOrgEx").Call(dc, 0, 0, 0)
	gdi.NewProc("StretchDIBits").Call(dc, a.scaled(x), a.scaled(y), a.scaled(w), a.scaled(h), 0, 0, uintptr(p.w), uintptr(p.h), uintptr(unsafe.Pointer(&p.data[0])), uintptr(unsafe.Pointer(&head[0])), 0, 0x00cc0020)
}
func (a *appWindow) drawControl(d *drawItem) {
	dc := d.dc
	saved, _, _ := gdi.NewProc("SaveDC").Call(dc)
	defer gdi.NewProc("RestoreDC").Call(dc, saved)
	stock := func(which uintptr) uintptr { o, _, _ := gdi.NewProc("GetStockObject").Call(which); return o }
	brush := stock(18)
	selectObj := func(obj uintptr) { gdi.NewProc("SelectObject").Call(dc, obj) }
	selectObj(brush)
	selectObj(stock(19))
	paint := func(bg, edge uintptr) {
		gdi.NewProc("SetDCBrushColor").Call(dc, bg)
		gdi.NewProc("SetDCPenColor").Call(dc, edge)
	}
	paint(a.page.background, a.page.background)
	user.NewProc("FillRect").Call(dc, uintptr(unsafe.Pointer(&d.bounds)), brush)
	if d.id == idQRImage {
		drawQR(d, a.wifi.qr.bitmap, brush)
		return
	}
	if d.id == idHelpArt {
		_, topics := guide()
		icon := topics[a.help.index].art
		if icon == "devices" {
			a.picture(dc, icon, a.page.background, 0, 0, 160, 112)
		} else if icon == "wifi" || icon == "cast" || icon == "usb" {
			a.picture(dc, icon, a.page.background, 46, 22, 68, 68)
		} else {
			a.picture(dc, icon, a.page.background, 0, 0, 160, 112)
		}
		return
	}
	if d.id == heroArtID {
		a.picture(dc, "devices", a.page.background, 0, 0, 340, 240)
		return
	}
	if d.id == statusDotID {
		tint := color(154, 157, 165)
		if a.receiver != nil {
			switch a.lastState {
			case ready, connected, audio, mirroring, streaming:
				tint = color(113, 219, 179)
			case failed:
				tint = color(246, 130, 129)
			case starting, stopping:
				tint = color(240, 191, 110)
			}
		}
		paint(tint, tint)
		gdi.NewProc("Ellipse").Call(dc, 1, 1, uintptr(d.bounds.right)-1, uintptr(d.bounds.bottom)-1)
		return
	}
	fg, bg, edge := a.page.foreground, color(34, 35, 40), color(78, 80, 89)
	primary := d.id == uint32(idTopic+a.help.index) || d.id == idQR || d.id == idStart || d.id == idConnect
	tile := d.id == idAndroid || d.id == idWifi || d.id == idCast
	picker := d.id == idLanguage || d.id == idQuality || d.id == idFPS
	hot := a.hover == d.window
	if hot {
		bg, edge = color(48, 50, 57), color(147, 149, 157)
	}
	if d.state&1 != 0 {
		bg = color(57, 60, 68)
	}
	if primary {
		fg, bg = color(23, 24, 27), color(241, 241, 243)
		if hot {
			bg = color(255, 255, 255)
		}
		if d.state&1 != 0 {
			bg = color(202, 203, 207)
		}
		edge = bg
	}
	if d.state&4 != 0 {
		fg, bg, edge = color(140, 143, 152), color(32, 33, 37), color(57, 58, 65)
	}
	paint(bg, edge)
	r := d.bounds
	gdi.NewProc("RoundRect").Call(dc, 0, 0, uintptr(r.right), uintptr(r.bottom), a.scaled(15), a.scaled(15))
	font, _, _ := send.Call(d.window, 0x31, 0, 0)
	selectObj(font)
	gdi.NewProc("SetTextColor").Call(dc, fg)
	gdi.NewProc("SetBkMode").Call(dc, 1)
	var buf [160]uint16
	n, _, _ := user.NewProc("GetWindowTextW").Call(d.window, uintptr(unsafe.Pointer(&buf[0])), 160)
	flags := buttonFlags()
	px := func(i int32) int32 { return int32(a.scaled(i)) }
	if tile {
		icon := "usb"
		if d.id == idWifi {
			icon = "wifi"
		} else if d.id == idCast {
			icon = "cast"
		}
		a.picture(dc, icon, bg, 48, 14, 25, 25)
		r.top = px(40)
		r.bottom -= px(7)
	} else if picker {
		r.left = px(13)
		r.right -= px(28)
		flags = 0x824
		x, y := d.bounds.right-px(18), d.bounds.bottom/2
		paint(fg, fg)
		path := [3]point{{x - px(4), y - px(2)}, {x, y + px(2)}, {x + px(5), y - px(3)}}
		gdi.NewProc("Polyline").Call(dc, uintptr(unsafe.Pointer(&path[0])), 3)
	} else if d.id == idStart {
		var size point
		gdi.NewProc("GetTextExtentPoint32W").Call(dc, uintptr(unsafe.Pointer(&buf[0])), n, uintptr(unsafe.Pointer(&size)))
		x, y := (r.right-size.x-px(25))/2, r.bottom/2
		paint(fg, fg)
		if a.receiver != nil && a.lastState < stopped {
			gdi.NewProc("RoundRect").Call(dc, uintptr(x), uintptr(y-px(6)), uintptr(x+px(12)), uintptr(y+px(6)), a.scaled(3), a.scaled(3))
		} else {
			shape := [3]point{{x, y - px(7)}, {x + px(11), y}, {x, y + px(7)}}
			gdi.NewProc("Polygon").Call(dc, uintptr(unsafe.Pointer(&shape[0])), 3)
		}
		r.left += px(25)
	}
	user.NewProc("DrawTextW").Call(dc, uintptr(unsafe.Pointer(&buf[0])), n, uintptr(unsafe.Pointer(&r)), flags)
	if d.state&0x10 != 0 && d.state&0x200 == 0 {
		r = d.bounds
		in := px(4)
		r.left += in
		r.right -= in
		r.top += in
		r.bottom -= in
		user.NewProc("DrawFocusRect").Call(dc, uintptr(unsafe.Pointer(&r)))
	}
}

// Show connection hints only while idle. Never cover a live PIN or a failure.
func (a *appWindow) idleHint() {
	if a.receiver != nil && a.lastState != stopped {
		return
	}
	id, _, _ := user.NewProc("GetDlgCtrlID").Call(a.hover)
	text := tr("initial")
	switch id {
	case idAndroid:
		text = tr("usbHint")
	case idWifi:
		text = tr("wifiHint")
	case idCast:
		text = tr("castHint")
	case idStart:
		text = tr("hint1") + " " + tr("hint2")
	}
	setText.Call(a.displayName, uintptr(unsafe.Pointer(wide(text))))
}
