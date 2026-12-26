// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/htmltext"
)

// EL ÍNDICE DENTRO DE LA NOTA: una lista con enlaces a sus propios títulos (`indiceHtml` de la
// web, con los mismos casos en `testdata/indice.json`). Son enlaces de siempre, absolutos, así
// que se abren igual desde una nota exportada; por eso no se ofrece donde el título no puede
// salir en una URL (un cuaderno cifrado) ni donde no hay URL (la edición local).

// indiceHTML es la lista de los títulos de `fuente`; `url` es el enlace a la nota. Un salto de
// nivel sangra una sola vez. Sin títulos, nada.
func indiceHTML(fuente, url string) string {
	var b strings.Builder
	var abiertos []int // el nivel de cada lista abierta
	for _, t := range titulosDe(fuente) {
		n := len(abiertos)
		for len(abiertos) > 0 && abiertos[len(abiertos)-1] >= t.nivel {
			abiertos = abiertos[:len(abiertos)-1]
		}
		// Las que se han cerrado, menos la suya, que sigue con otro elemento.
		for k := n - len(abiertos) - 1; k > 0; k-- {
			b.WriteString("</li></ul>")
		}
		if n > len(abiertos) {
			b.WriteString("</li>")
		} else {
			b.WriteString("<ul>")
		}
		abiertos = append(abiertos, t.nivel)
		b.WriteString(`<li><a href="` + htmltext.Escape(url+"&h="+t.slug) + `">` + htmltext.Escape(t.texto) + `</a>`)
	}
	for range abiertos {
		b.WriteString("</li></ul>")
	}
	return b.String()
}

// indiceEn son los bloques [a, z) del índice que la nota ya tiene: la primera lista en la que
// todo son enlaces a títulos de la propia nota.
func indiceEn(d *Documento, esPropio func(href string) bool) (a, z int, ok bool) {
	for a < len(d.Bloques) {
		if !esLista(d.Bloques[a].Tipo) {
			a++
			continue
		}
		z = a
		todos := true
		for ; z < len(d.Bloques) && esLista(d.Bloques[z].Tipo) && d.Bloques[z].Celda == d.Bloques[a].Celda && d.Bloques[z].Caja == d.Bloques[a].Caja; z++ {
			todos = todos && len(d.Bloques[z].Tramos) > 0 && !slices.ContainsFunc(d.Bloques[z].Tramos, func(t Tramo) bool { return !esPropio(t.Enlace) })
		}
		if todos {
			return a, z, true
		}
		a = z
	}
	return 0, 0, false
}

// ponerIndice inserta el índice donde está el cursor, o pone al día el que ya hay, en un paso
// de deshacer.
func (e *EditorNota) ponerIndice() {
	if e.URLPropia == nil {
		return
	}
	url := e.URLPropia("")
	nuevo := Leer(indiceHTML(e.HTML(), url))
	if len(nuevo.Bloques) == 0 {
		llamar1(e.AlAvisar, e.tr.T("editor.tocNone", nil))
		return
	}
	a, z, ya := indiceEn(e.doc, func(href string) bool { return strings.HasPrefix(href, url+"&h=") })
	e.hacer(func() {
		if ya {
			// En su sitio: con su celda y su caja, que son las de la lista de antes.
			for i := range nuevo.Bloques {
				nuevo.Bloques[i].Celda, nuevo.Bloques[i].Caja = e.doc.Bloques[a].Celda, e.doc.Bloques[a].Caja
			}
			e.doc.Bloques = slices.Replace(slices.Clone(e.doc.Bloques), a, z, nuevo.Bloques...)
			e.cur = Pos{a, 0}
		} else {
			if e.haySeleccion() {
				x, y := e.seleccion()
				e.cur = e.doc.Borrar(x, y)
			}
			// Dentro de una caja, en ella: la de la línea donde cae.
			for i := range nuevo.Bloques {
				nuevo.Bloques[i].Caja = e.doc.Bloques[e.cur.B].Caja
			}
			e.cur = e.doc.InsertarDocumento(e.cur, nuevo)
		}
		e.cur = e.acotar(e.cur)
		e.ancla = e.cur
	})
}

// avisoSuelto es un aviso informativo del editor, que no sabe de avisos.
func (p *Pantalla) avisoSuelto(texto string) {
	p.avisos.Notificar(ui.NuevoAviso(ui.AvisoInfo, texto, ""))
}
