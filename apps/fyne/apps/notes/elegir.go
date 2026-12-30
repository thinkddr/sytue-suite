// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// # Elegir texto en la prosa de lectura
//
// En Notes pulsar la prosa es empezar a escribir, y quien elige es el editor. En un correo
// con formato, que solo se lee, lo hace `ui.Elector` sobre lo ya maquetado.

// trozoElegido es lo elegido de una línea, de x0 a x1.
type trozoElegido struct {
	linea  LineaProsa
	x0, x1 float32
}

// franjas es lo que se elige de `a` a `b`, línea a línea. Lo que sigue en la línea
// siguiente o en otro bloque acaba con el hueco `salto`, como el salto que el navegador
// pinta elegido.
func (m *Maquetado) franjas(a, b Pos, salto float32) []trozoElegido {
	var out []trozoElegido
	for _, l := range m.Lineas {
		if l.Bloque < a.B || l.Bloque > b.B {
			continue
		}
		desde, hasta := l.Desde, l.Hasta
		if l.Bloque == a.B {
			desde = max(desde, a.O)
		}
		if l.Bloque == b.B {
			hasta = min(hasta, b.O)
		}
		if hasta < desde || (hasta == desde && l.Bloque == b.B) {
			continue
		}
		x0, x1 := l.XDe(desde), l.XDe(hasta)
		if (Pos{l.Bloque, l.Hasta}).antes(b) {
			x1 += salto
		}
		out = append(out, trozoElegido{l, x0, max(x1, x0)})
	}
	return out
}

// Elegible pone un Elector a la prosa y lo devuelve, para engancharle su menú.
func (p *Prosa) Elegible() *ui.Elector {
	if p.elector == nil {
		p.elector, p.capaElector = ui.NuevoElector(textoDeProsa{p}, p)
		p.elector.EnlaceEn = p.enlaceEn
	}
	return p.elector
}

// textoDeProsa es el texto de una prosa, para el Elector: los mismos puntos del editor.
type textoDeProsa struct{ p *Prosa }

var _ ui.TextoElegible = textoDeProsa{}

func (t textoDeProsa) PuntoEn(q fyne.Position) (ui.Punto, bool) {
	if t.p.maq == nil {
		return ui.Punto{}, false
	}
	r, ok := t.p.maq.posEn(q.X, q.Y)
	return ui.Punto(r), ok
}

func (t textoDeProsa) PalabraEn(q ui.Punto) (ui.Punto, ui.Punto) {
	b := t.p.Doc.Bloques[q.B]
	i, j := palabraEn([]rune(b.Texto()), q.O, 0)
	return ui.Punto{B: q.B, O: i}, ui.Punto{B: q.B, O: j}
}

func (t textoDeProsa) ParrafoEn(q ui.Punto) (ui.Punto, ui.Punto) {
	return ui.Punto{B: q.B}, ui.Punto{B: q.B, O: largo(t.p.Doc.Bloques[q.B])}
}

func (t textoDeProsa) Extremos() (ui.Punto, ui.Punto) {
	n := len(t.p.Doc.Bloques) - 1
	if n < 0 {
		return ui.Punto{}, ui.Punto{}
	}
	return ui.Punto{}, ui.Punto{B: n, O: largo(t.p.Doc.Bloques[n])}
}

func (t textoDeProsa) Franjas(a, b ui.Punto) []ui.Franja {
	m := t.p.maq
	if m == nil {
		return nil
	}
	var out []ui.Franja
	for _, f := range m.franjas(Pos(a), Pos(b), laLetra(t.p.letras()).Escalon.Tam*0.3) {
		// En un bloque de código que se desplaza de lado, solo lo que se ve de él.
		x0, x1 := m.xEnLinea(f.linea, f.x0), m.xEnLinea(f.linea, f.x1)
		out = append(out, ui.Franja{Pos: fyne.NewPos(x0, f.linea.Y), Tam: fyne.NewSize(x1-x0, f.linea.Alto)})
	}
	return out
}

func (t textoDeProsa) TextoEntre(a, b ui.Punto) string { return t.p.Doc.TextoEntre(Pos(a), Pos(b)) }

func (t textoDeProsa) HTMLEntre(a, b ui.Punto) string { return t.p.Doc.fragmentoHTML(Pos(a), Pos(b)) }
