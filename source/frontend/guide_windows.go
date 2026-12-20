package main

import (
	"fmt"
	"unsafe"
)

const (
	idHelp     = 120
	idHelpBack = 121
	idHelpArt  = 122
	idTopic    = 130
)

type helpPage struct {
	controls, previous      []uintptr
	active                  bool
	index                   int
	title, art, back, focus uintptr
	nav                     [8]uintptr
	rows                    [4]uintptr
}

func (a *appWindow) setupHelp() {
	h := &a.help
	home := a.homeControls
	a.homeControls = nil
	h.title = a.label("", a.title, a.page, 26, 15, 640, 47)
	h.back = a.control("BUTTON", "@back", 0, wsTabStop, idHelpBack, a.font, 672, 17, 122, 37)
	a.rule(26, 68, 768, 1)
	h.art = a.control("STATIC", "", 0, 0xd, idHelpArt, 0, 57, 76, 160, 112)
	for i := range h.nav {
		h.nav[i] = a.control("BUTTON", "", 0, wsTabStop, uintptr(idTopic+i), a.small, 26, 192+int32(i)*41, 222, 35)
	}
	a.rule(265, 89, 1, 425)
	for i := range h.rows {
		y := int32(100 + i*107)
		a.label(fmt.Sprintf("%02d", i+1), a.strong, a.muted, 285, y, 36, 32)
		h.rows[i] = a.label("", a.font, a.page, 333, y, 460, 94)
	}
	h.controls = a.homeControls
	a.homeControls = home
	for _, c := range h.controls {
		user.NewProc("ShowWindow").Call(c, 0)
	}
}
func putGuide(h uintptr, text string) { setText.Call(h, uintptr(unsafe.Pointer(wide(text)))) }
func (a *appWindow) topic(i int) {
	h := &a.help
	name, topics := guide()
	h.index = i
	direction(h.title)
	putGuide(h.title, name+"   /   "+topics[i].name)
	for j, b := range h.nav {
		putGuide(b, topics[j].name)
	}
	for j, row := range h.rows {
		direction(row)
		putGuide(row, topics[i].steps[j])
	}
	user.NewProc("RedrawWindow").Call(a.hwnd, 0, 0, 0x85)
}
func (a *appWindow) toggleHelp() {
	h := &a.help
	if a.wifi.qr.result != nil {
		return
	}
	hide, show, focus := h.controls, h.previous, h.focus
	if !h.active {
		h.focus, _, _ = user.NewProc("GetFocus").Call()
		h.previous = a.homeControls
		topic := 0
		if vis, _, _ := user.NewProc("IsWindowVisible").Call(a.wifi.qr.button); vis != 0 {
			h.previous = a.wifiControls
			topic = 3
		}
		hide, show, focus = h.previous, h.controls, h.back
		h.index = topic
	}
	h.active = !h.active
	proc := user.NewProc("ShowWindow")
	for _, c := range hide {
		proc.Call(c, 0)
	}
	if h.active {
		a.topic(h.index)
	}
	for _, c := range show {
		proc.Call(c, 5)
	}
	user.NewProc("RedrawWindow").Call(a.hwnd, 0, 0, 0x85)
	user.NewProc("SetFocus").Call(focus)
}
