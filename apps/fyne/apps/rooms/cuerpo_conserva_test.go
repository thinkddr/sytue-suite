// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rooms

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// TestElCuerpoConservaSusObjetos: un mensaje nuevo recoloca el canal entero, y el cuerpo
// que no ha cambiado no se rehace; el que sí, sí.
//
// VISTO EN ROJO sin la salida anticipada de cuerpoRenderer.Layout, y con ella pero sin la
// tinta en su clave.
func TestElCuerpoConservaSusObjetos(t *testing.T) {
	c := NuevoCuerpoRico("hola **mundo**\n```go\nx := 1\n```", nil)
	c.T = traductorDe(t, i18n.Locale("es"))
	c.Resize(fyne.NewSize(300, 200))
	r := test.WidgetRenderer(c)
	antes := slices.Clone(r.Objects())
	if len(antes) == 0 {
		t.Fatal("el cuerpo no pinta nada")
	}
	rehecho := func() bool {
		ahora := slices.Clone(r.Objects())
		defer func() { antes = ahora }()
		return !slices.Equal(antes, ahora)
	}
	c.Refresh()
	if rehecho() {
		t.Error("sin cambios, el cuerpo se rehace")
	}
	for nombre, cambiar := range map[string]func(){
		"el texto":  func() { c.Cuerpo += " y más" },
		"la tinta":  func() { c.Tinta = "text-muted" },
		"el idioma": func() { c.T = traductorDe(t, i18n.Locale("en")) },
	} {
		cambiar()
		c.Refresh()
		if !rehecho() {
			t.Errorf("cambia %s y el cuerpo sigue como estaba", nombre)
		}
	}
	c.Resize(fyne.NewSize(200, 200))
	if !rehecho() {
		t.Error("cambia el ancho y el cuerpo sigue como estaba")
	}
}
