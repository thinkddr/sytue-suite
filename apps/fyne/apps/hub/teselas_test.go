// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package hub

import (
	"image"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// TestLaTeselaApagadaPintaLaMarcaEnGris es el `opacity-40 grayscale` de la tesela
// deshabilitada de la web: la marca sale en gris, no solo más clara. Encendida, la
// misma marca conserva su color. Sin el `Apagar` del renderer, la marca de la tesela
// apagada sale en color y el test lo dice.
func TestLaTeselaApagadaPintaLaMarcaEnGris(t *testing.T) {
	saturacion := func(apagada bool) int {
		t.Helper()
		ts := NuevaTeselaApp(Productos[1], "Correo", "Sytue Mail — Correo", nil)
		ts.Deshabilitada = apagada
		var img image.Image
		var marca image.Rectangle
		fyne.DoAndWait(func() {
			w := test.NewWindow(ts)
			t.Cleanup(w.Close)
			w.SetPadded(false)
			r := test.WidgetRenderer(ts).(*teselaRenderer)
			ts.Resize(fyne.NewSize(240, AltoTesela(1)))
			w.Resize(fyne.NewSize(240, AltoTesela(1)))
			img = w.Canvas().Capture()
			o := r.marca.Objeto()
			p, s := o.Position(), o.Size()
			marca = image.Rect(int(p.X), int(p.Y), int(p.X+s.Width), int(p.Y+s.Height))
		})
		peor := 0
		for y := marca.Min.Y; y < marca.Max.Y; y++ {
			for x := marca.Min.X; x < marca.Max.X; x++ {
				r, g, b, _ := img.At(x, y).RGBA()
				hi, lo := max(r, g, b)>>8, min(r, g, b)>>8
				peor = max(peor, int(hi-lo))
			}
		}
		return peor
	}
	if s := saturacion(false); s < 40 {
		t.Fatalf("la marca encendida de Mail no tiene color (saturación %d): el test no mide nada", s)
	}
	// Dos de margen: el redondeo de la captura y del suavizado de bordes.
	if s := saturacion(true); s > 2 {
		t.Errorf("la marca de la tesela apagada sale en color (saturación %d); va en gris, como `grayscale` en la web", s)
	}
}

func TestLaTeselaDeshabilitadaMantieneContrasteInsigniaConBordeYEnlace44(t *testing.T) {
	ts := NuevaTeselaApp(Productos[1], "Solo disponible para organizaciones", "SyERP", nil)
	ts.Deshabilitada, ts.Inerte = true, true
	ts.RotuloDeshabilitada = "Desactivado"
	ts.RotuloAyuda = "Más información"
	ts.NombreAyuda = "Más información sobre SyERP"
	ayudas := 0
	ts.AlAyuda = func() { ayudas++ }

	// Sin aplanado al 40 % en la tarjeta ni en los textos: solo se apaga la marca.
	if got, quiero := ts.relleno(tema.Claro), tema.Color("surface", tema.Claro); got != quiero {
		t.Errorf("relleno deshabilitada=%v; quiero surface íntegro %v", got, quiero)
	}
	if got, quiero := ts.tintaNombre(tema.Claro), tema.Color("text-muted", tema.Claro); got != quiero {
		t.Errorf("tintaNombre deshabilitada=%v; quiero text-muted íntegro %v", got, quiero)
	}
	if got, quiero := ts.borde(tema.Claro), tokens.SobreConAlfa(tokens.Crudo("border-subtle", tema.Claro), tema.Color("surface", tema.Claro)); got != quiero {
		t.Errorf("borde deshabilitada=%v; quiero border-subtle íntegro %v", got, quiero)
	}

	// En táctil el enlace «Más información» alcanza los 44 px y abre su acción al pulsarlo.
	t.Cleanup(ui.TactilDePrueba(true))
	alto := ts.AltoEn(240)
	w := test.NewTempWindow(t, ts)
	w.SetPadded(false)
	w.Resize(fyne.NewSize(240, alto))
	r := test.WidgetRenderer(ts).(*teselaRenderer)
	if r.cajaInsignia == nil || r.textoInsignia == nil || r.textoInsignia.Text != "Desactivado" {
		t.Fatal("falta la insignia con borde «Desactivado»")
	}
	if r.ayuda == nil {
		t.Fatal("falta el enlace «Más información» en la tesela deshabilitada")
	}
	if r.ayuda.Size().Height < ui.SueloTactilBarra {
		t.Fatalf("el enlace «Más información» en táctil mide %v (< %v)", r.ayuda.Size().Height, ui.SueloTactilBarra)
	}
	test.Tap(r.ayuda)
	if ayudas != 1 {
		t.Errorf("pulsar «Más información» llamó %d veces a AlAyuda", ayudas)
	}
	if got := AyudaSoloOrganizaciones("pages", i18n.Locale("es")); got != "https://www.sytue.eu/es/product/web" {
		t.Errorf("AyudaSoloOrganizaciones(pages, es) = %q", got)
	}
	if got := AyudaSoloOrganizaciones("bases", i18n.Locale("es")); got != "https://www.sytue.eu/es/product/dashboards" {
		t.Errorf("AyudaSoloOrganizaciones(bases, es) = %q", got)
	}
	if got := AyudaSoloOrganizaciones("erp", i18n.Default); got != "https://www.sytue.eu/product/erp" {
		t.Errorf("AyudaSoloOrganizaciones(erp, en) = %q", got)
	}
}
