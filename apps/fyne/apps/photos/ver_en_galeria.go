// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import "git.sytue.eu/sytue/one/apps/nucleo/api"

// paginasBuscando es cuántas páginas más se cargan para llegar a la foto de «Ver en la
// galería»: con más, un día de mil fotos se pediría entero.
const paginasBuscando = 5

// verEnGaleria lleva de la foto del visor a la galería: al día suyo (en UTC, como agrupa
// la línea), con ella a la vista y con el foco.
func (a *App) verEnGaleria(f api.Photo) {
	a.irCon(RutaFotos, estadoGaleria{desde: f.TakenAt.UTC().Format("2006-01-02"), buscada: f.ID, masPaginas: paginasBuscando})
}

// enfocarBuscada deja con el foco la foto con la que se vuelve del editor a su álbum, en
// cuanto el álbum está.
func (a *App) enfocarBuscada() {
	if id := a.uno.buscada; id != "" && a.ruta == RutaAlbum && !a.uno.cargando {
		a.uno.buscada = ""
		a.enfocarFoto(id)
	}
}

// seguirBuscando enfoca la foto de «Ver en la galería» si ya está entre lo cargado y, si
// no, pide otra página. Agotadas, se queda en la fecha.
func (a *App) seguirBuscando() {
	id := a.g.buscada
	switch {
	case id == "":
	case posicion(a.lineaMezclada(), id) >= 0:
		a.g.buscada = ""
		a.enfocarFoto(id)
	case a.g.fin || a.g.masPaginas == 0:
		a.g.buscada = ""
	default:
		a.g.masPaginas--
		a.cargarMas()
	}
}
