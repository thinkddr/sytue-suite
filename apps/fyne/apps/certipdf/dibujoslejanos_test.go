// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image"
	"testing"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// pesanDibujos son los megas de lo dibujado de las páginas.
func pesanDibujos(p *Pantalla) (megas int) {
	for _, m := range []map[int]image.Image{p.imagenes, p.viejas, p.chicas} {
		for _, img := range m {
			t := img.Bounds().Size()
			megas += 4 * t.X * t.Y
		}
	}
	return megas >> 20
}

// Leer un documento largo no guarda todas sus páginas: las que no caben se quedan en pequeño, y al
// volver a ellas se dibujan otra vez.
//
// VISTO EN ROJO sin encoger ninguna (300 MB) y sin volver a pedir la que se encogió.
func TestLeerUnDocumentoLargoNoLlenaLaMemoria(t *testing.T) {
	const total = 40
	p, _, w := abrirDeVerdad(t, paginasDeTexto(total, "Dice algo."))
	fyne.DoAndWait(func() { w.Resize(fyne.NewSize(1280, 1600)); p.PonerZoom(2) })
	for n := 1; n <= total; n++ {
		fyne.DoAndWait(func() { p.IrA(n) })
		hasta(t, func() bool { return p.imagenes[n] != nil })
	}
	hasta(t, func() bool { return len(p.pidiendo) == 0 && !p.encogiendo })
	fyne.DoAndWait(func() {
		if megas := pesanDibujos(p); megas > memoriaDibujos>>20+10 {
			t.Errorf("tras leerlo, sus páginas ocupan %d MB", megas)
		}
		h, mini := p.hojas[0], p.panel.Imagen(1)
		if mini == nil || mini.Bounds().Dy() != ladoChico || h.imagen != mini || h.estado != HojaDibujada {
			t.Error("de la primera no queda la pequeña, en su hoja y en el panel")
		}
		if p.imagenes[total] == nil || p.imagenes[total-paginasLote] == nil {
			t.Error("se ha soltado una de las que se están leyendo")
		}
		p.IrA(1)
	})
	hasta(t, func() bool { return p.imagenes[1] != nil && p.hojas[0].imagen == p.imagenes[1] && p.chicas[1] == nil })
}

// En un teléfono, ampliar una página no trae otras seis igual de grandes.
//
// VISTO EN ROJO con el alcance de siempre: siete páginas de 60 MB.
func TestAmpliarEnUnTelefonoNoTraeLasDeAlrededor(t *testing.T) {
	defer ui.TactilDePrueba(true)()
	p, _, w := abrirDeVerdad(t, paginasDeTexto(12, "Dice algo."))
	fyne.DoAndWait(func() { w.Resize(fyne.NewSize(390, 844)); p.IrA(6) })
	hasta(t, func() bool { return p.imagenes[6] != nil && len(p.pidiendo) == 0 })
	fyne.DoAndWait(func() { p.PonerZoom(6) })
	hasta(t, func() bool { return p.imagenes[6] != nil && len(p.pidiendo) == 0 && !p.encogiendo })
	fyne.DoAndWait(func() {
		if n := len(p.imagenes); n > 3 {
			t.Errorf("con una página de %v se han dibujado %d", p.imagenes[6].Bounds().Size(), n)
		}
		if p.imagenes[5] == nil || p.imagenes[7] == nil {
			t.Error("falta una de las de al lado, que se ven a la vez")
		}
	})
}
