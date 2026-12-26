// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"context"
	"image/color"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Buscar, ordenar y fijar: los álbumes en su página y las fotos dentro de uno. Todo se
// calcula en el dispositivo, con lo que ya está cargado (orden_fotos.go, personal.go).

// ---- La fila de buscar y ordenar ----

// anchoBuscadorAlbum es el del campo cuando va en la misma fila que «Ordenar por».
const anchoBuscadorAlbum = 64 * 0.25 * tema.Rem

// nuevoBuscadorDe es el buscador de una lista ya cargada: filtra al escribir y repinta.
func (a *App) nuevoBuscadorDe(clave string) *ui.Entrada {
	e := ui.NuevoBuscador(a.v.Traduce(clave))
	e.AlCambiar(func(string) {
		// Con una selección en marcha, siguen marcadas solo las que siguen a la vista.
		if m := a.marcas(); m.seleccion != nil {
			vistas := a.fotosALaVista()
			for id := range m.seleccion {
				if posicion(vistas, id) < 0 {
					delete(m.seleccion, id)
				}
			}
		}
		a.pintar()
	})
	return e
}

// filaDeBusqueda es el campo a la izquierda y «Ordenar por» a la derecha; en el teléfono,
// uno debajo del otro.
func filaDeBusqueda(v Vista, campo *ui.Entrada, orden fyne.CanvasObject) fyne.CanvasObject {
	switch {
	case campo == nil:
		return orden
	case v.Ventana > 0 && v.Ventana < ui.CorteSM:
		return ui.PilaBloques(ui.Bloque{Obj: campo, Margen: tema.Espacio(2)}, ui.Bloque{Obj: orden})
	}
	return container.New(ui.FilaAuto{Hueco: tema.Espacio(4), Derecha: 1}, ui.AlAncho(anchoBuscadorAlbum, campo), orden)
}

// selectorDeOrden es «Ordenar por» con su rótulo visible, empujado a la derecha: la
// `<label>` con el `<Select size="sm">` de la web. El rótulo es también el nombre
// accesible del selector, que si no anunciaría solo el valor elegido.
func selectorDeOrden(v Vista, claves []string, elegida int, al func(int)) fyne.CanvasObject {
	rotulo := v.Traduce("albums.sort.label")
	opciones := make([]string, len(claves))
	for i, c := range claves {
		opciones[i] = v.Traduce(c)
	}
	sel := ui.NuevoSelector(opciones, al).Con(ui.CampoSM)
	sel.Rotulo = rotulo
	// El `CAMPO_TACTIL` de la web: con el dedo, 44 de alto.
	sel.Alto = ui.SueloTactil(ui.MedidaSelector(ui.CampoSM, 0).Height)
	sel.Elegida = max(elegida, 0)
	return container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: 0},
		ParrafoEn(rotulo, tema.TextoXS, ui.Normal, "text-muted", v.Variante), sel)
}

// selectorOrdenFotos es el de las fotos de un álbum.
func selectorOrdenFotos(v Vista, o ordenFotos, al func(ordenFotos)) fyne.CanvasObject {
	claves, elegida := make([]string, len(ordenesFotos)), 0
	for i, x := range ordenesFotos {
		claves[i] = x.clave
		if x.orden == o {
			elegida = i
		}
	}
	return selectorDeOrden(v, claves, elegida, func(i int) {
		if al != nil {
			al(ordenesFotos[i].orden)
		}
	})
}

// vacioDeFiltro es una lista que lo escrito ha dejado sin nada, con «Borrar búsqueda».
func vacioDeFiltro(v Vista, titulo string, alLimpiar func()) *ui.Vacio {
	vacio := ui.NuevoVacio(titulo, "")
	vacio.Compacto = true
	vacio.Accion = ui.NuevoBoton(v.Traduce("gallery.clearSearch"), alLimpiar).Con(ui.Secundario, ui.TallaMD)
	return vacio
}

