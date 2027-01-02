// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"

	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// porLlamada es cuántas fotos entran en un álbum en cada llamada: el tope de uno
// compartido para editar (`POR_LLAMADA` en AnyadirAlAlbum.tsx).
const porLlamada = 100

// anyadirAlAlbum es AnyadirAlAlbum.tsx: la galería en un diálogo, para marcar las que
// entran. Las que ya están dentro se ven y se dice, pero no se pueden marcar.
type anyadirAlAlbum struct {
	rejillaParaElegir
	album    api.Album
	dentro   map[string]bool
	anyadir  *ui.Boton
	marcadas map[string]bool
	ancla    int
}

// anyadirDesdeElAlbum abre la galería para elegir las que entran en el álbum abierto.
func (a *App) anyadirDesdeElAlbum() {
	if a.cli == nil || a.uno.fotos == nil {
		return
	}
	x := &anyadirAlAlbum{album: a.uno.album, dentro: map[string]bool{}, marcadas: map[string]bool{}, ancla: -1}
	x.a, x.vestir, x.alEmpezar = a, x.vestida, func() { x.ancla = -1 }
	x.pagina = paginaDeLaGaleria
	x.album.ID = a.uno.id
	for _, f := range a.uno.fotos {
		x.dentro[f.ID] = true
	}
	cancelar := ui.NuevoBoton(a.v.Traduce("common.cancel"), a.cerrarEleccion).Con(ui.Fantasma, ui.TallaMD)
	x.anyadir = ui.NuevoBoton("", x.confirmar).Con(ui.Primario, ui.TallaMD)
	x.d = ui.NuevoDialogo(a.v.T.T("album.addPhotosTitle", i18n.Vars{"title": x.album.Title}), x.armar()).
		Con(ui.DialogoXL, container.New(ui.PieAcciones{}, cancelar, x.anyadir))
	x.d.RotuloCerrar = a.v.Traduce("ui.close")
	x.d.AlCerrar = a.cerrarEleccion
	a.eligiendo = x
	x.contar()
	x.cargar(true)
	if a.w != nil {
		x.d.Mostrar(a.w.Canvas())
	}
}

// cerrarEleccion cierra el diálogo.
func (a *App) cerrarEleccion() {
	if x := a.eligiendo; x != nil {
		a.eligiendo = nil
		x.cerrar()
	}
}

func (x *anyadirAlAlbum) vestida(i int, m *Miniatura) {
	m.Fija, m.Seleccionada = x.dentro[m.Foto.ID], x.marcadas[m.Foto.ID]
	if m.Fija {
		m.Rotulo = m.Foto.Name + " — " + x.a.v.Traduce("album.alreadyIn")
	} else {
		m.AlPulsar = func() { x.alternar(i) }
	}
}

// alternar marca o suelta una; con Mayús, el tramo desde la última, sin las que ya están.
func (x *anyadirAlAlbum) alternar(i int) {
	if x.anyadir.Cargando {
		return
	}
	if ancla := ui.MarcarConTramo(x.marcadas, x.fotos, idDeFoto, i, x.ancla, mayusPulsada()); ancla >= 0 {
		x.ancla = ancla
	}
	for j, f := range x.fotos {
		if x.dentro[f.ID] {
			delete(x.marcadas, f.ID)
			continue
		}
		if m := x.teselas[j]; m.Seleccionada != x.marcadas[f.ID] {
			m.Seleccionada = x.marcadas[f.ID]
			m.Refrescar()
		}
	}
	x.contar()
}

// contar pone en el botón cuántas entran.
func (x *anyadirAlAlbum) contar() {
	x.anyadir.Texto = x.a.v.T.T("album.addPhotosConfirm", i18n.Vars{"count": len(x.marcadas)})
	x.anyadir.Inerte = len(x.marcadas) == 0
	x.anyadir.Refresh()
	x.d.Recolocar()
}

// confirmar las mete de cien en cien. Las que no entran se quedan marcadas: «Añadir» otra
// vez sigue por ellas, y meter la que ya está no hace nada.
func (x *anyadirAlAlbum) confirmar() {
	if x.anyadir.Cargando || len(x.marcadas) == 0 {
		return
	}
	ids := make([]string, 0, len(x.marcadas))
	for _, f := range x.fotos {
		if x.marcadas[f.ID] {
			ids = append(ids, f.ID)
		}
	}
	// Las de una búsqueda anterior ya no están en la lista, y también se marcaron.
	for id := range x.marcadas {
		if posicion(x.fotos, id) < 0 {
			ids = append(ids, id)
		}
	}
	x.anyadir.Cargando, x.error = true, ""
	x.anyadir.Refresh()
	a, album := x.a, x.album
	type resultado struct {
		quedan []string
		fotos  []api.Photo
	}
	pedirAlbum(a, func(c context.Context, cli *api.Photos) (resultado, error) {
		quedan, err := meterDeCienEnCien(c, cli, album.ID, ids)
		r := resultado{quedan: quedan}
		if len(r.quedan) < len(ids) {
			// El álbum se vuelve a pedir, que es quien sabe el orden; si eso falla, lo
			// añadido está añadido y sale al volver a entrar.
			if fotos, e := cli.AlbumPhotos(c, album.ID); e == nil {
				r.fotos = fotos
			}
		}
		return r, err
	}, func(r resultado, err error) {
		x.anyadir.Cargando = false
		if n := len(ids) - len(r.quedan); n > 0 {
			if r.fotos != nil {
				a.uno.fotos = r.fotos
			}
			a.avisar(ui.AvisoExito, a.v.T.T("gallery.addedToAlbum", i18n.Vars{"count": n, "title": album.Title}), "")
		}
		if err == nil {
			a.cerrarEleccion()
			return
		}
		x.marcadas = map[string]bool{}
		for _, id := range ids {
			x.dentro[id] = true
		}
		for _, id := range r.quedan {
			x.marcadas[id] = true
			delete(x.dentro, id)
		}
		x.error, x.deNuevo = a.textoDeFallo(err), x.confirmar
		x.contar()
	})
}
