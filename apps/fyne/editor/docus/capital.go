// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/office/model"
)

// La letra capital (rico/capital.go): su orden y su formulario, que es `CapitalCuerpo` de la web.

func (f *Folio) ponerCapital(valor string) {
	b := f.bloques[f.cur.b]
	f.antesDeCambiar(false)
	l, corre, hecho := f.doc.PonerCapital(&b, valor)
	if !hecho {
		f.hist.atras = f.hist.atras[:len(f.hist.atras)-1]
		return
	}
	en := max(f.cur.p+corre, 0)
	if b.EnCapital() {
		en = 0
	}
	f.irA(l, en)
	f.reestructurado()
}

func cuerpoCapital(c *editor.Contexto, f *Folio, cerrar func()) fyne.CanvasObject {
	ahora, cabe := f.doc.Capital(&f.bloques[f.cur.b])
	renglones := strconv.Itoa(max(ahora.Renglones, 0))
	if ahora == (model.Capital{}) {
		ahora.Modo, renglones = "none", "3"
	}
	vale := func() bool {
		n, ok := enteroDe(renglones, model.RenglonesMinCapital)
		return ok && n <= model.RenglonesMaxCapital
	}
	modos := make([]*editor.BotonPequeno, 0, 3)
	var campo *ui.Entrada
	campo = campoCuerpo("", renglones, func(s string) {
		renglones = s
		campo.Invalida = !vale()
		campo.Refresh()
		for _, m := range modos[1:] {
			m.Inerte = !cabe || !vale()
			m.Refresh()
		}
	}, nil)
	apagar(campo, !cabe)
	caja := container.New(ui.Columna{Hueco: tema.Espacio(1)})
	for _, m := range [][2]string{{"none", "dropCap.none"}, {model.CapitalEnTexto, "dropCap.text"}, {model.CapitalEnMargen, "dropCap.margin"}} {
		b := fichaElegible(c.Traducir(m[1]), m[0] == ahora.Modo, func() {
			valor := m[0]
			if valor != "none" {
				valor += " " + renglones
			}
			cerrar()
			c.Mandar(editor.LetraCapital, valor)
		})
		b.Inerte = !cabe
		modos = append(modos, b)
		caja.Add(b)
	}
	o, _ := formulario(rotulado(c.Traducir("dropCap.lines"), campo), caja)
	return o
}
