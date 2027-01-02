// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/editor"
	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

/*
La CINTA de CertiPDF (`pdf/Barra.tsx`): una fila con la salida, el cajón y las seis
pestañas, y debajo los grupos de la pestaña abierta.

Era una barra única de 415 px con catorce herramientas, seis colores, el grosor, la
paginación, el zoom y seis diálogos, todo a la vez. Ahora son pestañas por el mismo
motivo que en el editor: en un programa con sesenta acciones lo que ahorra tiempo no es
tenerlas a la vista, es saber dónde mirar.

De la cinta del editor, `Barra.tsx` importa EXACTAMENTE una cosa: `RibbonGroup`. Aquí
igual: [editor.NuevoGrupo] y nada más. Las pestañas NO son las del editor —aquellas son
`text-sm` con subrayado; estas, `text-xs` con la esquina de arriba redondeada y el fondo
de la banda en la abierta— y los botones tampoco (`h-8`/`h-7` con `rounded-md`).
*/

// Herramienta es la del puntero sobre el documento. Son las de `Barra.tsx`.
type Herramienta uint8

// Las herramientas, en el orden de `HERRAMIENTAS`.
const (
	Mano Herramienta = iota
	Resaltar
	ResaltarZona
	Subrayar
	Ondular
	Tachar
	Reemplazar
	Insertar
	Nota
	Lapiz
	Goma
	Rectangulo
	Elipse
	Linea
	Flecha
	Polilinea
	Poligono
	Nube
	Medida
	Perimetro
	Area
	Angulo
	Diametro
	Radio
	RadioDeArco
	AreaDeCirculo
	Volumen
	TextoLibre
	Llamada
	Sello
	AdjuntoEnPagina
	Enlazar
	PonerMultimedia
	PonerVisto
	PonerAspa
	PonerPunto
	PonerAro
	PonerRaya
	CampoNuevo
	Recorte
	EditarImagenes
	EditarObjetos
	EditarTexto
	Censura
	// MarcarArticulo no va en la cinta: se coge desde la lista de artículos.
	MarcarArticulo
	// Ampliar no toca nada: su botón está con los del zoom.
	Ampliar
	// Calibrar traza una línea de referencia para calcular la escala del plano.
	Calibrar
)

// herramienta es la fila de la tabla `HERRAMIENTAS` de la web: su clave y su glifo.
type herramienta struct {
	id    Herramienta
	clave string
	icono iconos.Icono
}

// herramientas es `HERRAMIENTAS` de `Barra.tsx`, con el MISMO glifo en cada fila.
var herramientas = []herramienta{
	{Mano, "pdf.tool.hand", iconos.Mano},
	{Resaltar, "pdf.tool.highlight", iconos.Rotulador},
	// Lo que no es texto: un trozo de un plano, una foto, un escaneo.
	{ResaltarZona, "pdf.tool.highlightArea", iconos.ResaltarZona},
	{Subrayar, "pdf.tool.underline", iconos.Subrayado},
	{Ondular, "pdf.tool.squiggle", iconos.Ondulado},
	{Tachar, "pdf.tool.strike", iconos.Tachado},
	{Reemplazar, "pdf.tool.replaceText", iconos.ReemplazarTexto},
	{Insertar, "pdf.tool.insertText", iconos.InsertarTexto},
	{Nota, "pdf.tool.note", iconos.Comentario},
	{Lapiz, "pdf.tool.pen", iconos.Lapiz},
	{Goma, "drawing.tool.eraser", iconos.Ninguno}, // su glifo, en glifoPropio
	{Rectangulo, "pdf.tool.rect", iconos.Cuadrado},
	{Elipse, "pdf.tool.ellipse", iconos.Circulo},
	{Linea, "pdf.tool.line", iconos.Linea},
	{Flecha, "pdf.tool.arrow", iconos.FlechaArribaDerecha},
	{Polilinea, "pdf.tool.polyline", iconos.Polilinea},
	{Poligono, "pdf.tool.polygon", iconos.Poligono},
	{Nube, "pdf.tool.cloud", iconos.Nube},
	{Medida, "pdf.tool.measure", iconos.Regla},
	{Perimetro, "pdf.tool.perimeter", iconos.Perimetro},
	{Area, "pdf.tool.area", iconos.Area},
	{Angulo, "pdf.tool.angle", iconos.Angulo},
	{Diametro, "pdf.tool.diameter", iconos.Diametro},
	{Radio, "pdf.tool.radius", iconos.Radio},
	{RadioDeArco, "pdf.tool.arcRadius", iconos.RadioDeArco},
	{AreaDeCirculo, "pdf.tool.circleArea", iconos.AreaDeCirculo},
	{Volumen, "pdf.tool.volume", iconos.Volumen},
	{TextoLibre, "pdf.tool.text", iconos.Texto},
	{Llamada, "pdf.tool.callout", iconos.Llamada},
	{Sello, "pdf.tool.stamp", iconos.Sello},
	// Un fichero en la página: el clip de Foxit y Acrobat. Es un comentario más.
	{AdjuntoEnPagina, "pdf.tool.attach", iconos.Clip},
	{Enlazar, "pdf.tool.link", iconos.Enlace},
	{PonerMultimedia, "pdf.tool.media", iconos.Video},
	{PonerVisto, "pdf.mark.check", iconos.Tic},
	{PonerAspa, "pdf.mark.cross", iconos.Cerrar},
	{PonerPunto, "pdf.mark.dot", iconos.Ninguno},
	{PonerAro, "pdf.mark.circle", iconos.Ninguno},
	{PonerRaya, "pdf.mark.line", iconos.Menos},
	{CampoNuevo, "pdf.tool.field", iconos.CampoDeFormulario},
	{Recorte, "pdf.tool.snapshot", iconos.Recorte},
	// Los textos, las imágenes y las formas del propio documento, no un comentario encima.
	{EditarTexto, "pdf.tool.block", iconos.Texto},
	{EditarImagenes, "pdf.tool.image", iconos.Imagen},
	{EditarObjetos, "pdf.tool.objects", iconos.Formas},
	{Censura, "pdf.tool.redact", iconos.Censura},
}

