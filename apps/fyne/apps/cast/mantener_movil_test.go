// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

func primeraTarjetaCast(o fyne.CanvasObject) *Tarjeta {
	if tj, ok := o.(*Tarjeta); ok && tj.Visible() && tj.Propia {
		return tj
	}
	var hijos []fyne.CanvasObject
	switch x := o.(type) {
	case *fyne.Container:
		hijos = x.Objects
	case fyne.Widget:
		hijos = test.WidgetRenderer(x).Objects()
	}
	for _, h := range hijos {
		if tj := primeraTarjetaCast(h); tj != nil {
			return tj
		}
	}
	return nil
}

// TestMantenerEnMovilSeleccionaVideoEnMisVideos: mantener pulsado un vídeo propio en
// «Inicio» entra en selección múltiple con ese vídeo marcado sin abrir el reproductor.
func TestMantenerEnMovilSeleccionaVideoEnMisVideos(t *testing.T) {
	t.Cleanup(ui.MovilDePrueba(true))
	t.Cleanup(ui.TactilDePrueba(true))

	v1 := videoDePrueba("v1", "Demo producto", "Ana", 1, 90*time.Second, 12)
	v2 := videoDePrueba("v2", "Resumen trimestral", "Ana", 2, 45*time.Second, 8)
	s := &servicioFalso{mios: []api.CastVideo{v1, v2}}
	a, w := appDePrueba(t, s, true)
	w.Resize(fyne.NewSize(390, 744))
	a.Arrancar()
	_ = w.Canvas().Capture()

	tj := primeraTarjetaCast(a.scroll.Content)
	if tj == nil {
		t.Fatal("no se encontró ninguna tarjeta de «Mis vídeos»")
	}
	pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(tj)
	centro := fyne.NewPos(pos.X+tj.Size().Width/2, pos.Y+tj.Size().Height/2)

	if !ui.MantenerDePrueba(w.Canvas(), centro, 600*time.Millisecond, fyne.NewDelta(4, -2)) {
		t.Fatal("mantener pulsado el vídeo en Cast móvil no inició la selección múltiple")
	}
	if a.ruta != RutaInicio {
		t.Fatalf("mantener pulsado cambió de ruta a %v en lugar de seleccionar", a.ruta)
	}
	if a.ini.elegidos == nil || !a.ini.elegidos[tj.Video.ID] || len(a.ini.elegidos) != 1 {
		t.Fatalf("elegidos=%v; quiero solo %s", a.ini.elegidos, tj.Video.ID)
	}
}

// El primer toque debe llegar a la misma tarjeta que se mostró al abrir.
// Inspeccionamos el primer árbol antes de que Capture procese repintados.
func TestPrimeraRejillaDeCastUsaElAnchoReal(t *testing.T) {
	a, w := appDePrueba(t, &servicioFalso{}, true)
	w.Resize(fyne.NewSize(390, 744))
	a.ruta = RutaInicio
	a.ini.pedidos = true
	a.ini.d.Mios = []api.CastVideo{videoDePrueba("v1", "Demo", "Ana", 1, time.Minute, 1)}
	a.pintar()
	tj := primeraTarjetaCast(a.scroll.Content)
	if tj == nil {
		t.Fatal("falta la tarjeta en la primera rejilla")
	}
	if ancho := ui.AreaUtil(w.Canvas()).Width; tj.v.Ventana != ancho {
		t.Fatalf("el vídeo se dibujó para %.0f px en una ventana de %.0f px", tj.v.Ventana, ancho)
	}
}
