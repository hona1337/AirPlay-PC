package main

import (
	_ "embed"
	"strings"
)

//go:embed guide.txt
var helpData string
var guideRows = strings.Split(strings.TrimSpace(helpData), "\n")

type topic struct {
	name, art string
	steps     [4]string
}

func guide() (string, []topic) {
	v := strings.Split(guideRows[current], "|")
	wifi := tr("wifi") + "  →  "
	return v[1], []topic{
		{v[2], "devices", [4]string{v[16], "iPhone  →  AirPlay  ·  " + tr("start"), "Android 5+  →  " + tr("usb") + "     /     Android 11+  →  " + tr("wifi"), v[19]}},
		{"iPhone · AirPlay", "devices", [4]string{tr("quality") + "  →  1080p   ·   60 FPS   →   " + tr("start"), tr("hint1") + " " + tr("hint2"), v[5], tr("stop") + "   →   " + tr("quality") + " / FPS   →   " + tr("start")}},
		{v[3], "developer", [4]string{v[6], v[7], "Android 11+  ·  " + tr("debug"), tr("qrSafety")}},
		{"Android · QR", "scan", [4]string{tr("network") + " " + tr("debug"), wifi + tr("qrTitle") + "   ·   " + tr("qrWait"), tr("qrScan"), v[14]}},
		{"Wi-Fi · " + tr("pairing"), "ports", [4]string{tr("network") + " " + tr("debug"), wifi + tr("selectPair"), v[17] + " «" + tr("pair") + "»", v[18] + " «" + tr("connect") + "»"}},
		{"Android · USB", "usb", [4]string{v[3] + "   →   " + v[8], "Android 5+  →  " + tr("usb") + "   ·   " + v[19], v[15], tr("qrSafety")}},
		{"Miracast", "cast", [4]string{v[9], v[10], v[11], "Windows  →  " + tr("castHint")}},
		{v[4], "wifi", [4]string{v[12] + " " + tr("reason"), v[13], v[14], v[15]}},
	}
}
