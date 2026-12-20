package main

import (
	"os"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

const (
	wmDestroy         = 0x0002
	wmClose           = 0x0010
	wmSetFont         = 0x0030
	wmSetIcon         = 0x0080
	wmCommand         = 0x0111
	wmTimer           = 0x0113
	wmCtlColorStatic  = 0x0138
	wmDWMColorCaption = 35

	wsChild       = 0x40000000
	wsVisible     = 0x10000000
	wsTabStop     = 0x00010000
	wsCaption     = 0x00c00000
	wsSysMenu     = 0x00080000
	wsMinimizeBox = 0x00020000
	wsExClient    = 0x0200
	ssNoPrefix    = 0x0080
	esAutoHScroll = 0x0080
	emSetLimit    = 0x00c5

	idStart   = 100
	idFPS     = 101
	idQuality = 111
	idDesktop = 109
	idLogs    = 102
	idAndroid = 103
	idWifi    = 104
	idBack    = 105
	idPair    = 106
	idConnect = 107
	idCast    = 108
)

type point struct{ x, y int32 }
type rect struct{ left, top, right, bottom int32 }

// MSG uses a 32-bit message identifier and aligned pointer fields on Win64.
type winMessage struct {
	window         uintptr
	id             uint32
	wParam, lParam uintptr
	time           uint32
	pos            point
	private        uint32
}

type windowClass struct {
	style                                                   uint32
	windowProc                                              uintptr
	classExtra, windowExtra                                 int32
	instance, icon, cursor, background, menuName, className uintptr
}

type surface struct{ foreground, background, brush uintptr }

type appWindow struct {
	help                       helpPage
	hwnd, instance             uintptr
	font, small, title, strong uintptr
	family                     string
	page, card, muted, accent  surface
	sheet, sub                 surface
	styles                     map[uintptr]surface
	name, fps, quality, start  uintptr
	dot, hover                 uintptr
	fpsIndex, qualityIndex     int
	status, displayName, code  uintptr
	closing                    bool
	dpi                        int32
	lastState                  int
	receiver                   *receiver
	homeControls, wifiControls []uintptr
	wifi                       wifiPage
	androidButton              uintptr
	android                    *androidSession
}

var (
	user   = syscall.NewLazyDLL("user32.dll")
	kernel = syscall.NewLazyDLL("kernel32.dll")
	gdi    = syscall.NewLazyDLL("gdi32.dll")
	dwm    = syscall.NewLazyDLL("dwmapi.dll")
	window appWindow

	createWindow = user.NewProc("CreateWindowExW")
	defaultProc  = user.NewProc("DefWindowProcW")
	postQuit     = user.NewProc("PostQuitMessage")
	send         = user.NewProc("SendMessageW")
	setText      = user.NewProc("SetWindowTextW")
	enable       = user.NewProc("EnableWindow")
	msgBox       = user.NewProc("MessageBoxW")
)

func wide(text string) *uint16 {
	value, _ := syscall.UTF16PtrFromString(strings.ReplaceAll(text, "\x00", "�"))
	return value
}

func color(r, g, b uintptr) uintptr { return r | g<<8 | b<<16 }

func makeSurface(foreground, background uintptr) surface {
	brush, _, _ := gdi.NewProc("CreateSolidBrush").Call(background)
	return surface{foreground, background, brush}
}

func (a *appWindow) scaled(v int32) uintptr { return uintptr((v*a.dpi + 48) / 96) }

func (a *appWindow) makeFont(size int32, weight uintptr) uintptr {
	font, _, _ := gdi.NewProc("CreateFontW").Call(-a.scaled(size), 0, 0, 0, weight, 0, 0, 0,
		1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wide(a.family))))
	return font
}

func (a *appWindow) control(class, text string, exStyle, style, id, font uintptr, x, y, w, h int32) uintptr {
	key, local := strings.CutPrefix(text, "@")
	if local {
		text = tr(key)
	}
	if class == "BUTTON" {
		style = (style &^ 15) | 11
	} // BS_OWNERDRAW
	control, _, _ := createWindow.Call(exStyle, uintptr(unsafe.Pointer(wide(class))), uintptr(unsafe.Pointer(wide(text))),
		wsChild|wsVisible|style, a.scaled(x), a.scaled(y), a.scaled(w), a.scaled(h), a.hwnd, id, a.instance, 0)
	if font != 0 {
		send.Call(control, wmSetFont, font, 1)
	}
	if class == "BUTTON" {
		a.rounded(control, w, h, 15)
		buttons[control] = true
	}
	if class == "EDIT" {
		a.styles[control] = a.card
		a.rounded(control, w, h, 12)
		send.Call(control, 0x00d3, 3, a.scaled(11)*65537)
	}
	if local {
		bindings[control] = binding{key, class, font, w}
	}
	a.homeControls = append(a.homeControls, control)
	return control
}

