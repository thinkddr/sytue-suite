// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"errors"
	"net/http"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/notes/model"
)

// UNA IMPORTACIÓN DE LA QUE NO SE SABE CÓMO ACABÓ (`importacionIncierta` de NotesApp.tsx).
// Si la respuesta se pierde por el camino, el cuaderno puede estar creado, entero o a
// medias. Decir que el fichero no se puede importar es falso, y repetir a ciegas lo deja
// dos veces. Una franja lo cuenta hasta que se mira: «Actualizar cuadernos» para verlo y
// «volver a la copia» para importarla otra vez, o para dejarlo.

// resultadoIncierto dice si el servicio pudo haber importado algo a pesar del error: lo
// que rechazó él (4xx) o ni salió de aquí es un no.
func resultadoIncierto(err error) bool {
	if e, es := errors.AsType[*api.Error](err); es {
		return e.Status >= http.StatusInternalServerError || e.Status == http.StatusRequestTimeout
	}
	return !errors.Is(err, api.ErrPrivateNotesOperation) && !errors.Is(err, model.ErrInvalidInput)
}

// importarAparte importa fuera del hilo de la interfaz, de una en una.
func (p *Pantalla) importarAparte(importar func()) {
	if p.importando.Swap(true) {
		return
	}
	fin := func() {
		p.importando.Store(false)
		p.enHilo(p.repintarIncierta)
	}
	if !p.iniciar(func() { defer fin(); importar() }) {
		p.importando.Store(false)
		return
	}
	p.repintarIncierta() // sus botones, quietos mientras tanto
}

func (p *Pantalla) repintarIncierta() {
	if p.volverAImportar != nil {
		p.Repintar()
	}
}

// importacionFallida dice lo que ha pasado; `volver` abre otra vez la misma copia.
func (p *Pantalla) importacionFallida(err error, volver func()) {
	if !resultadoIncierto(err) {
		p.avisar(ui.AvisoPeligro, p.tr.T("import.failed", nil), "")
		return
	}
	p.enHilo(func() { p.volverAImportar = volver })
	p.avisar(ui.AvisoAdvertencia, p.tr.T("import.resultUnknown", nil), "")
	p.cargarCuadernos()
}

// dejarImportacion quita la franja: se importó, o se ha mirado y no hace falta repetir.
func (p *Pantalla) dejarImportacion() {
	if p.volverAImportar != nil {
		p.volverAImportar = nil
		p.Repintar()
	}
}

// conImportacionIncierta pone la franja encima de la página, sea cual sea.
func (p *Pantalla) conImportacionIncierta(pagina fyne.CanvasObject, v tema.Variante) fyne.CanvasObject {
	if p.volverAImportar == nil {
		return pagina
	}
	boton := func(clave string, hacer func()) fyne.CanvasObject {
		b := ui.NuevoBoton(p.tr.T(clave, nil), hacer).Con(ui.Fantasma, ui.TallaXS)
		b.Inerte = p.importando.Load()
		return b
	}
	botones := container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: 2, Partir: true, SaltoFila: tema.Espacio(1)},
		boton("import.reviewNotebooks", func() { p.iniciar(p.cargarCuadernos) }),
		boton("import.reviewedReopen", func() { p.volverAImportar() }))
	franja := container.New(ui.MargenXY(tema.Espacio(4), tema.Espacio(2)), container.New(ui.Columna{Hueco: tema.Espacio(1)},
		ui.NuevoParrafo(p.tr.T("import.resultUnknown", nil), tema.TextoSM, ui.Normal, "warning-text", v), botones))
	return container.New(pilaElastica{elastico: 1}, franja, pagina)
}
