// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"testing"

	"fyne.io/fyne/v2"
)

// Lienzos de mentira que apuntan qué se manda refrescar: en el de verdad, refrescar algo tira su textura
// y la de todo lo que lleva dentro, salvo las canvas.Image.
type (
	appQueApunta struct {
		fyne.App
		d *controlQueApunta
	}
	controlQueApunta struct {
		fyne.Driver
		visto []fyne.CanvasObject
	}
	lienzoQueApunta struct {
		fyne.Canvas
		d *controlQueApunta
	}
)

func (a appQueApunta) Driver() fyne.Driver { return a.d }

func (d *controlQueApunta) CanvasForObject(o fyne.CanvasObject) fyne.Canvas {
	c := d.Driver.CanvasForObject(o)
	if c == nil {
		return nil
	}
	return lienzoQueApunta{c, d}
}

func (l lienzoQueApunta) Refresh(o fyne.CanvasObject) { l.d.visto = append(l.d.visto, o) }

// Seleccionar texto, dibujar o rellenar no vuelve a subir la página a la tarjeta gráfica, que son 20 MB
// por fotograma; cambiar lo que se ve de ella, sí.
//
// VISTO EN ROJO con canvas.Refresh(h) en repintar y sin poner `pintada` a falso en PonerImagen ni en ponerPapel.
func TestLoDeEncimaNoVuelveASubirLaPagina(t *testing.T) {
	p, _, w := abrirDeVerdad(t, paginasDeTexto(2, "texto"))
	w.Canvas().Capture()
	h := p.hojas[0]
	if !h.pintada {
		t.Fatal("la página no se ha pintado")
	}
	antes := fyne.CurrentApp()
	t.Cleanup(func() { fyne.SetCurrentApp(antes) })
	d := &controlQueApunta{Driver: antes.Driver()}
	fyne.SetCurrentApp(appQueApunta{antes, d})
	sube := func(f func()) (si bool) {
		d.visto = nil
		f()
		for _, o := range d.visto {
			si = si || o == h || o == h.r.dibujo
		}
		if len(d.visto) == 0 {
			t.Error("no se repinta nada")
		}
		return si
	}
	for nombre, f := range map[string]func(){
		"seleccionar": func() { h.PonerSeleccion([]CajaSVG{{X: 10, Y: 10, Ancho: 50, Alto: 12}}) },
		"arrastrar":   h.refrescarPrevia,
		"refrescar":   h.Refresh,
	} {
		if sube(f) {
			t.Errorf("%s vuelve a subir la página", nombre)
		}
	}
	for nombre, f := range map[string]func(){
		"el dibujo": func() { h.PonerImagen(paginaDePrueba(1), "", "") },
		"el papel":  func() { h.ponerPapel(papelNoche) },
		"el zoom":   func() { h.PonerZoom(h.zoom * 1.05) },
	} {
		h.pintada = true
		if !sube(f) {
			t.Errorf("al cambiar %s se queda la de antes", nombre)
		}
	}
}
