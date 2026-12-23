// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"path/filepath"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// # Filtrar por tipo
//
// `lib/tipos.ts` de la web: carpetas, documentos, PDF, imágenes o vídeo y audio, sobre
// lo que la carpeta ya tiene cargado. Es lo que se hace con la vista cuando se busca
// «aquel PDF» sin recordar el nombre. Va en el cliente porque el Drive vive en la
// bóveda: el servicio no ve los ficheros, así que no puede filtrarlos. La web lo tenía
// desde el 2026-11-25 y aquí faltaba (`drive-filtro-tipo` en el registro de paridad).
//
// El tipo sale del `content_type` y, si no lo trae, de la extensión. Los MISMOS casos
// que la web, en `testdata/tipos.json` (`tipos.test.ts` los lee de ahí).

// FiltroTipo es uno de los botones de la fila de filtros. Los valores son los de la web.
type FiltroTipo string

const (
	FiltroTodo       FiltroTipo = "todo"
	FiltroCarpetas   FiltroTipo = "carpetas"
	FiltroDocumentos FiltroTipo = "documentos"
	FiltroPDF        FiltroTipo = "pdf"
	FiltroImagenes   FiltroTipo = "imagenes"
	FiltroMedia      FiltroTipo = "media"
	// tipoOtros no es un filtro: es lo que no cae en ninguno (un .zip, un .exe).
	tipoOtros FiltroTipo = "otros"
)

// FiltrosTipo son los botones, en el orden en que se pintan (`FILTROS_TIPO`).
var FiltrosTipo = []FiltroTipo{FiltroTodo, FiltroCarpetas, FiltroDocumentos, FiltroPDF, FiltroImagenes, FiltroMedia}

// rotuloTipo es la clave de catálogo de cada botón (`ROTULO_TIPO` de PrivateFileBrowser).
var rotuloTipo = map[FiltroTipo]string{
	FiltroTodo:       "files.type.all",
	FiltroCarpetas:   "files.type.folders",
	FiltroDocumentos: "files.type.documents",
	FiltroPDF:        "files.type.pdf",
	FiltroImagenes:   "files.type.images",
	FiltroMedia:      "files.type.media",
}

// Las extensiones de cada tipo, las de las expresiones de `lib/tipos.ts`.
var (
	extImagen = conjunto("png", "jpg", "jpeg", "gif", "webp", "svg", "heic", "heif", "avif", "bmp", "tif", "tiff")
	extMedia  = conjunto("mp4", "m4v", "mov", "mkv", "webm", "avi", "mp3", "wav", "flac", "ogg", "oga", "m4a", "opus", "aac")
	extDoc    = conjunto("doc", "docx", "odt", "rtf", "txt", "md", "pages", "xls", "xlsx", "ods", "csv", "numbers",
		"ppt", "pptx", "odp", "key", "sytue-doc", "sytue-sheet", "sytue-slides")
	// mimeDoc es `MIME_DOC`: trozos del content-type que dicen «documento».
	mimeDoc = []string{"officedocument", "opendocument", "msword", "ms-excel", "ms-powerpoint", "rtf", "csv"}
)

func conjunto(xs ...string) map[string]bool {
	m := make(map[string]bool, len(xs))
	for _, x := range xs {
		m[x] = true
	}
	return m
}

// colaNombre es lo que va detrás del último punto, en minúsculas: la `$` de las
// expresiones de la web. No es `Extension`, que deja fuera `sytue-doc` por el guion.
func colaNombre(nombre string) string {
	i := strings.LastIndexByte(nombre, '.')
	if i < 0 || i == len(nombre)-1 {
		return ""
	}
	return strings.ToLower(nombre[i+1:])
}

