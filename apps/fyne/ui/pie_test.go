// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// En el teléfono, lo que llega abajo pinta también la barra de inicio, y ningún mando
// baja con ello: la hoja del armazón, el cajón con su velo y el fondo de una pantalla.
func TestElFondoLlegaAlBordeDeLaPantalla(t *testing.T) {
	enMarco(t)
	t.Cleanup(TactilDePrueba(true))
	t.Cleanup(PieDePrueba(34))
	fondo := NuevoFondoAlPie("surface")
	a := NuevoArmazon(fondo)
	menu := NuevoLateral("Menú", nil)
	a.Menu = menu
	b := NuevaBarraSuite(traductorPrueba(t), nil, iconos.Mail)
	t.Cleanup(b.Parar)
	w := test.NewTempWindow(t, b.Montar(a))
	w.SetPadded(false)
	w.Resize(fyne.NewSize(393, 852))

	bajo := func(que string, o fyne.CanvasObject, arriba, quiero float32) {
		t.Helper()
		if y := arriba + o.Position().Y + o.Size().Height; y != quiero {
			t.Errorf("%s acaba en %v y la pantalla en %v", que, y, quiero)
		}
	}
	r := test.WidgetRenderer(a).(*armazonRenderer)
	rect := test.WidgetRenderer(fondo).(*lisoRenderer).rect
	bajo("el fondo de la pantalla", rect, fondo.Position().Y, 852+34)
	bajo("la hoja", r.marco.hoja, 0, 852+34)
	bajo("la pantalla", fondo, 0, 852)

	a.AbrirCajon()
	a.Refresh()
	bajo("el velo del cajón", r.velo, 0, 852+34)
	bajo("el fondo del cajón", r.fondoCajon.liso, 0, 852+34)
	bajo("el menú", menu, 0, 852)
	bajo("el borde del cajón", r.bordeCajon, 0, 852+34)
	a.moverCajonEnVivo() // y mientras se desliza, que es otra colocación
	bajo("el borde del cajón al deslizarlo", r.bordeCajon, 0, 852+34)
	bajo("el fondo del cajón al deslizarlo", r.fondoCajon.liso, 0, 852+34)

	// En ancho la hoja de Marco se separa del borde: no hay nada que prolongar.
	a.CerrarCajon()
	w.Resize(fyne.NewSize(1024, 768))
	if rect.Size() != fondo.Size() {
		t.Errorf("en ancho el fondo mide %v y su pantalla %v", rect.Size(), fondo.Size())
	}
}

// En Carril el menú de cada app pinta lo suyo y acaba donde sus mandos: hasta el borde
// baja la base del cajón, del mismo color.
func TestLaBaseDelCajonDeCarrilLlegaAlBorde(t *testing.T) {
	tema.ElegirForma("carril")
	t.Cleanup(tema.FormaDeLosGuardianes)
	t.Cleanup(TactilDePrueba(true))
	t.Cleanup(PieDePrueba(34))
	a := NuevoArmazon(contenidoDePrueba())
	a.Menu = NuevoLateral("Menú", nil)
	w := test.NewTempWindow(t, a)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(393, 852))
	a.AbrirCajon()
	a.Refresh()
	r := test.WidgetRenderer(a).(*armazonRenderer)
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if !r.base.Visible() || r.base.FillColor != tema.Color("sidebar-bg", v) || r.base.Position().Y+r.base.Size().Height != 852+34 {
		t.Errorf("la base del cajón: visible=%v color=%v %v+%v", r.base.Visible(), r.base.FillColor, r.base.Position(), r.base.Size())
	}
}

// Una hoja también sigue hasta el borde, y sin la raya de su borde de abajo donde
// empieza el pie. Sin pie, el borde se queda.
func TestLaHojaLlegaAlBordeSinRaya(t *testing.T) {
	t.Cleanup(TactilDePrueba(true))
	w := test.NewTempWindow(t, contenidoDePrueba())
	w.SetPadded(false)
	w.Resize(fyne.NewSize(393, 852))
	for _, pie := range []float32{34, 0} {
		restaurar := PieDePrueba(pie)
		m := NuevoMenu(NuevoElementoMenu("Mail", iconos.Ninguno, nil))
		m.Mostrar(w.Content())
		f, panel := m.capa.faldon, m.capa.panel
		abajo := panel.Position().Y + panel.Size().Height
		tapa := float32(0)
		if pie > 0 {
			tapa = tema.Borde
		}
		if abajo != 852 || f.Position().Y != abajo-tapa || f.Size().Height != pie+tapa {
			t.Errorf("pie %v: la hoja acaba en %v y su pie va en %v con %v de alto", pie, abajo, f.Position().Y, f.Size().Height)
		}
		if v := m.capa.fondo; v.Position() != (fyne.Position{}) || v.Size() != fyne.NewSize(393, 852+pie) {
			t.Errorf("pie %v: el velo va de %v con %v y no cubre la pantalla", pie, v.Position(), v.Size())
		}
		m.Cerrar()
		restaurar()
	}
}

// Fuera del teléfono no hay pie, y un fondo mide lo que su pieza.
func TestSinTelefonoNoHayPie(t *testing.T) {
	t.Cleanup(TactilDePrueba(false))
	t.Cleanup(PieDePrueba(34))
	r := canvas.NewRectangle(tema.Color("surface", tema.Claro))
	test.NewTempWindow(t, r).Resize(fyne.NewSize(300, 200))
	FondoHastaElPie(r, r, fyne.NewSize(300, 200))
	if PieSeguro(r) != 0 || r.Size() != fyne.NewSize(300, 200) {
		t.Errorf("en escritorio el pie es %v y el fondo %v", PieSeguro(r), r.Size())
	}
}
