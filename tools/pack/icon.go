package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
)

// Ícone do OverTex: quadrado arredondado azul com uma folha de texto e um
// "Σ" estilizado (fórmula) — desenhado em código para não depender de arte externa.

var (
	bgTop    = color.RGBA{0x3a, 0x7b, 0xc8, 0xff}
	bgBottom = color.RGBA{0x24, 0x5a, 0x9a, 0xff}
	paper    = color.RGBA{0xfd, 0xfe, 0xff, 0xff}
	fold     = color.RGBA{0xd5, 0xe0, 0xee, 0xff}
	ink      = color.RGBA{0x9a, 0xa9, 0xbd, 0xff}
	accent   = color.RGBA{0xf2, 0x9b, 0x38, 0xff}
)

// shape devolve a cor do ponto (x, y em 0..1) ou transparente.
func shape(x, y float64) color.RGBA {
	// fundo: quadrado arredondado
	if !inRoundRect(x, y, 0.04, 0.04, 0.96, 0.96, 0.2) {
		return color.RGBA{}
	}
	c := mix(bgTop, bgBottom, y)
	// folha com canto dobrado
	px0, py0, px1, py1, f := 0.27, 0.17, 0.73, 0.83, 0.13
	if inRoundRect(x, y, px0, py0, px1, py1, 0.03) && !(x > px1-f && y < py0+f && (px1-x)+(y-py0) < f) {
		c = paper
		if x > px1-f && y < py0+f && (px1-x)+(y-py0) < f+0.012 {
			c = fold
		}
		// linhas de texto
		for i, w := range []float64{0.3, 0.36, 0.26} {
			ly := 0.33 + float64(i)*0.075
			if y > ly && y < ly+0.028 && x > px0+0.06 && x < px0+0.06+w {
				c = ink
			}
		}
		// Σ (fórmula) em laranja
		sx0, sy0, sx1, sy1, t := 0.39, 0.56, 0.61, 0.75, 0.034
		mid := (sy0 + sy1) / 2
		switch {
		case y > sy0 && y < sy0+t && x > sx0 && x < sx1, // traço de cima
			y > sy1-t && y < sy1 && x > sx0 && x < sx1, // traço de baixo
			y >= sy0 && y <= mid && distSeg(x, y, sx0+0.01, sy0+t/2, sx0+0.11, mid) < t/2,
			y >= mid && y <= sy1 && distSeg(x, y, sx0+0.11, mid, sx0+0.01, sy1-t/2) < t/2:
			c = accent
		}
	}
	return c
}

func inRoundRect(x, y, x0, y0, x1, y1, r float64) bool {
	if x < x0 || x > x1 || y < y0 || y > y1 {
		return false
	}
	cx := math.Max(x0+r, math.Min(x, x1-r))
	cy := math.Max(y0+r, math.Min(y, y1-r))
	return (x-cx)*(x-cx)+(y-cy)*(y-cy) <= r*r
}

func distSeg(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	t := math.Max(0, math.Min(1, ((px-ax)*dx+(py-ay)*dy)/(dx*dx+dy*dy)))
	return math.Hypot(px-(ax+t*dx), py-(ay+t*dy))
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	l := func(x, y uint8) uint8 { return uint8(float64(x)*(1-t) + float64(y)*t) }
	return color.RGBA{l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), 0xff}
}

// Logo rasteriza o ícone com antisserrilhado (4×4 amostras por pixel).
func Logo(size int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	const ss = 4
	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			var r, g, b, a float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					c := shape((float64(px)+(float64(sx)+0.5)/ss)/float64(size), (float64(py)+(float64(sy)+0.5)/ss)/float64(size))
					fa := float64(c.A) / 255
					r, g, b, a = r+float64(c.R)*fa, g+float64(c.G)*fa, b+float64(c.B)*fa, a+fa
				}
			}
			if a == 0 {
				continue
			}
			img.SetNRGBA(px, py, color.NRGBA{uint8(r / a), uint8(g / a), uint8(b / a), uint8(a / ss / ss * 255)})
		}
	}
	return img
}

// LogoPNG codifica o ícone em PNG.
func LogoPNG(size int) []byte {
	var buf bytes.Buffer
	_ = png.Encode(&buf, Logo(size))
	return buf.Bytes()
}

// LogoICO: .ico com imagens PNG (Windows Vista+).
func LogoICO(sizes ...int) []byte {
	var imgs [][]byte
	for _, s := range sizes {
		imgs = append(imgs, LogoPNG(s))
	}
	var buf bytes.Buffer
	binary.Write(&buf, binary.LittleEndian, []uint16{0, 1, uint16(len(imgs))})
	offset := 6 + 16*len(imgs)
	for i, data := range imgs {
		s := sizes[i]
		dim := uint8(s)
		if s >= 256 {
			dim = 0
		}
		buf.Write([]byte{dim, dim, 0, 0})
		binary.Write(&buf, binary.LittleEndian, []uint16{1, 32})
		binary.Write(&buf, binary.LittleEndian, []uint32{uint32(len(data)), uint32(offset)})
		offset += len(data)
	}
	for _, d := range imgs {
		buf.Write(d)
	}
	return buf.Bytes()
}
