package main

import (
	"encoding/base64"
	"fmt"
	"html"
	"os"
	"strings"
	"testing"
)

func TestGuide(t *testing.T) {
	defer func() { current = 0 }()
	if len(guideRows) != len(locales) {
		t.Fatal("guide rows")
	}
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html><html lang="ru"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>AirPlay PC · Graphite</title><style>body{background:#191a1e;color:#f4f5f8;font:17px/1.55 system-ui;margin:2em auto;max-width:820px;padding:0 18px}select{font:inherit;color:inherit;background:#28292f;padding:8px;border-radius:8px}article{border-top:1px solid #525560;padding:15px 0;display:flow-root}img{float:right;max-width:24%;margin:24px 0 8px 16px}li{margin-bottom:12px}li::marker{color:#94e2ca}h2{font-size:1.28em}h1{font-size:1.65em}a{color:#aff2da} [dir=rtl] img{float:left;margin:24px 16px 8px 0}</style><body><h1>AirPlay PC · Graphite</h1><select aria-label="Language" onchange="document.querySelectorAll('section').forEach((s,i)=>s.hidden=i!==this.selectedIndex)">`)
	for _, l := range locales {
		fmt.Fprintf(&b, "<option>%s</option>", l.name)
	}
	b.WriteString("</select><style>.pic{float:right;width:23%;height:112px;background:center/contain no-repeat;margin:22px 0 12px 16px}[dir=rtl] .pic{float:left;margin:22px 16px 12px 0}")
	_, list := guide()
	seen := map[string]bool{}
	for _, p := range list {
		if seen[p.art] {
			continue
		}
		seen[p.art] = true
		data, e := graphite.ReadFile("graphite/" + p.art + ".png")
		if e != nil {
			t.Fatal(e)
		}
		fmt.Fprintf(&b, ".pic.%s{background-image:url(data:image/png;base64,%s)}", p.art, base64.StdEncoding.EncodeToString(data))
	}
	b.WriteString("</style>")
	for i, l := range locales {
		current = i
		fields := strings.Split(guideRows[i], "|")
		if len(fields) != 20 || fields[0] != l.code {
			t.Fatal(l.code)
		}
		title, topics := guide()
		if title == "" || len(topics) != 8 {
			t.Fatal(l.code)
		}
		attrs := ""
		if i != 0 {
			attrs = " hidden"
		}
		if rtl() {
			attrs += " dir=rtl"
		}
		fmt.Fprintf(&b, "<section lang=%q%s><h1>%s</h1>", l.code, attrs, title)
		for _, p := range topics {
			if p.name == "" || artwork(p.art, 0).w == 0 {
				t.Fatal(l.code)
			}
			fmt.Fprintf(&b, `<article><div class="pic %s"></div><h2>%s</h2><ol>`, p.art, html.EscapeString(p.name))
			for _, s := range p.steps {
				if len(strings.TrimSpace(s)) == 0 || strings.Contains(s, "�") || len([]rune(s)) > 205 {
					t.Fatal(l.code, s)
				}
				fmt.Fprintf(&b, "<li>%s</li>", html.EscapeString(s))
			}
			b.WriteString("</ol></article>")
		}
		b.WriteString("</section>")
	}
	b.WriteString("</body></html>")
	if f := os.Getenv("GUIDE_OUTPUT"); f != "" {
		if e := os.WriteFile(f, []byte(b.String()), 0644); e != nil {
			t.Fatal(e)
		}
	}
}