// glifoPropio es el de las que no lo tienen en el catálogo común; nil, el de las demás.
func glifoPropio(h Herramienta) *iconos.Dibujo {
	tinta := tema.Color("text", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	switch h {
	case Goma:
		return iconos.TrazoEdConTinta(iconos.EdEraser, iconos.TallaSM, tinta)
	case Calibrar:
		return iconos.TrazoEdConTinta(iconos.EdRegla, iconos.TallaSM, tinta)
	case PonerPunto:
		return iconos.TrazoDeRutaRelleno("M12 8a4 4 0 1 0 0 8 4 4 0 0 0 0-8Z", iconos.TallaSM, tinta)
	case PonerAro:
		return iconos.TrazoDeRuta("M12 5a7 7 0 1 0 0 14 7 7 0 0 0 0-14Z", iconos.TallaSM, tinta)
	default:
		return nil
	}
}

// PestanaCinta es una de las seis de la cinta.
type PestanaCinta uint8

// Las seis, en el orden en que se usan a lo largo de un documento.
const (
	PestInicio PestanaCinta = iota
	PestAnotar
	PestFormulario
	PestOrganizar
	PestFirmar
	PestVer
)

// rotuloPestana es la clave de catálogo del rótulo de cada pestaña (`PESTANAS`).
var rotuloPestana = map[PestanaCinta]string{
	PestInicio:     "ribbon.tab.home",
	PestAnotar:     "pdf.ribbon.tab.annotate",
	PestFormulario: "pdf.ribbon.tab.form",
	PestOrganizar:  "pdf.menu.organize",
	// «Firmar» y no «Proteger» (orden del dueño, 2026-10-16): firmar es a lo que se viene
	// a CertiPDF. El rótulo es el del botón «Firmar», como «Organizar» es el del suyo;
	// `pdf.menu.protect` sigue nombrando el botón de la contraseña, que sí protege.
	PestFirmar: "pdf.menu.sign",
	PestVer:    "ribbon.tab.view",
}

// enPestana es `EN_PESTANA`: qué herramientas viven en cada pestaña.
//
// Censurar vive en Firmar, con la contraseña, y no junto al resaltador: es lo ÚNICO de la
// cinta que DESTRUYE contenido.
var enPestana = map[PestanaCinta][]Herramienta{
	PestInicio:     {Mano, Resaltar, ResaltarZona, Subrayar, Ondular, Tachar, Reemplazar, Insertar, Nota},
	PestAnotar:     {Lapiz, Goma, Rectangulo, Elipse, Linea, Flecha, Polilinea, Poligono, Nube, TextoLibre, Llamada, Sello, AdjuntoEnPagina, Enlazar, PonerMultimedia},
	PestFormulario: {CampoNuevo, Recorte},
	// Lo que cambia el contenido de las páginas, con las marcas de agua y los encabezados.
	PestOrganizar: {EditarTexto, EditarImagenes, EditarObjetos},
	PestFirmar:    {Censura},
	PestVer:       nil,
}

// medir y masMedidas son `MEDIR` y `MAS_MEDIDAS`: las de medir, en su grupo de «Anotar» con la escala
// del plano, y las de su menú.
var (
	medir      = []Herramienta{Medida, Perimetro, Area}
	masMedidas = []Herramienta{Angulo, Diametro, Radio, RadioDeArco, AreaDeCirculo, Volumen}
)

// ColorAnotacion es uno de los seis de la paleta de anotación (`COLORES`).
type ColorAnotacion struct {
	// Hex es el color tal cual lo escribe la web: es el que va DENTRO del PDF.
	Hex   string
	Clave string
}

// ColoresAnotacion son los seis de `COLORES`, en su orden.
var ColoresAnotacion = []ColorAnotacion{
	{"#f9b923", "pdf.color.amber"},
	{"#22c55e", "pdf.color.green"},
	{"#3b82f6", "pdf.color.blue"},
	{"#ef4444", "pdf.color.red"},
	{"#a855f7", "pdf.color.violet"},
	{"#111827", "pdf.color.ink"},
}

// Traductor es lo que la cinta necesita del catálogo.
type Traductor func(clave string) string

// Ajuste es cómo se calcula el zoom: al ancho, a la página o a mano.
type Ajuste uint8

// Los de `visor.ts`. El cero es «al ancho», que es con el que nace; AjusteContenido es al ancho de lo
// que tiene la página, sin sus márgenes.
const (
	AjusteAncho Ajuste = iota
	AjustePagina
	AjusteContenido
	AjusteLibre
)

// Barra es la cinta entera. Sus campos son las props de `BarraHerramientas`: la
// pantalla los pone antes de componer.
type Barra struct {
	t      Traductor
	activa PestanaCinta
	// Herramienta es la seleccionada.
	Herramienta Herramienta
	// trazos es con qué dibuja cada herramienta, y suelta, que tras comentar se vuelve a la mano.
	trazos trazos
	suelta bool
	// Escala es la del plano que se mide, 1:Escala, como se escribe.
	Escala            string
	AlCambiarEscala   func(string)
	AlConfirmarEscala func()
	// PuedeAnotar sale de los permisos del documento.
	PuedeAnotar bool
	// PuedeImprimir también: con él a false «Imprimir» sale apagado y con el motivo.
	PuedeImprimir bool
	// SinImpresion quita «Imprimir»: el móvil no tiene cadena de impresión que pedir y
	// un botón que no hace nada es peor que no tenerlo.
	SinImpresion bool

	// Lo de «Ver»: página, zoom y lectura.
	Pagina, Total int
	// Rotulos es cómo se llama cada página; nil si es por su número.
	Rotulos []string
	// AlNoEncontrar recibe lo que se ha escrito como página y no es ninguna.
	AlNoEncontrar func(escrito string)
	Zoom          float64
	Ajuste        Ajuste
	DosPaginas    bool
	// EnColumna: el zoom es el tamaño de la letra, y lo que es de la página dibujada no hace
	// nada.
	EnColumna bool
	Leyendo   bool
	// Trabajando es la rueda del final de la fila (`pdf.working`) y apaga los botones
	// de los diálogos. Progreso es el texto que la acompaña desde `sm:` (ui.CorteSM).
	Trabajando bool
	Progreso   string
	// DesdeDrive cambia el rótulo de la salida: vuelve a la carpeta y no al Hub.
	DesdeDrive bool
	// SinPedirFirma quita «Pedir firma»: sin servidor no hay a quién mandarle la petición
	// (la edición local).
	SinPedirFirma bool
	// PanelAbierto es el `aria-expanded` del botón del cajón.
	PanelAbierto bool

	// Portal es donde se pintan las pistas de sus botones, fuera del desplazador que las
	// recortaría. Nil: junto al botón.
	Portal *fyne.Container

	// AlCambiar lo llama la cinta cuando algo suyo cambia. Puede ser nil.
	AlCambiar func()
	// AlPulsarDialogo lo llama un botón de texto de Organizar o Firmar.
	AlPulsarDialogo func(d Dialogo)
	AlIrA           func(n int)
	AlZoom          func(delta float64)
	AlPonerZoom     func(zoom float64)
	AlAjuste        func(a Ajuste)
	AlDosPaginas    func(bool)
	AlLeer          func()
	AlVolver        func()
	AlPanel         func(abierto bool)
	// AlBuscar es buscar una función por su nombre. Nil: no hay dónde, y el botón no sale.
	AlBuscar func()
	// AlDescargar y AlImprimir son «Descargar» e «Imprimir» del grupo «Documento». Nil:
	// el botón no sale.
	AlDescargar, AlImprimir func()
	// AlCompartir lleva el documento al menú Compartir del sistema, colgado de su botón. Nil:
	// el sistema no lo tiene, o no hay documento.
	AlCompartir func(fyne.CanvasObject)
	// AlDescargarTexto, AlResumen y AlCopiarPagina son el texto fuera del PDF: el del
	// documento entero, el resumen de los comentarios y el de la página que se mira.
	AlDescargarTexto, AlResumen, AlCopiarPagina func()
	// AlNuevo y AlAbrir son «Crear nuevo» y «Abrir un archivo» del grupo «Archivo»:
	// orden del dueño para los editores de Fyne (2026-09-23), que la cinta de la web no
	// tiene —allí se crea y se abre desde la portada—. Nil: el grupo no sale.
	AlNuevo, AlAbrir func()

	// pant es la pantalla que la lleva, de la que leen los botones de `cintavista.go`; nil
	// en una cinta suelta, que no los tiene.
	pant *Pantalla

	// porciento es el menú del zoom, que el ajuste cambia sin rehacer la cinta.
	porciento *Accion
	// Ancho es el de la ventana: por debajo de `md` los grupos no pintan rótulo y la
	// banda es más baja (`max-md:py-1`). Lo pone la pantalla antes de componer.
	Ancho float32
	// grupos son los de la última banda compuesta, para saber cuánto mide.
	grupos []*editor.Grupo

	// tiraBanda y tiraPestanas son las dos tiras de la última cinta compuesta, y abierta, el
	// botón de su pestaña. La banda es la de bandaDe.
	tiraBanda, tiraPestanas *ui.DesplazaLado
	abierta                 *pestanaBarra
	bandaDe                 PestanaCinta
	// xBanda y xPestanas son lo que estaban deslizadas antes de rehacerla, y traida, la
	// pestaña que ya se trajo a la vista y en qué ancho (trasComponer).
	xBanda, xPestanas float32
	traida            struct {
		pestana PestanaCinta
		ancho   float32
	}
}

// md es el `md:` de Tailwind medido con la raíz de 16: 768 px de ventana.
const md float32 = 768

// Dialogo es uno de los seis diálogos de la cinta (`type Dialogo` en `Paneles.tsx`).
type Dialogo uint8

// Los seis.
const (
	SinDialogo Dialogo = iota
	DialogoOrganizar
	DialogoHerramientas
	DialogoCapas
	DialogoComparar
	DialogoProteger
	DialogoFirmar
	DialogoPedirFirma
	DialogoVersiones
	// DialogoCartera es «Crear → Portfolio PDF» de Foxit.
	DialogoCartera
	// DialogoPaginas es el organizador (organizador.go); DialogoDividir y
	// DialogoRecomponer, los de recomponer.go; DialogoRotulos, rotulos.go; y
	// DialogoImagenes, imagenesdocumento.go; DialogoResumen, resumencomentarios.go; DialogoRecuento, recuento.go;
	// DialogoTransiciones, transiciones.go; DialogoExportar, exportara.go.
	DialogoPaginas
	DialogoDividir
	DialogoRecomponer
	DialogoRotulos
	DialogoImagenes
	DialogoResumen
	DialogoRecuento
	DialogoTransiciones
	DialogoExportar
	// DialogoEnImagenes es el mismo, con PNG ya elegido.
	DialogoEnImagenes
	// DialogoAcciones es el de las acciones por lotes (acciones.go).
	DialogoAcciones
	// DialogoCopiaDeImprenta es el paso de una acción; suelta, sale del panel «Imprenta».
	DialogoCopiaDeImprenta
)

// Las medidas de `Barra.tsx`, con raíz de16px.
var (
	// ladoSalida es el `h-9 w-9` de la salida y del botón del cajón.
	ladoSalida = tema.Espacio(9)
	// margenFila es el `px-1 pt-1` de la fila de arriba y el `gap-1` entre sus piezas.
	margenFila = tema.Espacio(1)
	// pestanaPXBarra y pestanaPYBarra son el `px-3 py-1.5` de una pestaña.
	pestanaPXBarra = tema.Espacio(3)
	pestanaPYBarra = tema.Espacio(1.5)
	// rellenoCintaY es el `py-0.5` de la banda; el `px-1` y el `gap-1` son margenFila.
	rellenoCintaY = tema.Espacio(0.5)
)

// AltoFilaBarra es la fila de arriba: su `pt-1` y la salida de `h-9` (o 44 en táctil),
// que es lo más alto que lleva (las pestañas van centradas).
func AltoFilaBarra() float32 { return margenFila + ui.SueloTactil(ladoSalida) }

// AltoGrupoBarra es un `RibbonGroup` a su alto natural: `pt-1.5`, la fila de `min-h-11`,
// el `gap-0.5`, el rótulo con `leading-none` y el `pb-1`. En el editor la banda tiene
// alto fijo y el grupo lo llena; aquí la banda mide lo que mide el grupo.
func AltoGrupoBarra() float32 {
	return editor.ArribaGrupo + editor.AltoFilaGrupo + editor.HuecoControl + editor.AltoRotuloGrupo + editor.AbajoGrupo
}

// AltoBarra es lo que ocupa la cinta cuando sus grupos caben sin encogerse: la fila, la
// banda con su `py-0.5` y el `border-b`.
func AltoBarra() float32 {
	return AltoFilaBarra() + AltoGrupoBarra() + 2*rellenoCintaY + tema.Borde
}

// Alto es lo que ocupa la cinta con sus grupos: una sola fila por grupo, más baja por
// debajo de `md` (`max-md:py-1` sin rótulos, como `RibbonGroup` sin `BandaDesplegada`).
func (b *Barra) Alto() float32 {
	_, alto := repartoBanda(b.grupos)
	return AltoFilaBarra() + alto + 2*rellenoCintaY + tema.Borde
}

// repartoBanda es la banda `overflow-x-auto` con `RibbonGroup` `shrink-0` en una sola
// fila (`BandaDesplegada = false` en `Barra.tsx`): cada grupo conserva su ancho natural
// sin envolver tampoco en el teléfono, y lo que no cabe se alcanza deslizando la banda.
func repartoBanda(grupos []*editor.Grupo) (anchos []float32, alto float32) {
	anchos = make([]float32, len(grupos))
	for i, g := range grupos {
		anchos[i] = editor.MedidaGrupo(g).Width
		// Por debajo de `md` el grupo no lleva rótulo (RibbonGroup) y la banda es más baja.
		alto = max(alto, editor.AltoGrupoEn(g, anchos[i]))
	}
	if alto == 0 {
		alto = AltoGrupoBarra()
	}
	return anchos, alto
}

// NuevaBarra monta la cinta con la pestaña de Inicio abierta, que es como nace.
func NuevaBarra(t Traductor) *Barra {
	b := &Barra{t: t, PuedeAnotar: true, PuedeImprimir: true, Zoom: 1, Escala: "1"}
	b.reiniciar()
	return b
}

// reiniciar la deja como nace, para otro documento: Inicio, la mano y lo que se recuerde de cada
// herramienta.
func (b *Barra) reiniciar() {
	b.activa, b.Herramienta, b.trazos, b.suelta = PestInicio, Mano, trazos{}, false
	b.tiraBanda, b.tiraPestanas, b.xBanda, b.xPestanas = nil, nil, 0, 0
	if b.pant != nil {
		b.trazos = leerTrazos(b.pant.leerGuardado(claveTrazos))
		b.suelta = b.pant.leerGuardado(claveSeguir) == sinSeguir
	}
}

// Elegir abre una pestaña.
func (b *Barra) Elegir(p PestanaCinta) {
	b.activa = p
	b.cambio()
}

func (b *Barra) cambio() {
	if b.AlCambiar != nil {
		b.AlCambiar()
	}
}

// Activa es la pestaña abierta.
func (b *Barra) Activa() PestanaCinta { return b.activa }

// Objeto compone la cinta: `border-border bg-surface flex flex-col border-b`.
//
// Los tres rellenos son `ui.Liso`, que resuelve su token al pintarse: con rectángulos
// resueltos aquí, la cinta y la tira de pestañas se quedaban en el tema en que se
// compusieron al cambiarlo en caliente.
func (b *Barra) Objeto() fyne.CanvasObject {
	// Una tira que no llegó a colocarse (la cinta oculta del modo lectura) no sabe dónde
	// estaba: vale lo de la anterior.
	if s := b.tiraBanda; s != nil && s.Size().Width > 0 {
		b.xBanda = s.X()
	}
	if s := b.tiraPestanas; s != nil && s.Size().Width > 0 {
		b.xPestanas = s.X()
	}
	if b.bandaDe != b.activa {
		b.xBanda = 0
	}
	banda := ui.NuevoLiso("bg-subtle")
	grupos, s := deslizableCon(b.bandaDeGrupos())
	b.tiraBanda, b.bandaDe = s, b.activa
	// La banda es el `<Toolbar>` que la web enmascara entero —fondo incluido— sobre el
	// `bg-surface` de la cinta.
	cinta := conMascara(container.New(ui.Margen{Izq: margenFila, Arr: rellenoCintaY, Der: margenFila, Abj: rellenoCintaY}, grupos), s, "surface")
	return container.New(pilaBarra{b: b},
		ui.NuevoLiso("surface"), ui.NuevoLiso("border"), banda,
		b.fila(), cinta)
}

// trasComponer deja las dos tiras de la cinta como estaban. La cinta se rehace entera con
// cada cambio, y elegir un color o una herramienta en un teléfono devolvía las dos al
// principio: lo que se acababa de pulsar y la pestaña abierta quedaban fuera de la vista. La
// banda de otra pestaña sí empieza por el principio, y la pestaña recién abierta se trae
// entera a la vista. Se llama con la cinta ya colocada.
func (b *Barra) trasComponer() {
	if b.tiraBanda == nil || b.tiraPestanas == nil || b.tiraPestanas.Size().Width <= 0 {
		return
	}
	b.tiraBanda.Mostrar(b.xBanda, b.tiraBanda.Size().Width)
	ancho := b.tiraPestanas.Size().Width
	b.tiraPestanas.Mostrar(b.xPestanas, ancho)
	if b.abierta != nil && (b.traida.pestana != b.activa || b.traida.ancho != ancho) {
		b.tiraPestanas.Mostrar(b.abierta.Position().X-ui.AnchoDifuminado, b.abierta.Size().Width+2*ui.AnchoDifuminado)
		b.traida.pestana, b.traida.ancho = b.activa, ancho
	}
}

// pilaBarra coloca [fondo, línea, banda, fila, cinta]: la fila arriba con su alto, la
// cinta debajo sobre la banda `bg-bg-subtle` y el `border-b` al pie.
type pilaBarra struct{ b *Barra }

func (p pilaBarra) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(max(objs[3].MinSize().Width, 0), p.b.Alto())
}

