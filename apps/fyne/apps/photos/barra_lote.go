// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Lote son los mandos del modo selección (`BarraDeLote` en Lote.tsx). Los comparten la
// galería, un álbum y los álbumes cifrados: el que va a nil no se ofrece.
type Lote struct {
	// Bytes es lo que pesan juntas las marcadas.
	Bytes int64
	// Suyas y Cifradas son cuántas de las marcadas son del servidor y cuántas de la
	// galería cifrada: hay mandos que solo valen para unas.
	Suyas, Cifradas int
	// Todas es que ya están marcadas todas las que hay a la vista; Parcial, que quedan
	// fotos sin cargar, y entonces «todas» son las cargadas y se dice.
	Todas, Parcial bool
	// EnCurso es la acción que corre sobre lo marcado (`tanda.accion`); "", ninguna.
	EnCurso string

	AlTodas, AlInvertir func()

	// ClaveAlbum es el rótulo del menú de álbumes («Añadir a un álbum», «Pasar a otro
	// álbum»); "", no hay menú. PedirAlbumes da los del servidor, que se piden al abrirlo, y
	// Cifrados son los de la bóveda.
	ClaveAlbum        string
	PedirAlbumes      func(mostrar func(albumesDelMenu))
	Cifrados          []api.Album
	AlNuevoAlbum      func()
	AlAnyadirA        func(api.Album)
	AlNuevoCifrado    func()
	AlAnyadirACifrado func(api.Album)

	// QuitarFavoritas es que TODO lo marcado es ya favorita: el corazón de la barra va
	// lleno y dice «Quitar de favoritas» (`planFavoritas`).
	QuitarFavoritas bool
	// AlFavoritas es el corazón: marca lo que falte o, si todas lo son, las quita.
	AlFavoritas func()

	AlDescargar func()
	// AlSistema guarda lo marcado en la galería del sistema (`ClaveSistema` es su rótulo:
	// «Añadir a Fotos», «Guardar en Imágenes»); nil, este equipo no lo ofrece.
	AlSistema    func()
	ClaveSistema string

	// Describiendo es el «Describiendo 3 de 12…» mientras corre el lote de Sytue AI;
	// vacío, no corre.
	Describiendo                      string
	AlDescribir, AlParar, AlParecidas func()

	// HayAjustes es que se han copiado los de una foto y se pueden pegar.
	HayAjustes                                        bool
	AlGirar, AlCopiar, AlPegar, AlPegarTodo, Comparar func()
	// AlEtiquetar suma etiquetas a las marcadas.
	AlEtiquetar func()

	// AlQuitar las saca del álbum y ocupa el sitio de lo que destruye, en el extremo: con
	// él, AlTirar pasa a «Más acciones».
	AlQuitar, AlTirar func()

	// AlRestaurar y AlPurgar son las dos de la papelera.
	AlRestaurar, AlPurgar func()
}

// delExtremo es lo que las quita: del álbum, a la papelera o, desde ella, para siempre.
func (l Lote) delExtremo() (iconos.Icono, string, func()) {
	switch {
	case l.AlPurgar != nil:
		return iconos.Papelera, "trash.purge", l.AlPurgar
	case l.AlQuitar != nil:
		return iconos.Menos, "albums.remove", l.AlQuitar
	}
	return iconos.Papelera, "viewer.delete", l.AlTirar
}

