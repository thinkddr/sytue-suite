// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package diapos

import (
	"cmp"
	"slices"
	"strconv"

	"git.sytue.eu/sytue/one/apps/fyne/editor/dibujo"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
	"git.sytue.eu/sytue/one/apps/nucleo/office/figuras"
)

// «Combinar formas»: unir, combinar, fragmentar, intersecar y restar (`slides/combinar.ts`). La geometría
// es de `escena`; aquí, qué cajas entran y cómo queda la que sale.

// seCombina es `seCombina`: las que tienen algo que rellenar.
func seCombina(c Caja) bool {
	return c.Tipo == "shape" && !esLinea(c) && !escena.SoloLineas(c.Forma)
}

func margenDeForma(c Caja) float64 {
	return max(0, dibujo.GrosorDe(c.Grosor, dibujo.GrosorDeSerie(c.Forma))/2-1)
}

// bordeDe es el borde de una forma en px del escenario, volteado y girado como se ve.
func bordeDe(c Caja, alto float64) string {
	w, h := c.W/100*float64(AnchoEscenario), c.H/100*alto
	cx, cy := c.X/100*float64(AnchoEscenario)+w/2, c.Y/100*alto+h/2
	giro, volH, volV := GiroDe(c), cierto(c.VolteoH), cierto(c.VolteoV)
	a2 := func(n float64) string { return strconv.FormatFloat(dibujo.Redondo(n*100)/100+0, 'f', -1, 64) }
	return escena.ConPuntos(escena.ContornoDe(cmp.Or(c.Forma, "rect"), w, h, margenDeForma(c)), func(p escena.Punto) string {
		x, y := p.X-w/2, p.Y-h/2
		if volH {
			x = -x
		}
		if volV {
			y = -y
		}
		x, y = dibujo.Girar(x, y, giro)
		return a2(cx+x) + " " + a2(cy+y)
	})
}

// Combinar es `combinarCajas`: las cajas que quedan y los id de las que salen. Manda la primera de `ids`,
// que es la que se eligió antes: de ella se resta, y lo que sale se queda con su aspecto, su texto y su
// sitio en los conectores. Sin dos formas o si no queda nada, no hay ids.
func Combinar(cajas []Caja, ids []string, op string, alto float64, nuevoID func() string) (quedan []Caja, salen []string) {
	var formas []Caja
	fuera := map[string]bool{}
	for _, id := range ids {
		if i := slices.IndexFunc(cajas, func(c Caja) bool { return c.ID == id }); i >= 0 && !fuera[id] && seCombina(cajas[i]) {
			formas = append(formas, cajas[i])
			fuera[id] = true
		}
	}
	if len(formas) < 2 {
		return cajas, nil
	}
	bordes := make([]string, len(formas))
	for i, c := range formas {
		bordes[i] = bordeDe(c, alto)
	}
	queda := formas[0]
	margen := margenDeForma(queda)
	queda.Giro, queda.VolteoH, queda.VolteoV = 0, nil, nil
	// Un grupo de una sola caja no es un grupo.
	if !slices.ContainsFunc(cajas, func(c Caja) bool { return c.Grupo == queda.Grupo && !fuera[c.ID] }) {
		queda.Grupo = ""
	}
	var nuevas []Caja
	for i, d := range escena.Combinar(op, bordes) {
		c := queda
		if i > 0 {
			c.ID, c.HTML, c.Anims, c.Anim, c.Accion, c.Enlace, c.Alt = nuevoID(), "", nil, nil, nil, "", ""
		}
		forma, r := escena.FormaDeTrazado(d, margen)
		if !escena.EsLibre(forma) {
			return cajas, nil
		}
		c.Forma = forma
		c.X, c.W = r3(r.X/float64(AnchoEscenario)*100), r3(r.W/float64(AnchoEscenario)*100)
		c.Y, c.H = r3(r.Y/alto*100), r3(r.H/alto*100)
		nuevas, salen = append(nuevas, c), append(salen, c.ID)
	}
	if len(nuevas) == 0 {
		return cajas, nil
	}
	tope := 0
	for i, c := range cajas {
		if fuera[c.ID] {
			tope = i
		}
	}
	for i, c := range cajas {
		if i == tope {
			quedan = append(quedan, nuevas...)
		} else if !fuera[c.ID] {
			quedan = append(quedan, c)
		}
	}
	return NormalizarOrden(quedan), salen
}

// reanclar es `reanclarConectores`: los de las cajas quitadas, que se han fundido en `a`, pasan a ella; el
// que las unía entre sí se va.
func reanclar(cs []Conector, quitadas map[string]bool, a string) []Conector {
	var out []Conector
	for _, c := range cs {
		for _, e := range []*figuras.Extremo{&c.Desde, &c.Hasta} {
			if quitadas[e.Caja] {
				e.Caja = a
			}
		}
		if c.Desde.Caja != a || c.Hasta.Caja != a {
			out = append(out, c)
		}
	}
	return out
}

// CombinarFormas une, resta… las formas de `ids` en la diapositiva i, y devuelve las que salen.
func (m *Modelo) CombinarFormas(i int, ids []string, op string, nuevoID func() string) []string {
	quedan, salen := Combinar(m.cajas(i), ids, op, float64(m.AltoEscenario()), nuevoID)
	if len(salen) == 0 {
		return nil
	}
	quitadas := conjunto(ids)
	for _, c := range quedan {
		delete(quitadas, c.ID)
	}
	m.cambiarCajas(i, false, func([]Caja) []Caja { return quedan })
	if i >= 0 {
		m.Diapos[i].Conectores = reanclar(m.Diapos[i].Conectores, quitadas, salen[0])
	}
	return salen
}

// combinarSeleccion es la orden de «Organizar»: manda la primera que se eligió.
func (e *Editor) combinarSeleccion(op string) {
	ids := append([]string{e.sel}, e.efectiva()...)
	e.cambiar(func() {
		if salen := e.m.CombinarFormas(e.objetivo(), ids, op, uuid); len(salen) > 0 {
			e.sel, e.extra = salen[0], salen[1:]
		}
	}, true)
}

// cuantasSeCombinan son las formas elegidas que se pueden combinar.
func (e *Editor) cuantasSeCombinan() int {
	n := 0
	for _, id := range e.efectiva() {
		if c := e.m.caja(e.objetivo(), id); c != nil && seCombina(*c) {
			n++
		}
	}
	return n
}
