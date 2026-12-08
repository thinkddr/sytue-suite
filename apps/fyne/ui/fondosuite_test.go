// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// InteractiveArea incluye la cabecera del driver en las ventanas secundarias.
// El negro de Presentar no debe tapar su fondo claro, pero sí llegar a ambos
// bordes y bajo el indicador de inicio después de girar.
func TestElFondoDePresentarRespetaLaCabeceraNativa(t *testing.T) {
	for _, segura := range []fyne.Position{{X: 0, Y: 80}, {X: 44, Y: 48}, {X: 0, Y: 48}} {
		total := fyne.NewSize(390, 260)
		cabecera := canvas.NewRectangle(color.White)
		cabecera.Resize(total)
		fondo := canvas.NewRectangle(color.Black)
		raiz := container.NewWithoutLayout(fondo)
		raiz.Move(segura)
		colocarFondoDeVentana(fondo, segura, total)
		for _, escala := range []float32{1, 3} {
			img := pintaA(t, escala, total.Width, total.Height, cabecera, raiz)
			for _, p := range []fyne.Position{{X: 2, Y: 2}, {X: 195, Y: segura.Y - 1}} {
				if got := px(img, int(p.X*escala), int(p.Y*escala)); got != (color.NRGBA{R: 255, G: 255, B: 255, A: 255}) {
					t.Errorf("la presentación tapa la cabecera en %v: %v", p, got)
				}
			}
			for _, p := range []fyne.Position{{X: 2, Y: segura.Y + 1}, {X: 388, Y: segura.Y + 1}, {X: 195, Y: 258}} {
				if got := px(img, int(p.X*escala), int(p.Y*escala)); got != (color.NRGBA{A: 255}) {
					t.Errorf("el fondo deja una franja después de girar en %v: %v", p, got)
				}
			}
		}
	}
}

// Un fondo plano debe cubrir también una página larga sin pedir una textura de
// página completa. El pintor GL sube cada Raster a Size×escala y no limita esa
// subida al máximo de la GPU; el pintor de software no tiene ese límite.
func TestElFondoSolidoNoGastaUnaTexturaDelAltoDeLaPagina(t *testing.T) {
	const retina, presupuesto = float32(3), float32(4096) // presupuesto del guardián, no límite atribuido a un dispositivo
	f := NuevoFondoSuite(tema.Claro)
	for _, v := range []tema.Variante{tema.Claro, tema.Oscuro, tema.Translucido, tema.Claro} {
		f.PonerVariante(v)
		for _, alto := range []float32{32, 6000, 32} {
			f.Resize(fyne.NewSize(8, alto))
			for _, o := range test.WidgetRenderer(f).Objects() {
				if !o.Visible() {
					continue
				}
				var textura fyne.Size
				switch x := o.(type) {
				case *canvas.Raster:
					textura = x.Size()
				case *canvas.Image:
					if x.Image != nil {
						b := x.Image.Bounds()
						textura = fyne.NewSize(float32(b.Dx()), float32(b.Dy()))
					}
				}
				if max(textura.Width, textura.Height)*retina > presupuesto {
					t.Errorf("fondo %v, página de %g: textura %v a ×%g excede el presupuesto de %g px", v, alto, textura, retina, presupuesto)
				}
			}
			// Se pinta el inicio, el centro y el final, con el mismo color opaco y
			// sin depender de una captura de toda la página ni de su fondo blanco.
			for _, y := range []float32{0, max(alto/2-4, 0), alto - 8} {
				f.Move(fyne.NewPos(0, -y))
				img := pintaA(t, 1, 8, 8, f)
				for _, p := range [][2]int{{0, 0}, {4, 4}, {7, 7}} {
					if got, quiero := px(img, p[0], p[1]), tema.Color("bg", v); got != quiero || got.A != 255 {
						t.Errorf("fondo %v, alto=%g, y=%g, píxel=%v: %v; quiero %v opaco", v, alto, y, p, got, quiero)
					}
				}
			}
			f.Move(fyne.Position{})
		}
	}
}