// barraSeleccion es el `Toolbar` del modo selección: `bg-surface-raised border rounded-md
// px-2 py-1.5 shadow-sm gap-1`. Una barra de CONTEXTO y no una fila de botones: cómo se
// sale y cuántas van, con lo que pesan, a la izquierda; lo que se puede hacer con ellas,
// de fantasma y con su icono; lo menos frecuente, en «Más acciones»; y, tras un filete y
// en el extremo, lo que las quita.
//
// `surface-raised` y no `surface`: va pegada encima de las fotos, y `surface` es
// translúcida en el tema traslúcido.
//
// También es pegajosa (`sticky top-0 z-20`): ver pegar en app_pegar.go.
func barraSeleccion(v Vista, d Galeria) fyne.CanvasObject {
	n := len(d.Seleccion)
	l := d.Lote
	inerte := n == 0 || l.EnCurso != ""
	// `max-xl:sr-only`: por debajo de `xl` los rótulos no caben en una fila en los idiomas
	// largos y queda el icono, con el rótulo de nombre accesible.
	conRotulo := v.Ventana >= ui.CorteXL
	boton := func(clave string, ic iconos.Icono, al func()) *ui.Boton {
		b := ui.NuevoBoton(v.Traduce(clave), al).Con(ui.Fantasma, ui.TallaSM).ConIcono(ic, 0)
		if !conRotulo {
			b.Rotulo, b.Texto = b.Texto, ""
		}
		b.Inerte = inerte
		return b
	}
	mando := func(ic iconos.Icono, clave string, al func()) *ui.BotonIcono {
		b := ui.NuevoBotonIcono(ic, v.Traduce(clave), al)
		b.Lado, b.TamIcono = ui.LadoIconoLG, IconoMando
		return b
	}

	cerrar := mando(iconos.Cerrar, "gallery.cancelSelection", d.AlSalir)
	cuantas := v.T.T("gallery.selectedCount", i18n.Vars{"count": n})

	var acciones []fyne.CanvasObject
	todas := boton("gallery.selectAll", iconos.Tic, l.AlTodas)
	todas.Inerte = l.Todas
	acciones = append(acciones, todas)

	if l.ClaveAlbum != "" {
		// «¿A qué álbum van?» es UN menú, con el nuevo arriba.
		var album *ui.Boton
		album = boton(l.ClaveAlbum, iconos.Album, func() {
			pedir := l.PedirAlbumes
			if pedir == nil || l.Suyas == 0 {
				pedir = func(mostrar func(albumesDelMenu)) { mostrar(albumesDelMenu{}) }
			}
			abrirMenuDeAlbumes(v.Traduce(l.ClaveAlbum), album, pedir, func(al albumesDelMenu, reintentar func()) []fyne.CanvasObject {
				return menuDeAlbumes(v, l, al, reintentar)
			})
		})
		album.Cargando = l.EnCurso == "album" || l.EnCurso == "pasar"
		acciones = append(acciones, album)
	}
	if l.AlFavoritas != nil {
		// El corazón dice lo que hará, como el de una foto: si todas lo son ya, quitarlas
		// (y va lleno); si falta alguna, marcarlas.
		clave := "gallery.favorite"
		if l.QuitarFavoritas {
			clave = "gallery.unfavorite"
		}
		favoritas := boton(clave, iconos.Corazon, l.AlFavoritas)
		if l.QuitarFavoritas {
			favoritas.Glifo = iconos.TrazoLleno(iconos.Corazon, ui.TamGlifoBoton, "text", v.Variante)
		}
		favoritas.Cargando = l.EnCurso == "favorita"
		acciones = append(acciones, favoritas)
	}
	if l.AlRestaurar != nil {
		restaurar := boton("trash.restore", iconos.Deshacer, l.AlRestaurar)
		restaurar.Cargando = l.EnCurso == "restaurar"
		acciones = append(acciones, restaurar)
	}
	if l.AlDescargar != nil {
		descargar := boton("gallery.downloadSelected", iconos.Descargar, l.AlDescargar)
		descargar.Cargando = l.EnCurso == "descargar"
		acciones = append(acciones, descargar)
	}
	if l.AlSistema != nil {
		b := boton(l.ClaveSistema, iconos.Dispositivo, l.AlSistema)
		b.Inerte = inerte || l.Suyas == 0
		acciones = append(acciones, b)
	}
	if l.Describiendo != "" {
		// El progreso se lee siempre, también donde los rótulos se esconden. Y parar
		// tiene que estar a mano MIENTRAS corre: cada foto es una llamada que se cobra, y
		// quien se arrepiente a la décima no debería tener que cerrar la app.
		progreso := boton("gallery.describeSelected", iconos.Texto, nil)
		progreso.Texto, progreso.Rotulo, progreso.Inerte = l.Describiendo, "", true
		acciones = append(acciones, progreso,
			ui.NuevoBoton(v.Traduce("gallery.describeStop"), l.AlParar).Con(ui.Fantasma, ui.TallaSM))
	}
	var mas *ui.BotonIcono
	mas = mando(iconos.Puntos, "gallery.more", func() { mostrarMenu(v.Traduce("gallery.more"), mas, masAcciones(v, l)) })
	acciones = append(acciones, mas)

	tirar := mando(l.delExtremo())
	tirar.Inerte = inerte
	tirar.FondoEncima, tirar.TrazoEncima = "bg-subtle", "danger-text" // `tone="danger"`

	// Por debajo de `md` es una sola fila (`FILA_UNICA_EN_MOVIL`), con el cierre y el
	// recuento compacto fijos a la izquierda y la papelera (o quitar/purgar) fija a la
	// derecha para que esté siempre a un toque sin desplazar; las acciones del medio se
	// desplazan de lado con su máscara.
	movil := v.Ventana < ui.CorteMD
	var cuerpo fyne.CanvasObject
	if movil {
		izq := container.New(ui.FilaAuto{Hueco: tema.Espacio(1)},
			cerrar, ParrafoEn(strconv.Itoa(n), tema.TextoSM, ui.SemiNegrita, "text", v.Variante))
		medio := filaDeLado(container.New(ui.FilaAuto{Hueco: tema.Espacio(1)}, acciones...), "surface-raised", v.Variante, d.Afuera)
		der := container.New(ui.FilaAuto{Hueco: tema.Espacio(1)}, filete(v), tirar)
		cuerpo = container.New(&filaBarraMovil{hueco: tema.Espacio(1), izq: izq, medio: medio, der: der}, izq, medio, der)
	} else {
		hijos := []fyne.CanvasObject{
			cerrar,
			ParrafoEn(cuantas, tema.TextoSM, ui.Medio, "text", v.Variante),
		}
		if n > 0 {
			pesan := i18n.FormatBytes(v.T.Locale(), float64(l.Bytes))
			if l.Todas && l.Parcial {
				pesan += " · " + v.Traduce("gallery.selectedLoaded")
			}
			hijos = append(hijos, ParrafoEn(pesan, tema.TextoXS, ui.Normal, "text-muted", v.Variante))
		}
		// El recuento lleva `mr-auto`: lo que le sigue va empujado a la derecha.
		derecha := len(hijos)
		hijos = append(hijos, acciones...)
		hijos = append(hijos, filete(v), tirar)
		cuerpo = container.New(ui.FilaAuto{Hueco: tema.Espacio(1), Derecha: derecha, Partir: true, SaltoFila: tema.Espacio(1)}, hijos...)
	}
	return conSombra(tema.SombraSM, tema.RadioMD, recuadro(v, "surface-raised", "border", tema.RadioMD,
		ui.Margen{Izq: tema.Espacio(2), Der: tema.Espacio(2), Arr: tema.Espacio(1.5), Abj: tema.Espacio(1.5)}, cuerpo))
}