func (pilaBarra) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(t)
	objs[1].Move(fyne.NewPos(0, t.Height-tema.Borde))
	objs[1].Resize(fyne.NewSize(t.Width, tema.Borde))
	fila := AltoFilaBarra()
	cinta := t.Height - fila - tema.Borde
	objs[2].Move(fyne.NewPos(0, fila))
	objs[2].Resize(fyne.NewSize(t.Width, cinta))
	objs[3].Move(fyne.NewPos(0, 0))
	objs[3].Resize(fyne.NewSize(t.Width, fila))
	objs[4].Move(fyne.NewPos(0, fila))
	objs[4].Resize(fyne.NewSize(t.Width, cinta))
}

// fila es `flex items-center gap-1 px-1 pt-1`: la salida, el botón del cajón (solo en
// estrecho), la tira de pestañas y, al final, la rueda si se está trabajando.
func (b *Barra) fila() fyne.CanvasObject {
	rotulo := "pdf.back"
	if b.DesdeDrive {
		rotulo = "pdf.backToDrive"
	}
	salida := ui.EsAtras(botonBarra(iconos.ChevronIzquierda, b.t(rotulo), ladoSalida, 18, b.AlVolver))
	cajon := botonBarra(iconos.Menu, b.t("pdf.panel.title"), ladoSalida, 18, func() {
		if b.AlPanel != nil {
			b.AlPanel(!b.PanelAbierto)
		}
	})
	cajon.Pulsado = b.PanelAbierto
	pestanas := make([]fyne.CanvasObject, 0, 6)
	for p := PestInicio; p <= PestVer; p++ {
		q := p
		x := nuevaPestanaBarra(b.t(rotuloPestana[p]), p == b.activa, func() { b.Elegir(q) })
		if p == b.activa {
			b.abierta = x
		}
		pestanas = append(pestanas, x)
	}
	// Con su aviso, como la banda: a 390 la fila acababa justo en el hueco entre
	// «Organizar» y «Firmar», y nada decía que seguían dos pestañas más.
	desliza, s := deslizableCon(container.New(ui.Fila{Hueco: tema.Espacio(0.5)}, pestanas...))
	b.tiraPestanas = s
	tira := conMascara(desliza, s, "surface")
	var rueda fyne.CanvasObject = canvas.NewRectangle(color.Transparent)
	var progreso fyne.CanvasObject = canvas.NewRectangle(color.Transparent)
	if b.Trabajando {
		v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
		r := ui.NuevaRueda(16, "text-muted", v)
		if b.Progreso != "" {
			r.Rotulo = b.Progreso
			progreso = ui.NuevoRotulo(b.Progreso, tema.TextoXS, ui.Normal, "text-muted")
		} else {
			r.Rotulo = b.t("pdf.working")
		}
		rueda = r
	}
	var buscar fyne.CanvasObject = canvas.NewRectangle(color.Transparent)
	if b.AlBuscar != nil {
		// «Dime qué quieres hacer» de Foxit: lo de todas las pestañas, por su nombre.
		x := botonBarra(iconos.Buscar, b.t("pdf.functions.search"), ladoSalida, 18, b.AlBuscar)
		buscar = b.pista(x, x.Rotulo+" · "+ui.AtajoDelSistema("Ctrl+K"))
	}
	return container.New(&filaBarra{b: b}, b.pista(salida, salida.Rotulo), b.pista(cajon, cajon.Rotulo), tira, rueda, progreso, buscar)
}

