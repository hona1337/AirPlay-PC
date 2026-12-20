package main

import (
	"context"
	"image"
	"image/png"
	"os"
	"strings"
	"testing"
)

func TestQRImage(t *testing.T) {
	a, b := newTicket(), newTicket()
	if a.name == b.name || a.secret == b.secret {
		t.Fatal("duplicate ticket")
	}
	ticket := qrTicket{"studio-0123456789", strings.Repeat("12345678", 4)}
	bits := ticket.matrix()
	if len(bits) == 0 || len(bits) > 84 {
		t.Fatal(len(bits))
	}
	if path := os.Getenv("QR_TEST_IMAGE"); path != "" {
		im := image.NewGray(image.Rect(0, 0, 336, 336))
		for i := range im.Pix {
			im.Pix[i] = 255
		}
		step := 336 / len(bits)
		start := (336 - step*len(bits)) / 2
		for y, row := range bits {
			for x, b := range row {
				if b {
					for v := 0; v < step; v++ {
						for u := 0; u < step; u++ {
							im.Pix[(start+y*step+v)*336+start+x*step+u] = 0
						}
					}
				}
			}
		}
		f, e := os.Create(path)
		if e != nil {
			t.Fatal(e)
		}
		defer f.Close()
		if e = png.Encode(f, im); e != nil {
			t.Fatal(e)
		}
	}
}
func TestQRFlow(t *testing.T) {
	ctx := context.Background()
	f := qrFlow{ticket: qrTicket{"studio-0123456789", "test-only"}}
	mdns := "studio-other _adb-tls-pairing._tcp 192.168.2.3:39000\n"
	devices := "other device\n"
	run := func(ctx context.Context, in string, args ...string) (string, error) {
		switch strings.Join(args, " ") {
		case "mdns services":
			return mdns, nil
		case "pair 192.168.2.4:33999":
			if in != "test-only\n" {
				t.Fatal("missing stdin")
			}
			return "Enter pairing code: Successfully paired to 192.168.2.4:33999 [guid=adb-abc-xyz]", nil
		case "devices":
			return devices, nil
		case "connect 192.168.2.4:34999":
			return "connected", nil
		case "-s 192.168.2.4:34999 get-state":
			return "device\r\n", nil
		default:
			t.Fatal(args)
			return "", nil
		}
	}
	if r := f.step(ctx, run); r != (qrResult{}) || f.paired {
		t.Fatal(r)
	}
	mdns += "studio-0123456789\t_adb-tls-pairing._tcp.\t192.168.2.4:33999\r\n"
	if r := f.step(ctx, run); r != (qrResult{}) || !f.paired {
		t.Fatal(r)
	}
	mdns += "adb-abc-xyz _adb-tls-connect._tcp 192.168.2.3:34999\n"
	if r := f.step(ctx, run); r.serial != "" {
		t.Fatal("wrong host")
	}
	mdns += "adb-abc-xyz _adb-tls-connect._tcp 192.168.2.4:34999\n"
	if r := f.step(ctx, run); r.serial != "192.168.2.4:34999" {
		t.Fatal(r)
	}
	devices += "adb-abc-xyz._adb-tls-connect._tcp\tdevice\r\n"
	if r := f.step(ctx, run); r.serial != "adb-abc-xyz._adb-tls-connect._tcp" {
		t.Fatal(r)
	}
}
func TestQRCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := followQR(ctx, newTicket(), nil, nil)
	if r.serial != "" {
		t.Fatal("connected after cancellation")
	}
}
