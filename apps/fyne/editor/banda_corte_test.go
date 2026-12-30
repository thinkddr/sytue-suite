// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package editor

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestLaBandaConMasAcabaEnUnControlEntero: con «Más», la banda acaba tras el último
// control que cabe entero y ninguno se queda a medias pegado a «Más». La galería de
// estilos de Docus dejaba un retal de su cuarta ficha (auditoría del 2026-11-24).
func TestLaBandaConMasAcabaEnUnControlEntero(t *testing.T) {
	defer ui.TactilDePrueba(false)()
	casos := []struct{ ancho, corrida float32 }{{1280, 0}, {1100, 0}, {900, 0}, {900, 45}, {900, 130}, {1100, 70}}
	for _, caso := range casos {
		ancho := caso.ancho
		c, _ := cintaAncha(t, ancho)
		if !c.mas.Visible() {
			t.Fatalf("a %v no sale «Más»", ancho)
		}
		// Al correrla se corta por otro sitio: con el corte de antes, el control que entraba
		// se quedaba a medias y no salía el que ya cabía.
		c.banda.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.NewDelta(-caso.corrida, 0)})
		if caso.corrida > 0 && c.banda.X() == 0 {
			t.Fatalf("a %v la banda no se corre", ancho)
		}
		fin := c.banda.Size().Width
		if quiere := c.corteEntero(c.anchoBanda); fin != quiere {
			t.Errorf("a %v y corrida %v la banda acaba en %v; el último control que cabe, en %v", ancho, caso.corrida, fin, quiere)
		}
		if fin > ancho-c.anchoZonaMas()+0.5 {
			t.Errorf("a %v la banda llega a %v y «Más» empieza en %v", ancho, fin, ancho-c.anchoZonaMas())
		}
		var ir func(o fyne.CanvasObject, x float32)
		ir = func(o fyne.CanvasObject, x float32) {
			x += o.Position().X
			switch h := o.(type) {
			case *fyne.Container:
				for _, n := range h.Objects {
					ir(n, x)
				}
				return
			case *Grupo:
				for _, n := range h.Controles {
					ir(n, x)
				}
				return
			}
			if _, ok := o.(fyne.Tappable); ok && x < fin && x+o.Size().Width > fin+0.5 {
				t.Errorf("a %v un control va de %v a %v y la banda acaba en %v: se ve a medias", ancho, x, x+o.Size().Width, fin)
			}
		}
		for _, o := range objetosDeBanda(c.banda.Contenido) {
			ir(o, c.banda.Contenido.Position().X)
		}
	}
}

// TestLaBandaEnsenaLasFichasDeUnaGaleriaQueCaben: la galería de estilos de Docus es un desplazable
// de 322 dentro de la banda; contada entera no cabía a 1440 y dejaba el sitio en blanco, cuando en
// la web se ven las tres primeras fichas.
func TestLaBandaEnsenaLasFichasDeUnaGaleriaQueCaben(t *testing.T) {
	test.NewTempApp(t)
	defer ui.TactilDePrueba(false)()
	ficha := func() fyne.CanvasObject {
		b := NuevoBotonCinta(iconos.EdNegrita, "ficha", nil)
		b.LadoMin = 72
		return b
	}
	c := &Cinta{banda: ui.NuevoDesplazaLado(nil, 0, nil)}
	tira := container.New(ui.FilaAuto{Hueco: 4, Derecha: -1, AlturaFila: 72}, ficha(), ficha(), ficha(), ficha())
	galeria := container.NewHScroll(tira)
	galeria.Resize(fyne.NewSize(322, 72))
	tira.Resize(tira.MinSize())
	c.banda.Contenido = container.NewWithoutLayout(galeria)
	for hasta, quiero := range map[float32]float32{70: 0, 100: 72, 160: 148, 290: 224, 310: 300, 400: 322} {
		if corte := c.corteEntero(hasta); corte != quiero {
			t.Errorf("con %g de sitio acaba en %g y se esperaba %g", hasta, corte, quiero)
		}
	}
}