// filaBarra coloca [salida, cajón, tira, rueda, progreso, buscar]. El cajón es `lg:hidden`, y
// `lg:` mide la VENTANA con el rem de 16: 1024. La fila ocupa la ventana entera de ancho,
// así que su propio ancho es el de la ventana.
type filaBarra struct{ b *Barra }

// Estrecho es `max-lg:`: por debajo de 1024 el panel es un cajón.
const Estrecho float32 = 1024

func (*filaBarra) MinSize(objs []fyne.CanvasObject) fyne.Size {
	lado := ui.SueloTactil(ladoSalida)
	return fyne.NewSize(2*margenFila+2*lado, AltoFilaBarra())
}

func (f *filaBarra) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	lado := ui.SueloTactil(ladoSalida)
	y := margenFila
	x := margenFila
	objs[0].Show()
	objs[0].Move(fyne.NewPos(x, y))
	objs[0].Resize(fyne.NewSize(lado, lado))
	x += lado + margenFila
	if t.Width < Estrecho {
		objs[1].Show()
		objs[1].Move(fyne.NewPos(x, y))
		objs[1].Resize(fyne.NewSize(lado, lado))
		// `mr-1` además del `gap-1`.
		x += lado + margenFila + margenFila
	} else {
		objs[1].Hide()
	}
	rueda := float32(0)
	if _, es := objs[3].(*ui.Rueda); es {
		conProgreso := t.Width >= ui.CorteSM && f.b != nil && f.b.Progreso != ""
		if conProgreso {
			pm := objs[4].MinSize()
			hueco := tema.Espacio(1.5)
			grupo := 16 + hueco + pm.Width
			xg := t.Width - tema.Espacio(2) - grupo
			objs[3].Move(fyne.NewPos(xg, y+(lado-16)/2))
			objs[3].Resize(fyne.NewSize(16, 16))
			objs[4].Show()
			objs[4].Move(fyne.NewPos(xg+16+hueco, y+(lado-pm.Height)/2))
			objs[4].Resize(pm)
			// `mr-2` y el `gap-1`.
			rueda = grupo + tema.Espacio(2) + margenFila
		} else {
			objs[4].Hide()
			// `mr-2` y el `gap-1`.
			rueda = 16 + tema.Espacio(2) + margenFila
			objs[3].Move(fyne.NewPos(t.Width-16-tema.Espacio(2), y+(lado-16)/2))
			objs[3].Resize(fyne.NewSize(16, 16))
		}
	} else {
		objs[4].Hide()
	}
	if _, es := objs[5].(*ui.Pista); es {
		// Delante de la rueda, con el `gap-1` de la fila.
		objs[5].Move(fyne.NewPos(t.Width-margenFila-rueda-lado, y))
		objs[5].Resize(fyne.NewSize(lado, lado))
		rueda += lado + margenFila
	}
	// `min-w-0` con `flex-1` detrás: la tira mide lo que sus pestañas y, si no caben, se
	// desliza.
	pestanas := contenidoDe(objs[2]).Width
	alto := objs[2].MinSize().Height
	ancho := min(pestanas, max(t.Width-x-margenFila-rueda, 0))
	objs[2].Move(fyne.NewPos(x, y+(lado-alto)/2))
	objs[2].Resize(fyne.NewSize(ancho, alto))
}

