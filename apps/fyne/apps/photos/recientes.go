// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"time"

	"fyne.io/fyne/v2"

	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// # Las búsquedas recientes
//
// Salen al enfocar el buscador de la galería vacío: escribiendo ya se está buscando, y la
// lista solo taparía los resultados. Se apuntan las que se confirman con Intro o de las que
// se abre una foto; no salen de este dispositivo.

// demoraRecientes deja soltar el botón del ratón antes de poner la lista: puesta con el
// botón apretado, el campo no se entera de que se ha soltado.
const demoraRecientes = 150 * time.Millisecond

func (a *App) prepararBuscador() {
	a.buscador = nuevoBuscador(a.v, "")
	a.buscador.AlCambiar(func(texto string) {
		a.buscar(texto)
		a.ofrecerRecientes()
	})
	a.buscador.AlEnfocar = func(bool) { a.ofrecerRecientes() }
	a.buscador.AlTeclear = func(e *fyne.KeyEvent) bool {
		if e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter {
			a.apuntarBusqueda()
		}
		return false
	}
	a.recientes.AlAccion = func() { a.ponerJSON(claveBusquedas, []string{}) }
}

// apuntarBusqueda pone delante de las recientes la que hay escrita.
func (a *App) apuntarBusqueda() {
	if texto := a.buscador.Texto(); texto != "" {
		a.ponerJSON(claveBusquedas, anotarBusqueda(a.listaPersonal(claveBusquedas), texto))
	}
}

// ofrecerRecientes enseña la lista si el buscador tiene el foco y está vacío, y la quita si
// no lo está.
func (a *App) ofrecerRecientes() {
	if a.buscador.Texto() != "" {
		a.recientes.Cerrar()
		return
	}
	if a.w == nil || !a.buscador.Enfocado() || len(a.listaPersonal(claveBusquedas)) == 0 {
		return
	}
	time.AfterFunc(min(a.espera, demoraRecientes), func() {
		fyne.Do(func() {
			if a.cerrada || !a.enLineaDeTiempo() || hayCapa(a.w) || a.buscador.Texto() != "" || !a.buscador.Enfocado() {
				return
			}
			a.recientes.Titulo, a.recientes.Accion = a.v.Traduce("gallery.recentSearches"), a.v.Traduce("gallery.clearRecent")
			a.recientes.Poner(a.w.Canvas(), a.listaPersonal(claveBusquedas))
		})
	})
}

// abrirDeLinea abre el visor en esa foto de la línea. De una búsqueda, la apunta: ha
// encontrado lo que buscaba.
func (a *App) abrirDeLinea(f api.Photo) {
	if a.g.texto != "" {
		a.apuntarBusqueda()
	}
	a.abrirEnGaleria(f.ID)
}
