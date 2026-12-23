// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

// TestLasAccionesDeLaCabeceraBajanSiNoCaben: el título de `SettingsShell` pide una
// BASE (`grow basis-64`; `basis-48` en `SettingsSection`) y, si con ella no caben las
// acciones, la fila salta y las acciones bajan a su renglón (`flex-wrap`). Aquí la
// columna era `flex-1` con base 0, como la web antes: en el teléfono «Unidades de
// equipo» salía en dos renglones y su descripción en siete junto a «Nueva unidad»
// (auditoría del 2026-12-20, drive equipos-360). Con sitio, nada cambia.
// VISTO EN ROJO (2026-12-20) con la columna a base 0.
func TestLasAccionesDeLaCabeceraBajanSiNoCaben(t *testing.T) {
	boton := NuevoBoton("Nueva unidad", func() {}).Con(Primario, TallaMD)
	m := NuevoMarcoAjustes("Unidades de equipo",
		"En «Mi unidad» los archivos son tuyos y se van contigo. Aquí son de la organización.")
	m.Acciones = []fyne.CanvasObject{boton}
	test.WidgetRenderer(m)

	m.Resize(fyne.NewSize(360, m.AltoPara(360)))
	x, ancho := CajaAjustes(360)
	cab := m.cabecera()
	if w := cab.titulo.Size().Width; w != ancho {
		t.Errorf("a 360 el título mide %v; con el botón abajo quiero todo el ancho, %v", w, ancho)
	}
	finTexto := cab.desc.Position().Y + cab.desc.Size().Height
	if p := boton.Position(); p.X != x || p.Y < finTexto+HuecoCabeceraAjustes {
		t.Errorf("a 360 el botón está en %v; quiero %v, %v por debajo del texto (acaba en %v)",
			p, x, HuecoCabeceraAjustes, finTexto)
	}
	if alto := m.AltoPara(360); alto < finTexto+HuecoCabeceraAjustes+boton.MinSize().Height {
		t.Errorf("a 360 el marco mide %v: no cuenta el renglón del botón", alto)
	}

	m.Resize(fyne.NewSize(1280, m.AltoPara(1280)))
	if p := boton.Position(); p.Y != cab.titulo.Position().Y && p.Y > cab.titulo.Position().Y+HuecoCabeceraAjustes {
		t.Errorf("a 1280 el botón bajó (%v): con sitio va a la derecha del título", p)
	}
}
