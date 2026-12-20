package main

import "unsafe"

// Use the system menu for keyboard navigation, checked values and dismissal.
func (a *appWindow) pick(id, h uintptr) {
	var options []string
	var sel int
	switch id {
	case idLanguage:
		for _, l := range locales {
			options = append(options, l.name)
		}
		sel = current
	case idQuality:
		for _, q := range airplayQuality {
			options = append(options, q.label)
		}
		sel = a.qualityIndex
	case idFPS:
		options = airplayFPS[:]
		sel = a.fpsIndex
	default:
		return
	}
	menu, _, _ := user.NewProc("CreatePopupMenu").Call()
	if menu == 0 {
		return
	}
	defer user.NewProc("DestroyMenu").Call(menu)
	for i, v := range options {
		flags := uintptr(0)
		if i == sel {
			flags = 8
		}
		user.NewProc("AppendMenuW").Call(menu, flags, uintptr(i+1), uintptr(unsafe.Pointer(wide(v))))
	}
	var r rect
	user.NewProc("GetWindowRect").Call(h, uintptr(unsafe.Pointer(&r)))
	choice, _, _ := user.NewProc("TrackPopupMenu").Call(menu, 0x180, uintptr(r.left), uintptr(r.bottom), 0, a.hwnd, 0)
	if choice == 0 || choice > uintptr(len(options)) {
		return
	}
	idx := int(choice) - 1
	switch id {
	case idLanguage:
		a.changeLanguage(idx)
	case idFPS:
		a.fpsIndex = idx
	case idQuality:
		a.qualityIndex = idx
	}
	setText.Call(h, uintptr(unsafe.Pointer(wide(options[idx]))))
	user.NewProc("InvalidateRect").Call(h, 0, 0)
}
