// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// albumesDelMenu es lo que un menú de álbumes sabe de ellos: los que hay, que aún vienen o
// que no llegaron.
type albumesDelMenu struct {
	Lista           []api.Album
	Cargando, Fallo bool
}

// conAlbumes le da a `mostrar` los álbumes a los que se puede añadir: enseguida los que ya
// se tienen o, sin ellos, que se están pidiendo, y al llegar otra vez. Se piden al abrir el
// menú, para no pagar una petición por cada foto que se mira. Un fallo no se guarda como
// «no hay ninguno»: el siguiente que los pida vuelve a preguntar.
func (a *App) conAlbumes(mostrar func(albumesDelMenu)) {
	if a.albumes != nil || a.cli == nil {
		mostrar(albumesDelMenu{Lista: a.albumes})
		return
	}
	mostrar(albumesDelMenu{Cargando: true})
	gen, dir := a.gen, a.Directorio
	a.enSesion(func(vida context.Context) {
		c, fin := ctx(vida)
		defer fin()
		lista, err := a.cli.Albums(c)
		if err == nil {
			lista = append(lista, editablesConmigo(c, a.cli, dir)...)
		}
		a.hilo(gen, func() {
			if err != nil {
				mostrar(albumesDelMenu{Fallo: true})
				return
			}
			if lista == nil {
				lista = []api.Album{}
			}
			a.albumes = lista
			mostrar(albumesDelMenu{Lista: lista})
		})
	})
}

// sinAlbum es conAlbumes sin uno: el álbum que se mira no es «otro álbum».
func (a *App) sinAlbum(id string) func(func(albumesDelMenu)) {
	return func(mostrar func(albumesDelMenu)) {
		a.conAlbumes(func(al albumesDelMenu) {
			otros := make([]api.Album, 0, len(al.Lista))
			for _, x := range al.Lista {
				if x.ID != id {
					otros = append(otros, x)
				}
			}
			al.Lista = otros
			mostrar(al)
		})
	}
}

// abrirMenuDeAlbumes cuelga el menú de su mando con lo que ya se sepa y lo rehace cuando
// llega lo demás.
func abrirMenuDeAlbumes(titulo string, disparador fyne.CanvasObject, pedir func(func(albumesDelMenu)),
	montar func(al albumesDelMenu, reintentar func()) []fyne.CanvasObject,
) {
	reintentar := func() { abrirMenuDeAlbumes(titulo, disparador, pedir, montar) }
	lienzo := fyne.CurrentApp().Driver().CanvasForObject(disparador)
	conTeclado := lienzo != nil && lienzo.Focused() != nil
	var menu *ui.Menu
	pedir(func(al albumesDelMenu) {
		elems := montar(al, reintentar)
		switch {
		case menu == nil:
			menu = mostrarMenu(titulo, disparador, elems)
		case menu.Abierto():
			menu.Reemplazar(elems...)
			// Quien lo abrió con el teclado se queda sin la fila que tenía el foco.
			if i := primeraAccion(elems); conTeclado && i != nil {
				lienzo.Focus(i)
			}
		}
	})
}

func primeraAccion(elems []fyne.CanvasObject) *ui.ElementoMenu {
	for _, e := range elems {
		if i, ok := e.(*ui.ElementoMenu); ok && !i.Inerte {
			return i
		}
	}
	return nil
}

// filasDeAlbumes son los álbumes del menú, la rueda mientras llegan, o que no llegaron con
// «Reintentar».
func filasDeAlbumes(v Vista, al albumesDelMenu, reintentar func(), fila func(api.Album) *ui.ElementoMenu) []fyne.CanvasObject {
	nota := func(objs ...fyne.CanvasObject) fyne.CanvasObject {
		return container.New(ui.MargenXY(tema.Espacio(3), tema.Espacio(2)), container.New(ui.Fila{Hueco: tema.Espacio(2)}, objs...))
	}
	switch {
	case al.Cargando:
		return []fyne.CanvasObject{nota(ui.NuevaRueda(iconos.TallaSM, "text-muted", v.Variante),
			ParrafoEn(v.Traduce("ui.loading"), tema.TextoSM, ui.Normal, "text-muted", v.Variante))}
	case al.Fallo:
		return []fyne.CanvasObject{
			nota(ParrafoEn(v.Traduce("albums.loadFailed"), tema.TextoSM, ui.Normal, "danger-text", v.Variante)),
			ui.NuevoElementoMenu(v.Traduce("action.retry"), iconos.Rotar, reintentar),
		}
	}
	elems := make([]fyne.CanvasObject, len(al.Lista))
	for i, x := range al.Lista {
		elems[i] = fila(x)
	}
	return elems
}

// nuevoAlbumCon crea un álbum con la foto del visor: el mismo diálogo que el de lo marcado.
func (a *App) nuevoAlbumCon(f api.Photo) {
	a.preguntar(a.v.Traduce("gallery.newAlbumTitle"), a.v.T.T("gallery.newAlbumPrompt", i18n.Vars{"count": 1}),
		a.v.Traduce("gallery.newAlbumCreate"), "", func(titulo string) {
			a.crearCon(titulo, []string{f.ID}, func(al api.Album, err error) {
				if err != nil {
					a.avisarVisor(a.textoDeFallo(err))
					return
				}
				a.avisarVisor(a.v.T.T("albums.added", i18n.Vars{"title": al.Title}))
			})
		})
}
