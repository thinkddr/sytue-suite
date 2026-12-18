// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package bases

import (
	"net/http/httptest"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// TestElInterroganteDeLaListaAbreLaHojaDeLaSuite: en «Mis bases», sin ninguna abierta,
// «?» abre la hoja de la suite, como en la web (`BasesApp` no atiende «?» y lo hace el
// shell). Se monta como en cmd/bases: la barra primero y la pantalla, que se queda la
// ranura de runas para su propia hoja, cuando ya hay sesión.
//
// PEDIDO (roadmap, «Notepads, 5 + 5 mejoras»): «la que pone su ranura de teclas después
// de montar la barra de la suite se queda sin la hoja de «?» (arreglado solo en
// Notepads)». De las demás, Bases es la única que no atiende «?» en todas sus pantallas.
// VISTO EN ROJO (2026-12-06): con `c.SetOnTypedRune` en vez de `ui.RanuraDeRunas`, «?» en la
// lista no abre nada: «la hoja de la suite no se abre en la lista de bases».
func TestElInterroganteDeLaListaAbreLaHojaDeLaSuite(t *testing.T) {
	d := &doble{rutas: map[string]string{"GET /bases": "[" + baseClientes + "]"}}
	srv := httptest.NewServer(d)
	t.Cleanup(srv.Close)
	tr, err := Traductor("es")
	if err != nil {
		t.Fatal(err)
	}
	barra, parar := ui.BarraSuiteDePrueba(tr, iconos.Bases)
	t.Cleanup(parar)
	w := test.NewWindow(nil)
	t.Cleanup(w.Close)
	w.SetPadded(false)
	p := NuevaPantalla(tr, api.NewBases(srv.URL, nil, nil), w)
	p.fondo = func(f func()) { f() }
	w.SetContent(barra.Montar(p.Objeto()))
	w.Resize(fyne.NewSize(1280, 800))
	w.Canvas().Capture()
	p.Arrancar()
	if !strings.Contains(textos(w), "Clientes") {
		t.Fatalf("no se ve la lista de bases:\n%s", textos(w))
	}

	teclearRuna(w.Canvas(), '?')
	// La hoja de la suite cierra con su grupo («Buscar en toda la suite», ⌘K); la de
	// Bases, con lo de la rejilla, que en la lista no hace nada.
	buscar, celda := tr.T("shell.shortcuts.search", nil), tr.T("shortcuts.copy", nil)
	var hoja strings.Builder
	enCapas(w, func(o fyne.CanvasObject) {
		if x, ok := o.(*ui.Parrafo); ok {
			hoja.WriteString(x.Texto + "\n")
		}
	})
	if !strings.Contains(hoja.String(), buscar) || strings.Contains(hoja.String(), celda) {
		t.Fatalf("la hoja de la suite no se abre en la lista de bases; en las capas:\n%s", hoja.String())
	}

	// Otra «?» con la hoja delante es de la hoja: no se apila otra encima.
	n := len(w.Canvas().Overlays().List())
	teclearRuna(w.Canvas(), '?')
	if m := len(w.Canvas().Overlays().List()); m != n {
		t.Fatalf("«?» con la hoja abierta apila otra: %d capas, eran %d", m, n)
	}
}

// teclearRuna entrega la tecla a la ranura de runas del lienzo, que es por donde llega
// una tecla sin nada enfocado.
func teclearRuna(c fyne.Canvas, r rune) {
	fyne.DoAndWait(func() {
		if f := c.OnTypedRune(); f != nil {
			f(r)
		}
	})
}