func (a *appWindow) label(text string, font uintptr, appearance surface, x, y, w, h int32) uintptr {
	handle := a.control("STATIC", text, 0, ssNoPrefix, 0, font, x, y, w, h)
	a.styles[handle] = appearance
	return handle
}

func (a *appWindow) panel(appearance surface, x, y, w, h int32) {
	// A disabled static panel is transparent to tab navigation and backgrounds its sibling labels.
	handle := a.control("STATIC", "", 0, 0x0c000000, 0, 0, x, y, w, h)
	a.styles[handle] = appearance
	a.rounded(handle, w, h, 24)
	user.NewProc("SetWindowPos").Call(handle, 1, 0, 0, 0, 0, 0x0013) // HWND_BOTTOM, no move, size or activation
}

func (a *appWindow) controls() {
	a.family = "Segoe UI"
	a.font = a.makeFont(16, 400)
	a.small = a.makeFont(13, 400)
	a.title = a.makeFont(27, 700)
	a.strong = a.makeFont(19, 650)

	a.label("@title", a.strong, a.page, 27, 19, 174, 32)
	name, _ := guide()
	a.control("BUTTON", "?  "+name, 0, wsTabStop, idHelp, a.small, 206, 14, 110, 36)
	a.languagePicker()
	a.control("BUTTON", "@desktop", 0, wsTabStop, idDesktop, a.small, 478, 14, 194, 36)
	a.control("BUTTON", "@log", 0, wsTabStop, idLogs, a.small, 682, 14, 110, 36)
	a.rule(0, 64, 820, 1)
	a.rule(375, 91, 1, 412)
	a.control("STATIC", "", 0, 0xd, heroArtID, 0, 21, 91, 340, 240)
	a.label("@name", a.small, a.muted, 38, 349, 302, 22)
	a.name = a.control("EDIT", "AirPlay PC", 0, wsTabStop|esAutoHScroll, 0, a.font, 38, 375, 302, 31)
	send.Call(a.name, emSetLimit, 32, 0)
	a.displayName = a.label("@initial", a.small, a.muted, 38, 421, 302, 46)
	a.code = a.label("", a.strong, a.page, 38, 472, 304, 30)
	a.label("iPhone · AirPlay", a.title, a.page, 407, 86, 385, 38)
	a.dot = a.control("STATIC", "", 0, 0xd, statusDotID, 0, 407, 131, 12, 12)
	a.status = a.label("@off", a.font, a.muted, 430, 125, 361, 27)
	a.label("@quality", a.font, a.page, 407, 177, 148, 26)
	a.quality = a.control("BUTTON", airplayQuality[defaultQuality].label, 0, wsTabStop, idQuality, a.font, 562, 169, 230, 38)
	a.label("FPS", a.font, a.page, 407, 228, 148, 26)
	a.fps = a.control("BUTTON", airplayFPS[len(airplayFPS)-1], 0, wsTabStop, idFPS, a.font, 562, 220, 230, 38)
	a.start = a.control("BUTTON", "@start", 0, wsTabStop, idStart, a.strong, 407, 280, 385, 50)
	a.rule(407, 356, 385, 1)
	a.label("@android", a.strong, a.page, 407, 376, 385, 31)
	a.androidButton = a.control("BUTTON", "@usb", 0, wsTabStop, idAndroid, a.font, 407, 418, 121, 85)
	a.control("BUTTON", "@wifi", 0, wsTabStop, idWifi, a.font, 539, 418, 121, 85)
	a.control("BUTTON", "Miracast", 0, wsTabStop, idCast, a.font, 671, 418, 121, 85)
	a.setupWifi()
	a.setupHelp()
	a.applyLanguage()
	a.fpsIndex = len(airplayFPS) - 1
	a.qualityIndex = defaultQuality
	user.NewProc("SetFocus").Call(a.start)
}

var airplayFPS = [...]string{"30", "60", "120"}

func (a *appWindow) startReceiver() {
	if a.receiver != nil && a.receiver.stateNow() < stopped {
		return
	}
	var name [64]uint16
	user.NewProc("GetWindowTextW").Call(a.name, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)))
	index, quality := a.fpsIndex, a.qualityIndex
	engine, err := startReceiver(strings.TrimSpace(syscall.UTF16ToString(name[:])), airplayFPS[index], airplayQuality[quality])
	if err != nil {
		msgBox.Call(a.hwnd, uintptr(unsafe.Pointer(wide(err.Error()))), uintptr(unsafe.Pointer(wide("AirPlay PC"))), 0x30)
		return
	}
	a.receiver = engine
	a.lastState = -1
	a.refresh()
}

