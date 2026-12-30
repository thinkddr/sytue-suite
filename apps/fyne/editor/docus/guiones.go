// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"cmp"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/silabas"
)

// guionQueNoParte es el «guion de no separación» de Word.
const guionQueNoParte = '\u2011'

// cuerpoGuiones es el «Guiones» de Word: si el documento divide las palabras al final del renglón, y los dos
// guiones que se escriben a mano. Es `GuionesCuerpo` de la web.
func cuerpoGuiones(c *editor.Contexto, f *Folio, cerrar func()) fyne.CanvasObject {
	caja := container.New(ui.Columna{Hueco: tema.Espacio(1)})
	for _, m := range []struct {
		clave   string
		guiones bool
	}{{"hyphenation.none", false}, {"hyphenation.auto", true}} {
		caja.Add(fichaElegible(c.Traducir(m.clave), m.guiones == f.pagina.Guiones, func() {
			p := f.Pagina()
			// Se divide en el idioma del documento, no en el de quien lo abre.
			if p.Guiones = m.guiones; m.guiones {
				p.Idioma = cmp.Or(p.Idioma, string(c.Loc))
			}
			cerrar()
			f.GuardarPagina(p)
			if c.Refrescar != nil {
				c.Refrescar()
			}
		}))
	}
	for _, g := range []struct {
		clave string
		guion rune
	}{{"chars.shy", silabas.GuionOpcional}, {"chars.nbhyphen", guionQueNoParte}} {
		caja.Add(fichaElegible(c.Traducir(g.clave), false, func() {
			cerrar()
			c.Mandar(editor.InsertarTexto, string(g.guion))
		}))
	}
	o, _ := formulario(caja)
	return o
}
