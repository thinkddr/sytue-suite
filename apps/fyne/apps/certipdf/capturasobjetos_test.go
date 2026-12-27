// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"os"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// TestCapturasDeLosObjetos deja en SYTUE_CAPTURAS la herramienta en uso, con el motor de verdad.
func TestCapturasDeLosObjetos(t *testing.T) {
	dir := os.Getenv("SYTUE_CAPTURAS")
	if dir == "" {
		t.Skip("sin SYTUE_CAPTURAS")
	}
	temaDeLaSuite()
	p, w, _, listo := abrirLasFormas(t, conFormas(t))
	tam := fyne.NewSize(1280, 900)
	foto := func(nombre string) { t.Helper(); fotoDeLaPantalla(t, dir, "objeto-"+nombre, p, w, listo, tam) }
	h := func() *Hoja { return p.hojas[0] }
	p.pasarPor(h(), enHoja(p, 80, 610), true)
	foto("se-elegiria")
	p.pasarPor(h(), enHoja(p, 200, 651), true)
	foto("se-elegiria-raya")
	p.pasarPor(h(), [2]float64{}, false)
	for k, nombre := range []string{"fondo", "recuadro", "celda", "raya", "degradado", "imagen"} {
		p.elegirObjetos(&p.objetos, elegidos{pagina: 0, ids: []string{p.objetos.de[0][k].ID}})
		foto(nombre)
	}
	p.elegirObjetos(&p.objetos, elegidos{})
	desde := enHoja(p, 20, 780)
	h().Arrastrar(fyne.NewPos(float32(270*h().zoom), float32(320*h().zoom)), fyne.NewDelta(float32((270-desde[0])*h().zoom), float32((320-desde[1])*h().zoom)))
	foto("eligiendo")
	h().Soltar()
	foto("varios")
	desde = enHoja(p, 80, 610)
	h().AlGesto(h(), Gesto{Desde: desde, Hasta: alLado(desde, 40, 60)}, false)
	foto("moviendo")
	h().AlGesto(h(), Gesto{Desde: desde, Hasta: alLado(desde, 40, 60)}, true)
	foto("movido")
	x := &probador{t: t, p: p, w: w}
	x.con(p.objetos.de[0][laCelda].ID)
	test.Tap(unoDe(t, h().marco.opciones, func(d *dianaMuestra) bool { return d.muestra.Nombre == "Color de relleno" }))
	foto("color")
	w.Canvas().Overlays().Top().Hide()
	w.Canvas().Overlays().Remove(w.Canvas().Overlays().Top())
	x.con()
	w.Canvas().Focus(h().objetos.zona(laFoto))
	foto("teclado")
	p.ponerPapel(papelNoche)
	x.con(p.objetos.de[0][laCelda].ID, p.objetos.de[0][laRaya].ID)
	foto("noche")
	p.ponerPapel(papelBlanco)
	x.con()
	p.panel.Abrir(PanelEditar)
	p.PanelAbierto = true
	p.Recomponer()
	foto("panel")
	p.PanelAbierto = false
	p.IrA(2)
	esperarQue(t, listo, "leer la segunda", func() bool { return p.objetos.de[1] != nil })
	p.elegirObjetos(&p.objetos, elegidos{pagina: 1, ids: []string{p.objetos.de[1][0].ID}})
	foto("girada")
	p.IrA(1)

	defer ui.TactilDePrueba(true)()
	tam = fyne.NewSize(390, 780)
	p.Recomponer()
	foto("dedo")
	x.con(p.objetos.de[0][elRecuadro].ID)
	foto("dedo-elegido")
	hayElegirVarios(h()).Tapped(nil)
	p.pulsarObjeto(&p.objetos, h(), p.objetos.de[0][laCelda].ID, p.sumando())
	foto("dedo-varios")
}