// limpiarBuscador vacía el campo —que repinta— y le devuelve el foco, que es donde se va
// a escribir.
func (a *App) limpiarBuscador(e *ui.Entrada) func() {
	return func() {
		e.PonerTexto("")
		a.enfocar(e)
	}
}

func (a *App) enfocar(f fyne.Focusable) {
	if a.w != nil {
		a.w.Canvas().Focus(f)
	}
}

// revelarFoco desplaza la página lo justo para que lo enfocado se vea.
func (a *App) revelarFoco() {
	if a.w != nil {
		ui.MostrarFoco(a.scroll, a.w.Canvas(), 0)
	}
}

// buscadorDeLaPantalla es el campo al que lleva «/» en la página abierta; nil, ninguno.
func (a *App) buscadorDeLaPantalla() *ui.Entrada {
	switch {
	case a.enLineaDeTiempo():
		return a.buscador
	case a.ruta == RutaAlbum && len(a.uno.fotos) > 1:
		return a.campoEnAlbum
	case a.ruta == RutaAlbumes && a.cuantosAlbumes() > 1:
		return a.campoBuscarAlbum
	}
	return nil
}

// cuantosAlbumes son los del servidor y los cifrados juntos.
func (a *App) cuantosAlbumes() int { return len(a.alb.lista) + len(a.cif.indice.Albumes) }

// visiblesDelAlbum son las fotos del álbum abierto como se ven: en el orden elegido y con
// lo que se busca. Las recorren la selección, el visor y el pase.
func (a *App) visiblesDelAlbum() []api.Photo {
	return a.comoSeVen(a.uno.id, a.uno.fotos, a.campoEnAlbum)
}

func (a *App) comoSeVen(album string, fotos []api.Photo, campo *ui.Entrada) []api.Photo {
	return buscarEnAlbum(ordenarFotos(fotos, a.ordenDeFotos(album), a.v.T.Locale()), campo.Texto())
}

// ordenarEl cambia el orden de las fotos de un álbum, lo recuerda y repinta.
func (a *App) ordenarEl(album string) func(ordenFotos) {
	return func(o ordenFotos) {
		a.ponerOrdenDeFotos(album, o)
		a.pintar()
	}
}

// ---- La tarjeta ----

// opcionesTarjeta es lo que lleva una tarjeta además de su álbum.
type opcionesTarjeta struct {
	AlAbrir func(api.Album)
	// Fijado pone la chincheta; Abierto, el borde de la que está abierta debajo.
	Fijado, Abierto bool
	// Menu son los elementos de su «⋯»; nil, no lleva.
	Menu func() []fyne.CanvasObject
}

// menuDeAlbum es el «⋯» de una tarjeta: fijarla, renombrar el álbum y, aparte, borrarlo.
func menuDeAlbum(v Vista, fijado bool, alFijar, alRenombrar, alBorrar func()) func() []fyne.CanvasObject {
	return func() []fyne.CanvasObject {
		clave := "albums.pin"
		if fijado {
			clave = "albums.unpin"
		}
		borrar := ui.NuevoElementoMenu(v.Traduce("albums.delete"), iconos.Papelera, alBorrar)
		borrar.Peligro = true
		return []fyne.CanvasObject{
			ui.NuevoElementoMenu(v.Traduce(clave), iconos.Chincheta, alFijar),
			ui.NuevoElementoMenu(v.Traduce("album.rename"), iconos.Lapiz, alRenombrar),
			ui.NuevoSeparadorMenu(), borrar,
		}
	}
}

// chinchetaSobreFoto es la marca de un álbum fijado: el par de todo lo que va sobre una
// foto (`negro60`/`blanco`).
func chinchetaSobreFoto() *fyne.Container {
	c := &chinchetaLayout{caja: ui.NuevaCaja(negro60, color.NRGBA{}, tema.RadioPill), icono: iconos.TrazoConTinta(iconos.Chincheta, iconoTesela, blanco)}
	return container.New(c, append(c.caja.Objetos(), c.icono.Objeto())...)
}