// FiltroDe es el tipo de un elemento para el filtro (`tipoDe` de la web); "otros" no cae
// en ninguno.
func FiltroDe(el Elemento) FiltroTipo {
	if el.Carpeta {
		return FiltroCarpetas
	}
	ct := strings.ToLower(el.Tipo)
	ext := colaNombre(el.Nombre)
	switch {
	case ct == "application/pdf" || ext == "pdf":
		return FiltroPDF
	case strings.HasPrefix(ct, "image/") || extImagen[ext]:
		return FiltroImagenes
	case strings.HasPrefix(ct, "video/") || strings.HasPrefix(ct, "audio/") || extMedia[ext]:
		return FiltroMedia
	case esMimeDoc(ct) || extDoc[ext]:
		return FiltroDocumentos
	}
	return tipoOtros
}

func esMimeDoc(ct string) bool {
	if strings.HasPrefix(ct, "text/") {
		return true
	}
	for _, m := range mimeDoc {
		if strings.Contains(ct, m) {
			return true
		}
	}
	return false
}

// FiltrarPorTipo es lo que deja ver un filtro, en el orden en que llegó. «Todo» (o
// ninguno) no quita nada y devuelve la misma lista.
func FiltrarPorTipo(els []Elemento, f FiltroTipo) []Elemento {
	if f == "" || f == FiltroTodo {
		return els
	}
	out := make([]Elemento, 0, len(els))
	for _, el := range els {
		if FiltroDe(el) == f {
			out = append(out, el)
		}
	}
	return out
}

// ---- La fila de filtros ----

// filtrando dice si hay un filtro puesto.
func (e *Explorador) filtrando() bool { return e.Tipo != "" && e.Tipo != FiltroTodo }

// Visibles es lo que se ve con el filtro puesto: todo, si no hay. Es lo que pintan la
// lista y la rejilla y sobre lo que cuentan la selección y la vista previa.
func (e *Explorador) Visibles() []Elemento {
	els := FiltrarPorTipo(e.Elementos, e.Tipo)
	if !e.afinando() {
		return els
	}
	ahora := time.Now()
	out := make([]Elemento, 0, len(els))
	for _, el := range els {
		mirar := el
		mirar.Ruta = filepath.ToSlash(el.Ruta) // en Sytue Office es la del disco
		if e.Afinado.Pasa(mirar, e.RutaAqui, ahora) {
			out = append(out, el)
		}
	}
	return out
}

// afinando dice si hay algún filtro de búsqueda puesto (busqueda.go).
func (e *Explorador) afinando() bool { return e.EnBusqueda && e.Afinado.Puesto() }

// rotulosAfinar son los de cada fecha y cada tamaño, en el orden en que se ofrecen.
var (
	rotuloFecha  = []string{"files.search.date.any", "recent.group.today", "files.search.date.week", "files.search.date.month", "files.search.date.year"}
	rotuloTamano = []string{"files.search.size.any", "files.search.size.small", "files.search.size.medium", "files.search.size.large"}
)

// filaAfinar es la fila de filtros de una búsqueda: cuándo cambió, cuánto ocupa y si solo
// en la carpeta abierta. Nil fuera de una búsqueda.
func (e *Explorador) filaAfinar() fyne.CanvasObject {
	if !e.EnBusqueda || e.AlAfinar == nil {
		return nil
	}
	selector := func(rotulo string, claves, valores []string, elegido string, poner func(*FiltroBusqueda, string)) *ui.Selector {
		opciones := make([]string, len(claves))
		for i, k := range claves {
			opciones[i] = e.t(k)
		}
		s := ui.NuevoSelector(opciones, func(i int) {
			f := e.Afinado
			poner(&f, valores[i])
			e.AlAfinar(f)
		}).Con(ui.CampoSM)
		s.Elegida, s.Rotulo = max(slices.Index(valores, elegido), 0), rotulo
		return s
	}
	hijos := []fyne.CanvasObject{
		selector(e.t("files.search.date"), rotuloFecha, FechasBusqueda, e.Afinado.Fecha, func(f *FiltroBusqueda, x string) { f.Fecha = x }),
		selector(e.t("files.col.size"), rotuloTamano, TamanosBusqueda, e.Afinado.Tamano, func(f *FiltroBusqueda, x string) { f.Tamano = x }),
	}
	if e.RutaAqui != "" && e.RutaAqui != "/" {
		variante := ui.Fantasma
		if e.Afinado.Aqui {
			variante = ui.Secundario
		}
		hijos = append(hijos, ui.NuevoBoton(e.t("files.search.here"), func() {
			f := e.Afinado
			f.Aqui = !f.Aqui
			e.AlAfinar(f)
		}).Con(variante, ui.TallaSM))
	}
	if e.Afinado.Puesto() {
		hijos = append(hijos, ui.NuevoBoton(e.t("files.search.clearFilters"), func() { e.AlAfinar(FiltroBusqueda{}) }).Con(ui.Fantasma, ui.TallaSM))
	}
	return container.New(ui.FilaAuto{Hueco: tema.Espacio(2), Derecha: len(hijos), Partir: true, SaltoFila: tema.Espacio(2)}, hijos...)
}

