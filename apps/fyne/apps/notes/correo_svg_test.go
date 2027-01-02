// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"fmt"
	"image/color"
	"strings"
	"testing"
	"time"
)

// Un SVG de un correo se pinta como en Chromium: los puntos de esta prueba se leyeron allí.
//
// VISTO EN ROJO con `oksvg` a secas: un `rgba()` dejaba sin leer el dibujo entero, ningún degradado
// caía en su sitio, las reglas por `id` no contaban, un `<symbol>` no encajaba en su `<use>` y el
// `viewBox` se estiraba a la caja.
func TestElSVGDeUnCorreoComoEnElNavegador(t *testing.T) {
	for _, c := range []struct {
		nom, svg string
		puntos   [][3]int
	}{
		{
			"trazos", `<svg width="100" height="100" viewBox="0 0 10 10"><path d="M1 1h3v3H1z" fill="#f00"/><path d="M5 1l4 0 0 3-4 0" fill="none" stroke="blue"/><path d="M1 8q2-4 4 0t4 0" fill="none" stroke="#0a0" stroke-width="1"/></svg>`,
			[][3]int{{25, 25, 0xff0000}, {70, 25, 0xffffff}, {70, 10, 0x0000ff}, {30, 60, 0x00aa00}, {70, 95, 0x00aa00}, {50, 80, 0x00aa00}},
		},
		{
			"arcos", `<svg width="100" height="100" viewBox="0 0 24 24"><path fill-rule="evenodd" d="M12 2a10 10 0 100 20 10 10 0 000-20zm0 5a1.5 1.5 0 110 3 1.5 1.5 0 010-3zm-1 5h2v5h-2z"/></svg>`,
			[][3]int{{50, 35, 0xffffff}, {50, 60, 0xffffff}, {20, 50, 0x000000}, {80, 50, 0x000000}, {4, 4, 0xffffff}, {50, 12, 0x000000}},
		},
		{
			"grupos", `<svg width="100" height="100" viewBox="0 0 100 100"><g transform="translate(50 50) rotate(90)" fill="#00f"><rect x="10" y="-10" width="30" height="20"/><g transform="scale(-1,1)" stroke="red" stroke-width="4"><line x1="10" x2="40"/></g></g></svg>`,
			[][3]int{{50, 75, 0x0000ff}, {75, 50, 0xffffff}, {50, 25, 0xff0000}, {25, 50, 0xffffff}},
		},
		{
			"usados", `<svg width="100" height="100" viewBox="0 0 100 100"><defs><g id="a"><circle cx="15" cy="15" r="10"/></g><symbol id="s" viewBox="0 0 2 2"><path d="M0 0h1v1H0z"/></symbol></defs><use href="#a" fill="red"/><use href="#a" x="50" y="50" fill="#0c0"/><use href="#s" x="60" width="40" height="40" fill="blue"/></svg>`,
			[][3]int{{15, 15, 0xff0000}, {65, 65, 0x00cc00}, {70, 10, 0x0000ff}, {90, 30, 0xffffff}},
		},
		{
			"reglas", `<svg width="100" height="100" viewBox="0 0 100 100"><style>.a,.b{fill:#f0f}.b{fill:#0ff}#c{fill:#ff0}</style><rect class="a" width="50" height="50" fill="#000"/><rect class="b" x="50" width="50" height="50"/><rect id="c" y="50" width="50" height="50"/><rect class="a" x="50" y="50" width="50" height="50" style="fill:#00f"/></svg>`,
			[][3]int{{25, 25, 0xff00ff}, {75, 25, 0x00ffff}, {25, 75, 0xffff00}, {75, 75, 0x0000ff}},
		},
		{
			"degradados", `<svg width="200" height="100" viewBox="0 0 200 100"><linearGradient id="g"><stop stop-color="#f00"/><stop offset="1" stop-color="#00f"/></linearGradient><linearGradient id="v" href="#g" gradientUnits="userSpaceOnUse" x1="0" x2="0" y1="20" y2="80"/><radialGradient id="r"><stop stop-color="#ff0"/><stop offset="100%" style="stop-color:#080"/></radialGradient><rect width="50" height="100" fill="url(#g)"/><rect x="50" width="50" height="100" fill="url(#v)"/><rect x="100" width="100" height="100" fill="url(#r)"/></svg>`,
			[][3]int{{10, 50, 0xc90035}, {40, 50, 0x3000ce}, {75, 10, 0xff0000}, {75, 50, 0x7e0082}, {75, 90, 0x0000ff}, {150, 50, 0xfbfd00}, {150, 10, 0x35a100}, {125, 50, 0x82c500}},
		},
		{
			"encaje", `<svg width="200" height="100" viewBox="0 0 10 10"><rect width="10" height="10" fill="red"/></svg>`,
			[][3]int{{20, 50, 0xffffff}, {60, 50, 0xff0000}, {140, 50, 0xff0000}, {180, 50, 0xffffff}},
		},
		{
			"sin proporción", `<svg width="200" height="100" viewBox="0 0 10 10" preserveAspectRatio="none"><circle cx="5" cy="5" r="5" fill="red"/></svg>`,
			[][3]int{{5, 50, 0xff0000}, {195, 50, 0xff0000}, {10, 10, 0xffffff}, {100, 5, 0xff0000}},
		},
		{
			"opacidad", `<svg width="100" height="100" viewBox="0 0 100 100"><rect width="50" height="100" fill="#f00" opacity=".5"/><rect x="50" width="50" height="100" fill="rgba(0,0,255,.5)" fill-opacity="50%"/></svg>`,
			[][3]int{{25, 50, 0xff7f7f}, {75, 50, 0xbfbfff}},
		},
	} {
		s, ok := LeerSVG([]byte(c.svg), false)
		if !ok {
			t.Errorf("%s: no se lee", c.nom)
			continue
		}
		b := s.Bounds()
		im := s.A(b.Dx(), b.Dy(), color.NRGBA{A: 0xff})
		for _, p := range c.puntos {
			r, g, bl, a := im.At(p[0], p[1]).RGBA()
			papel := func(v uint32) uint8 { return uint8((v + 0xffff - a) >> 8) }
			if es := (color.NRGBA{papel(r), papel(g), papel(bl), 0xff}); !parecido(es, uint32(p[2]), 6) {
				t.Errorf("%s: en (%d,%d) es %v y tocaba %06x", c.nom, p[0], p[1], es, p[2])
			}
		}
	}
}

