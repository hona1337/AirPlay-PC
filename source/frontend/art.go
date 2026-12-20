package main

import (
	"bytes"
	"embed"
	"image"
	palette "image/color"
	"image/draw"
	"image/png"
)

//go:embed graphite/*.png
var graphite embed.FS

type artKey struct {
	name string
	bg   uintptr
}
type pixels struct {
	w, h int
	data []byte
}

var images = map[artKey]pixels{}

// Flatten each surface once into a top-down BGRX DIB.
func artwork(name string, bg uintptr) pixels {
	key := artKey{name, bg}
	if p, ok := images[key]; ok {
		return p
	}
	data, e := graphite.ReadFile("graphite/" + name + ".png")
	if e != nil {
		panic(e)
	}
	src, e := png.Decode(bytes.NewReader(data))
	if e != nil {
		panic(e)
	}
	r := src.Bounds()
	dst := image.NewRGBA(r)
	draw.Draw(dst, r, image.NewUniform(palette.RGBA{uint8(bg), uint8(bg >> 8), uint8(bg >> 16), 255}), image.Point{}, draw.Src)
	draw.Draw(dst, r, src, image.Point{}, draw.Over)
	for i := 0; i < len(dst.Pix); i += 4 {
		dst.Pix[i], dst.Pix[i+2] = dst.Pix[i+2], dst.Pix[i]
	}
	p := pixels{r.Dx(), r.Dy(), dst.Pix}
	images[key] = p
	return p
}