// conFiltros dice si se pinta la fila: con algo cargado, o con un filtro puesto aunque
// no deje nada (para poder quitarlo). Como la web: `items.length > 0 || tipo !== 'todo'`.
func (e *Explorador) conFiltros() bool {
	return e.AlFiltrar != nil && ((e.Fase == Exito && len(e.Elementos) > 0) || e.filtrando() || e.afinando())
}

// franjaFiltros es la fila «Todo / Carpetas / Documentos / PDF / Imágenes / Vídeo y
// audio» bajo la cabecera: `flex gap-1 px-4 pb-3 max-sm:overflow-x-auto sm:flex-wrap`
// de PrivateFileBrowser.tsx, con el elegido en secundario y los demás fantasma, de talla
// `xs`. Por debajo de `sm` (640 px) va en una tira deslizable; desde `sm` envuelve.
func (e *Explorador) franjaFiltros(v tema.Variante) fyne.CanvasObject {
	botones := make([]fyne.CanvasObject, 0, len(FiltrosTipo))
	actual := e.Tipo
	if actual == "" {
		actual = FiltroTodo
	}
	var elegido fyne.CanvasObject
	for _, f := range FiltrosTipo {
		variante := ui.Fantasma
		if f == actual {
			variante = ui.Secundario
		}
		b := ui.NuevoBoton(e.t(rotuloTipo[f]), func() {
			if e.AlFiltrar != nil {
				e.AlFiltrar(f)
			}
		}).Con(variante, ui.TallaXS)
		if f == actual {
			elegido = b
		}
		botones = append(botones, b)
	}
	var contenido fyne.CanvasObject
	if e.Ventana > 0 && e.Ventana < ui.CorteSM {
		tira := ui.NuevaTiraDeslizable(ui.MedidaBoton("", ui.TallaXS, 0).Height, HuecoFiltros, botones...)
		tira.AnchoPropio = true
		tira.Difuminar = fondoDifuminado()
		// La franja se rehace al filtrar, con una tira nueva: sin esto, «Vídeo y audio»
		// desaparecía detrás del difuminado justo al elegirlo.
		tira.Elegido = elegido
		contenido = tira
	} else {
		contenido = container.New(ui.FilaAuto{
			Hueco: HuecoFiltros, Derecha: len(botones), Partir: true, SaltoFila: HuecoFiltros,
		}, botones...)
	}
	if afinar := e.filaAfinar(); afinar != nil {
		contenido = container.New(ui.Columna{Hueco: tema.Espacio(2)}, afinar, contenido)
	}
	fondo := canvas.NewRectangle(tema.Color(ui.FondoHoja(), v))
	return container.New(&filaFiltros{ventana: e.Ventana, contenido: contenido}, fondo, contenido)
}