// Lo que mide un SVG sale de sus atributos, de su `viewBox` o, sin nada, de lo que da CSS; y el
// `currentColor` del que va en el propio HTML es el de su texto.
func TestLoQueMideUnSVGYSuColor(t *testing.T) {
	for _, c := range []struct {
		atributos string
		an, al    int
		suelto    bool
	}{
		{`viewBox="0 0 40 20"`, 300, 150, true},
		{`viewBox="0 0 40 20" width="60"`, 60, 30, false},
		{`viewBox="0 0 40 20" height="1in"`, 192, 96, false},
		{`width="60"`, 60, 150, false},
		{`viewBox="0 0 40 20" width="100%" height="100%"`, 300, 150, true},
		{``, 300, 150, false},
	} {
		s, ok := LeerSVG([]byte(`<?xml version="1.0"?><!DOCTYPE svg><svg `+c.atributos+`><path d="M0 0h9v9"/></svg>`), false)
		if !ok || s.Bounds().Dx() != c.an || s.Bounds().Dy() != c.al || s.Suelto() != c.suelto {
			t.Errorf("%q: mide %v, suelto %v", c.atributos, s.Bounds(), s.Suelto())
		}
	}
	const h = `<svg width="10" height="10"><rect width="10" height="10" fill="currentColor"/></svg>`
	rojo := color.NRGBA{R: 0xff, A: 0xff}
	for enLinea, quiero := range map[bool]uint32{true: 0xff0000, false: 0} {
		s, _ := LeerSVG([]byte(h), enLinea)
		if es := s.A(10, 10, rojo).At(5, 5); !parecido(es, quiero, 1) {
			t.Errorf("en línea %v: el del texto es %v", enLinea, es)
		}
	}
}

