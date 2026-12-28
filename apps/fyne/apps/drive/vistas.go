// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package drive

import (
	"net/url"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # Lo común de las secciones
//
// La cabecera, los estados de error y el pie de carga de lo que no es una carpeta de «Mi
// unidad». «Recientes» y «Favoritos» van en el explorador (plana.go).

// metaSeccion son el glifo y las CLAVES de cada vista plana (`SECTION_META`).
type metaSeccion struct {
	glifo                                                   string
	icono                                                   iconos.Icono
	titulo, subtitulo, error, vacioTitulo, vacioDescripcion string
}

var metaSecciones = map[Seccion]metaSeccion{
	Recientes: {
		glifo: glifoReloj, titulo: "recent.title", subtitulo: "recent.subtitle",
		error: "recent.errorTitle", vacioTitulo: "recent.emptyTitle", vacioDescripcion: "recent.emptyBody",
	},
	Favoritos: {
		icono: iconos.DriveEstrella, titulo: "favorites.title", subtitulo: "favorites.subtitle",
		error: "favorites.errorTitle", vacioTitulo: "favorites.emptyTitle", vacioDescripcion: "favorites.emptyBody",
	},
}

// cabeceraSeccion es el `SectionHeader` con el glifo de 18 de la sección.
func cabeceraSeccion(tr *i18n.Translator, titulo, subtitulo string, glifo *iconos.Dibujo) *ui.CabeceraApp {
	cab := ui.NuevaCabeceraApp(tr.T(titulo, nil))
	cab.Subtitulo = tr.T(subtitulo, nil)
	cab.Icono = glifo.Objeto()
	return cab
}

// subtituloDeSeccion es el renglón de ayuda de la cabecera de «Recientes», «Destacados»
// y la Papelera, que va desde `sm:` (`<span class="max-sm:hidden">` en la web): en el
// teléfono no cabe —se quedaba en «Los archivos que has subido o modificado hace p…»— y
// la cabecera es una sola fila con el glifo y el título. `ventana` a 0 es el escritorio.
func subtituloDeSeccion(ventana float32, texto string) string {
	if ventana > 0 && ventana < ui.CorteSM {
		return ""
	}
	return texto
}

// glifoSeccion pinta el glifo de la cabecera: 18 y `text-muted` (la caja del icono de
// SectionHeader es `text-text-muted`).
func glifoSeccion(cuerpo string, icono iconos.Icono, v tema.Variante) *iconos.Dibujo {
	if cuerpo != "" {
		return glifoCon(cuerpo, ui.GlifoMenu, tema.Color("text-muted", v))
	}
	return iconos.Trazo(icono, ui.GlifoMenu, "text-muted", v)
}

// metaPlana es la línea de debajo del nombre: «Carpeta» o el tamaño, la fecha si la
// hay.
func metaPlana(tr *i18n.Translator, l i18n.Locale, el Elemento) string {
	meta := Tamano(l, el.Tamano)
	if el.Carpeta {
		meta = tr.T("files.folder", nil)
	}
	if f := Fecha(l, el.Modificado); f != "" {
		meta += " · " + f
	}
	return meta
}

// UbicacionDe es `locationOf`: el nombre de la carpeta que contiene la ruta, o «Mi
// unidad» si cuelga de la raíz.
func UbicacionDe(tr *i18n.Translator, ruta string) string {
	var partes []string
	for s := range strings.SplitSeq(ruta, "/") {
		if s != "" {
			partes = append(partes, s)
		}
	}
	if len(partes) <= 1 {
		return tr.T("nav.myDrive", nil)
	}
	if d, err := url.PathUnescape(partes[len(partes)-2]); err == nil {
		return d
	}
	return partes[len(partes)-2]
}

// problemaVista son los estados de error de una vista plana: la sesión caducada con su
// botón de entrar, el permiso, la falta de red, y el fallo con su reintento.
func problemaVista(tr *i18n.Translator, f Fase, claveError string, reintentar func(), v tema.Variante) *ui.Vacio {
	var x *ui.Vacio
	switch f {
	case SinSesion:
		x = ui.NuevoVacio(tr.T("files.error.sessionTitle", nil), tr.T("files.error.sessionBody", nil))
		x.Accion = ui.NuevoBoton(tr.T("files.error.sessionCta", nil), reintentar).Con(ui.Primario, ui.TallaSM)
	case Prohibida:
		x = ui.NuevoVacio(tr.T("forbidden.title", nil), tr.T("forbidden.description", nil))
	case SinConexion:
		x = ui.NuevoVacio(tr.T("offline.status", nil), tr.T("offline.description", nil))
		x.Ilustracion = iconos.Trazo(iconos.Nube, 40, "text-subtle", v).Objeto()
		return x
	case Cargando, Exito, Vacia, Fallo:
		x = ui.NuevoVacio(tr.T(claveError, nil), tr.T("files.error.network", nil))
		x.Accion = ui.NuevoBoton(tr.T("files.retry", nil), reintentar).Con(ui.Secundario, ui.TallaSM)
	}
	x.Ilustracion = iconos.Trazo(iconos.Aviso, 40, "danger-text", v).Objeto()
	return x
}

// pieCargarMas es el centinela del final: `flex justify-center px-4 py-4` con «Cargar
// más» (fantasma, sm) o la rueda de 16 y «Cargando más…» mientras llega. El botón existe
// aunque la lista pida sola la página siguiente: con el teclado no hay desplazamiento que
// la dispare.
func pieCargarMas(tr *i18n.Translator, cargando bool, alPulsar func(), v tema.Variante) fyne.CanvasObject {
	var dentro fyne.CanvasObject
	if cargando {
		r := ui.NuevaRueda(LadoRuedaSubida, "text-subtle", v)
		r.Rotulo = tr.T("files.loadingMore", nil)
		texto := ui.Texto(tr.T("files.loadingMore", nil), tema.TextoSM, ui.Normal, tema.Color("text-subtle", v))
		dentro = container.New(ui.Fila{Hueco: tema.Espacio(2)}, r, texto)
	} else {
		dentro = ui.NuevoBoton(tr.T("files.loadMore", nil), alPulsar).Con(ui.Fantasma, ui.TallaSM)
	}
	return container.New(ui.Margen{Izq: tema.Espacio(4), Arr: tema.Espacio(4), Der: tema.Espacio(4), Abj: tema.Espacio(4)},
		container.NewCenter(dentro))
}

// listaPlana apila las filas dentro del `px-3 pb-6 max-sm:px-1` de la lista.
type listaPlana struct{ ventana float32 }

var _ fyne.Layout = listaPlana{}

func (listaPlana) MinSize(objs []fyne.CanvasObject) fyne.Size {
	alto := PieLista
	for _, o := range objs {
		alto += o.MinSize().Height
	}
	return fyne.NewSize(0, alto)
}

func (l listaPlana) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	y := float32(0)
	canalon := canalonLista(l.ventana)
	ancho := max(t.Width-2*canalon, 0)
	for _, o := range objs {
		h := o.MinSize().Height
		o.Move(fyne.NewPos(canalon, y))
		o.Resize(fyne.NewSize(ancho, h))
		y += h
	}
}