// bandaDeGrupos es la banda: los grupos de la pestaña abierta, con `gap-1`.
func (b *Barra) bandaDeGrupos() fyne.CanvasObject {
	grupos := make([]fyne.CanvasObject, 0, 4)

	if b.activa == PestInicio && (b.AlNuevo != nil || b.AlAbrir != nil) {
		var archivo []fyne.CanvasObject
		if b.AlNuevo != nil {
			archivo = append(archivo, b.botonAccion("list.new.heading", b.AlNuevo))
		}
		if b.AlAbrir != nil {
			archivo = append(archivo, b.botonAccion("list.new.open", b.AlAbrir))
		}
		grupos = append(grupos, editor.NuevoGrupo(b.t("file.menu"), archivo...))
	}
	// Lo primero de Firmar es firmar. Detrás, lo que protege el documento —quién lo abre y
	// qué se le puede hacer— y, la última, la censura: son los pasos con que se cierra un
	// documento antes de enviarlo.
	if b.activa == PestFirmar {
		firmas := []fyne.CanvasObject{b.botonDialogo("pdf.menu.sign", DialogoFirmar)}
		if !b.SinPedirFirma {
			firmas = append(firmas, b.botonDialogo("pdf.menu.requestSignature", DialogoPedirFirma))
		}
		grupos = append(grupos,
			editor.NuevoGrupo(b.t("pdf.panel.signatures"), firmas...),
			editor.NuevoGrupo(b.t("pdf.ribbon.group.security"),
				b.botonDialogo("pdf.menu.protect", DialogoProteger)))
	}
	if hs := enPestana[b.activa]; len(hs) > 0 {
		grupos = append(grupos, editor.NuevoGrupo(b.t("pdf.tools"), b.botonesDeHerramienta(hs)...))
		if b.activa == PestAnotar {
			medidas := append(b.botonesDeHerramienta(medir), b.menuDeMedidas(),
				b.pista(container.New(filaCentrada{hueco: tema.Espacio(1)},
					ui.NuevoRotulo("1 :", tema.TextoXS, ui.Normal, "text-muted"), b.campoDeEscala()), b.t("pdf.measure.scale")))
			medidas = append(medidas, b.controlesDeMedida()...)
			grupos = append(grupos, editor.NuevoGrupo(b.t("pdf.ribbon.group.measure"), medidas...))
		}
		if b.activa == PestFormulario {
			grupos = append(grupos, editor.NuevoGrupo(b.t("pdf.ribbon.group.marks"), b.botonesDeHerramienta(marcasDeRellenar)...))
		}
		if conTrazo(hs) {
			grupos = append(grupos, editor.NuevoGrupo(b.t("pdf.ribbon.group.stroke"),
				append([]fyne.CanvasObject{b.paleta(), b.controlDeGrosor()}, b.trazoLibre()...)...))
		}
	}

	switch b.activa {
	case PestOrganizar:
		grupos = append(grupos, editor.NuevoGrupo(b.t("pdf.ribbon.group.document"), b.botonesDeDocumento()...))
	case PestVer:
		grupos = append(grupos, b.gruposDeVer()...)
	case PestInicio, PestAnotar, PestFormulario, PestFirmar:
	}
	b.grupos = b.grupos[:0]
	for _, g := range grupos {
		if eg, ok := g.(*editor.Grupo); ok {
			eg.AlPrincipio = b.Ancho > 0 && b.Ancho < md
			b.grupos = append(b.grupos, eg)
		}
	}
	return container.New(bandaBarra{b: b}, grupos...)
}

// bandaBarra es flex items-stretch gap-1: grupos sin encoger por la suma de sus
// anchos, y todos al alto del más alto (ver repartoBanda).
type bandaBarra struct{ b *Barra }

func (l bandaBarra) MinSize(objs []fyne.CanvasObject) fyne.Size {
	anchos, alto := repartoBanda(l.b.grupos)
	var ancho float32
	for i, a := range anchos {
		if i > 0 {
			ancho += margenFila
		}
		ancho += a
	}
	return fyne.NewSize(ancho, alto)
}

func (l bandaBarra) Layout(objs []fyne.CanvasObject, _ fyne.Size) {
	anchos, alto := repartoBanda(l.b.grupos)
	var x float32
	for i, o := range objs {
		w := o.MinSize().Width
		if i < len(anchos) {
			w = anchos[i]
		}
		o.Move(fyne.NewPos(x, 0))
		o.Resize(fyne.NewSize(w, alto))
		x += w + margenFila
	}
}

