package main

import "testing"

func TestGraphiteArt(t *testing.T) {
	for _, name := range []string{"devices", "wifi", "usb", "cast"} {
		p := artwork(name, 0x1e1a19)
		w, h := 72, 72
		if name == "devices" {
			w, h = 1020, 720
		}
		if p.w != w || p.h != h || len(p.data) != w*h*4 {
			t.Fatal(name)
		}
		if p.data[0] != 30 || p.data[1] != 26 || p.data[2] != 25 || p.data[3] != 255 {
			t.Fatal(name, "unexpected background")
		}
		if &artwork(name, 0x1e1a19).data[0] != &p.data[0] {
			t.Fatal(name, "uncached")
		}
	}
}