type chinchetaLayout struct {
	caja  *ui.Caja
	icono *iconos.Dibujo
}

const ladoChincheta = 6 * 0.25 * tema.Rem

func (*chinchetaLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(ladoChincheta, ladoChincheta)
}

func (c *chinchetaLayout) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	ui.MoverCaja(c.caja, fyne.NewPos(0, 0), t)
	o := c.icono.Objeto()
	o.Resize(fyne.NewSize(iconoTesela, iconoTesela))
	o.Move(fyne.NewPos((t.Width-iconoTesela)/2, (t.Height-iconoTesela)/2))
}

// ---- Fijar, renombrar y borrar ----

// fijados son los álbumes fijados arriba, del servidor y cifrados juntos.
func (a *App) fijados() []string { return a.listaPersonal(claveAlbumesFijados) }

func idDeAlbum(al api.Album) string { return al.ID }

// alternarFijado fija el álbum o lo suelta. De paso quita los que ya no existen, pero solo
// con las dos listas a la vista: con la bóveda cerrada los cifrados siguen ahí.
func (a *App) alternarFijado(id string) {
	lista := a.fijados()
	if i := slices.Index(lista, id); i >= 0 {
		lista = slices.Delete(slices.Clone(lista), i, i+1)
	} else {
		lista = append(slices.Clone(lista), id)
	}
	if a.alb.lista != nil && (a.GaleriaCifrada == nil || a.cif.galeria != nil) {
		existe := map[string]bool{}
		for _, al := range slices.Concat(a.alb.lista, a.albumesCifrados()) {
			existe[al.ID] = true
		}
		lista = slices.DeleteFunc(lista, func(x string) bool { return !existe[x] })
	}
	a.ponerJSON(claveAlbumesFijados, lista)
	a.pintar()
}

// falloAqui dice en la pantalla abierta lo que no se pudo hacer.
func (a *App) falloAqui(err error) {
	texto := a.textoDeFallo(err)
	switch a.ruta {
	case RutaAlbum:
		a.uno.error = texto
	case RutaAlbumes:
		a.alb.error = texto
	case RutaParecidas, RutaCerca:
		a.enc.error = texto
	case RutaPapelera:
		a.pap.error = texto
	case RutaRepetidas:
		a.rep.error = texto
	case RutaFotos, RutaFavoritas, RutaPublica, RutaCompartidos, RutaCompartido:
		a.g.error = texto
	}
}

// renombrarEl es «Renombrar»: el diálogo con el título de ahora escrito.
func (a *App) renombrarEl(al api.Album) {
	if al.ID == "" {
		return
	}
	a.preguntar(a.v.Traduce("album.rename"), a.v.Traduce("album.renamePrompt"), a.v.Traduce("ui.save"),
		al.Title, func(escrito string) { a.ponerTitulo(al, escrito) })
}

// ponerTitulo le pone al álbum lo escrito, si cambia algo.
func (a *App) ponerTitulo(al api.Album, escrito string) {
	nuevo := tituloRenombrado(al.Title, escrito)
	if al.ID == "" || nuevo == "" {
		return
	}
	pedir(a, func(x context.Context, c *api.Photos) (struct{}, error) {
		return struct{}{}, c.RenameAlbum(x, al.ID, nuevo)
	}, func(_ struct{}, err error) {
		if err != nil {
			a.falloAqui(err)
			return
		}
		if a.uno.id == al.ID {
			a.uno.album.Title = nuevo
		}
		if i := slices.IndexFunc(a.alb.lista, func(x api.Album) bool { return x.ID == al.ID }); i >= 0 {
			a.alb.lista[i].Title = nuevo
		}
		a.albumes = nil // la lista de «Añadir a un álbum…» lleva el título viejo
		a.avisar(ui.AvisoExito, a.v.Traduce("album.renamed"), "")
	})
}