// ---- «Documentos» ----

// # «Documentos»
//
// `DocumentsView`: los documentos de Sytue Docs vistos desde Drive, porque un documento
// no vive en ninguna carpeta y lo creado con «Nuevo → Documento» desaparecía de la vista.
// De solo lectura a propósito: renombrar o borrar un documento son cosas de Docs.
//
// Su cabecera NO es `SectionHeader`: va escrita a mano con `px-4 py-3`, el título en
// `text-base font-semibold` y un buscador de `sm:w-64` que filtra EN EL SERVICIO, con el
// mismo rebote de 300 ms que el explorador.

// Documento es una fila de «Documentos».
type Documento struct {
	ID, Titulo string
	Tipo       api.DocKind
	Cambiado   time.Time
}

// VistaDocumentos es la sección «Documentos».
type VistaDocumentos struct {
	tr  *i18n.Translator
	loc i18n.Locale

	Fase       Fase
	Documentos []Documento
	Consulta   string
	Ventana    float32
	// Ahora es desde cuándo se cuenta el «hace 5 min»; se inyecta para el guardián.
	Ahora time.Time

	AlAbrir      func(Documento)
	AlBuscar     func(string)
	AlReintentar func()

	buscador    *ui.Entrada
	desplazable *container.Scroll
}

// NuevaVistaDocumentos crea la vista en su estado inicial: cargando.
func NuevaVistaDocumentos(tr *i18n.Translator) *VistaDocumentos {
	return &VistaDocumentos{tr: tr, loc: tr.Locale()}
}