func (a *appWindow) refresh() {
	if a.receiver == nil {
		return
	}
	state := a.receiver.stateNow()
	if a.closing && state >= stopped {
		user.NewProc("DestroyWindow").Call(a.hwnd)
		return
	}
	if a.lastState == state {
		return
	}
	a.lastState = state

	var title, detail, code string
	switch state {
	case starting:
		title, detail = tr("starting"), tr("wait")
	case ready:
		title = tr("ready")
	case connected:
		title, detail = tr("connected"), tr("request")
	case audio:
		title, detail = tr("audio"), tr("picture")
	case mirroring:
		title, detail = tr("pending"), tr("data")
	case streaming:
		title, detail = tr("streaming"), tr("separate")
	case stopping:
		title, detail = tr("stopping"), tr("closing")
	case stopped:
		title, detail = tr("off"), tr("initial")
	case failed:
		title, detail = tr("failed"), tr("reason")
	}
	if state == ready {
		detail = tr("choose") + " · " + a.receiver.name
	}
	if state >= ready && state <= streaming {
		code = tr("pin") + " · " + a.receiver.pin
	}
	setText.Call(a.status, uintptr(unsafe.Pointer(wide(title))))
	setText.Call(a.displayName, uintptr(unsafe.Pointer(wide(detail))))
	setText.Call(a.code, uintptr(unsafe.Pointer(wide(code))))
	idle := state >= stopped
	active := uintptr(0)
	if idle {
		active = 1
	}
	for _, h := range []uintptr{a.name, a.fps, a.quality} {
		enable.Call(h, active)
	}
	action := tr("stop")
	if idle {
		action = tr("start")
	}
	setText.Call(a.start, uintptr(unsafe.Pointer(wide(action))))
	if state == stopping {
		enable.Call(a.start, 0)
	} else {
		enable.Call(a.start, 1)
	}
	user.NewProc("InvalidateRect").Call(a.dot, 0, 0)
	user.NewProc("InvalidateRect").Call(a.start, 0, 0)
}

func windowProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	a := &window
	switch msg {
	case 0x002b: // WM_DRAWITEM
		if lParam != 0 {
			a.drawControl(*(**drawItem)(unsafe.Pointer(&lParam)))
			return 1
		}
		return 0
	case wmCommand:
		if wParam>>16 != 0 {
			return 0
		}
		switch wParam & 0xffff {
		case idHelp, idHelpBack:
			a.toggleHelp()
		case idTopic, idTopic + 1, idTopic + 2, idTopic + 3, idTopic + 4, idTopic + 5, idTopic + 6, idTopic + 7:
			a.topic(int(wParam&0xffff) - idTopic)
		case idLanguage, idFPS, idQuality:
			a.pick(wParam&0xffff, lParam)
		case idWifi:
			a.showWifi(true)
		case idBack:
			a.showWifi(false)
		case idQR:
			a.startQR()
		case idQRBack:
			a.finishQR(qrResult{})
		case idPair, idConnect:
			a.wifiAction(wParam&0xffff == idPair)
		case idCast:
			r, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(a.hwnd, 0, uintptr(unsafe.Pointer(wide("ms-settings:project"))), 0, 0, 1)
			if r <= 32 {
				a.androidError(tr("project"))
			}
		case idAndroid:
			a.startAndroid("")
		case idStart:
			if a.receiver == nil || a.receiver.stateNow() >= stopped {
				a.startReceiver()
			} else {
				a.receiver.stop()
				a.refresh()
			}
		case idDesktop:
			a.desktopShortcut()
		case idLogs:
			text := tr("empty")
			if a.receiver != nil {
				text = a.receiver.diagnostic()
			}
			msgBox.Call(hwnd, uintptr(unsafe.Pointer(wide(text))), uintptr(unsafe.Pointer(wide("AirPlay · "+tr("log")))), 0x40)
		}
		return 0
	case wmTimer:
		a.trackHover()
		a.pollQR()
		a.pollWifi()
		a.pollAndroid()
		a.refresh()
		return 0
	case wmCtlColorStatic, 0x0133:
		if appearance, ok := a.styles[lParam]; ok {
			gdi.NewProc("SetTextColor").Call(wParam, appearance.foreground)
			gdi.NewProc("SetBkColor").Call(wParam, appearance.background)
			return appearance.brush
		}
	case wmClose:
		if a.receiver != nil && a.receiver.stateNow() < stopped {
			a.closing = true
			a.receiver.stop()
			a.refresh()
			return 0
		}
	case wmDestroy:
		if a.wifi.qr.cancel != nil {
			a.wifi.qr.cancel()
		}
		if a.wifi.cancel != nil {
			a.wifi.cancel()
		}
		if a.android != nil {
			a.android.cmd.Process.Kill()
		}
		postQuit.Call(0)
		return 0
	}
	result, _, _ := defaultProc.Call(hwnd, msg, wParam, lParam)
	return result
}

