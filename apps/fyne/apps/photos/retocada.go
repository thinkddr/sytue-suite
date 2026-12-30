// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"image"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/render"
)

// # La foto con su retoque
//
// Rellenar un trozo grande o pasar el dedo de lado a lado lleva más de medio segundo: el retoque se
// hace fuera del hilo de la interfaz y mientras se ve lo de antes. Arrastrando algo que lo cambia en
// cada movimiento —licuar, la lente, un parche— se hace ahí mismo, sobre una copia pequeña.

// loQueTarda es desde cuándo se dice que se está trabajando.
const loQueTarda = 500 * time.Millisecond

type retoqueHecho struct {
	// entera es la foto `de` con los pasos de `clave`; chica, la pequeña con los de claveChica.
	entera, de, chica *image.NRGBA
	clave, claveChica string
	// vista es la última que se ha enseñado, que mientras se hace otra se queda.
	vista *image.NRGBA
	// avance lo toca solo quien la está haciendo, que es uno; avanceChico, el hilo de la interfaz.
	avance, avanceChico render.AvanceDeRetoque
	// haciendo es que hay una en marcha, y tarda, que se nota.
	haciendo, tarda bool
	reloj           *time.Timer
}

// conRetoque la trae ya hecha, para abrir el editor con ella.
func conRetoque(c context.Context, foto *image.NRGBA, r api.Receta) (h retoqueHecho) {
	solo := soloRetoque(r)
	h.entera = h.avance.Foto(c, foto, model.Receta(solo))
	if c.Err() == nil {
		h.de, h.clave = foto, solo.Canonica()
	}
	return h
}

func (h *retoqueHecho) pararReloj() {
	if h.reloj != nil {
		h.reloj.Stop()
	}
}

// retocar es la foto con el retoque de esa receta o, mientras se hace, la que se veía.
func (a *App) retocar(vista api.Receta) *image.NRGBA {
	e, h := a.ed, &a.ed.retoque
	solo := soloRetoque(vista)
	clave := solo.Canonica()
	switch {
	case len(solo.Pasos) == 0:
		h.vista = e.original
	case h.de == e.original && h.clave == clave && !e.aprisa:
		h.vista = h.entera
	case e.aprisa:
		if e.pequenya == nil {
			e.pequenya = enPequenyo(e.original, ladoAprisa)
		}
		if h.claveChica != clave {
			h.chica, h.claveChica = h.avanceChico.Foto(a.vida, e.pequenya, model.Receta(solo)), clave
		}
		h.vista = h.chica
	default:
		if h.vista == nil {
			h.vista = e.original
		}
		if !h.haciendo { // y si no, al acabar esa se mira cuál toca
			a.hacerRetoque(clave, solo)
		}
	}
	return h.vista
}

func (a *App) hacerRetoque(clave string, solo api.Receta) {
	e, h := a.ed, &a.ed.retoque
	foto := e.original
	h.haciendo = true
	h.reloj = time.AfterFunc(loQueTarda, func() {
		a.deVueltaA(e, func() {
			if h.haciendo && !h.tarda {
				h.tarda = true
				a.trasElRetoque()
			}
		})
	})
	a.enSesion(func(vida context.Context) {
		hecha := h.avance.Foto(vida, foto, model.Receta(solo))
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		a.deVueltaA(e, func() {
			h.pararReloj()
			h.haciendo, h.tarda = false, false
			h.entera, h.de, h.clave = hecha, foto, clave
			a.trasElRetoque()
		})
	})
}

// trasElRetoque repinta lo que lo enseña; a mitad de un gesto, sin rehacer el panel.
func (a *App) trasElRetoque() {
	if a.ed.taller.gesto != nil {
		a.pintarLienzo()
		return
	}
	a.pintarEditor()
}

// trabajando es la ficha que lo dice encima de la foto.
func trabajando(v Vista) *fyne.Container {
	r := ui.NuevaRueda(tema.Espacio(3.5), "text", v.Variante)
	r.Rotulo = v.Traduce("editor.working")
	return recuadroCon(tema.Color("menu-surface", v.Variante), tema.Color("border", v.Variante), tema.RadioLG,
		ui.Margen{Izq: tema.Espacio(3), Der: tema.Espacio(3), Arr: tema.Espacio(1.5), Abj: tema.Espacio(1.5)},
		container.New(ui.Fila{Hueco: tema.Espacio(2)}, r, ParrafoEn(r.Rotulo, tema.TextoSM, ui.Normal, "text-muted", v.Variante)))
}