// filaBarraMovil fija el cierre y el número a la izquierda, la papelera a la derecha, y
// reparte lo que sobre en el centro para la tira desplazable de acciones.
type filaBarraMovil struct {
	hueco           float32
	izq, medio, der fyne.CanvasObject
}

var _ fyne.Layout = (*filaBarraMovil)(nil)

func (f *filaBarraMovil) MinSize([]fyne.CanvasObject) fyne.Size {
	mi, mm, md := f.izq.MinSize(), f.medio.MinSize(), f.der.MinSize()
	return fyne.NewSize(mi.Width+f.hueco+mm.Width+f.hueco+md.Width, max(mi.Height, mm.Height, md.Height))
}

func (f *filaBarraMovil) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	mi, md := f.izq.MinSize(), f.der.MinSize()
	f.izq.Move(fyne.NewPos(0, (t.Height-mi.Height)/2))
	f.izq.Resize(fyne.NewSize(mi.Width, mi.Height))
	xDer := max(t.Width-md.Width, mi.Width+f.hueco)
	f.der.Move(fyne.NewPos(xDer, (t.Height-md.Height)/2))
	f.der.Resize(fyne.NewSize(md.Width, md.Height))
	xMed := mi.Width + f.hueco
	anchoMed := max(xDer-f.hueco-xMed, 0)
	mm := f.medio.MinSize()
	f.medio.Move(fyne.NewPos(xMed, (t.Height-mm.Height)/2))
	f.medio.Resize(fyne.NewSize(anchoMed, mm.Height))
}