func main() {
	runtime.LockOSThread()
	loadLanguage()
	class := wide("AirPlayPCReceiverWindow")
	mutex, _, mutexErr := kernel.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(wide(`Local\AirPlayPCReceiver`))))
	if mutex != 0 {
		defer kernel.NewProc("CloseHandle").Call(mutex)
		if mutexErr == syscall.Errno(183) {
			hwnd, _, _ := user.NewProc("FindWindowW").Call(uintptr(unsafe.Pointer(class)), 0)
			if hwnd != 0 {
				user.NewProc("ShowWindow").Call(hwnd, 9)
				user.NewProc("SetForegroundWindow").Call(hwnd)
			}
			return
		}
	}

	user.NewProc("SetProcessDPIAware").Call()
	a := &window
	dpi, _, _ := user.NewProc("GetDpiForSystem").Call()
	a.dpi = int32(dpi)
	if a.dpi == 0 {
		a.dpi = 96
	}
	a.styles = make(map[uintptr]surface)
	a.page = makeSurface(color(246, 246, 247), color(25, 26, 30))
	a.card = makeSurface(color(250, 248, 255), color(44, 46, 52))
	a.muted = makeSurface(color(187, 190, 199), a.page.background)
	a.accent = makeSurface(0, color(64, 66, 73))
	a.sheet = makeSurface(a.page.foreground, color(34, 35, 40))
	a.sub = makeSurface(a.muted.foreground, a.sheet.background)
	a.instance, _, _ = kernel.NewProc("GetModuleHandleW").Call(0)
	cursor, _, _ := user.NewProc("LoadCursorW").Call(0, 32512)
	icon, _, _ := user.NewProc("LoadIconW").Call(a.instance, 1)
	if icon == 0 {
		icon, _, _ = user.NewProc("LoadIconW").Call(0, 32512)
	}
	wc := windowClass{windowProc: syscall.NewCallback(windowProc), instance: a.instance,
		cursor: cursor, icon: icon, background: a.page.brush, className: uintptr(unsafe.Pointer(class))}
	registered, _, _ := user.NewProc("RegisterClassW").Call(uintptr(unsafe.Pointer(&wc)))
	if registered == 0 {
		os.Exit(1)
	}

	style := uintptr(wsCaption | wsSysMenu | wsMinimizeBox)
	bounds := rect{right: int32(a.scaled(820)), bottom: int32(a.scaled(532))}
	user.NewProc("AdjustWindowRectExForDpi").Call(uintptr(unsafe.Pointer(&bounds)), style, 0, 0, uintptr(a.dpi))
	a.hwnd, _, _ = createWindow.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(wide("AirPlay PC"))), style,
		0x80000000, 0x80000000, uintptr(bounds.right-bounds.left), uintptr(bounds.bottom-bounds.top),
		0, 0, a.instance, 0)
	if a.hwnd == 0 {
		os.Exit(1)
	}
	dark := uint32(1)
	dwm.NewProc("DwmSetWindowAttribute").Call(a.hwnd, 20, uintptr(unsafe.Pointer(&dark)), 4)
	caption := uint32(a.page.background)
	dwm.NewProc("DwmSetWindowAttribute").Call(a.hwnd, wmDWMColorCaption, uintptr(unsafe.Pointer(&caption)), unsafe.Sizeof(caption))
	send.Call(a.hwnd, wmSetIcon, 1, icon)
	a.controls()
	user.NewProc("ShowWindow").Call(a.hwnd, 5)
	user.NewProc("UpdateWindow").Call(a.hwnd)
	user.NewProc("SetTimer").Call(a.hwnd, 1, 150, 0)

	get := user.NewProc("GetMessageW")
	dialog := user.NewProc("IsDialogMessageW")
	translate := user.NewProc("TranslateMessage")
	dispatch := user.NewProc("DispatchMessageW")
	var m winMessage
	for {
		result, _, _ := get.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(result) <= 0 {
			break
		}
		if m.id == 0x100 && (m.wParam == 0x70 || (m.wParam == 27 && a.help.active)) {
			if m.lParam&(1<<30) == 0 {
				a.toggleHelp()
			}
			continue
		}
		used, _, _ := dialog.Call(a.hwnd, uintptr(unsafe.Pointer(&m)))
		if used == 0 {
			translate.Call(uintptr(unsafe.Pointer(&m)))
			dispatch.Call(uintptr(unsafe.Pointer(&m)))
		}
	}
}
