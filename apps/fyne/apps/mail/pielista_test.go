// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// PEDIDO (2026-12-05, «Aplica 20 mejoras visuales y de funcionalidades en notepads,
// calendar, drive y en mail»): el pie de la lista con más páginas llega a Fyne. La web
// acaba la lista con «Cargando más…» y su rueda mientras llega la página siguiente, o
// con «Cargar más» para pedirla a mano (`sentinelRef` de MessageList.tsx); la bandeja
// de Fyne la pedía al acercarse al final, pero en silencio: la lista se acababa sin
// decir que había más, y con una red lenta parecía que la carpeta terminaba ahí.
//
// Vigila: con más páginas, debajo de la última fila va «Cargar más» y pulsarlo pide la
// página; con la página en camino, la rueda y «Cargando más…»; sin más páginas, nada.

// pieALaVista es el pie que la lista enseña, con la Y en la que empieza, y dónde acaba
// la última fila de conversación a la vista. Nil si no hay pie.
func pieALaVista(o fyne.CanvasObject) (pie *pieLista, y, finFilas float32) {
	var mirar func(fyne.CanvasObject, fyne.Position)
	mirar = func(x fyne.CanvasObject, off fyne.Position) {
		if !x.Visible() {
			return
		}
		pos := off.Add(x.Position())
		switch e := x.(type) {
		case *pieLista:
			pie, y = e, pos.Y
			return
		case *FilaConversacion:
			finFilas = max(finFilas, pos.Y+e.Size().Height)
			return
		}
		for _, h := range hijos(x) {
			mirar(h, pos)
		}
	}
	mirar(o, fyne.Position{})
	return pie, y, finFilas
}

func TestElPieDeLaListaDiceQueHayMas(t *testing.T) {
	tr := traductor(t)
	b := NuevaBandeja(tr, "es")
	b.Ahora = reloj()
	b.Estado = Listo
	b.Conversaciones = ejemplo()
	b.HayMas = true
	pedidas := 0
	b.AlFinal = func() { pedidas++ }
	w := test.NewWindow(b)
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(ui.AnchoPanelBase, 744))
	w.Canvas().Capture()

	pie, y, fin := pieALaVista(b)
	if pie == nil {
		t.Fatal("con más páginas la lista se acaba sin decirlo")
	}
	if y < fin-0.5 {
		t.Errorf("el pie empieza en %v, encima del final de la última fila (%v)", y, fin)
	}
	if !pie.boton.Visible() || pie.boton.Texto != tr.T("common.loadMore", nil) || pie.rueda.Visible() {
		t.Fatalf("sin nada en camino el pie no ofrece «%s»", tr.T("common.loadMore", nil))
	}
	antes := pedidas
	test.Tap(pie.boton)
	if pedidas != antes+1 {
		t.Errorf("«Cargar más» ha pedido %d páginas", pedidas-antes)
	}

	b.CargandoMas = true
	b.Refresh()
	w.Canvas().Capture()
	if pie, _, _ = pieALaVista(b); pie == nil || !pie.rueda.Visible() || pie.boton.Visible() ||
		pie.texto.Texto != tr.T("list.loadingMoreShort", nil) || pie.rueda.Rotulo != tr.T("list.loadingMore", nil) {
		t.Fatal("con la página en camino el pie no dice «Cargando más…» con su rueda")
	}

	b.HayMas, b.CargandoMas = false, false
	b.Refresh()
	w.Canvas().Capture()
	if pie, _, _ = pieALaVista(b); pie != nil {
		t.Error("sin más páginas la lista sigue con el pie")
	}
}

// La captura: Recibidos con la página siguiente en camino.
func TestLaCapturaDelPieDeLaLista(t *testing.T) {
	s := servicioConTodas()
	b, w, _ := buzonConVentana(t, s, fyne.NewSize(1280, 800))
	b.P.Bandeja.HayMas, b.P.Bandeja.CargandoMas = true, true
	b.P.Bandeja.Refresh()
	if pie, _, _ := pieALaVista(b.P.Bandeja); pie == nil {
		t.Fatal("no hay pie que capturar")
	}
	guardarCaptura(t, w.Canvas().Capture(), "mail-escritorio-cargando-mas")
}
