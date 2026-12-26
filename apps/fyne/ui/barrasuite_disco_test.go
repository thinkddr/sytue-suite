// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TestLosDiscosDeLaCabeceraLimpiaLlevanElEstado: en la cabecera móvil limpia el selector
// de apps y la cuenta son discos de 40 como los de la web (`claseBotonCircular`):
// `surface-raised` en reposo, `bg-subtle` bajo el puntero y `selected` apretados. El
// estado va en el DISCO y no en un velo del botón: el de la marca se pinta ENCIMA del
// icono de la app, y con `chrome-hover` (#eceeef, opaco en claro) lo tapaba entero.
//
// Visto en ROJO con el velo de antes: el de la marca salía `chrome-hover` y el disco
// seguía en reposo.
func TestLosDiscosDeLaCabeceraLimpiaLlevanElEstado(t *testing.T) {
	b, parar := BarraSuiteDePrueba(traductorPrueba(t), iconos.Mail)
	t.Cleanup(parar)
	b.AlPulsarMarcaEnBarra("Secciones", func() {})
	montarConjunto(t, b, canvas.NewRectangle(color.NRGBA{}), 390)

	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := test.WidgetRenderer(b).(*barraSuiteRenderer)
	bm := b.botonMarca
	if !b.marca.circular || bm == nil || bm.disco != r.aroMarca || b.cuenta.boton.disco != r.aroCuenta {
		t.Fatal("a 390 la marca y la cuenta tienen que ir en sus discos de la cabecera limpia")
	}
	if got, want := r.aroMarca.FillColor, tema.Color("surface-raised", v); got != want {
		t.Fatalf("en reposo el disco de la marca es %v; quiero surface-raised %v", got, want)
	}

	bm.MouseIn(&desktop.MouseEvent{})
	velo := test.WidgetRenderer(bm).(*botonMarcaRenderer).velo
	if got := velo.relleno; got != (color.NRGBA{}) {
		t.Fatalf("bajo el puntero el botón de la marca pinta un velo %v ENCIMA del icono; quiero transparente", got)
	}
	if got, want := r.aroMarca.FillColor, tema.Color("bg-subtle", v); got != want {
		t.Fatalf("bajo el puntero el disco de la marca es %v; quiero bg-subtle %v", got, want)
	}
	bm.MouseOut()
	if got, want := r.aroMarca.FillColor, tema.Color("surface-raised", v); got != want {
		t.Fatalf("al salir el puntero el disco de la marca es %v; quiero volver a surface-raised %v", got, want)
	}

	cuenta := b.cuenta.boton
	cuenta.MouseIn(&desktop.MouseEvent{})
	if got, want := r.aroCuenta.FillColor, tema.Color("bg-subtle", v); got != want {
		t.Fatalf("bajo el puntero el disco de la cuenta es %v; quiero bg-subtle %v", got, want)
	}
	cr := test.WidgetRenderer(cuenta).(*botonAvatarRenderer)
	if got := cr.caja.relleno; got != (color.NRGBA{}) {
		t.Fatalf("en circular la cuenta pinta además un velo %v más pequeño que su disco", got)
	}
	cuenta.MouseOut()
}
