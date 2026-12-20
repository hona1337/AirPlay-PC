package main

import (
	"os"
	"path/filepath"
	"strings"
)

var locales = [...]struct{ code, name string }{
	{"ru", "Русский"}, {"en", "English"}, {"zh", "简体中文"}, {"es", "Español"}, {"de", "Deutsch"}, {"fr", "Français"}, {"ar", "العربية"}, {"ja", "日本語"}, {"ko", "한국어"}, {"kk", "Қазақша"}, {"tr", "Türkçe"}, {"pt", "Português (BR)"}, {"uz", "Oʻzbekcha"}, {"fa", "فارسی"},
}

// Only accessed by the UI thread. Background processes return raw diagnostics.
var current int

func rtl() bool { return locales[current].code == "fa" || locales[current].code == "ar" }
func tr(key string) string {
	if row, ok := messages[key]; ok {
		return row[current]
	}
	return key
}
func loadLanguage() {
	current = 0
	base, e := os.UserConfigDir()
	if e != nil {
		return
	}
	b, e := os.ReadFile(filepath.Join(base, "AirPlay-PC", "language.txt"))
	if e != nil {
		return
	}
	for i, l := range locales {
		if l.code == strings.TrimSpace(string(b)) {
			current = i
			return
		}
	}
}
func saveLanguage() error {
	base, e := os.UserConfigDir()
	if e != nil {
		return e
	}
	dir := filepath.Join(base, "AirPlay-PC")
	if e = os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	return os.WriteFile(filepath.Join(dir, "language.txt"), []byte(locales[current].code), 0600)
}
