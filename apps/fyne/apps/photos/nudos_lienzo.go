// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image"
	"image/color"
	"math"
	"slices"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/ayudas"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/trazado"
)

// # Los nudos encima de la foto
//
// Los de pico son cuadros y los demás, puntos; los elegidos van rellenos y enseñan sus asas. Quien los toca es
// nudos_editor.go y quien dibuja, pluma_editor.go: aquí solo se ven (`NudosALaVista.tsx`).

// nudosPuestos es lo que se enseña de las curvas, en fracciones del marco. sentido es su último tramo, que dice
// hacia dónde van; tramo, el que se tocaría, y goma, por dónde iría el siguiente.
type nudosPuestos struct {
	sentido, tramo, goma, asas, guias [][]punto
	puntos                            []puntoPuesto
	hoja                              ayudas.Hoja
}

// puntoPuesto es uno de color con su borde blanco, o al revés si va relleno. aviso es que va en rojo.
type puntoPuesto struct {
	en                       punto
	ancho                    float32
	cuadrado, relleno, aviso bool
}

// dobleces son las rectas de un tramo curvo que se enseña.
const dobleces = 32

// encimaDeLosNudos pone lo de las curvas elegidas y lo de la que se está dibujando.
func (t *taller) encimaDeLosNudos(s *sobreLaFoto) {
	if !conNudos(t.puesta) {
		return
	}
	x, m := &t.nudos, t.enQue()
	hoja, k := m.enHoja(), t.escala()
	_, capas := t.curvasTocadas()
	for i := range capas { // a la escala de la pantalla: de cerca, las rectas no se tienen que notar
		for _, l := range trazado.Contorno(&capas[i], hoja.W*k, hoja.H*k) {
			en := make([]punto, len(l))
			for j, p := range l {
				en[j] = punto{p[0] / (hoja.W * k), p[1] / (hoja.H * k)}
			}
			s.Contornos = append(s.Contornos, en)
		}
	}
	n := &nudosPuestos{hoja: hoja}
	v, cuales := t.nudosALaVista()
	for _, a := range v.Asas(cuales) {
		n.ponAsa(nudoDe(v, a.Nudo).P, a.En)
	}
	primero := (*nudoNuevo)(nil)
	if d := t.pluma.dibujo; d != nil && t.puesta == herramientaPluma {
		primero = d.primero
	}
	if primero != nil && primero.sale != (trazado.Punto{}) {
		p, sale := primero.p, primero.sale
		n.ponAsa(p, trazado.Punto{p[0] - sale[0], p[1] - sale[1]})
		n.ponAsa(p, trazado.Punto{p[0] + sale[0], p[1] + sale[1]})
	}
	for i := range v {
		n.ponCurva(&v[i], cuales, x)
	}
	if primero != nil {
		n.pon(primero.p, 6, true, true)
	}
	n.ponLoTocado(v, x.sobre)
	for _, g := range x.guias {
		n.guias = append(n.guias, n.linea(g.De, g.A))
		if g.Clase == trazado.GuiaTrazo {
			n.puntos = append(n.puntos, puntoPuesto{en: n.enPartes(g.A), ancho: 5, relleno: true, aviso: true})
		}
	}
	if va, hay := t.porDondeIria(); hay {
		n.goma = append(n.goma, n.linea(doblado(va)...))
	}
	if len(x.rodeando) > 1 {
		s.Punteadas = append(s.Punteadas, n.linea(append(slices.Clone(x.rodeando), x.rodeando[0])...))
	}
	s.Nudos = n
	if asas := t.asasDeLaCaja(s); asas != nil {
		t.asas = asas
		s.Asas = t.asasPuestas()
	}
}

func (n *nudosPuestos) enPartes(p trazado.Punto) punto {
	return punto{p[0] / n.hoja.W, p[1] / n.hoja.H}
}

func (n *nudosPuestos) linea(ps ...trazado.Punto) []punto {
	l := make([]punto, len(ps))
	for i, p := range ps {
		l[i] = n.enPartes(p)
	}
	return l
}

func (n *nudosPuestos) pon(en trazado.Punto, ancho float32, cuadrado, relleno bool) {
	n.puntos = append(n.puntos, puntoPuesto{en: n.enPartes(en), ancho: ancho, cuadrado: cuadrado, relleno: relleno})
}

func (n *nudosPuestos) ponAsa(de, en trazado.Punto) {
	n.asas = append(n.asas, n.linea(de, en))
	n.pon(en, 4, false, false)
}

// ponCurva pone los nudos de una, hacia dónde va y el tramo suyo que se tocaría.
func (n *nudosPuestos) ponCurva(c *trazado.CurvaALaVista, cuales []int, x *tocandoNudos) {
	tramos := c.Tramos()
	if x.sentido && len(tramos) > 0 {
		n.sentido = append(n.sentido, n.linea(doblado(tramos[len(tramos)-1])...))
	}
	if j := x.sobre.Nudo - c.Primero; x.sobre.Que == trazado.TocaTramo && j >= 0 && j < len(tramos) {
		n.tramo = append(n.tramo, n.linea(doblado(tramos[j])...))
	}
	for j, y := range c.Nudos {
		pico, elegido, ancho := y.Clase == model.NudoPico, slices.Contains(cuales, c.Primero+j), float32(6)
		switch {
		case pico && !elegido:
			ancho = 5
		case !pico && elegido:
			ancho = 7
		}
		n.pon(y.P, ancho, pico, elegido)
	}
}