// Medidas de la cabecera de «Documentos».
const (
	// RellenoXDocs y RellenoYDocs son el `px-4 py-3`, y HuecoDocs su `gap-3`.
	RellenoXDocs float32 = 4 * 0.25 * tema.Rem
	RellenoYDocs float32 = 3 * 0.25 * tema.Rem
	HuecoDocs    float32 = 3 * 0.25 * tema.Rem
	// AnchoBuscadorDocs es el `sm:w-64`.
	AnchoBuscadorDocs float32 = 64 * 0.25 * tema.Rem
)

// glifoDeTipo es el glifo del tipo de documento (los tres comparten encuadre).
func glifoDeTipo(k api.DocKind) iconos.Icono {
	switch k {
	case api.DocSheet:
		return iconos.DriveHoja
	case api.DocSlides:
		return iconos.DrivePresentacion
	case api.DocText:
	}
	return iconos.DriveDocumento
}

func claveDeTipo(k api.DocKind) string {
	switch k {
	case api.DocSheet:
		return "docs.kind.spreadsheet"
	case api.DocSlides:
		return "docs.kind.presentation"
	case api.DocText:
	}
	return "docs.kind.document"
}

// Objeto arma la vista.
func (d *VistaDocumentos) Objeto(v tema.Variante) fyne.CanvasObject {
	return container.New(Pila{Elastico: 1}, d.cabecera(v), d.cuerpo(v))
}

func (d *VistaDocumentos) cabecera(v tema.Variante) fyne.CanvasObject {
	if d.buscador == nil {
		b := ui.NuevaEntrada(d.tr.T("docs.search", nil))
		b.Busqueda = true
		b.PonerTexto(d.Consulta)
		b.AlCambiar(func(s string) {
			if d.AlBuscar != nil {
				d.AlBuscar(s)
			}
		})
		d.buscador = b
	}
	glifo := iconos.Trazo(iconos.DriveFichero, ui.GlifoMenu, "text-muted", v)
	titulo := ui.Texto(d.tr.T("docs.title", nil), tema.TextoBase, ui.SemiNegrita, tema.Color("text", v))
	sub := ui.Texto(d.tr.T("docs.subtitle", nil), tema.TextoSM, ui.Normal, tema.Color("text-muted", v))
	c := &cabeceraDocs{glifo: glifo, titulo: titulo, sub: sub, completoTitulo: titulo.Text, completoSub: sub.Text, buscador: d.buscador, ventana: d.Ventana}
	return container.New(c, canvas.NewRectangle(tema.Color("border", v)), glifo.Objeto(), titulo, sub, d.buscador)
}

// cabeceraDocs coloca la cabecera de «Documentos». Por debajo de `sm` el buscador es
// `w-full` y baja a su propia línea (`flex-wrap`).
type cabeceraDocs struct {
	glifo       *iconos.Dibujo
	titulo, sub *canvas.Text
	// completoTitulo y completoSub son los textos enteros: Layout recorta desde ellos y
	// no desde lo que pintó la vez anterior, que a un ancho estrecho ya iba recortado.
	completoTitulo, completoSub string
	buscador                    *ui.Entrada
	ventana                     float32
}

var _ fyne.Layout = (*cabeceraDocs)(nil)

func (c *cabeceraDocs) estrecha() bool { return c.ventana > 0 && c.ventana < ui.CorteSM }

func (c *cabeceraDocs) MinSize([]fyne.CanvasObject) fyne.Size {
	texto := tema.TextoBase.Linea + tema.TextoSM.Linea
	campo := c.buscador.MinSize().Height
	if c.estrecha() {
		return fyne.NewSize(0, 2*RellenoYDocs+texto+HuecoDocs+campo+tema.Borde)
	}
	return fyne.NewSize(0, 2*RellenoYDocs+max(texto, campo)+tema.Borde)
}

func (c *cabeceraDocs) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(0, t.Height-tema.Borde))
	objs[0].Resize(fyne.NewSize(t.Width, tema.Borde))
	texto := tema.TextoBase.Linea + tema.TextoSM.Linea
	campo := c.buscador.MinSize().Height
	linea := max(texto, campo)
	if c.estrecha() {
		linea = texto
	}
	x := RellenoXDocs
	c.glifo.Colocar(x, RellenoYDocs+(linea-ui.GlifoMenu)/2, ui.GlifoMenu)
	x += ui.GlifoMenu + HuecoDocs
	derecha := t.Width - RellenoXDocs
	if c.estrecha() {
		c.buscador.Move(fyne.NewPos(RellenoXDocs, RellenoYDocs+texto+HuecoDocs))
		c.buscador.Resize(fyne.NewSize(max(t.Width-2*RellenoXDocs, 0), campo))
	} else {
		c.buscador.Move(fyne.NewPos(derecha-AnchoBuscadorDocs, RellenoYDocs+(linea-campo)/2))
		c.buscador.Resize(fyne.NewSize(AnchoBuscadorDocs, campo))
		derecha -= AnchoBuscadorDocs + HuecoDocs
	}
	cabe := max(derecha-x, 0)
	y := RellenoYDocs + (linea-texto)/2
	ui.Truncar(c.titulo, c.completoTitulo, tema.TextoBase, ui.SemiNegrita, cabe)
	ui.ColocarTexto(c.titulo, tema.TextoBase, x, y)
	ui.Truncar(c.sub, c.completoSub, tema.TextoSM, ui.Normal, cabe)
	ui.ColocarTexto(c.sub, tema.TextoSM, x, y+tema.TextoBase.Linea)
}