// menuDeAlbumes son los del servidor si hay marcada alguna suya y los cifrados si hay
// alguna cifrada: una foto no cabe en el álbum de la otra clase.
func menuDeAlbumes(v Vista, l Lote, suyos albumesDelMenu, reintentar func()) []fyne.CanvasObject {
	var elems []fyne.CanvasObject
	seccion := func(ic iconos.Icono, nuevo string, alNuevo func(), albumes albumesDelMenu, alElegir func(api.Album)) {
		if len(elems) > 0 {
			elems = append(elems, ui.NuevoSeparadorMenu())
		}
		if alNuevo != nil {
			elems = append(elems, ui.NuevoElementoMenu(v.Traduce(nuevo), iconos.Mas, alNuevo))
		}
		filas := filasDeAlbumes(v, albumes, reintentar, func(a api.Album) *ui.ElementoMenu {
			return ui.NuevoElementoMenu(a.Rotulo(), ic, func() { alElegir(a) })
		})
		if alNuevo != nil && len(filas) > 0 {
			elems = append(elems, ui.NuevoSeparadorMenu())
		}
		elems = append(elems, filas...)
	}
	if l.Suyas > 0 && l.AlAnyadirA != nil {
		seccion(iconos.Ninguno, "gallery.newAlbum", l.AlNuevoAlbum, suyos, l.AlAnyadirA)
	}
	if l.Cifradas > 0 && l.AlAnyadirACifrado != nil {
		seccion(iconos.Candado, "gallery.encrypted.newAlbum", l.AlNuevoCifrado, albumesDelMenu{Lista: l.Cifrados}, l.AlAnyadirACifrado)
	}
	return elems
}

// masAcciones es «Más acciones»: invertir y lo que solo vale para las fotos del servidor.
func masAcciones(v Vista, l Lote) []fyne.CanvasObject {
	elems := []fyne.CanvasObject{ui.NuevoElementoMenu(v.Traduce("gallery.invertSelection"), iconos.Intercambiar, l.AlInvertir)}
	poner := func(clave string, ic iconos.Icono, al func(), vale bool) {
		if al != nil {
			e := ui.NuevoElementoMenu(v.Traduce(clave), ic, al)
			e.Inerte = !vale || l.EnCurso != ""
			elems = append(elems, e)
		}
	}
	if l.AlGirar != nil {
		elems = append(elems, ui.NuevoSeparadorMenu())
	}
	poner("viewer.rotate", iconos.Rotar, l.AlGirar, l.Suyas > 0)
	poner("gallery.copySettings", iconos.Copias, l.AlCopiar, l.Suyas == 1)
	if l.HayAjustes {
		poner("gallery.pasteSettings", iconos.Clip, l.AlPegar, l.Suyas > 0)
		poner("gallery.pasteSettingsAll", iconos.Recorte, l.AlPegarTodo, l.Suyas > 0)
	}
	poner("gallery.tagSelected", iconos.Etiqueta, l.AlEtiquetar, l.Suyas > 0 && l.Describiendo == "")
	poner("gallery.compare", iconos.DosPaginas, l.Comparar, l.Suyas >= 2 && l.Suyas <= topeComparar)
	if l.AlDescribir != nil {
		elems = append(elems, ui.NuevoSeparadorMenu())
	}
	poner("gallery.describeSelected", iconos.Texto, l.AlDescribir, l.Suyas > 0 && l.Describiendo == "")
	// El mismo icono que «Fotos parecidas» en el visor: es la misma pregunta.
	poner("gallery.moreLikeThese", iconos.Imagen, l.AlParecidas, l.Suyas > 0)
	if l.AlQuitar != nil && l.AlTirar != nil {
		elems = append(elems, ui.NuevoSeparadorMenu())
		e := ui.NuevoElementoMenu(v.Traduce("viewer.delete"), iconos.Papelera, l.AlTirar)
		e.Peligro, e.Inerte = true, l.Suyas+l.Cifradas == 0 || l.EnCurso != ""
		elems = append(elems, e)
	}
	return elems
}

// ---- Los mandos de cada pantalla ----

// teselasDe son los datos de una rejilla que se puede seleccionar fuera de la galería.
func (a *App) teselasDe(alAbrir func(api.Photo)) Galeria {
	m := a.marcas()
	return Galeria{
		EnSeleccion: m.seleccion != nil, Seleccion: m.seleccion,
		AlAbrir: alAbrir, AlAlternar: a.alternar, AlMantener: a.empezarSeleccion,
		AlSeleccionar: a.entrarEnSeleccion, AlSalir: a.salirDeSeleccion,
		Afuera: func() fyne.Scrollable { return a.scroll },
	}
}

