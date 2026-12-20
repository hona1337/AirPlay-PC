package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestLanguages(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	base, _ := os.UserConfigDir()
	if base != dir {
		t.Skip("Config location not redirected")
	}
	defer func() { current = 0 }()
	if len(locales) != 14 {
		t.Fatal("locale count")
	}
	for i, l := range locales {
		current = i
		if rtl() != (l.code == "ar" || l.code == "fa") {
			t.Fatal(l.code)
		}
		for k := range messages {
			s := tr(k)
			if !utf8.ValidString(s) || strings.TrimSpace(s) == "" || strings.ContainsAny(s, "\x00�") {
				t.Fatal(k, l.code)
			}
		}
		if e := saveLanguage(); e != nil {
			t.Fatal(e)
		}
		current = -1
		loadLanguage()
		if current != i {
			t.Fatal(l.code)
		}
	}
	if e := os.WriteFile(filepath.Join(dir, "AirPlay-PC", "language.txt"), []byte("bad"), 0600); e != nil {
		t.Fatal(e)
	}
	loadLanguage()
	if current != 0 {
		t.Fatal("fallback")
	}
	t.Log(len(messages), "keys per locale")
}
func TestBindings(t *testing.T) {
	files, _ := filepath.Glob("*_windows.go")
	files = append(files, "qr.go")
	used := map[string]bool{}
	re := regexp.MustCompile(`(?:status: *"|tr\("|wifiStatus\("|"@)([a-zA-Z0-9]+)"`)
	for _, p := range files {
		b, e := os.ReadFile(p)
		if e != nil {
			t.Fatal(e)
		}
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			used[m[1]] = true
			if _, ok := messages[m[1]]; !ok {
				t.Error(m[1])
			}
		}
	}
	for k := range messages {
		if !used[k] {
			t.Error("unused", k)
		}
	}
}