// borrarEl pregunta y borra el álbum. Sus fotos se quedan, y se dice al preguntar.
func (a *App) borrarEl(al api.Album) {
	a.confirmar(a.v.Traduce("albums.delete"), a.v.Traduce("albums.deleteConfirm"), a.v.Traduce("albums.delete"), func() {
		pedir(a, func(x context.Context, c *api.Photos) (struct{}, error) { return struct{}{}, c.DeleteAlbum(x, al.ID) }, func(_ struct{}, err error) {
			if err != nil {
				a.falloAqui(err)
				return
			}
			a.albumes = nil
			a.alb.lista = slices.DeleteFunc(slices.Clone(a.alb.lista), func(x api.Album) bool { return x.ID == al.ID })
			a.avisar(ui.AvisoExito, a.v.T.T("gallery.encrypted.albumDeleted", i18n.Vars{"title": al.Title}), "")
			if a.ruta == RutaAlbum {
				// Fuera de este `listo`: Ir rehace la pantalla y cambia la generación.
				defer a.Ir(RutaAlbumes)
			}
		})
	})
}

// ---- Llevar el foco por la pantalla ----

// buscarObjeto es el primero que cumple, bajando por los contenedores.
func buscarObjeto(o fyne.CanvasObject, vale func(fyne.CanvasObject) bool) fyne.CanvasObject {
	if o == nil {
		return nil
	}
	if vale(o) {
		return o
	}
	switch c := o.(type) {
	case *fyne.Container:
		for _, h := range c.Objects {
			if x := buscarObjeto(h, vale); x != nil {
				return x
			}
		}
	case *container.Scroll:
		return buscarObjeto(c.Content, vale)
	}
	return nil
}

// enfocarFoto deja a la vista y con el foco la tesela de esa foto, si está. Solo desplaza si
// no se veía.
func (a *App) enfocarFoto(id string) {
	if a.w == nil || a.scroll.Content == nil {
		return
	}
	// La portada de un álbum lleva el id de una foto suya y tampoco tiene marcas; en un
	// álbum compartido no las tiene ninguna, y ahí no hay portadas.
	compartido := a.ruta == RutaPublica || a.ruta == RutaCompartido
	o := buscarObjeto(a.scroll.Content, func(o fyne.CanvasObject) bool {
		m, ok := o.(*Miniatura)
		return ok && m.Foto.ID == id && m.AlPulsar != nil && (compartido || !m.SinMarcas)
	})
	m, ok := o.(*Miniatura)
	if !ok {
		return
	}
	a.enfocar(m)
	a.revelarFoco()
}

// enfocarTarjeta devuelve el foco a la tarjeta de un álbum cifrado.
func (a *App) enfocarTarjeta(id string) {
	tarjeta := buscarObjeto(a.scroll.Content, func(o fyne.CanvasObject) bool {
		c, ok := o.(*fyne.Container)
		if !ok {
			return false
		}
		l, ok := c.Layout.(tarjetaAlbumLayout)
		return ok && l.id == id
	})
	if f, ok := buscarObjeto(tarjeta, esEnfocable).(fyne.Focusable); ok {
		a.enfocar(f)
		a.revelarFoco()
	}
}

// llevarA sube el desplazamiento hasta que `o` queda arriba.
func (a *App) llevarA(o fyne.CanvasObject) {
	app := fyne.CurrentApp()
	if o == nil || app == nil {
		return
	}
	d := app.Driver()
	y := d.AbsolutePositionForObject(o).Y - d.AbsolutePositionForObject(a.scroll).Y + a.scroll.Offset.Y - tema.Espacio(4)
	a.scroll.ScrollToOffset(fyne.NewPos(a.scroll.Offset.X, max(y, 0)))
}