// FilasEsqueletoDocs son las cinco filas del esqueleto de «Documentos».
const FilasEsqueletoDocs = 5

func (d *VistaDocumentos) cuerpo(v tema.Variante) fyne.CanvasObject {
	switch d.Fase {
	case Cargando:
		return d.esqueleto(v)
	case Vacia:
		titulo, desc := "docs.emptyTitle", "docs.emptyBody"
		if strings.TrimSpace(d.Consulta) != "" {
			titulo, desc = "docs.emptyQueryTitle", "docs.emptyQueryBody"
		}
		x := ui.NuevoVacio(d.tr.T(titulo, nil), d.tr.T(desc, nil))
		x.Ilustracion = ilustracion(iconos.VacioDrive, v)
		return centrar(x, v)
	case SinSesion:
		x := ui.NuevoVacio(d.tr.T("files.error.sessionTitle", nil), d.tr.T("docs.sessionBody", nil))
		x.Accion = ui.NuevoBoton(d.tr.T("files.error.sessionCta", nil), d.AlReintentar).Con(ui.Primario, ui.TallaSM)
		x.Ilustracion = iconos.Trazo(iconos.Aviso, 40, "danger-text", v).Objeto()
		return centrar(x, v)
	case Fallo:
		x := ui.NuevoVacio(d.tr.T("docs.errorTitle", nil), d.tr.T("docs.errorBody", nil))
		x.Accion = ui.NuevoBoton(d.tr.T("files.retry", nil), d.AlReintentar).Con(ui.Secundario, ui.TallaSM)
		x.Ilustracion = iconos.Trazo(iconos.Aviso, 40, "danger-text", v).Objeto()
		return centrar(x, v)
	case Prohibida, SinConexion:
		return centrar(problemaVista(d.tr, d.Fase, "docs.errorTitle", d.AlReintentar, v), v)
	case Exito:
	}
	filas := make([]fyne.CanvasObject, 0, len(d.Documentos))
	ahora := d.Ahora
	if ahora.IsZero() {
		ahora = time.Now()
	}
	for _, doc := range d.Documentos {
		f := NuevaFilaPlana(doc.Titulo)
		f.Glifo = iconos.Trazo(glifoDeTipo(doc.Tipo), LadoGlifoDoc, "text-muted", v)
		f.Meta, f.MetaDocs = d.tr.T(claveDeTipo(doc.Tipo), nil), true
		f.Derecha = i18n.FormatTimeAgo(d.loc, doc.Cambiado, ahora)
		documento := doc
		f.AlAbrir = func() {
			if d.AlAbrir != nil {
				d.AlAbrir(documento)
			}
		}
		filas = append(filas, f)
	}
	contenido := container.New(listaPlana{ventana: d.Ventana}, filas...)
	if d.desplazable == nil {
		d.desplazable = container.NewVScroll(contenido)
	} else {
		ui.Reponer(d.desplazable, contenido)
	}
	return container.NewStack(canvas.NewRectangle(tema.Color(ui.FondoHoja(), v)), d.desplazable)
}

// esqueleto son las cinco filas de carga, las comunes (`SkeletonRows`): la tesela de 36
// —la misma que la fila de verdad, así que al llegar los documentos nada salta— y una
// raya, con el filete de cada fila, dentro del `px-3` de la lista.
func (d *VistaDocumentos) esqueleto(v tema.Variante) fyne.CanvasObject {
	filas := ui.NuevasFilasEsqueleto(FilasEsqueletoDocs, ui.DelanteroTesela, 1)
	filas.Margen, filas.Filete = canalonLista(d.Ventana), true
	return container.NewStack(canvas.NewRectangle(tema.Color(ui.FondoHoja(), v)), container.NewVScroll(filas))
}