// fondoDifuminado es el token en que se funde el borde de la tira: el color de la hoja
// (ui.FondoHoja), pero con un nombre que exista en las DOS formas. La tira lo busca en
// cada colocación, también después de cambiar de Marco a Carril y antes de repintar, y
// `sheet-bg` no existe en Carril: el recorrido de rotación entraba en pánico. En Marco
// la hoja es `bg` en claro y oscuro, y `surface` con el cromo «papel».
func fondoDifuminado() string {
	if tema.EsMarco() && tema.EsPapel() {
		return "surface"
	}
	return "bg"
}

// HuecoFiltros es el `gap-1` entre los botones, MargenFiltros el `px-4` y AbajoFiltros el
// `pb-3` de la fila (`flex gap-1 px-4 pb-3 max-sm:overflow-x-auto sm:flex-wrap` de
// PrivateFileBrowser.tsx). ArribaFiltros la separa de la raya de la cabecera.
var (
	HuecoFiltros  = tema.Espacio(1)
	MargenFiltros = tema.Espacio(4)
	AbajoFiltros  = tema.Espacio(3)
	ArribaFiltros = tema.Espacio(2)
)

// filaFiltros coloca la fila de filtros con `px-4`, su hueco arriba y `pb-3`. Implementa
// `AltoCon` para que `ui.Pila` reserve el alto de todas las filas cuando envuelve desde `sm`.
type filaFiltros struct {
	ventana   float32
	contenido fyne.CanvasObject
	ancho     float32
}

func (f *filaFiltros) AltoCon(_ []fyne.CanvasObject, ancho float32) float32 {
	if ancho <= 0 {
		return ArribaFiltros + f.contenido.MinSize().Height + AbajoFiltros
	}
	return ArribaFiltros + ui.AltoA(f.contenido, max(ancho-2*MargenFiltros, 0)) + AbajoFiltros
}

func (f *filaFiltros) MinSize([]fyne.CanvasObject) fyne.Size {
	ancho := f.ancho
	if ancho <= 0 {
		ancho = f.ventana
	}
	return fyne.NewSize(0, f.AltoCon(nil, ancho))
}

func (f *filaFiltros) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	f.ancho = t.Width
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(t)
	w := max(t.Width-2*MargenFiltros, 0)
	h := ui.AltoA(f.contenido, w)
	f.contenido.Move(fyne.NewPos(MargenFiltros, ArribaFiltros))
	f.contenido.Resize(fyne.NewSize(w, h))
}

// vacioFiltro es el estado de un filtro que no deja nada: lo dice y ofrece «Todo», como
// el `EmptyState` de la web con el dibujo de la búsqueda vacía.
func (e *Explorador) vacioFiltro(v tema.Variante) fyne.CanvasObject {
	if e.afinando() {
		x := ui.NuevoVacio(e.t("files.search.filteredEmpty"), "")
		x.Ilustracion = ilustracion(iconos.VacioBusqueda, v)
		x.Accion = ui.NuevoBoton(e.t("files.search.clearFilters"), func() { e.AlAfinar(FiltroBusqueda{}) }).Con(ui.Secundario, ui.TallaSM)
		return centrar(x, v)
	}
	x := ui.NuevoVacio(e.t("files.type.empty"), "")
	x.Ilustracion = ilustracion(iconos.VacioBusqueda, v)
	if e.AlFiltrar != nil {
		x.Accion = ui.NuevoBoton(e.t("files.type.all"), func() { e.AlFiltrar(FiltroTodo) }).Con(ui.Secundario, ui.TallaSM)
	}
	return centrar(x, v)
}

// filtrarPorTipo pone el filtro de la fila. La selección se suelta, como al buscar:
// algo marcado que el filtro esconde es como se tira a la papelera lo que no se ve. Y la
// lista vuelve arriba, que lo de antes ya no está donde estaba.
func (p *Pantalla) filtrarPorTipo(f FiltroTipo) {
	e := p.explor
	if f == FiltroTodo {
		f = ""
	}
	if e.Tipo == f {
		return
	}
	e.Tipo = f
	clear(e.Seleccion)
	p.ancla = -1
	e.AlPrincipio()
	p.Repintar()
}