// gruposDeVer son los tres grupos de la pestaña «Ver»: página, zoom y lectura.
func (b *Barra) gruposDeVer() []fyne.CanvasObject {
	anterior := botonSimple(iconos.ChevronIzquierda, b.t("pdf.page.prev"), func() { b.irA(b.Pagina - 1) })
	anterior.Inerte = b.Pagina <= 1
	siguiente := botonSimple(iconos.ChevronDerecha, b.t("pdf.page.next"), func() { b.irA(b.Pagina + 1) })
	siguiente.Inerte = b.Pagina >= b.Total

	// `border-border w-14 rounded-md border px-1.5 py-1 text-center text-xs tabular-nums`:
	// 23 de alto, no los 24 de la entrada `sm` de la suite.
	// ponytail: sin las flechas que Chromium pinta en un `type="number"` al pasar por
	// encima; se sube y se baja con los botones de al lado.
	campo := ui.NuevaEntrada("").ConPropia(ui.CampoPropio{
		MargenX: tema.Espacio(1.5), MargenY: tema.Espacio(1), Texto: tema.TextoXS, Borde: "border", Centrado: true, Tactil: true,
	})
	campo.Ancho = tema.Espacio(14)
	actual, de := strconv.Itoa(b.Pagina), "/ "+strconv.Itoa(b.Total)
	if b.Rotulos != nil {
		campo.Ancho = tema.Espacio(20)
		actual, de = rotuloDe(b.Rotulos, b.Pagina), fmt.Sprintf("(%d / %d)", b.Pagina, b.Total)
	}
	campo.PonerTexto(actual)
	// `onChange` de un `<input>`: salta al confirmar con Intro y al salir, si se ha tocado
	// —dos páginas se pueden llamar igual—. Y el campo es CONTROLADO (`value={pagina}`): lo
	// que no lleva a otra página vuelve a enseñar la actual.
	ir := func() {
		escrito := strings.TrimSpace(campo.Texto())
		campo.PonerTexto(actual)
		if escrito == "" || escrito == actual {
			return
		}
		if n, ok := paginaEscrita(escrito, b.Rotulos); !ok {
			b.alNoEncontrarla(escrito)
		} else if n != b.Pagina {
			b.irA(n)
		}
	}
	campo.AlTeclear = func(e *fyne.KeyEvent) bool {
		if e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter {
			ir()
			return true
		}
		return false
	}
	campo.AlEnfocar = func(dentro bool) {
		if !dentro {
			ir()
		}
	}
	pagina := container.New(filaCentrada{hueco: tema.Espacio(1)}, campo,
		ui.NuevoRotulo(de, tema.TextoXS, ui.Normal, "text-muted"))

	menos := botonSimple(iconos.Menos, b.t("pdf.zoom.out"), func() { b.zoom(-pasoZoom) })
	mas := botonSimple(iconos.Mas, b.t("pdf.zoom.in"), func() { b.zoom(pasoZoom) })
	ancho := botonSimple(iconos.AjustarAncho, b.t("pdf.zoom.width"), func() { b.ajuste(AjusteAncho) })
	ancho.FondoPulsado, ancho.Pulsado = "selected", b.Ajuste == AjusteAncho
	pag := botonSimple(iconos.AjustarPagina, b.t("pdf.zoom.page"), func() { b.ajuste(AjustePagina) })
	pag.FondoPulsado, pag.Pulsado = "selected", b.Ajuste == AjustePagina

	dos := botonSimple(iconos.DosPaginas, b.t("pdf.view.twoUp"), func() {
		if b.AlDosPaginas != nil {
			b.AlDosPaginas(!b.DosPaginas)
		}
	})
	dos.FondoPulsado, dos.Pulsado = "selected", b.DosPaginas
	ancho.Inerte, pag.Inerte, dos.Inerte = b.EnColumna, b.EnColumna, b.EnColumna
	leer := "pdf.speak.start"
	if b.Leyendo {
		leer = "pdf.speak.stop"
	}
	voz := botonSimple(iconos.Voz, b.t(leer), func() {
		if b.AlLeer != nil {
			b.AlLeer()
		}
	})
	voz.FondoPulsado, voz.Pulsado = "selected", b.Leyendo

	return []fyne.CanvasObject{
		editor.NuevoGrupo(b.t("pdf.ribbon.group.page"),
			append([]fyne.CanvasObject{b.conPista(anterior), pagina, b.conPista(siguiente)}, b.botonesDeRastro()...)...),
		editor.NuevoGrupo(b.t("pdf.ribbon.group.zoom"), append([]fyne.CanvasObject{
			b.conPista(menos), b.menuDeZoom(), b.conPista(mas), b.conPista(ancho), b.conPista(pag), b.botonDeRecuadro(),
		}, b.botonesDeLupa()...)...),
		editor.NuevoGrupo(b.t("pdf.ribbon.group.reading"), b.lectura(dos, voz)...),
		editor.NuevoGrupo(b.t("pdf.ribbon.group.rulers"), b.botonesDeReglas()...),
	}
}

// lectura son los mandos de «Lectura»: dos páginas, leer en voz alta y, si hay quien lo
// atienda, «Copiar el texto de la página».
func (b *Barra) lectura(dos, voz *ui.BotonIcono) []fyne.CanvasObject {
	out := append([]fyne.CanvasObject{b.conPista(dos), b.conPista(voz)}, b.botonesDeLectura()...)
	if b.AlCopiarPagina != nil {
		out = append(out, b.botonAccion("pdf.text.copyPage", b.AlCopiarPagina))
	}
	return out
}

// conPista es [Barra.pista] con el nombre del botón: el `title={titulo}` de `BotonSimple`.
func (b *Barra) conPista(bot *ui.BotonIcono) fyne.CanvasObject { return b.pista(bot, bot.Rotulo) }

func (b *Barra) irA(n int) {
	if b.AlIrA != nil {
		b.AlIrA(n)
	}
}

func (b *Barra) alNoEncontrarla(escrito string) {
	if b.AlNoEncontrar != nil {
		b.AlNoEncontrar(escrito)
	}
}

func (b *Barra) zoom(d float64) {
	if b.AlZoom != nil {
		b.AlZoom(d)
	}
}

func (b *Barra) ajuste(a Ajuste) {
	if b.AlAjuste != nil {
		b.AlAjuste(a)
	}
}

// botonBarra es un botón de solo icono de `Barra.tsx`: `rounded-md text-text
// hover:bg-bg-subtle`, `bg-selected` si está pulsado y al 40 % si está apagado.
//
// Al pulsarlo SUELTA el foco: casi todo lo que hace la cinta la rehace, y el botón viejo
// se quedaba enfocado fuera de la pantalla. Con algo enfocado Fyne no da las teclas
// sueltas a [Pantalla.Tecla], así que tras elegir una herramienta Escape no volvía a la
// mano, y tras «siguiente» Av Pág no pasaba de hoja; en la web el `keydown` del
// documento las oye igual.
// ponytail: quien va con el teclado vuelve a empezar el tabulador desde el principio,
// como con cualquier control que la cinta rehace; la web sigue desde el botón.
func botonBarra(i iconos.Icono, rotulo string, lado, icono float32, alPulsar func()) *ui.BotonIcono {
	var b *ui.BotonIcono
	b = ui.NuevoBotonIcono(i, rotulo, func() {
		soltarFoco(b)
		if alPulsar != nil {
			alPulsar()
		}
	})
	b.Lado, b.TamIcono, b.Radio = ui.SueloTactil(lado), icono, tema.Forma("radius-control")
	b.Trazo, b.TrazoEncima = "text", "text"
	b.FondoPulsado = ""
	return b
}

// soltarFoco se lo quita a ese control, si lo tiene.
func soltarFoco(o fyne.Focusable) {
	x, _ := o.(fyne.CanvasObject)
	if c := fyne.CurrentApp().Driver().CanvasForObject(x); c != nil && c.Focused() == o {
		c.Unfocus()
	}
}

// botonSimple es `BotonSimple`: `h-7 w-7` con el glifo a 15.
func botonSimple(i iconos.Icono, rotulo string, alPulsar func()) *ui.BotonIcono {
	return botonBarra(i, rotulo, tema.Espacio(7), 15, alPulsar)
}

// pista es el `title` de la web en un control de la cinta: debajo, en el portal.
// ponytail: la del navegador sale junto al puntero y con su retardo; esta es la Tooltip
// de la suite, centrada bajo el control a los 300 ms.
func (b *Barra) pista(o fyne.CanvasObject, texto string) fyne.CanvasObject {
	p := ui.NuevaPista(texto, o)
	p.Abajo, p.Portal = true, b.Portal
	return p
}

// botonesDeHerramienta son los botones de una pestaña, ya con el permiso aplicado.
func (b *Barra) botonesDeHerramienta(hs []Herramienta) []fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, 0, len(hs))
	for _, id := range hs {
		h, ok := buscarHerramienta(id)
		if !ok {
			continue
		}
		bloqueada := h.id != Mano && !b.PuedeAnotar
		rotulo := b.t(h.clave)
		// Lo que el documento PROHÍBE no se enseña deshabilitado a secas: su pista es el
		// MOTIVO, que es lo que evita que se pruebe tres veces (`title={motivo}`); el
		// nombre sigue siendo el de la herramienta, como el `aria-label` de la web.
		pista := rotulo
		if bloqueada {
			pista = b.t("pdf.blocked.annotate")
		} else if esMarca(h.id) {
			pista += ". " + b.t("pdf.mark.help")
		}
		id := h.id
		// `BotonHerramienta`: `h-8 w-8 rounded-md` con glifo de 16, y `bg-selected`
		// —NO `bg-accent`: en tema claro accent y accent-text son el mismo gris y la
		// herramienta activa salía como un cuadrado negro sin icono—.
		bot := botonBarra(h.icono, rotulo, ui.LadoIconoLG, iconos.TallaSM, func() {
			b.coger(id)
		})
		bot.Glifo = glifoPropio(h.id)
		bot.FondoPulsado = "selected"
		bot.Pulsado = b.Herramienta == h.id
		bot.Inerte = bloqueada
		objs = append(objs, b.pista(bot, pista))
	}
	return objs
}

