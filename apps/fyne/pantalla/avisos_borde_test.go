// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pantalla

import (
	"math"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/fyne/ui/recorrido"
)

// TestLosAvisosLleganAlBordeDeLaFranja: en la sección «avisos» las tarjetas iban a 360
// fijos dentro de cada celda de la rejilla, y la segunda columna acababa 12 px antes que
// la franja de solo lectura de debajo (auditoría del 2026-12-22). La rejilla y la franja
// comparten los dos bordes.
func TestLosAvisosLleganAlBordeDeLaFranja(t *testing.T) {
	t.Cleanup(IdiomaDelMuestrario())
	contenido, _, _ := Muestrario("avisos", tema.Claro)
	w := test.NewWindow(contenido)
	defer w.Close()
	w.SetPadded(false)
	w.Resize(fyne.NewSize(AnchoMuestrario, AltoMuestrario))
	w.Canvas().Capture()
	d := fyne.CurrentApp().Driver()
	bordes := func(o fyne.CanvasObject) (izq, der float32) {
		p := d.AbsolutePositionForObject(o)
		return p.X, p.X + o.Size().Width
	}
	var franja fyne.CanvasObject
	for _, o := range recorrido.Buscar(contenido, func(o fyne.CanvasObject) bool { _, es := o.(*ui.FranjaSoloLectura); return es }) {
		franja = o
	}
	avisos := recorrido.Buscar(contenido, func(o fyne.CanvasObject) bool { _, es := o.(*ui.Aviso); return es })
	if franja == nil || len(avisos) < 4 {
		t.Fatalf("la sección no tiene la franja (%v) o le faltan avisos (%d)", franja != nil, len(avisos))
	}
	fi, fd := bordes(franja)
	izq, der := float32(math.MaxFloat32), float32(0)
	for _, a := range avisos[:4] {
		i, d := bordes(a)
		izq, der = min(izq, i), max(der, d)
	}
	if math.Abs(float64(izq-fi)) > 0.5 || math.Abs(float64(der-fd)) > 0.5 {
		t.Fatalf("los avisos van de %.1f a %.1f y la franja de %.1f a %.1f", izq, der, fi, fd)
	}
}
