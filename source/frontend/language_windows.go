package main

import (
	"unicode/utf16"
	"unsafe"
)

const idLanguage = 110

var languagesBox uintptr

type binding struct {
	key, class string
	font       uintptr
	width      int32
}

var bindings = map[uintptr]binding{}

func (a *appWindow) languagePicker() {
	languagesBox = a.control("BUTTON", locales[current].name, 0, wsTabStop, idLanguage, a.small, 324, 14, 144, 36)
}
func (a *appWindow) changeLanguage(i int) {
	if current == i {
		return
	}
	current = i
	setText.Call(languagesBox, uintptr(unsafe.Pointer(wide(locales[i].name))))
	a.applyLanguage()
	if saveLanguage() != nil {
		msgBox.Call(a.hwnd, uintptr(unsafe.Pointer(wide(tr("saveError")))), uintptr(unsafe.Pointer(wide("AirPlay PC"))), 0x30)
	}
}
func direction(h uintptr) {
	// WS_EX_RTLREADING and SS_RIGHT on labels only. Addresses, PINs and editable fields remain LTR.
	for _, v := range [][2]uintptr{{^uintptr(19), 0x2000}, {^uintptr(15), 2}} {
		old, _, _ := user.NewProc("GetWindowLongW").Call(h, v[0])
		next := old &^ v[1]
		if rtl() {
			next |= v[1]
		}
		if old != next {
			user.NewProc("SetWindowLongW").Call(h, v[0], next)
		}
	}
}
func buttonFlags() uintptr {
	if rtl() {
		return 0x20825
	}
	return 0x825
}

var cachedFonts = map[[2]int32]uintptr{}

func (a *appWindow) fitFont(dc uintptr, b binding, text string) uintptr {
	size, weight := int32(16), int32(400)
	switch b.font {
	case a.title:
		size, weight = 27, 700
	case a.strong:
		size, weight = 19, 650
	case a.small:
		size = 13
	}
	w := b.width - 3
	if b.class == "BUTTON" {
		w -= 12
	}
	if b.key == "initial" || b.key == "pairedTip" {
		w *= 2
	}
	font := b.font
	for {
		old, _, _ := gdi.NewProc("SelectObject").Call(dc, font)
		var extent point
		gdi.NewProc("GetTextExtentPoint32W").Call(dc, uintptr(unsafe.Pointer(wide(text))), uintptr(len(utf16.Encode([]rune(text)))), uintptr(unsafe.Pointer(&extent)))
		gdi.NewProc("SelectObject").Call(dc, old)
		if extent.x <= int32(a.scaled(w)) || size <= 11 {
			return font
		}
		size--
		key := [2]int32{size, weight}
		if cachedFonts[key] == 0 {
			cachedFonts[key] = a.makeFont(size, uintptr(weight))
		}
		font = cachedFonts[key]
	}
}
func (a *appWindow) applyLanguage() {
	dc, _, _ := user.NewProc("GetDC").Call(a.hwnd)
	defer user.NewProc("ReleaseDC").Call(a.hwnd, dc)
	for h, b := range bindings {
		if b.class == "STATIC" {
			direction(h)
		}
		text := tr(b.key)
		send.Call(h, wmSetFont, a.fitFont(dc, b, text), 0)
		setText.Call(h, uintptr(unsafe.Pointer(wide(text))))
	}
	name, _ := guide()
	for _, page := range [][]uintptr{a.homeControls, a.wifiControls} {
		for _, h := range page {
			id, _, _ := user.NewProc("GetDlgCtrlID").Call(h)
			if id == idHelp {
				putGuide(h, "?  "+name)
			}
		}
	}
	direction(a.code)
	a.lastState = -1
	a.refresh()
	a.idleHint()
	user.NewProc("RedrawWindow").Call(a.hwnd, 0, 0, 0x0085)
}