// botonesDeDocumento es el grupo «Documento» de Organizar: los cinco diálogos y, detrás,
// lo que saca el documento de la app tal como está —con lo anotado ya aplicado—, que es
// donde la web pone «Descargar» e «Imprimir». Fuera de la cinta solo se llegaba a ellos
// con Ctrl+P o desde dentro de Firmar, que no es donde nadie los busca.
func (b *Barra) botonesDeDocumento() []fyne.CanvasObject {
	objs := append([]fyne.CanvasObject{b.botonDialogo("pdf.menu.organize", DialogoOrganizar)}, b.botonesDePaginas()...)
	objs = append(objs,
		// «Crear → Portfolio PDF» de Foxit: este documento y otros, tal cual.
		b.botonDialogo("pdf.menu.portfolio", DialogoCartera),
		b.botonDialogo("pdf.menu.tools", DialogoHerramientas),
		b.botonDialogo("pdf.menu.stamp", DialogoCapas),
		b.botonDialogo("pdf.menu.compare", DialogoComparar),
		// Volver a como estaba antes de un cambio: Drive guarda cada escritura.
		b.botonDialogo("pdf.menu.versions", DialogoVersiones),
	)
	if b.AlDescargar != nil {
		objs = append(objs, b.botonAccion("pdf.menu.download", b.AlDescargar))
	}
	if b.AlCompartir != nil {
		var o fyne.CanvasObject
		o = b.botonAccion("shell.os.share", func() { b.AlCompartir(o) })
		objs = append(objs, o)
	}
	if b.pant != nil {
		objs = append(objs, b.siSeCopia(b.botonDialogo("pdf.export.menu", DialogoExportar)))
	}
	// Tras «Descargar», como en la web: el texto, para pegarlo donde no cabe un PDF, y el
	// resumen de los comentarios, para mandarlo o archivarlo sin el documento.
	if b.AlDescargarTexto != nil {
		objs = append(objs, b.botonAccion("pdf.text.download", b.AlDescargarTexto))
	}
	if b.AlResumen != nil {
		objs = append(objs, b.botonAccion("pdf.comments.summary", b.AlResumen))
	}
	if b.AlImprimir != nil && !b.SinImpresion {
		imprimir := accionBarra(b.t("pdf.menu.print"), b.AlImprimir)
		imprimir.Inerte = b.Trabajando || !b.PuedeImprimir
		if b.PuedeImprimir {
			objs = append(objs, imprimir)
		} else {
			// Como las herramientas que el documento prohíbe: apagado y con el MOTIVO de
			// pista, para que no se pruebe tres veces.
			objs = append(objs, b.pista(imprimir, b.t("pdf.blocked.print")))
		}
	}
	return append(objs, b.botonesDeSacar()...)
}

// accionBarra es `BotonTexto` con el suelo táctil de `data-suelo-tactil` (44 px en dedo).
func accionBarra(texto string, f func()) *Accion {
	a := NuevaAccion(texto, f)
	if ui.EsTactil() {
		a.Alto = ui.SueloTactil(MedidaAccion(a).Height)
	}
	return a
}

// botonAccion es un `BotonTexto` que no abre un diálogo sino que hace algo.
func (b *Barra) botonAccion(clave string, f func()) fyne.CanvasObject {
	a := accionBarra(b.t(clave), f)
	a.Inerte = b.Trabajando
	return a
}

// botonDialogo es `BotonTexto`: `text-text hover:bg-bg-subtle rounded-md px-2 py-1.5
// text-xs font-medium`, apagado mientras se trabaja.
func (b *Barra) botonDialogo(clave string, d Dialogo) *Accion {
	a := accionBarra(b.t(clave), func() {
		if b.AlPulsarDialogo != nil {
			b.AlPulsarDialogo(d)
		}
	})
	a.Inerte = b.Trabajando
	return a
}

// El recorrido del grosor es el `min="1" max="12" step="1"` de `Barra.tsx`, y el valor
// de arranque el `useState(2)` de `PdfApp.tsx`.
const (
	GrosorMin        = 1
	GrosorMax        = 12
	GrosorPorDefecto = 2
)

// AnchoDeslizadorGrosor es w-16 del input type=range: 64 px con raíz de 16.
var AnchoDeslizadorGrosor = tema.Espacio(16)

// La paleta es UNA pieza del grupo, con su propio aire (`flex items-center gap-1.5
// px-0.5 pointer-coarse:gap-0 pointer-coarse:px-0` en `Barra.tsx`): a los 2 px del grupo
// las seis muestras se tocaban y la elegida, un 10 % mayor, pisaba a la de al lado. Con
// el dedo el aire lo pone la diana de 44 alrededor de la muestra de 24.
const ladoMuestraBarra float32 = 24

var (
	HuecoPaleta  = tema.Espacio(1.5) // gap-1.5 → 6
	MargenPaleta = tema.Espacio(0.5) // px-0.5 → 2
)

// paleta es la fila de las seis muestras.
func (b *Barra) paleta() fyne.CanvasObject {
	hueco, margen := HuecoPaleta, MargenPaleta
	if ui.EsTactil() {
		hueco, margen = 0, 0
	}
	return container.New(ui.Margen{Izq: margen, Der: margen},
		container.New(ui.Fila{Hueco: hueco}, b.muestrasDeColor()...))
}

// muestrasDeColor son los seis botones redondos de la paleta.
func (b *Barra) muestrasDeColor() []fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, 0, len(ColoresAnotacion))
	elegida := b.trazo().color
	for _, c := range ColoresAnotacion {
		tinta, ok := tokens.ParseColor(c.Hex)
		if !ok {
			continue
		}
		m := ui.NuevaMuestraColor(tinta, b.t(c.Clave), func() { b.ponerTrazo(cambioDeTrazo{Color: &c.Hex}) })
		// `h-[24px] w-[24px]`: el lado de CertiPDF es fijo, independiente del rem. En
		// táctil la muestra se queda en 24 centrada dentro de una diana de 44×44.
		m.Lado, m.Elegida = ladoMuestraBarra, elegida == c.Hex
		var obj fyne.CanvasObject = m
		if ui.EsTactil() {
			obj = nuevaDianaMuestra(m)
		}
		objs = append(objs, b.pista(obj, b.t(c.Clave)))
	}
	return objs
}

// dianaMuestra envuelve una muestra de 24×24 en una diana táctil de 44×44 sin hinchar el
// disco pintado (`grid h-[24px] w-[24px] place-items-center` bajo `data-suelo-tactil`).
// Solo atiende el toque en el margen exterior y delega en la muestra, para no duplicar
// parada de tabulador ni nombre accesible.
type dianaMuestra struct {
	widget.BaseWidget
	muestra *ui.MuestraColor
	// sin es por qué no enseña uno.
	sin sinMuestra
	// junta es la de una paleta que no se separa con el dedo (`SelectorDeColor`): el blanco
	// se reparte el hueco en vez de llegar a 44.
	junta bool
}

// sinMuestra es por qué una muestra no enseña un color: no lo lleva, y va tachada, o no es uno
// solo, y va con un guion.
type sinMuestra uint8

const (
	conColor sinMuestra = iota
	sinColor
	variosColores
)

func nuevaDianaMuestra(m *ui.MuestraColor) *dianaMuestra {
	d := &dianaMuestra{muestra: m}
	d.ExtendBaseWidget(d)
	return d
}

