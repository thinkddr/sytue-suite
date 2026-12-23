// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// porLlamada es cuántas fotos entran en un álbum en cada llamada: el tope de uno
// compartido para editar (`POR_LLAMADA` en AnyadirAlAlbum.tsx).
const porLlamada = 100

// escalaElegir es el tamaño de las fotos en el diálogo, más pequeñas que en la galería.
const escalaElegir = 0.65

// anyadirAlAlbum es AnyadirAlAlbum.tsx: la galería en un diálogo, para marcar las que
// entran. Las que ya están dentro se ven y se dice, pero no se pueden marcar.
type anyadirAlAlbum struct {
	a      *App
	d      *ui.Dialogo
	album  api.Album
	dentro map[string]bool

	buscador *ui.Entrada
	espera   *time.Timer
	cuerpo   *fyne.Container
	anyadir  *ui.Boton

	fotos    []api.Photo
	teselas  []*Miniatura
	cursor   string
	cargando bool
	error    string
	marcadas map[string]bool
	ancla    int
	// vuelta distingue una página de la búsqueda de ahora de la de una anterior.
	vuelta int
}

// anyadirDesdeElAlbum abre la galería para elegir las que entran en el álbum abierto.
func (a *App) anyadirDesdeElAlbum() {
	if a.cli == nil || a.uno.fotos == nil {
		return
	}
	x := &anyadirAlAlbum{a: a, album: a.uno.album, dentro: map[string]bool{}, marcadas: map[string]bool{}, ancla: -1}
	x.album.ID = a.uno.id
	for _, f := range a.uno.fotos {
		x.dentro[f.ID] = true
	}
	x.buscador = nuevoBuscador(a.v, "")
	x.buscador.AlCambiar(func(string) { x.buscar() })
	x.cuerpo = container.New(ui.Margen{})
	cancelar := ui.NuevoBoton(a.v.Traduce("common.cancel"), a.cerrarEleccion).Con(ui.Fantasma, ui.TallaMD)
	x.anyadir = ui.NuevoBoton("", x.confirmar).Con(ui.Primario, ui.TallaMD)
	x.d = ui.NuevoDialogo(a.v.T.T("album.addPhotosTitle", i18n.Vars{"title": x.album.Title}),
		ui.PilaBloques(ui.Bloque{Obj: x.buscador, Margen: tema.Espacio(3)}, ui.Bloque{Obj: x.cuerpo})).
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

// cerrarEleccion cierra el diálogo; lo que siga llegando para él se tira.
func (a *App) cerrarEleccion() {
	x := a.eligiendo
	if x == nil {
		return
	}
	a.eligiendo = nil
	x.vuelta++
	if x.espera != nil {
		x.espera.Stop()
	}
	x.d.Cerrar()
}

func (x *anyadirAlAlbum) buscar() {
	if x.espera != nil {
		x.espera.Stop()
	}
	x.vuelta++
	mia := x.vuelta
	x.espera = time.AfterFunc(x.a.espera, func() {
		fyne.Do(func() {
			if x.vuelta == mia {
				x.cargar(true)
			}
		})
	})
}

// cargar pide la primera página de lo buscado o la siguiente.
func (x *anyadirAlAlbum) cargar(desdeElPrincipio bool) {
	x.vuelta++
	mia, texto, cursor := x.vuelta, strings.TrimSpace(x.buscador.Texto()), x.cursor
	if desdeElPrincipio {
		cursor = ""
	}
	x.cargando, x.error = true, ""
	x.pintar()
	type pagina struct {
		fotos     []api.Photo
		siguiente string
	}
	pedir(x.a, func(c context.Context, cli *api.Photos) (pagina, error) {
		fotos, siguiente, err := cli.Timeline(c, cursor, 100, false, texto)
		return pagina{fotos, siguiente}, err
	}, func(p pagina, err error) {
		if x.vuelta != mia {
			return
		}
		// Lo pinta [App.pintar], que corre después de esto.
		x.cargando = false
		switch {
		case err != nil:
			x.error = x.a.textoDeFallo(err)
		case desdeElPrincipio:
			x.fotos, x.cursor, x.ancla = p.fotos, p.siguiente, -1
		default:
			x.fotos, x.cursor = append(x.fotos, p.fotos...), p.siguiente
		}
	})
}

// pintar rehace lo de debajo del buscador, que conserva su foco y lo escrito.
func (x *anyadirAlAlbum) pintar() {
	v := x.a.v
	v.Escala = escalaElegir
	v.Desplaza = x.d.Desplazador()
	var bloques []ui.Bloque
	if x.error != "" {
		bloques = append(bloques, ui.Bloque{Obj: ui.NuevoParrafo(x.error, tema.TextoSM, ui.Normal, "danger-text", v.Variante), Margen: tema.Espacio(3)})
		if len(x.fotos) == 0 {
			bloques = append(bloques, ui.Bloque{Obj: container.New(ui.Fila{},
				ui.NuevoBoton(v.Traduce("action.retry"), func() { x.cargar(true) }).Con(ui.Secundario, ui.TallaSM)), Margen: tema.Espacio(3)})
		}
	}
	if !x.cargando && x.error == "" && len(x.fotos) == 0 {
		titulo := v.Traduce("gallery.empty.title")
		if q := strings.TrimSpace(x.buscador.Texto()); q != "" {
			titulo = v.T.T("gallery.noResults.title", i18n.Vars{"query": q})
		}
		vacio := ui.NuevoVacio(titulo, "")
		vacio.Compacto = true
		bloques = append(bloques, ui.Bloque{Obj: vacio})
	}
	x.teselas = x.teselas[:0]
	if len(x.fotos) > 0 {
		hijos := make([]fyne.CanvasObject, len(x.fotos))
		for i, f := range x.fotos {
			m := NuevaMiniatura(f, v.Teca)
			m.Filete, m.Seleccionando = true, true
			m.Fija, m.Seleccionada = x.dentro[f.ID], x.marcadas[f.ID]
			m.Rotulo = v.T.T("gallery.selectTile", i18n.Vars{"name": f.Name})
			if m.Fija {
				m.Rotulo = f.Name + " — " + v.Traduce("album.alreadyIn")
			} else {
				m.AlPulsar = func() { x.alternar(i) }
			}
			x.teselas = append(x.teselas, m)
			hijos[i] = m
		}
		enlazarFlechas(v, hijos)
		bloques = append(bloques, ui.Bloque{Obj: container.New(filasDe(v, x.fotos), hijos...), Margen: tema.Espacio(3)})
	}
	switch {
	case x.cargando:
		r := ui.NuevaRueda(ui.LadoRueda, "text", v.Variante)
		r.Rotulo = v.Traduce("ui.loading")
		bloques = append(bloques, ui.Bloque{Obj: container.New(centradoH{}, r)})
	case x.cursor != "":
		mas := ui.NuevoBoton(v.Traduce("notifications.loadMore"), func() { x.cargar(false) }).Con(ui.Secundario, ui.TallaSM)
		bloques = append(bloques, ui.Bloque{Obj: container.New(centradoH{}, mas)})
	}
	x.cuerpo.Objects = []fyne.CanvasObject{ui.PilaBloques(bloques...)}
	x.cuerpo.Refresh()
	x.d.Desplazador().Refresh()
	x.d.Recolocar()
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
	x.anyadir.Cargando = true
	x.anyadir.Refresh()
	a, album := x.a, x.album
	type resultado struct {
		quedan []string
		fotos  []api.Photo
	}
	pedirAlbum(a, func(c context.Context, cli *api.Photos) (resultado, error) {
		r := resultado{quedan: ids}
		var err error
		for len(r.quedan) > 0 && err == nil {
			n := min(porLlamada, len(r.quedan))
			if _, err = cli.AddToAlbum(c, album.ID, r.quedan[:n]); err == nil {
				r.quedan = r.quedan[n:]
			}
		}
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
		x.error = a.textoDeFallo(err)
		x.contar()
	})
}