// loteComun es lo que la barra lleva en las tres: cuántas, lo que pesan y qué corre.
func (a *App) loteComun(lista []api.Photo) Lote {
	m := a.marcas()
	l := Lote{
		Todas: len(lista) > 0 && todasMarcadas(lista, m.seleccion), AlTodas: a.seleccionarTodo, AlInvertir: a.invertirSeleccion,
		AlDescargar: a.descargarSeleccion,
	}
	for _, f := range lista {
		if !m.seleccion[f.ID] {
			continue
		}
		l.Bytes += f.SizeBytes
		if EsCifrada(f.ID) {
			l.Cifradas++
		} else {
			l.Suyas++
		}
	}
	if m.enCurso != nil {
		l.EnCurso = m.enCurso.accion
	}
	if len(m.seleccion) > 0 {
		valor, _ := planFavoritas(lista, m.seleccion)
		l.QuitarFavoritas = !valor
	}
	return l
}

// conAjustes añade girar, copiar y pegar ajustes, etiquetar y comparar.
func (a *App) conAjustes(l Lote) Lote {
	l.AlEtiquetar, l.Comparar = a.etiquetarSeleccion, a.compararSeleccion
	l.HayAjustes = a.ajustes != nil
	l.AlGirar, l.AlCopiar = a.girarSeleccion, a.copiarAjustes
	l.AlPegar = func() { a.pegarEnSeleccion(false) }
	l.AlPegarTodo = func() { a.pegarEnSeleccion(true) }
	return l
}

func (a *App) loteDeGaleria(linea []api.Photo) Lote {
	if a.g.seleccion == nil {
		return Lote{}
	}
	l := a.conAjustes(a.loteComun(linea))
	l.Parcial = !a.g.fin
	l.ClaveAlbum = "albums.addTo"
	l.PedirAlbumes, l.AlNuevoAlbum, l.AlAnyadirA = a.conAlbumes, a.albumDeLaSeleccion, a.anyadirSeleccionA
	l.Cifrados, l.AlAnyadirACifrado = a.albumesCifrados(), a.cifradasAlAlbum
	l.AlNuevoCifrado = func() { a.nuevoAlbumCifrado(nil, a.cifradasAlAlbum) }
	l.AlFavoritas = a.favoritasDeLaSeleccion
	l.AlDescribir, l.AlParecidas = a.describirSeleccion, a.parecidasALaSeleccion
	l.AlParar = func() { a.g.parar = true }
	if a.g.lote != nil {
		l.Describiendo = a.v.T.T("gallery.describing", i18n.Vars{"done": a.g.lote[0], "total": a.g.lote[1]})
	}
	if a.ofreceGaleria() {
		l.AlSistema = a.guardarSeleccionEnSistema
		l.ClaveSistema, _ = a.DestinoGaleria.claves()
	}
	l.AlTirar = a.tirarSeleccion
	return l
}

func (a *App) loteDelAlbum() Lote {
	l := a.conAjustes(a.loteComun(a.visiblesDelAlbum()))
	l.ClaveAlbum, l.PedirAlbumes, l.AlAnyadirA = "album.moveTo", a.sinAlbum(a.uno.id), a.pasarSeleccionA
	l.AlFavoritas = a.favoritasDeLaSeleccion
	l.AlQuitar = a.quitarSeleccionDelAlbum
	return l
}

func (a *App) loteDePapelera() Lote {
	l := a.loteComun(a.pap.fotos)
	l.AlDescargar = nil
	l.AlRestaurar, l.AlPurgar = a.restaurarSeleccion, a.purgarSeleccion
	return l
}

func (a *App) loteDelAlbumCifrado(fotos []api.Photo) Lote {
	l := a.loteComun(fotos)
	l.AlFavoritas, l.AlQuitar, l.AlTirar = a.favoritasDeLaSeleccion, a.quitarDelAlbumCifrado, a.tirarSeleccion
	return l
}

// albumesCifrados son los de la bóveda, para el menú de la barra.
func (a *App) albumesCifrados() []api.Album {
	out := make([]api.Album, len(a.cif.indice.Albumes))
	for i, al := range a.cif.indice.Albumes {
		out[i] = api.Album{ID: al.ID, Title: al.Titulo}
	}
	return out
}