// Tapped delega en la muestra interior: pulsar en cualquier punto de la diana de 44×44
// elige el color.
func (d *dianaMuestra) Tapped(e *fyne.PointEvent) { d.muestra.Tapped(e) }

// MedidaDianaMuestra es el lado con suelo táctil de la diana de color.
func MedidaDianaMuestra() fyne.Size {
	lado := ui.SueloTactil(ladoMuestraBarra)
	return fyne.NewSize(lado, lado)
}

func (d *dianaMuestra) MinSize() fyne.Size {
	d.ExtendBaseWidget(d)
	if d.junta && ui.EsTactil() {
		return fyne.NewSquareSize(ladoMuestraBarra + HuecoPaleta)
	}
	return MedidaDianaMuestra()
}

func (d *dianaMuestra) CreateRenderer() fyne.WidgetRenderer {
	r := &dianaMuestraRenderer{d: d, raya: canvas.NewLine(color.Transparent)}
	r.raya.StrokeWidth = 2
	r.Refresh()
	return r
}

type dianaMuestraRenderer struct {
	d    *dianaMuestra
	raya *canvas.Line
}

func (r *dianaMuestraRenderer) MinSize() fyne.Size { return r.d.MinSize() }
func (r *dianaMuestraRenderer) Destroy()           {}
func (r *dianaMuestraRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.d.muestra, r.raya}
}

func (r *dianaMuestraRenderer) Layout(t fyne.Size) {
	m := fyne.NewSize(ladoMuestraBarra, ladoMuestraBarra)
	en := fyne.NewPos((t.Width-m.Width)/2, (t.Height-m.Height)/2)
	r.d.muestra.Move(en)
	r.d.muestra.Resize(m)
	const dentro = ladoMuestraBarra / 4
	de, a := en.AddXY(dentro, m.Height-dentro), en.AddXY(m.Width-dentro, dentro)
	if r.d.sin == variosColores {
		de.Y, a.Y = en.Y+m.Height/2, en.Y+m.Height/2
	}
	r.raya.Position1, r.raya.Position2 = de, a
}

func (r *dianaMuestraRenderer) Refresh() {
	r.d.muestra.Refresh()
	r.raya.Hidden = r.d.sin == conColor
	r.raya.StrokeColor = tema.Color("text-muted", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	r.Layout(r.d.Size())
}

var (
	_ fyne.Widget   = (*dianaMuestra)(nil)
	_ fyne.Tappable = (*dianaMuestra)(nil)
)

// controlDeGrosor es el `<label class="ml-2 flex items-center gap-1 text-xs">` con su
// deslizador de `w-16`.
func (b *Barra) controlDeGrosor() fyne.CanvasObject {
	rotulo := b.t("pdf.thickness")
	d := ui.NuevoDeslizador(GrosorMin, GrosorMax, float64(b.trazo().grosor), func(v float64) {
		b.ponerTrazo(cambioDeTrazo{Grosor: new(int(math.Round(v)))})
	}).Con(rotulo)
	// El de la suite, con su primario: el `<input type="range">` sin estilo era el azul
	// de Chromium (#0075ff), el único azul de la cinta (auditoría del 2026-11-24). La web
	// lo tiñe con `accent-primary`.
	d.Paso = 1
	hueco := canvas.NewRectangle(color.Transparent)
	hueco.SetMinSize(fyne.NewSize(AnchoDeslizadorGrosor, d.MinSize().Height))
	return container.New(ui.Margen{Izq: tema.Espacio(2)},
		container.New(filaCentrada{hueco: tema.Espacio(1)},
			ui.NuevoRotulo(rotulo, tema.TextoXS, ui.Normal, "text-muted"),
			container.NewStack(hueco, d)))
}

// conTrazo dice si alguna de estas herramientas dibuja algo con color y grosor. La censura
// no: lo suyo está en su «Aspecto…», y seis colores que no cambian nada eran la mitad de la
// pestaña de firmar.
func conTrazo(hs []Herramienta) bool {
	for _, h := range hs {
		if h != Mano && h != PonerMultimedia && h != Recorte && h != EditarTexto && h != EditarImagenes && h != EditarObjetos && h != Censura {
			return true
		}
	}
	return false
}

func buscarHerramienta(id Herramienta) (herramienta, bool) {
	for _, h := range herramientas {
		if h.id == id {
			return h, true
		}
	}
	return herramienta{}, false
}

// ---- La pestaña de la cinta ----

// pestanaBarra es una pestaña de `Barra.tsx`: `rounded-t-md px-3 py-1.5 text-xs
// font-medium`, con `bg-bg-subtle text-text` si está abierta y `text-text-muted
// hover:bg-bg-subtle hover:text-text` si no.
type pestanaBarra struct {
	ui.Pulsable
	rotulo string
	activa bool
}

func nuevaPestanaBarra(rotulo string, activa bool, alPulsar func()) *pestanaBarra {
	p := &pestanaBarra{rotulo: rotulo, activa: activa}
	p.Nombre, p.AlPulsar = rotulo, alPulsar
	p.ExtendBaseWidget(p)
	return p
}

// MedidaPestanaBarra es el rótulo con su `px-3` y la caja de línea con su `py-1.5`
// (suelo táctil de 44 px con el dedo).
func MedidaPestanaBarra(rotulo string) fyne.Size {
	return fyne.NewSize(ui.Medir(rotulo, tema.TextoXS, ui.Medio).Width+2*pestanaPXBarra,
		ui.SueloTactil(tema.TextoXS.Linea+2*pestanaPYBarra))
}

func (p *pestanaBarra) MinSize() fyne.Size {
	p.ExtendBaseWidget(p)
	return MedidaPestanaBarra(p.rotulo)
}

func (p *pestanaBarra) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	f := canvas.NewRectangle(color.Transparent)
	f.TopLeftCornerRadius, f.TopRightCornerRadius = tema.Forma("radius-control"), tema.Forma("radius-control")
	r := &pestanaBarraRenderer{
		p: p, fondo: f,
		aro:    ui.NuevoAro(tema.Forma("radius-control"), ui.SinHueco, v).Abierto(),
		rotulo: ui.Texto(p.rotulo, tema.TextoXS, ui.Medio, color.Black),
	}
	r.Refresh()
	return r
}

type pestanaBarraRenderer struct {
	p      *pestanaBarra
	fondo  *canvas.Rectangle
	aro    *ui.Aro
	rotulo *canvas.Text
}

func (r *pestanaBarraRenderer) MinSize() fyne.Size { return MedidaPestanaBarra(r.p.rotulo) }
func (r *pestanaBarraRenderer) Destroy()           {}
func (r *pestanaBarraRenderer) Objects() []fyne.CanvasObject {
	return r.aro.Antes(r.fondo, r.rotulo)
}

func (r *pestanaBarraRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.fondo.Resize(t)
	ui.ColocarTexto(r.rotulo, tema.TextoXS, pestanaPXBarra, (t.Height-tema.TextoXS.Linea)/2)
}

func (r *pestanaBarraRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.FillColor = color.Transparent
	r.rotulo.Color = tema.Color("text-muted", v)
	if r.p.activa || r.p.Encima() {
		r.fondo.FillColor = tema.Color("bg-subtle", v)
		r.rotulo.Color = tema.Color("text", v)
	}
	r.fondo.Refresh()
	r.rotulo.Refresh()
	r.aro.Pintar(v)
	r.aro.Ver(r.p.Enfocado())
	r.Layout(r.p.Size())
}

var _ fyne.Widget = (*pestanaBarra)(nil)
