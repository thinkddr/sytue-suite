// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"cmp"
	"encoding/json"
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/nucleo/office"
)

// La portada (rico/portada.go): su orden y su galería, que es `PortadaCuerpo` de la web.

func (f *Folio) ponerPortada(valor string) {
	f.antesDeCambiar(false)
	l, hecho := f.doc.PonerPortada(valor)
	if !hecho {
		f.hist.atras = f.hist.atras[:len(f.hist.atras)-1]
		return
	}
	f.irA(l, 0)
	f.reestructurado()
}

func cuerpoPortada(c *editor.Contexto, f *Folio, cerrar func()) fyne.CanvasObject {
	fichas := make([]*editor.FichaPortada, 0, len(office.Portadas()))
	for _, p := range office.Portadas() {
		fichas = append(fichas, editor.NuevaFichaPortada(p.Dibujo, c.Traducir(p.LabelKey), func() {
			valor, err := json.Marshal(map[string]string{
				"id": p.ID, "titulo": c.Titulo, "subtitulo": c.Traducir("cover.subtitle"),
				"autor":        cmp.Or(f.Autor.Nombre, c.Traducir("bib.field.author")),
				"fecha":        FormatosFechaHora(c.Loc, time.Now())[1],
				"organizacion": c.Traducir("cover.organization"),
			})
			cerrar()
			if err == nil {
				c.Mandar(editor.PonerPortada, string(valor))
			}
		}))
	}
	filas := []fyne.CanvasObject{rejilla(3, fichas...)}
	if f.doc.TienePortada() {
		filas = append(filas, fichaElegible(c.Traducir("cover.remove"), false, func() {
			cerrar()
			c.Mandar(editor.PonerPortada, "")
		}))
	}
	o, _ := formulario(filas...)
	return o
}
