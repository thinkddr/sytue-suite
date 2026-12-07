// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"testing"

	"fyne.io/fyne/v2/test"
)

// TestQuitarColumnasDejaElContenidoSeguido: «Quitar columnas» deja lo de cada columna en
// su sitio, una detrás de otra, con sus paneles; las columnas vacías (un párrafo sin
// nada, como salen al insertarlas) no dejan nada, y si todas lo son queda un párrafo
// vacío. Los mismos casos que `mover-bloques.test.ts` en la web.
//
// VISTO EN ROJO (2026-12-05): sin saltar las columnas vacías, «la vacía no deja nada» y
// «todas vacías…» dejaron sus párrafos; sin sacar los bloques de la columna (`Celda`),
// «dos columnas», «la vacía…» y «el panel…» salieron con las columnas puestas.
func TestQuitarColumnasDejaElContenidoSeguido(t *testing.T) {
	const (
		dos   = `<div data-columnas="2"><div data-columna=""><p>a</p></div><div data-columna=""><p>b</p><p>c</p></div></div>`
		vacia = `<div data-columnas="3"><div data-columna=""><p>a</p></div><div data-columna=""><p><br/></p></div><div data-columna=""><p>b</p></div></div>`
		nada  = `<div data-columnas="2"><div data-columna=""><p><br/></p></div><div data-columna=""><p><br/></p></div></div>`
		panel = `<div data-columnas="2"><div data-columna=""><div data-panel="info"><p>x</p></div></div><div data-columna=""><p>y</p></div></div>`
	)
	for _, c := range []struct {
		nombre, html string
		cursor       Pos
		quiero, en   string
	}{
		{"dos columnas", `<p>antes</p>` + dos, Pos{3, 1}, `<p>antes</p><p>a</p><p>b</p><p>c</p>`, "c"},
		{"la vacía no deja nada", vacia, Pos{0, 0}, `<p>a</p><p>b</p>`, "a"},
		{"todas vacías dejan un párrafo", nada, Pos{1, 0}, `<p><br/></p>`, ""},
		{"el panel sigue siendo un panel", panel, Pos{1, 0}, `<div data-panel="info"><p>x</p></div><p>y</p>`, "y"},
	} {
		t.Run(c.nombre, func(t *testing.T) {
			d := editar(t, c.html)
			p := d.QuitarColumnas(c.cursor)
			quiero(t, d, c.quiero)
			if got := d.Bloques[p.B].Texto(); got != c.en {
				t.Errorf("el cursor queda en «%s»; tenía que quedar en «%s»", got, c.en)
			}
		})
	}
	// Fuera de unas columnas no hace nada.
	d := editar(t, `<p>a</p>`)
	if p := d.QuitarColumnas(Pos{0, 0}); p != (Pos{0, 0}) {
		t.Errorf("fuera de columnas mueve el cursor a %v", p)
	}
	quiero(t, d, `<p>a</p>`)
}

// TestElAsaDeUnasColumnasLasQuita: en un bloque de unas columnas el asa ofrece solo
// «Quitar columnas» (mover o duplicar uno lo sacaría de su columna), es un paso de
// deshacer, y en una tabla sigue sin ofrecer nada.
//
// VISTO EN ROJO (2026-12-05) con el menú de antes, que no daba nada dentro de una tabla
// y las columnas lo son: «el asa de unas columnas ofrece []».
func TestElAsaDeUnasColumnasLasQuita(t *testing.T) {
	test.NewTempApp(t)
	ed := editorNotas(t, `<div data-columnas="2"><div data-columna=""><p>a</p></div><div data-columna=""><p>b</p></div></div>`)
	ed.cur = Pos{1, 0}
	ed.ancla = ed.cur
	o := ed.opcionesDeBloque()
	if len(o) != 1 || o[0] == nil || o[0].rotulo != "Quitar columnas" {
		var rotulos []string
		for _, x := range o {
			if x != nil {
				rotulos = append(rotulos, x.rotulo)
			}
		}
		t.Fatalf("el asa de unas columnas ofrece %q", rotulos)
	}
	o[0].hacer()
	if got := ed.HTML(); got != `<p>a</p><p>b</p>` {
		t.Fatalf("quitar las columnas deja %s", got)
	}
	ed.deshacerUno()
	if got := ed.HTML(); got != `<div data-columnas="2"><div data-columna=""><p>a</p></div><div data-columna=""><p>b</p></div></div>` {
		t.Errorf("deshacer deja %s", got)
	}
	tabla := editorNotas(t, `<table><tbody><tr><td>a</td></tr></tbody></table>`)
	if o := tabla.opcionesDeBloque(); len(o) != 0 {
		t.Errorf("en una tabla el asa ofrece %d opciones", len(o))
	}
}
