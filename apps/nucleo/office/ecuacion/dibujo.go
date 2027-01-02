// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ecuacion

import (
	"image"
	"image/color"
	"math"

	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

// maxLado acota el dibujo: su tamaño sale de un documento compartido.
const maxLado = 6000

// Pintar dibuja la caja en una imagen transparente de w × h píxeles, con su línea base donde le toca.
func (c *Caja) Pintar(w, h int, tinta color.Color) *image.NRGBA {
	w, h = min(max(w, 1), maxLado), min(max(h, 1), maxLado)
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	alto := c.Sube + c.Baja
	if c.Ancho <= 0 || alto <= 0 {
		return out
	}
	k := min(float64(w)/c.Ancho, float64(h)/alto)
	p := &pintor{z: vector.NewRasterizer(w, h), k: k, base: c.Sube}
	for _, l := range c.letras {
		p.letra(l)
	}
	for _, t := range c.trazos {
		p.trazo(t)
	}
	mascara := image.NewAlpha(out.Rect)
	p.z.Draw(mascara, mascara.Rect, image.Opaque, image.Point{})
	t, _ := color.NRGBAModel.Convert(tinta).(color.NRGBA)
	for i, a := range mascara.Pix {
		if a != 0 {
			out.Pix[4*i], out.Pix[4*i+1], out.Pix[4*i+2] = t.R, t.G, t.B
			out.Pix[4*i+3] = uint8(uint16(a) * uint16(t.A) / 255) //nolint:gosec // no pasa de 255
		}
	}
	return out
}

type pintor struct {
	z       *vector.Rasterizer
	k, base float64
}

// en es un punto de la caja en píxeles.
func (p *pintor) en(x, y float64) (px, py float32) {
	return float32(x * p.k), float32((y + p.base) * p.k)
}

func (p *pintor) letra(l letra) {
	c := matematica()
	if l.propia {
		c = documento()
	}
	var b sfnt.Buffer
	x := l.x
	for _, r := range l.texto {
		g := c.glifo(&b, r)
		segs, err := c.f.LoadGlyph(&b, g, fixed.Int26_6(c.upm), nil)
		if err != nil {
			continue
		}
		pt := func(q fixed.Point26_6) (px, py float32) {
			return p.en(x+float64(q.X)/c.upm*l.talla, l.y+float64(q.Y)/c.upm*l.talla)
		}
		for i, s := range segs {
			ax, ay := pt(s.Args[0])
			switch s.Op {
			case sfnt.SegmentOpMoveTo:
				if i > 0 {
					p.z.ClosePath()
				}
				p.z.MoveTo(ax, ay)
			case sfnt.SegmentOpLineTo:
				p.z.LineTo(ax, ay)
			case sfnt.SegmentOpQuadTo:
				bx, by := pt(s.Args[1])
				p.z.QuadTo(ax, ay, bx, by)
			case sfnt.SegmentOpCubeTo:
				bx, by := pt(s.Args[1])
				cx, cy := pt(s.Args[2])
				p.z.CubeTo(ax, ay, bx, by, cx, cy)
			}
		}
		p.z.ClosePath()
		x += c.medir(string(r)).avance * l.talla
	}
}

// trazo dibuja una línea quebrada de un solo contorno, con los codos a inglete: el relleno suma, y dos
// tramos solapados saldrían más oscuros en la junta.
func (p *pintor) trazo(t trazo) {
	ps := t.puntos
	if len(ps) < 2 {
		return
	}
	// Nunca más fino que un píxel: una raya de fracción pequeña desaparecería.
	g := max(t.grueso, 1/p.k) / 2
	normal := func(a, b punto) punto {
		dx, dy := b.x-a.x, b.y-a.y
		if d := math.Hypot(dx, dy); d > 0 {
			return punto{-dy / d, dx / d}
		}
		return punto{}
	}
	lados := make([]punto, len(ps))
	for i := range ps {
		var n1, n2 punto
		if i > 0 {
			n1 = normal(ps[i-1], ps[i])
		}
		if i < len(ps)-1 {
			n2 = normal(ps[i], ps[i+1])
		}
		s := punto{n1.x + n2.x, n1.y + n2.y}
		d := math.Hypot(s.x, s.y)
		if d == 0 {
			s, d = punto{n2.x, n2.y}, 1
		}
		largo := g
		if i > 0 && i < len(ps)-1 {
			largo = min(g*2/d, 3*g)
		}
		lados[i] = punto{s.x / d * largo, s.y / d * largo}
	}
	for i := range ps {
		x, y := p.en(ps[i].x+lados[i].x, ps[i].y+lados[i].y)
		if i == 0 {
			p.z.MoveTo(x, y)
		} else {
			p.z.LineTo(x, y)
		}
	}
	for i := len(ps) - 1; i >= 0; i-- {
		p.z.LineTo(p.en(ps[i].x-lados[i].x, ps[i].y-lados[i].y))
	}
	p.z.ClosePath()
}
