// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// conBordes es una ventana de pruebas con lo que un teléfono se queda en cada borde.
func conBordes(t *testing.T, o fyne.CanvasObject, tam fyne.Size, izquierda, arriba, derecha, abajo float32) fyne.Window {
	t.Helper()
	w := test.NewTempWindow(t, o)
	w.SetPadded(false)
	w.Canvas().(interface {
		SetInteractiveInsets(left, top, right, bottom float32)
	}).SetInteractiveInsets(izquierda, arriba, derecha, abajo)
	w.Resize(tam)
	return w
}

// Un iPhone tumbado mide más de 768 y lo útil no: es un teléfono por los dos lados del corte.
func TestElAreaUtilNoCuentaLaFranjaDeLaCamara(t *testing.T) {
	w := conBordes(t, contenidoDePrueba(), fyne.NewSize(874, 402), 62, 0, 62, 20)
	if a := AreaUtil(w.Canvas()); a != fyne.NewSize(750, 402) {
		t.Errorf("lo útil mide %v", a)
	}
}

// La barra y el fondo siguen por debajo de la cámara, y los mandos no se meten ahí.
func TestLaBarraLlegaALosLadosDeLaPantalla(t *testing.T) {
	t.Cleanup(TactilDePrueba(true))
	b := NuevaBarraSuite(traductorPrueba(t), nil, iconos.Mail)
	t.Cleanup(b.Parar)
	w := conBordes(t, b.Montar(NuevoArmazon(NuevoFondoAlPie("surface"))), fyne.NewSize(951, 669), 0, 0, 84, 34)
	b.Refresh()
	img := w.Canvas().Capture()
	escala := float32(img.Bounds().Dx()) / 951
	en := func(x, y float32) any { return img.At(int(x*escala), int(y*escala)) }
	for _, y := range []float32{4, 300, 660} {
		if dentro, fuera := en(951-84-3, y), en(951-20, y); dentro != fuera {
			t.Errorf("a %v de alto se ve %v y bajo la cámara %v", y, dentro, fuera)
		}
	}
}

func TestLoDeUnPopoverCabeEnLaPantalla(t *testing.T) {
	b := NuevoBoton("Filtros", nil)
	w := conBordes(t, container.NewStack(b), fyne.NewSize(320, 640), 0, 0, 0, 0)
	margenes := 2 * (MargenVentana + tema.Borde + RellenoPopover)
	if a := AnchoEnPopover(b, 320); a != 320-margenes {
		t.Errorf("en un teléfono de 320 mide %v y caben %v", a, 320-margenes)
	}
	w.Resize(fyne.NewSize(900, 640))
	if a := AnchoEnPopover(b, 320); a != 320 {
		t.Errorf("en ancho mide %v", a)
	}
}

func TestElPieDelMedidorSeParteSiNoCabe(t *testing.T) {
	m := NuevoMedidor("Almacenamiento", 0.28, "28 %")
	m.Cuanto, m.Nota = "57 GB de 200 GB en uso", "12 GB de ellos en Sytue Cast"
	textos := func() (lineas []string) {
		for _, o := range test.WidgetRenderer(m).Objects() {
			if x, es := o.(interface{ MinSize() fyne.Size }); es && o.Position().X+x.MinSize().Width > m.Size().Width+0.5 && o.Visible() {
				t.Errorf("a %v de ancho algo acaba en %v", m.Size().Width, o.Position().X+x.MinSize().Width)
			}
		}
		return m.lineasPie(m.Size().Width)
	}
	for _, ancho := range []float32{180, 240, 600} {
		m.Resize(fyne.NewSize(ancho, m.AltoPara(ancho)))
		lineas := textos()
		if junto := strings.Join(lineas, " "); junto != m.Cuanto+m.notaEscrita() {
			t.Errorf("a %v dice %q", ancho, junto)
		}
		if quiero := MedidaMedidor(true) + float32(len(lineas)-1)*tema.TextoXS.Linea; m.MinSize().Height != quiero {
			t.Errorf("a %v mide %v de alto y pide %v", ancho, m.MinSize().Height, quiero)
		}
		if (ancho == 600) != (len(lineas) == 1) {
			t.Errorf("a %v va en %d líneas", ancho, len(lineas))
		}
	}
}