// ponLoTocado agranda el nudo o el asa que se cogería.
func (n *nudosPuestos) ponLoTocado(v trazado.Vista, sobre trazado.Toque) {
	c, i := v.Curva(sobre.Nudo)
	if c == nil || sobre.Que != trazado.TocaNudo && sobre.Que != trazado.TocaAsa {
		return
	}
	y := c.Nudos[i]
	en := y.P
	if sobre.Que == trazado.TocaAsa {
		en = [...]trazado.Punto{y.Antes, y.Despues}[sobre.Asa]
	}
	n.pon(en, 8, sobre.Que == trazado.TocaNudo && y.Clase == model.NudoPico, true)
}

// doblado es un tramo hecho rectas.
func doblado(y trazado.Tramo) []trazado.Punto {
	if y.A == y.B && y.C == y.D {
		return []trazado.Punto{y.A, y.D}
	}
	ps := make([]trazado.Punto, dobleces+1)
	for i := range ps {
		s := float64(i) / dobleces
		u := 1 - s
		a, b, c, d := u*u*u, 3*u*u*s, 3*u*s*s, s*s*s
		ps[i] = trazado.Punto{a*y.A[0] + b*y.B[0] + c*y.C[0] + d*y.D[0], a*y.A[1] + b*y.B[1] + c*y.C[1] + d*y.D[1]}
	}
	return ps
}

// porDondeIria es el tramo siguiente, si se pulsara donde está el puntero.
func (t *taller) porDondeIria() (trazado.Tramo, bool) {
	x := &t.pluma
	if t.puesta != herramientaPluma || x.va == nil || !x.goma || t.gesto != nil {
		return trazado.Tramo{}, false
	}
	d, cabo := t.enMarcha()
	if d == nil {
		return trazado.Tramo{}, false
	}
	var de, sale trazado.Punto
	if y := d.primero; y != nil {
		de, sale = y.p, trazado.Punto{y.p[0] + y.sale[0], y.p[1] + y.sale[1]}
	} else {
		v, _ := t.nudosALaVista()
		n := nudoDe(v, cabo)
		if de, sale = n.P, n.Despues; d.alPrincipio {
			sale = n.Antes
		}
	}
	hasta := *x.va
	if t.conRumbos() {
		hasta = trazado.Punto(ayudas.Recta(ayudas.Punto(de), ayudas.Punto(hasta), enOctavos))
	}
	return trazado.Tramo{A: de, B: sale, C: hasta, D: hasta}, true
}

func (n *nudosPuestos) vacio() bool {
	return len(n.sentido)+len(n.tramo)+len(n.goma)+len(n.asas)+len(n.guias)+len(n.puntos) == 0
}

// nudos los dibuja: primero las líneas y encima los puntos.
func (p *pluma) nudos(n *nudosPuestos, en func(punto) [2]float32) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	primario, aviso := tema.Color("primary", v), tema.Color("danger", v)
	for _, l := range [...]struct {
		lineas [][]punto
		grosor float32
		tinta  color.NRGBA
	}{{n.sentido, 2, aviso}, {n.tramo, 3, primario}, {n.goma, 1, primario}, {n.asas, 1, primario}, {n.guias, 1, aviso}} {
		if len(l.lineas) == 0 {
			continue
		}
		p.Empezar()
		for _, linea := range l.lineas {
			for i, b := range linea[1:] {
				p.Tramo(en(linea[i]), en(b), l.grosor*p.escala/2)
			}
		}
		p.Rellenar(l.tinta)
	}
	blanco := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	for i := range n.puntos {
		x := &n.puntos[i]
		dentro, fuera := blanco, primario
		if x.aviso {
			fuera = aviso
		}
		if x.relleno {
			dentro, fuera = fuera, dentro
		}
		c := en(x.en)
		ponerPunto(p.Img, c, (x.ancho+3)*p.escala/2, x.cuadrado, fuera)
		ponerPunto(p.Img, c, x.ancho*p.escala/2, x.cuadrado, dentro)
	}
}

// ponerPunto lo pinta sin pasar por la pluma: cada pasada de ella recorre el lienzo entero, y aquí puede haber
// miles.
func ponerPunto(m *image.RGBA, en [2]float32, r float32, cuadrado bool, tinta color.NRGBA) {
	cx, cy := float64(en[0]), float64(en[1])
	lejos := float64(r) + 1
	caja := image.Rect(int(math.Floor(cx-lejos)), int(math.Floor(cy-lejos)), int(math.Ceil(cx+lejos)), int(math.Ceil(cy+lejos))).Intersect(m.Rect)
	for y := caja.Min.Y; y < caja.Max.Y; y++ {
		for x := caja.Min.X; x < caja.Max.X; x++ {
			dx, dy := math.Abs(float64(x)+0.5-cx), math.Abs(float64(y)+0.5-cy)
			cubre := acotado(float64(r)+0.5-math.Hypot(dx, dy), 0, 1)
			if cuadrado {
				cubre = acotado(float64(r)+0.5-dx, 0, 1) * acotado(float64(r)+0.5-dy, 0, 1)
			}
			if cubre == 0 {
				continue
			}
			i := m.PixOffset(x, y)
			for j, c := range [...]uint8{tinta.R, tinta.G, tinta.B, 255} {
				m.Pix[i+j] = uint8(math.Round(float64(c)*cubre + float64(m.Pix[i+j])*(1-cubre)))
			}
		}
	}
}