// El lienzo es el `bg` del tema, plano, en las TRES apariencias: el traslúcido pintaba un
// degradado con un foco de luz hasta el ADR 0092. Cambiar de apariencia conserva el
// rectángulo —no se recrea nada— y solo le cambia el color.
func TestElFondoSuiteConservaDimensionesYRefrescaLaApariencia(t *testing.T) {
	f := NuevoFondoSuite(tema.Claro)
	r := test.WidgetRenderer(f).(*fondoSuiteRenderer)
	solido := r.solido
	for _, v := range []tema.Variante{tema.Claro, tema.Oscuro, tema.Translucido, tema.Claro} {
		f.PonerVariante(v)
		if r.v != v || r.solido != solido || len(r.Objects()) != 1 {
			t.Fatalf("cambiar apariencia ha perdido la variante o el rectángulo: %v", r.v)
		}
		for _, tam := range []fyne.Size{fyne.NewSize(200, 100), fyne.NewSize(100, 200)} {
			f.Resize(tam)
			if solido.Size() != tam || f.MinSize() != (fyne.Size{}) {
				t.Errorf("el fondo no llena %v o exige un mínimo: %v / %v", tam, solido.Size(), f.MinSize())
			}
			img := pintaA(t, 1, tam.Width, tam.Height, f)
			quiero := tema.Color("bg", v)
			for _, p := range [][2]int{{0, 0}, {int(tam.Width) / 2, int(tam.Height) / 2}, {int(tam.Width) - 1, int(tam.Height) - 1}} {
				if got := color.NRGBAModel.Convert(img.At(p[0], p[1])); got != quiero {
					t.Errorf("fondo %v en %v: %v, quiero `bg` = %v", v, p, got, quiero)
				}
			}
		}
	}
	// También se admite editar la variante pública y después refrescar el widget.
	f.Variante = tema.Oscuro
	f.Refresh()
	if r.v != tema.Oscuro || r.solido.FillColor != color.Color(tema.Color("bg", tema.Oscuro)) {
		t.Error("Refresh no recoge la variante nueva")
	}
}

func TestElArmazonUsaElFondoSuiteYLoConservaAlRepintar(t *testing.T) {
	t.Cleanup(func() { tema.Elegir("") })
	tema.Elegir("traslucido")
	a := NuevoArmazon(iconoFalso())
	a.Resize(fyne.NewSize(800, 600))
	r := test.WidgetRenderer(a).(*armazonRenderer)
	fondo := r.fondo
	if r.Objects()[0] != fondo || fondo.Variante != tema.Translucido || fondo.Size() != a.Size() {
		t.Fatal("el lienzo translúcido no llena la raíz del armazón")
	}
	a.Refresh()
	if r.fondo != fondo {
		t.Fatal("repintar contenido ha recreado el lienzo")
	}
	tema.Elegir("oscuro")
	a.Refresh()
	if r.fondo != fondo || fondo.Variante != tema.Oscuro {
		t.Error("cambiar tema no conserva y refresca el lienzo del armazón")
	}
}

// TestElLienzoTraslucidoEsPlano: las seis muestras son las de la captura de Chromium con
// la que se comparaba el degradado (`--workspace-canvas` a 320×240, 2026-10-04): las cuatro
// esquinas, el centro y el foco de luz cálida, que caía en (281,76). Desde el ADR 0092 la
// web pinta ahí el `--sytue-bg` del traslúcido y nada más, y aquí también: #eff1f2 en
// petróleo, un gris frío sin tinte. VISTO EN ROJO con el degradado: cada punto salía de
// un tono distinto.
func TestElLienzoTraslucidoEsPlano(t *testing.T) {
	f := NuevoFondoSuite(tema.Translucido)
	f.Resize(fyne.NewSize(320, 240))
	img := pintaA(t, 1, 320, 240, f)
	quiero := color.NRGBA{R: 0xef, G: 0xf1, B: 0xf2, A: 0xff}
	if bg := tema.Color("bg", tema.Translucido); bg != quiero {
		t.Fatalf("el `bg` del traslúcido es %v y la web declara #eff1f2", bg)
	}
	for _, p := range [][2]int{{0, 0}, {319, 0}, {0, 239}, {319, 239}, {159, 119}, {281, 76}} {
		if got := color.NRGBAModel.Convert(img.At(p[0], p[1])).(color.NRGBA); got != quiero {
			t.Errorf("lienzo en (%d,%d) = %v; la web pinta %v, plano", p[0], p[1], got, quiero)
		}
	}
}
