package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/netip"
	"regexp"
	"strings"
	"time"

	qrcode "github.com/skip2/go-qrcode"
)

type qrTicket struct{ name, secret string }

func newTicket() qrTicket {
	var r [21]byte
	rand.Read(r[:])
	return qrTicket{"studio-" + hex.EncodeToString(r[:5]), hex.EncodeToString(r[5:])}
}
func (t qrTicket) matrix() [][]bool {
	q, err := qrcode.New("WIFI:T:ADB;S:"+t.name+";P:"+t.secret+";;", qrcode.Medium)
	if err != nil {
		return nil
	}
	return q.Bitmap()
}

// Match only the service named by this ticket, then the GUID returned by adb pair.
// Never choose an arbitrary phone from the device list.
func service(list, name, kind string, host netip.Addr) string {
	for _, line := range strings.Split(list, "\n") {
		f := strings.Fields(line)
		if len(f) < 3 || f[0] != name || strings.TrimSuffix(strings.TrimSuffix(f[1], "."), ".local") != kind {
			continue
		}
		ep, err := netip.ParseAddrPort(f[2])
		if err != nil || ep.Port() == 0 {
			continue
		}
		ip := ep.Addr().Unmap()
		if !ip.IsGlobalUnicast() && !ip.IsLinkLocalUnicast() {
			continue
		}
		if host.IsValid() && host != ip {
			continue
		}
		return ep.String()
	}
	return ""
}

var guidPattern = regexp.MustCompile(`\[guid=([A-Za-z0-9_.-]{1,128})\]`)

type adbRun func(context.Context, string, ...string) (string, error)
type qrResult struct{ serial, status string }
type qrFlow struct {
	ticket qrTicket
	guid   string
	host   netip.Addr
	paired bool
}

func (f *qrFlow) step(ctx context.Context, run adbRun) qrResult {
	list, e := run(ctx, "", "mdns", "services")
	if e != nil {
		if f.paired {
			return qrResult{status: "success"}
		}
		return qrResult{status: "qrUnavailable"}
	}
	if !f.paired {
		addr := service(list, f.ticket.name, "_adb-tls-pairing._tcp", netip.Addr{})
		if addr == "" {
			return qrResult{}
		}
		out, err := run(ctx, f.ticket.secret+"\n", "pair", addr)
		if err != nil || !strings.Contains(out, "Successfully paired to "+addr) {
			return qrResult{status: "qrFailed"}
		}
		f.paired = true
		f.host = netip.MustParseAddrPort(addr).Addr().Unmap()
		match := guidPattern.FindStringSubmatch(out)
		if match == nil {
			return qrResult{status: "success"}
		}
		f.guid = match[1]
		return qrResult{}
	}
	addr := service(list, f.guid, "_adb-tls-connect._tcp", f.host)
	devices, e := run(ctx, "", "devices")
	if e == nil {
		for _, line := range strings.Split(devices, "\n") {
			parts := strings.Fields(line)
			if len(parts) >= 2 && parts[1] == "device" && (parts[0] == f.guid+"._adb-tls-connect._tcp" || parts[0] == addr) {
				return qrResult{serial: parts[0]}
			}
		}
	}
	if addr != "" {
		if _, err := run(ctx, "", "connect", addr); err == nil {
			state, err := run(ctx, "", "-s", addr, "get-state")
			if err == nil && strings.TrimSpace(state) == "device" {
				return qrResult{serial: addr}
			}
		}
	}
	return qrResult{}
}
func followQR(ctx context.Context, t qrTicket, run adbRun, paired chan<- struct{}) qrResult {
	f := qrFlow{ticket: t}
	for ctx.Err() == nil {
		before := f.paired
		result := f.step(ctx, run)
		if result != (qrResult{}) {
			return result
		}
		if !before && f.paired {
			paired <- struct{}{}
			// Give the ADB server time to establish its own TLS connection.
			deadline, cancel := context.WithTimeout(ctx, 18*time.Second)
			defer cancel()
			ctx = deadline
		}
		select {
		case <-ctx.Done():
		case <-time.After(900 * time.Millisecond):
		}
	}
	if f.paired {
		return qrResult{status: "success"}
	}
	return qrResult{status: "qrTimeout"}
}