// Un SVG lo escribe cualquiera: ni se sigue a sí mismo, ni pide nada de fuera, ni tarda.
//
// VISTO EN ROJO: el que se usa a sí mismo dejaba a `oksvg` sin pila, y eso no hay `recover` que lo
// pare: se llevaba la aplicación. Sin los topes de lo que se lee, «risas» no acababa.
func TestUnSVGRetorcidoNoCuelga(t *testing.T) {
	risas := `<g id="a0"><path d="M0 0h9v9"/></g>`
	for i := range 12 {
		risas += fmt.Sprintf(`<g id="a%d">%s</g>`, i+1, strings.Repeat(fmt.Sprintf(`<use href="#a%d"/>`, i), 10))
	}
	dentro := func(s string) string { return `<svg viewBox="0 0 100 100">` + s + `</svg>` }
	for nom, h := range map[string]string{
		"a sí mismo":    dentro(`<g id="a"><use href="#a"/><use href="#a"/></g><use href="#a"/>`),
		"entre dos":     dentro(`<symbol id="a" viewBox="0 0 1 1"><use href="#b"/></symbol><g id="b"><use href="#a"/></g>`),
		"risas":         dentro(`<defs>` + risas + `</defs><use href="#a12"/>`),
		"hondo":         dentro(strings.Repeat(`<g>`, 5000) + `<path d="M0 0h9v9"/>`),
		"muchas":        dentro(strings.Repeat(`<path d="M0 0h90v90" stroke="red"/>`, 9000)),
		"degradados":    dentro(`<linearGradient id="g" href="#g"><stop/></linearGradient>` + strings.Repeat(`<path d="M0 0h90v90" fill="url(#g)"/>`, 3000)),
		"en círculo":    dentro(`<linearGradient id="g" href="#h"/><radialGradient id="h" href="#g"/><path d="M0 0h90v90" fill="url(#g)"/>`),
		"rayas":         dentro(`<path d="M0 0` + strings.Repeat(`h90h-90`, 5000) + `" stroke="red" stroke-width="50" stroke-linecap="round" stroke-dasharray="0.001" stroke-dashoffset="1e7"/>`),
		"zigzag":        dentro(`<path d="M0 0` + strings.Repeat(`v9999999v-9999999`, 20000) + `" stroke="red"/>`),
		"lejos":         dentro(`<path d="M-1e30 -1e30L1e30 NaN 1e999 5zA0 0 0 0 0 1e30 1e30" transform="scale(1e30) rotate(1e30)" stroke="red" stroke-width="1e30"/>`),
		"arcos":         dentro(`<path d="M0 0` + strings.Repeat(`a1e-9 1e9 45 1 1 .001 .001`, 5000) + `" stroke="red"/>`),
		"caja sin alto": `<svg viewBox="0 0 1e-30 1e30" width="1e30" height="-5"><rect width="100%" height="100%"/></svg>`,
		"roto":          `<svg viewBox="a b c"><path d="M"/><path d="Mx"/><path/><polygon points="1"/><rect width="-4" height="nan"/><use/><path fill="url(#" d="M0 0h1"/><path style="fill:;stroke" d="M0 0L`,
		"de fuera":      dentro(`<script>alert(1)</script><image href="https://x.eu/a.png" width="9" height="9"/><use href="https://x.eu/a.svg#b"/><foreignObject><img src="https://x.eu/b.png"></foreignObject><path d="M0 0h90v90" fill="url(https://x.eu/c.svg#g)"/>`),
		"no lo es":      `<p>hola</p>`,
		"vacío":         ``,
	} {
		empieza := time.Now()
		s, ok := LeerSVG([]byte(h), false)
		if ok {
			s.A(1600, 1600, color.NRGBA{A: 0xff})
		}
		d := time.Since(empieza)
		if d > 5*time.Second && !conRaza {
			t.Errorf("%s: tarda %v", nom, d)
		}
	}
	if _, ok := LeerSVG([]byte(dentro(strings.Repeat("<g></g>", maxBytesSVG/7))), false); ok {
		t.Error("lee uno más grande de la cuenta")
	}
}
