// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
	"sync"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Etiquetar varias a la vez
//
// Las etiquetas se SUMAN a las que tenga cada foto ahora, y «Deshacer» quita solo las que
// se pusieron: la que ya llevaba «mar» la conserva.

// errNoCaben es una foto que pasaría del tope: no se le pone ninguna.
var errNoCaben = errors.New("photos: la foto ya tiene todas las etiquetas que admite")

// etiquetasEscritas son las de un texto separado por comas, sin repetir.
func etiquetasEscritas(texto string) []string {
	var out []string
	for e := range strings.SplitSeq(texto, ",") {
		if e = etiquetaEscrita(e); e != "" && !tieneEtiqueta(out, e) {
			out = append(out, e)
		}
	}
	return out
}

// sumarEtiquetas añade esas y dice cuáles no tenía; false, no caben todas.
func sumarEtiquetas(actuales, nuevas []string) (todas, puestas []string, caben bool) {
	todas = actuales
	for _, n := range nuevas {
		con, cabe := conEtiqueta(todas, n)
		if !cabe {
			return actuales, nil, false
		}
		if len(con) > len(todas) {
			puestas = append(puestas, n)
		}
		todas = con
	}
	return todas, puestas, true
}

// etiquetada es lo que ha quedado escrito en una foto y qué etiquetas se le pusieron.
type etiquetada struct {
	foto    api.Photo
	puestas []string
}

// etiquetarSeleccion pregunta las etiquetas y las pone en las marcadas del servidor.
func (a *App) etiquetarSeleccion() {
	fotos := a.seleccionadas()
	if len(fotos) == 0 || a.cli == nil || a.marcas().enCurso != nil {
		return
	}
	a.avisarCifradasFuera()
	a.preguntar(a.v.Traduce("gallery.tagSelected"), a.v.T.T("gallery.tagSelectedPrompt", i18n.Vars{"count": len(fotos)}),
		a.v.Traduce("viewer.addTag"), "", func(escrito string) { a.etiquetar(fotos, etiquetasEscritas(escrito)) })
}

func (a *App) etiquetar(fotos []api.Photo, nuevas []string) {
	if len(nuevas) == 0 {
		return
	}
	var mu sync.Mutex
	var cambiadas []etiquetada
	var otro error // el primero que no es del tope
	var llenas int
	a.enLote("etiquetar", fotos, ui.EnParalelo, func(c context.Context, f api.Photo) error {
		x, err := a.sumarEn(c, f.ID, nuevas)
		mu.Lock()
		defer mu.Unlock()
		switch {
		case errors.Is(err, errNoCaben):
			llenas++
		case err != nil:
			otro = cmp.Or(otro, err)
		case len(x.puestas) > 0:
			cambiadas = append(cambiadas, x)
		}
		return err
	}, func(hechas, fallidas []api.Photo, _ error, misma bool) {
		a.ponerEtiquetadas(cambiadas)
		if misma {
			a.dejarMarcadas(idsDe(fallidas))
		}
		if n := len(hechas); n > 0 {
			texto := a.v.T.T("gallery.tagged", i18n.Vars{"count": n})
			if len(cambiadas) > 0 {
				identidad := a.identidad
				a.avisarDeshacer(texto, func() { a.quitarEtiquetadas(cambiadas, identidad) })
			} else {
				a.avisar(ui.AvisoExito, texto, "")
			}
		}
		// Si falla por las dos cosas se dice cada una: solo una se arregla repitiendo.
		if llenas > 0 {
			a.avisar(ui.AvisoAdvertencia, a.v.T.T("viewer.tagLimit", i18n.Vars{"count": maxEtiquetas}), "")
		}
		if otro != nil {
			a.avisar(ui.AvisoPeligro, a.v.T.T("gallery.batchFailed", i18n.Vars{"count": len(fallidas) - llenas}), a.textoDeFallo(otro))
		}
	})
}

// sumarEn relee la foto y le suma las que no tenga.
func (a *App) sumarEn(c context.Context, id string, nuevas []string) (etiquetada, error) {
	f, err := a.cli.Photo(c, id)
	if err != nil {
		return etiquetada{}, err
	}
	todas, puestas, caben := sumarEtiquetas(f.Tags, nuevas)
	switch {
	case !caben:
		return etiquetada{}, errNoCaben
	case len(puestas) == 0:
		return etiquetada{}, nil // repetir no escribe dos veces
	}
	f.Tags = todas
	return etiquetada{f, puestas}, a.cli.SetDescription(c, id, f.Description, todas)
}

func (a *App) ponerEtiquetadas(l []etiquetada) {
	for _, x := range l {
		a.ponerDescripcion(x.foto.ID, x.foto.Description, x.foto.Tags)
	}
}

// quitarEtiquetadas es el «Deshacer».
func (a *App) quitarEtiquetadas(l []etiquetada, identidad string) {
	if a.cli == nil || a.identidad != identidad {
		return
	}
	a.enSesion(func(vida context.Context) {
		var mu sync.Mutex
		var quitadas []etiquetada
		_, fallidas := ui.EnTandas(l, func(x etiquetada) error {
			c, fin := ctx(vida)
			defer fin()
			f, err := a.cli.Photo(c, x.foto.ID)
			if err != nil {
				return err
			}
			quedan := slices.DeleteFunc(slices.Clone(f.Tags), func(e string) bool { return tieneEtiqueta(x.puestas, e) })
			if err := a.cli.SetDescription(c, f.ID, f.Description, quedan); err != nil {
				return err
			}
			f.Tags = quedan
			mu.Lock()
			defer mu.Unlock()
			quitadas = append(quitadas, etiquetada{foto: f})
			return nil
		}, ui.EnParalelo)
		//nolint:contextcheck // Sólo reconstruye UI; los eventos futuros capturan la vida de cuenta en enSesion.
		fyne.Do(func() {
			if a.cerrada || vida.Err() != nil {
				return
			}
			a.ponerEtiquetadas(quitadas)
			if len(fallidas) > 0 {
				a.avisar(ui.AvisoPeligro, a.v.T.T("gallery.batchFailed", i18n.Vars{"count": len(fallidas)}), "")
			}
			a.pintar()
		})
	})
}
