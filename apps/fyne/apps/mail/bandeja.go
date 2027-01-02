// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"image"
	"math"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// La columna de la lista (`MessageList.tsx`), con raíz 16:
//
//	panel      320 de ancho (`md:w-80`) con su filete a la derecha → 319 de interior
//	cabecera   48 (`min-h-12`), sin borde inferior (`border-b-0!`), `py-2.5` en escritorio
//	           y `py-2` por debajo de 768 px (`max-md:py-2`)
//	búsqueda   `px-4 py-1.5` sin borde inferior y campo de 36 (44 en táctil) → 48 / 56
//	filtros    `px-4 py-1.5 border-b` con píldoras de 28 (44 en táctil) → 41 / 57
//	lista      separadores cronológicos pegajosos y filas de 76,875
const (
	// MargenBusqueda es el `px-4` de la franja de búsqueda y RellenoBusqueda su
	// `py-1.5` (6 px).
	MargenBusqueda  float32 = 4 * 0.25 * tema.Rem
	RellenoBusqueda float32 = 1.5 * 0.25 * tema.Rem
)

// AltoBusqueda es lo que ocupa la franja de búsqueda en escritorio (sin borde): 48 px.
var AltoBusqueda = 2*RellenoBusqueda + ui.AltoCampo(ui.CampoMD)

// altoFranjaBusqueda calcula el alto vivo de la franja de búsqueda (crece en táctil).
func altoFranjaBusqueda() float32 {
	return 2*RellenoBusqueda + max(ui.AltoCampo(ui.CampoMD), ui.MedidaBoton("", ui.TallaSM, 1).Height)
}

// AltoCabeceraLista es el `min-h-12` de SectionHeader: 48 px.
var AltoCabeceraLista float32 = ui.MinCabeceraApp

// FilasEsqueleto son las ocho filas de carga que pinta la web.
const FilasEsqueleto = 8

// AltoEsqueleto es el alto de una fila del esqueleto: la MISMA geometría que la fila real
// para que el layout no salte al llegar los datos.
var AltoEsqueleto = AltoFilaConversacion()

// Bandeja es la columna del centro: cabecera, búsqueda y la lista de conversaciones
// en sus seis estados.
type Bandeja struct {
	widget.BaseWidget

	// T y Locale son de la app: un widget no negocia idioma.
	T      *i18n.Translator
	Locale i18n.Locale
	// Ahora es el reloj con el que se escriben las fechas relativas. Se inyecta para
	// que el guardián no dependa de la hora a la que corra.
	Ahora func() time.Time

	// Titulo es el nombre de la vista: la carpeta, la etiqueta o «Resultados».
	Titulo string
	// Conversaciones es lo que se pinta cuando Estado es Listo.
	Conversaciones []Conversacion
	Estado         Estado
	// Buscando dice que lo de arriba son resultados y no una carpeta: cambia el
	// conteo y el texto del vacío.
	Buscando bool
	// Consulta es lo escrito en el campo de búsqueda.
	Consulta string
	// Filtro es el filtro rápido puesto (la lista ya llega filtrada) y AlFiltrar su
	// cambio. ConteosFiltro lleva los recuentos de la lista sin filtrar (`filterCounts`).
	Filtro        FiltroRapido
	ConteosFiltro *ConteosFiltro
	AlFiltrar     func(FiltroRapido)
	// ModoMovil activa el diseño estilo modernized (<768): sin cabecera repetida,
	// píldoras de categorías, búsqueda plegable bajo demanda y filas limpias de dos líneas.
	ModoMovil bool
	// BusquedaMovilAbierta despliega el campo de búsqueda arriba en móvil (lupa del muelle).
	BusquedaMovilAbierta bool
	// Categoria es la pestaña móvil activa en la bandeja de entrada (vacía = Principal).
	Categoria CategoriaBandeja
	// CategoriaNoLeidos cuenta los no leídos por categoría para el punto indicador.
	CategoriaNoLeidos map[CategoriaBandeja]int
	// TotalNoLeidos es el recuento total de no leídos de la carpeta para la píldora móvil.
	TotalNoLeidos         int
	AlCategoria           func(CategoriaBandeja)
	AlCerrarBusquedaMovil func()
	// Logo es el logo del remitente de una dirección si ya ha llegado (Buzon.LogoDe);
	// nil, o un Logo nil, deja las iniciales.
	Logo func(correo string) image.Image
	// FiltroTope dice que el filtro ya pidió sus páginas automáticas sin encontrar
	// nada y quedan más: el vacío ofrece «Cargar más» (AlSeguirFiltro).
	FiltroTope     bool
	AlSeguirFiltro func()
	// ConImportantes ofrece el filtro «Importantes»: hay alguien en la lista.
	ConImportantes bool
	// SinAutoPagina dice que llegar al final no pide otra página: la última falló
	// (FalloMas) o las va pidiendo el Buzón por su cuenta, con su tope.
	SinAutoPagina, FalloMas bool
	// SinLeerCarpeta es el número del lateral para la carpeta o la etiqueta entera; nil
	// donde solo se puede contar lo cargado.
	SinLeerCarpeta *int
	// CarpetaDeBusqueda es el nombre de la carpeta desde la que se busca, si se pueden
	// acotar los resultados a ella; SoloCarpeta, que lo están, y AlAcotar su cambio.
	CarpetaDeBusqueda string
	SoloCarpeta       bool
	AlAcotar          func(solo bool)
	// Preparando sustituye al recuento de la barra de selección mientras se prepara una
	// descarga.
	Preparando string
	// AbiertaID es el hilo que el lector está enseñando.
	AbiertaID string
	// Vuelven es cuándo vuelve cada hilo en «Pospuestos»: su fila dice eso, con el
	// reloj, y no cuándo llegó. Nil fuera de ella.
	Vuelven map[string]time.Time
	// Marcadas son los hilos con la casilla puesta.
	Marcadas map[string]bool
	// SoloLectura esconde las casillas y el triaje: un buzón compartido o sin red no
	// tiene acciones que confirmar en el servidor.
	SoloLectura bool
	// Acciones son las del triaje de cada fila (las monta el Buzón según la vista),
	// GestoDerecha/GestoIzquierda las de deslizar una fila en móvil, y Etiquetas el
	// registro con el que se pintan sus chips.
	Acciones                     *Acciones
	GestoDerecha, GestoIzquierda *GestoFila
	Etiquetas                    []Etiqueta
	// Lote son las acciones de la barra de selección.
	Lote *Lote
	// ConVaciar pone «Vaciar carpeta» en la cabecera (Papelera y Spam con algo dentro),
	// y AlVaciar lo atiende.
	ConVaciar bool
	AlVaciar  func()
	// ConLeerTodo pone «Marcar todo como leído» en la cabecera (una carpeta propia con
	// no leídos según su contador, que es el de la carpeta entera y no el de la página
	// cargada), y AlLeerTodo lo atiende. Nunca en resultados de búsqueda.
	ConLeerTodo bool
	AlLeerTodo  func()
	// Rol es el de la carpeta a la vista, propia o de una cuenta externa; vacío en una
	// búsqueda o una etiqueta. En lo que sale (Enviados, Borradores, Salida) cada fila
	// dice a quién va (QuienDeLaFila), y Recibidos, Spam y la Papelera tienen su propio
	// vacío (vaciosPorRol).
	Rol string
	// HayMas dice que quedan páginas: al acercarse al final se pide la siguiente
	// (el centinela de la web). CargandoMas es esa página en camino.
	HayMas, CargandoMas bool

	// Compacta es la densidad compacta y Fijadas los hilos que van delante, con su
	// chincheta y su grupo; nil fuera de Recibidos (recordatorios.go).
	Compacta bool
	// ConMinimizado dice que hay un redactor minimizado al pie.
	ConMinimizado bool
	Fijadas       map[string]bool
	// SinRespuesta son los envíos que nadie ha contestado en su plazo: la franja de encima
	// de la lista, con lo que abre y lo que quita uno.
	SinRespuesta                []AvisoDeRespuesta
	AlAbrirAviso, AlQuitarAviso func(hilo string)
	// Recordatorios son los que ya han llegado, en su franja encima de esa (recuerdame.go).
	Recordatorios        []AvisoDeRecordatorio
	AlQuitarRecordatorio func(hilo string)
	// Busquedas son las recientes y las guardadas del panel de opciones, y
	// AlCambiarBusquedas las guarda. Nil, el panel no las lleva.
	Busquedas          func() Busquedas
	AlCambiarBusquedas func(Busquedas)
	// NombreDeBusqueda es el que la persona le puso a una guardada, o la consulta. Nil, la
	// consulta.
	NombreDeBusqueda func(consulta string) string

	AlElegir func(Conversacion)
	// AlMarcar es la casilla de una fila: su índice en el orden visible, que es con lo
	// que se arma el rango de Mayúsculas + clic.
	AlMarcar     func(c Conversacion, indice int)
	AlBuscar     func(string)
	AlRedactar   func()
	AlReintentar func()
	r            *bandejaRenderer
	// cursor es la fila del cursor del teclado, cursorDe la abierta que ya siguió y filas,
	// qué conversación enseña cada fila pintada (teclado_lista.go).
	cursor   int
	cursorDe string
	filas    map[*FilaConversacion]int

	// AlFinal pide la página siguiente. Se llama FUERA del reciclado de la lista
	// (`fyne.Do`): repintar la bandeja desde dentro de su propio `UpdateItem` es
	// reentrar en el layout que la está pintando.
	AlFinal func()
	// Refresco shares the mailbox request lifecycle with pull-to-refresh.
	Refresco ui.RefrescoLista
}

var (
	_ fyne.Widget       = (*Bandeja)(nil)
	_ ui.ConHijosGestos = (*Bandeja)(nil)
)

// HijosGestos expone al árbitro móvil la lista de conversaciones y la cabecera pegajosa encima.
func (b *Bandeja) HijosGestos() []fyne.CanvasObject {
	if b.r == nil {
		return nil
	}
	return []fyne.CanvasObject{b.r.cuerpo, b.r.grupoFijo}
}

// NuevaBandeja crea la columna con su traductor.
func NuevaBandeja(t *i18n.Translator, l i18n.Locale) *Bandeja {
	b := &Bandeja{T: t, Locale: l, Ahora: time.Now, Marcadas: map[string]bool{}, Lote: &Lote{}, Categoria: CategoriaPrincipal}
	b.ExtendBaseWidget(b)
	return b
}

// AccessibilityLabel es el `aria-label` de la `<section>`.
func (b *Bandeja) AccessibilityLabel() string {
	return b.T.T("list.region", i18n.Vars{"folder": b.nombre()})
}

// AccessibilityRole implementa fyne.Accessible.
func (b *Bandeja) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleContainer }

// nombre es el título con el respaldo de la web cuando todavía no hay carpeta.
func (b *Bandeja) nombre() string {
	if b.Titulo != "" {
		return b.Titulo
	}
	return b.T.T("list.fallbackName", nil)
}

func (b *Bandeja) categoriaActiva() CategoriaBandeja {
	if b.Categoria == "" {
		return CategoriaPrincipal
	}
	return b.Categoria
}

func (b *Bandeja) enBandejaEntrada() bool {
	return !b.Buscando && b.Rol == "inbox"
}

func (b *Bandeja) noLeidosMovil() int {
	n := 0
	for _, c := range b.Conversaciones {
		if c.SinLeer {
			n++
		}
	}
	return max(b.TotalNoLeidos, n)
}

// AbrirBusquedaMovil despliega el campo de búsqueda superior en móvil y lo enfoca.
func (b *Bandeja) AbrirBusquedaMovil() {
	b.BusquedaMovilAbierta = true
	b.Refresh()
	b.EnfocarBusqueda()
}

// CerrarBusquedaMovil repliega el campo de búsqueda móvil y limpia la consulta activa.
func (b *Bandeja) CerrarBusquedaMovil() {
	b.BusquedaMovilAbierta = false
	if b.r != nil {
		b.r.busqueda.PonerTexto("")
	}
	if b.Consulta != "" && b.AlBuscar != nil {
		b.AlBuscar("")
	}
	if b.AlCerrarBusquedaMovil != nil {
		b.AlCerrarBusquedaMovil()
	}
	b.Refresh()
}

// EnfocarBusqueda es el atajo «/»: el cursor al campo de búsqueda.
func (b *Bandeja) EnfocarBusqueda() {
	if b.ModoMovil && !b.BusquedaMovilAbierta {
		b.BusquedaMovilAbierta = true
		b.Refresh()
	}
	if b.r == nil {
		return
	}
	if c := fyne.CurrentApp().Driver().CanvasForObject(b); c != nil {
		c.Focus(b.r.busqueda)
	}
}

// limpiarBuscador quita la búsqueda y deja el cursor en el campo, listo para otra.
func (b *Bandeja) limpiarBuscador() {
	if b.r != nil {
		b.r.busqueda.PonerTexto("")
	}
	if b.AlBuscar != nil {
		b.AlBuscar("")
	}
	b.EnfocarBusqueda()
}

// ahora devuelve la hora de referencia de la bandeja.
func (b *Bandeja) ahora() time.Time {
	if b.Ahora != nil {
		return b.Ahora()
	}
	return time.Now()
}

// VerFila trae a la vista la fila i: bajar con j más allá de lo visible no puede ser
// navegar a ciegas.
func (b *Bandeja) VerFila(i int) {
	if b.r == nil || i < 0 || i >= len(b.Conversaciones) {
		return
	}
	idx := b.r.celdaDeConv(i)
	if idx < 0 {
		return
	}
	b.r.lista.ScrollTo(idx)
	// `scroll-pt`: sin él, subiendo, la fila quedaba debajo del rótulo de fecha pegado.
	if y := b.r.yDeCelda(idx) - AltoGrupoFecha; len(b.r.gruposY) > 0 && y < b.r.lista.GetScrollOffset() {
		b.r.lista.ScrollToOffset(max(y, 0))
	}
}

// RefrescarFilas repinta únicamente las filas visibles de la lista sin reconstruir grupos
// ni recalcular altos (p. ej. al llegar los logos de remitentes mientras se desplaza).
func (b *Bandeja) RefrescarFilas() {
	if b.r == nil || b.Estado != Listo {
		return
	}
	b.r.lista.Refresh()
}

// hayMarcadas dice si alguna conversación VISIBLE tiene la casilla puesta: las marcas
// de hilos que ya no están en la lista (movidos, borrados) no cuentan.
func (b *Bandeja) hayMarcadas() bool { return b.CuantasMarcadas() > 0 }

// seleccionActiva es `hayMarcadas` tal como la contó el último Refresh. Quien cambia
// las marcas o la lista repinta la bandeja (`pintarSeleccion`), y la lista vuelve a
// rellenar sus filas DESDE ese Refresh: contarlas una vez por fila era O(N) por fila, y
// al desplazar, por cada fila que se recicla. Sin renderer todavía, se cuenta.
func (b *Bandeja) seleccionActiva() bool {
	if b.r == nil {
		return b.hayMarcadas()
	}
	return b.r.marcadas > 0
}

// CuantasMarcadas es `selectedCount`: las marcadas de entre las visibles.
func (b *Bandeja) CuantasMarcadas() int {
	n := 0
	for _, c := range b.Conversaciones {
		if b.Marcadas[c.HiloID] {
			n++
		}
	}
	return n
}

// encabezado es el h1 de la vista: «Resultados» en búsqueda y la carpeta si no.
func (b *Bandeja) encabezado() string {
	if b.Buscando {
		return b.T.T("list.searchResults", nil)
	}
	return b.nombre()
}

// conteo es el texto de la derecha de la cabecera: resultados, no leídos o total, en
// ese orden de prioridad, que es el de la web.
func (b *Bandeja) conteo() string {
	n := len(b.Conversaciones)
	if b.Buscando {
		return b.T.T("list.resultCount", i18n.Vars{"count": n})
	}
	sinLeer := 0
	for _, c := range b.Conversaciones {
		if c.SinLeer {
			sinLeer++
		}
	}
	if b.SinLeerCarpeta != nil {
		sinLeer = *b.SinLeerCarpeta
	}
	if sinLeer > 0 {
		return b.T.T("list.unreadCount", i18n.Vars{"count": sinLeer})
	}
	return b.T.T("list.conversationCount", i18n.Vars{"count": n})
}

// cabeceraLista es el `SectionHeader` de `MessageList.tsx` (`class="border-b-0! max-md:py-2"`):
// fondo `surface`, SIN borde inferior, `px-4`, `py-2.5` en escritorio y `py-2` por debajo
// de 768 px (`ui.Estrecho`), título `sytue-h4` y acciones envueltas con `flex-wrap`.
type cabeceraLista struct {
	widget.BaseWidget
	Titulo   string
	Acciones []fyne.CanvasObject
	Ancho    float32
}

var _ fyne.Widget = (*cabeceraLista)(nil)

func nuevaCabeceraLista(titulo string, acciones ...fyne.CanvasObject) *cabeceraLista {
	c := &cabeceraLista{Titulo: titulo, Acciones: acciones}
	c.ExtendBaseWidget(c)
	return c
}

func (c *cabeceraLista) AccessibilityLabel() string             { return c.Titulo }
func (c *cabeceraLista) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleText }

const (
	cabListaPX     float32 = 4 * 0.25 * tema.Rem   // px-4
	cabListaPYEscr float32 = 2.5 * 0.25 * tema.Rem // py-2.5
	cabListaPYMov  float32 = 2 * 0.25 * tema.Rem   // max-md:py-2
	cabListaHueco  float32 = 3 * 0.25 * tema.Rem   // gap-x-3
	cabListaGapAcc float32 = 2 * 0.25 * tema.Rem   // gap-2 / gap-y-2
	margenBotonCab float32 = 3 * 0.25 * tema.Rem   // el px-3 de Button size="sm"
	panelEstrecho  float32 = 20 * tema.Rem         // @max-xs
)

func (c *cabeceraLista) py(ancho float32) float32 {
	if ventana(c, ancho) < ui.Estrecho {
		return cabListaPYMov
	}
	return cabListaPYEscr
}

type repartoCabLista struct {
	envuelve       bool
	visibles       []fyne.CanvasObject
	linea1, linea2 float32
	anchoAcc       float32
	lineasAcc      [][]int
	altosAcc       []float32
}

func (c *cabeceraLista) repartir(ancho float32) repartoCabLista {
	r := repartoCabLista{linea1: ui.EscalonTitulo(4).Linea}
	for _, a := range c.Acciones {
		if a.Visible() {
			r.visibles = append(r.visibles, a)
		}
	}
	util := max(ancho-2*cabListaPX, 0)
	cabe := max(c.partirConteo(r.visibles, util), util)
	anchos := make([]float32, len(r.visibles))
	for i, a := range r.visibles {
		m := a.MinSize()
		anchos[i] = m.Width
		if i > 0 {
			r.anchoAcc += cabListaGapAcc
		}
		r.anchoAcc += m.Width
		r.linea2 = max(r.linea2, m.Height)
	}
	natural := ui.Medir(c.Titulo, ui.EscalonTitulo(4), ui.PesoTitulo(4)).Width
	r.envuelve = len(r.visibles) > 0 && ancho > 0 && natural+cabListaHueco+r.anchoAcc > util
	if !r.envuelve {
		r.linea1, r.linea2 = max(r.linea1, r.linea2), 0
		return r
	}
	r.lineasAcc = ui.RepartirEnLineas(anchos, cabe, func(int) float32 { return cabListaGapAcc })
	r.altosAcc = make([]float32, len(r.lineasAcc))
	r.linea2 = 0
	for n, l := range r.lineasAcc {
		var h float32
		for _, idx := range l {
			h = max(h, r.visibles[idx].MinSize().Height)
		}
		r.altosAcc[n] = h
		if n > 0 {
			r.linea2 += cabListaGapAcc
		}
		r.linea2 += h
	}
	return r
}

// partirConteo hace sitio a los botones partiendo el recuento en dos líneas, como el
// `flex flex-wrap items-center gap-2` de la web: «0 conversaciones» no cabe junto a «Marcar todo como
// leído» en un panel de 280, y bajar el botón movía la franja de filtros bajo el cursor.
// En el panel estrecho, el texto del botón llega hasta el filete y su relleno se sale, como allí. Si
// ni así cabe, el recuento sigue en una línea y los botones bajan (ver lineasAcc). Devuelve lo
// que mide esa línea, o 0 si el botón baja.
//
// Con los dos botones (papelera, spam) vale con el primero: el otro baja solo.
func (c *cabeceraLista) partirConteo(visibles []fyne.CanvasObject, util float32) float32 {
	if len(visibles) < 2 {
		return 0
	}
	conteo, ok := visibles[0].(*ui.Parrafo)
	if !ok {
		return 0
	}
	conteo.Ancho = anchoTexto(conteo.Texto, conteo.Escalon, conteo.Peso)
	resto := cabListaGapAcc + visibles[1].MinSize().Width
	limite := util
	if util+2*cabListaPX < panelEstrecho {
		limite += cabListaPX + tema.Borde + margenBotonCab
	}
	if util <= 0 || conteo.Ancho+resto <= limite {
		return conteo.Ancho + resto
	}
	palabra := float32(0)
	for p := range strings.FieldsSeq(conteo.Texto) {
		palabra = max(palabra, anchoTexto(p, conteo.Escalon, conteo.Peso))
	}
	partido := max(palabra, limite-resto)
	if partido+resto > limite || len(ui.LineasDe(conteo, partido)) != 2 {
		return 0
	}
	conteo.Ancho = partido
	return partido + resto
}

// anchoTexto es lo que hay que darle a un párrafo para que ese texto no se parta: su ancho,
// redondeado hacia arriba.
func anchoTexto(s string, e tema.Escalon, p ui.Peso) float32 {
	return float32(math.Ceil(float64(ui.Medir(s, e, p).Width)))
}

// MedidaCabeceraLista es la medida declarada (sin borde inferior).
func MedidaCabeceraLista(c *cabeceraLista) fyne.Size {
	ancho := c.Ancho
	if ancho == 0 {
		ancho = c.Size().Width
	}
	rep := c.repartir(ancho)
	contenido := rep.linea1
	if rep.envuelve {
		contenido += cabListaGapAcc + rep.linea2
	}
	return fyne.NewSize(0, max(AltoCabeceraLista, contenido+2*c.py(ancho)))
}

func (c *cabeceraLista) MinSize() fyne.Size { return MedidaCabeceraLista(c) }

func (c *cabeceraLista) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &cabeceraListaRenderer{
		c:      c,
		fondo:  canvas.NewRectangle(tema.Color("surface", v)),
		titulo: ui.Texto(c.Titulo, ui.EscalonTitulo(4), ui.PesoTitulo(4), tema.Color("text", v)),
	}
	r.objetos = append([]fyne.CanvasObject{r.fondo, r.titulo}, c.Acciones...)
	r.Refresh()
	return r
}

type cabeceraListaRenderer struct {
	c       *cabeceraLista
	fondo   *canvas.Rectangle
	titulo  *canvas.Text
	objetos []fyne.CanvasObject
}

func (r *cabeceraListaRenderer) MinSize() fyne.Size           { return MedidaCabeceraLista(r.c) }
func (r *cabeceraListaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *cabeceraListaRenderer) Destroy()                     {}

func (r *cabeceraListaRenderer) Layout(t fyne.Size) {
	c := r.c
	r.fondo.Move(fyne.NewPos(0, 0))
	r.fondo.Resize(t)
	ancho := t.Width
	if ancho <= 0 {
		ancho = c.Ancho
	}
	rep := c.repartir(ancho)
	util := max(t.Width-2*cabListaPX, 0)
	py := c.py(ancho)

	contenido := rep.linea1
	if rep.envuelve {
		contenido += cabListaGapAcc + rep.linea2
	}
	y := max((t.Height-contenido)/2, py)

	cabeTitulo := util
	if !rep.envuelve && len(rep.visibles) > 0 {
		cabeTitulo = max(util-cabListaHueco-rep.anchoAcc, 0)
	}
	ui.Truncar(r.titulo, c.Titulo, ui.EscalonTitulo(4), ui.PesoTitulo(4), cabeTitulo)
	ui.ColocarTexto(r.titulo, ui.EscalonTitulo(4), cabListaPX, y+(rep.linea1-ui.EscalonTitulo(4).Linea)/2)

	if !rep.envuelve {
		x := t.Width - cabListaPX - rep.anchoAcc
		for i, a := range rep.visibles {
			if i > 0 {
				x += cabListaGapAcc
			}
			m := a.MinSize()
			a.Move(fyne.NewPos(x, y+(rep.linea1-m.Height)/2))
			a.Resize(m)
			x += m.Width
		}
		return
	}
	ya := y + rep.linea1 + cabListaGapAcc
	for n, l := range rep.lineasAcc {
		x := cabListaPX
		h := rep.altosAcc[n]
		for j, idx := range l {
			if j > 0 {
				x += cabListaGapAcc
			}
			a := rep.visibles[idx]
			m := a.MinSize()
			a.Move(fyne.NewPos(x, ya+(h-m.Height)/2))
			a.Resize(m)
			x += m.Width
		}
		ya += h + cabListaGapAcc
	}
}

func (r *cabeceraListaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.FillColor = tema.Color("surface", v)
	r.titulo.Text = r.c.Titulo
	r.titulo.Color = tema.Color("text", v)
	r.fondo.Refresh()
	r.titulo.Refresh()
	for _, a := range r.c.Acciones {
		a.Refresh()
	}
	if t := r.c.Size(); t.Width > 0 {
		r.Layout(t)
	}
}

// loQueHaya llama a lo que tenga puesto el campo al pulsar: cambia con la carpeta.
func loQueHaya(f *func()) func() {
	return func() {
		if *f != nil {
			(*f)()
		}
	}
}

// CreateRenderer compone cabecera, búsqueda y cuerpo.
func (b *Bandeja) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &bandejaRenderer{
		b:            b,
		fondo:        canvas.NewRectangle(tema.Color("surface", v)),
		filete:       canvas.NewRectangle(tema.Color("border", v)),
		lineaFiltros: canvas.NewRectangle(tema.Color("border-subtle", v)),
		conteo:       ui.NuevoParrafo("", tema.TextoXS, ui.Normal, "text-subtle", v),
		grupoFijo:    nuevaCabeceraGrupoFecha(""),
	}
	r.grupoFijo.Hide()
	vaciar, leerTodo := loQueHaya(&b.AlVaciar), loQueHaya(&b.AlLeerTodo)
	r.vaciar = nuevoBotonVaciar(b.T.T("purge.emptyFolder", nil), vaciar)
	r.leerTodo = nuevoBotonLeerTodo(b.T.T("list.markAllRead", nil), leerTodo)
	r.cabecera = nuevaCabeceraLista(b.encabezado(), r.conteo)
	r.montarBusqueda()
	r.seleccion = nuevaBarraSeleccion(b.T, b.Lote)
	r.filtros = b.botonesFiltro()
	filtrosObjs := make([]fyne.CanvasObject, len(r.filtros))
	for i, f := range r.filtros {
		filtrosObjs[i] = f
	}
	r.tiraFiltros = ui.NuevaTiraDeslizable(ui.SueloTactil(altoBotonFiltro), huecoFiltros, filtrosObjs...)
	r.tiraFiltros.AnchoPropio = true
	r.tiraFiltros.Difuminar = "surface"
	for _, f := range r.filtros {
		bf := f
		bf.AlEnfocar = func() { r.tiraFiltros.Mostrar(bf) }
	}

	r.alcance = b.botonesAlcance()
	r.tiraAlcance = ui.NuevaTiraDeslizable(ui.SueloTactil(altoBotonFiltro), huecoFiltros, r.alcance[0], r.alcance[1])
	r.tiraAlcance.AnchoPropio, r.tiraAlcance.Difuminar = true, "surface"

	r.chipsCat = b.botonesCategoriaMovil()
	catObjs := make([]fyne.CanvasObject, len(r.chipsCat))
	for i, ch := range r.chipsCat {
		catObjs[i] = ch
	}
	r.tiraCategorias = ui.NuevaTiraDeslizable(altoChipCategoria(), huecoChipsCategoria, catObjs...)
	r.tiraCategorias.AnchoPropio = true
	r.tiraCategorias.Difuminar = "surface"
	r.tiraCategorias.Hide()
	for _, ch := range r.chipsCat {
		c := ch
		c.AlEnfocar = func() { r.tiraCategorias.Mostrar(c) }
	}

	// Cada celda recicla una fila de conversación, un separador cronológico o el pie de
	// «Cargar más» (`celdaBandeja` en grupos.go).
	var lista *listaBandeja
	lista = nuevaListaBandeja(
		r.celdas,
		func() fyne.CanvasObject {
			f := NuevaFilaConversacion()
			// La rueda y el arrastre vertical sobre la fila siguen siendo de la lista,
			// por su ruta rápida (sin re-medir el contenido en cada fotograma).
			f.AlDesplazarV = lista.desplazarRueda
			f.AlArrastrarV = lista.arrastrarVertical
			f.AlFinDesplazarV = lista.finArrastreVertical
			t := b.T
			pie := nuevoPieLista(t.T("list.loadingMoreShort", nil), t.T("list.loadingMore", nil), t.T("common.loadMore", nil), func() {
				switch {
				case b.FiltroTope && b.AlSeguirFiltro != nil:
					b.AlSeguirFiltro() // otra tanda, y no una página por pulsación
				case b.AlFinal != nil:
					b.AlFinal()
				}
			}).ConFallo(t.T("list.loadMoreFailed", nil), t.T("common.retry", nil))
			return nuevaCeldaBandeja(f, nuevaCabeceraGrupoFecha(""), pie)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			celda, ok := o.(*celdaBandeja)
			if !ok || i < 0 || i >= len(r.elementos) {
				return
			}
			el := r.elementos[i]
			switch {
			case el.esGrupo:
				b.sinFila(celda.fila)
				celda.ponerModo(celdaGrupo)
				celda.grupo.Texto = b.T.T(rotuloGrupoFecha[el.grupo], nil)
				celda.grupo.Refresh()
			case el.esPie:
				b.sinFila(celda.fila)
				celda.ponerModo(celdaPie)
				celda.pie.Poner(b.CargandoMas, b.FalloMas)
			default:
				celda.ponerModo(celdaFila)
				if b.HayMas && !b.CargandoMas && !b.SinAutoPagina && b.AlFinal != nil && el.indice >= len(b.Conversaciones)-casiAlFinal {
					fyne.Do(b.AlFinal)
				}
				if el.indice >= 0 && el.indice < len(b.Conversaciones) {
					b.rellenar(celda.fila, el.indice, b.Conversaciones[el.indice])
				}
			}
		},
		r.actualizarGrupoFijo,
	)
	r.tiraCategorias.AlDesplazarV = lista.desplazarRueda
	r.lista = lista
	// Una fila vacía al final en el teléfono: «Redactar» flotante tapaba la última.
	r.reserva = ui.ReservarEnLista(&lista.List)
	r.cuerpo = ui.ConFilasGestos(container.NewThemeOverride(lista, ui.TemaDeLista{}), r.reserva)

	r.esqueleto = nuevoEsqueleto(b.T.T("list.loading", nil), b.Compacta, b.ModoMovil)
	r.compacta = b.Compacta
	r.recordatorios, r.avisos = nuevosRecordatorios(b), nuevosAvisosRespuesta(b)
	r.vacio = ui.NuevoVacio("", "")
	b.r = r
	r.objetos = []fyne.CanvasObject{
		r.fondo, r.cabecera, r.cerrarBusqueda, r.busqueda, r.opciones, r.limpiar,
		r.lineaFiltros, r.tiraFiltros, r.tiraCategorias, r.tiraAlcance,
	}
	// Los atajos de una letra llegan también con un botón de la bandeja enfocado.
	ui.DejarSubirTeclas(r.objetos...)
	ui.DejarSubirTeclas(r.leerTodo.boton, r.vaciar.boton)
	r.objetos = append(r.objetos, r.seleccion, r.recordatorios, r.avisos, r.cuerpo, r.grupoFijo, r.esqueleto, r.vacio, r.filete)
	r.Refresh()
	return r
}

func (b *Bandeja) botonesCategoriaMovil() []*chipCategoria {
	elegirCat := func(cat CategoriaBandeja) func() {
		return func() {
			if b.AlCategoria != nil {
				b.AlCategoria(cat)
				return
			}
			b.Categoria = cat
			if b.Filtro.cruzaCategorias() {
				b.Filtro = FiltroTodas
			}
			b.Refresh()
		}
	}
	elegirFiltro := func(f FiltroRapido) func() {
		return func() {
			if b.AlFiltrar == nil {
				return
			}
			if b.Filtro == f {
				b.AlFiltrar(FiltroTodas)
				return
			}
			b.AlFiltrar(f)
		}
	}
	return []*chipCategoria{
		nuevoChipCategoriaGlifo(b.T.T("category.primary", nil), BandejaEntradaD, elegirCat(CategoriaPrincipal)),
		nuevoChipCategoriaIcono(b.T.T("category.social", nil), iconos.Usuarios, elegirCat(CategoriaSocial)),
		nuevoChipCategoriaGlifo(b.T.T("category.promotions", nil), MegafonoD, elegirCat(CategoriaPromociones)),
		nuevoChipCategoriaGlifo(b.T.T("category.newsletters", nil), BoletinD, elegirCat(CategoriaBoletines)),
		nuevoChipCategoriaGlifo(b.T.T("filter.starred", nil), EstrellaD, elegirFiltro(FiltroDestacadas)),
		nuevoChipCategoriaGlifo(b.T.T("filter.attachments", nil), ClipD, elegirFiltro(FiltroConAdjuntos)),
		nuevoChipCategoriaIcono(b.T.T("vip.filter", nil), iconos.UsuarioVisto, elegirFiltro(FiltroImportantes)),
	}
}

// filtrosDeCategorias son los filtros que en el teléfono van detrás de las categorías.
var filtrosDeCategorias = []FiltroRapido{FiltroDestacadas, FiltroConAdjuntos, FiltroImportantes}

// botonesAlcance son «En todo el correo» y «Solo en …», encima de los resultados.
func (b *Bandeja) botonesAlcance() [2]*botonFiltro {
	poner := func(solo bool) func() {
		return func() {
			if b.AlAcotar != nil && b.SoloCarpeta != solo {
				b.AlAcotar(solo)
			}
		}
	}
	return [2]*botonFiltro{nuevoBotonFiltro(b.T.T("list.scopeAll", nil), poner(false)), nuevoBotonFiltro("", poner(true))}
}

// rellenar es el `UpdateItem`: pone en la fila reciclada todo lo que depende del
// idioma, que es de la app y no del widget.
func (b *Bandeja) rellenar(f *FilaConversacion, i int, c Conversacion) {
	asunto := c.Ultimo.Asunto
	if asunto == "" {
		asunto = b.T.T("common.noSubject", nil)
	}
	b.tecladoDeFila(f, i)
	f.Movil, f.Compacta = b.ModoMovil, b.Compacta
	f.Fijada, f.FijadaTexto = b.Fijadas[c.HiloID], b.T.T("list.pinned", nil)
	f.ConCasilla = !b.SoloLectura
	f.Abierta = c.HiloID == b.AbiertaID
	f.Marcada = b.Marcadas[c.HiloID]
	f.SeleccionActiva = !b.SoloLectura && b.seleccionActiva()
	f.SinLeerTexto = b.T.T("list.unreadPrefix", nil)
	f.RespondidaTexto = b.T.T("list.answered", nil)
	f.ImportanteTexto = b.T.T("vip.badge", nil)
	f.T = b.T
	f.Acciones = nil
	f.GestoDerecha, f.GestoIzquierda = nil, nil
	if !b.SoloLectura {
		f.Acciones = b.Acciones
		if !f.SeleccionActiva {
			f.GestoDerecha, f.GestoIzquierda = b.GestoDerecha, b.GestoIzquierda
		}
	}
	f.Chips = EtiquetasDe(c, b.Etiquetas)
	// Lo buscado se marca en los resultados; fuera de una búsqueda, lo que haya a medio
	// teclear en la caja no marca nada (el `resalte` de MessageList.tsx).
	f.Resalte = ""
	if b.Buscando {
		f.Resalte = b.Consulta
	}
	quien, avatar, correo := QuienDeLaFila(b.T, c.Ultimo, rolSaliente(b.Rol))
	f.Avatar = avatar
	f.Logo = nil
	if b.Logo != nil && correo != "" {
		f.Logo = b.Logo(correo)
	}
	f.AlAbrir = func() {
		if b.AlElegir != nil {
			b.AlElegir(c)
		}
	}
	f.AlMarcar = func() {
		if b.AlMarcar != nil {
			b.AlMarcar(c, i)
		}
	}
	// La fecha de la fila es la de orden: lo vuelto de «Pospuestos» enseña cuándo
	// volvió (con el reloj, como la etiqueta «Pospuesto» de Gmail), que es por lo que
	// está arriba; si no, la de llegada.
	ahora := b.ahora()
	fecha := FechaCorta(b.Locale, c.Ultimo.FechaDeOrden(), ahora)
	vuelve, pospuesta := b.Vuelven[c.HiloID]
	if pospuesta {
		fecha = FechaCorta(b.Locale, vuelve.In(time.Local), ahora)
	}
	f.Pospuesta = pospuesta
	f.Vuelta = !pospuesta && !c.Ultimo.Vuelto.IsZero()
	f.VueltaTexto = ""
	switch {
	case pospuesta:
		f.VueltaTexto = b.T.T("snooze.done", i18n.Vars{"date": FechaLarga(b.Locale, vuelve.In(time.Local))})
	case f.Vuelta:
		f.VueltaTexto = b.T.T("snooze.returned", i18n.Vars{"date": FechaLarga(b.Locale, c.Ultimo.Vuelto.In(time.Local))})
	}
	f.Poner(c, quien, asunto, fecha)
}

type bandejaRenderer struct {
	b                           *Bandeja
	fondo, filete, lineaFiltros *canvas.Rectangle
	filtros                     []*botonFiltro
	tiraFiltros                 *ui.TiraDeslizable
	chipsCat                    []*chipCategoria
	tiraCategorias              *ui.TiraDeslizable
	chipActivo                  *chipCategoria // el que la tira trajo a la vista
	alcance                     [2]*botonFiltro
	tiraAlcance                 *ui.TiraDeslizable
	cabecera                    *cabeceraLista
	conteo                      *ui.Parrafo
	cerrarBusqueda              *ui.BotonIcono
	busqueda                    *ui.Entrada
	opciones                    *ui.Boton
	limpiar                     *ui.Boton
	vaciar, leerTodo            *botonGlifo
	seleccion                   *BarraSeleccion
	lista                       *listaBandeja
	reserva                     *ui.ReservaEnLista
	cuerpo                      fyne.CanvasObject
	grupoFijo                   *cabeceraGrupoFecha
	recordatorios, avisos       *avisosRespuesta
	esqueleto                   *ui.FilasEsqueleto
	compacta, esqMovil          bool // con qué densidad y en qué ancho se hizo `esqueleto`
	vacio                       *ui.Vacio
	marcaVacio                  marcaVacio // con qué se pintó `vacio`
	objetos                     []fyne.CanvasObject
	// elementos es la lista aplanada de separadores cronológicos, conversaciones y pie.
	elementos        []elementoLista
	gruposY          []grupoAncla
	yLista           float32
	anchoLista       float32
	grupoFijoVisible bool
	grupoFijoActivo  GrupoDeFecha
	grupoFijoY       float32
	grupoFijoAncho   float32
	grupoFijoVar     tema.Variante
	// altos son las celdas a las que se ha dado un alto propio (grupos, filas con chips y
	// filas móviles), para devolverlas al suyo cuando dejan de tenerlo.
	altos map[int]float32
	// marcadas es CuantasMarcadas() del último Refresh: lo leen las filas al rellenarse.
	marcadas int
	// anchoAltos es el ancho con el que se ajustaron los altos y altosAlDia dice que la
	// lista no ha cambiado desde entonces: ajustarlos recorre TODAS las conversaciones,
	// y Layout llega con cada fotograma que recoloca la bandeja, no solo al cambiar.
	anchoAltos float32
	modoAltos  bool
	altosAlDia bool
}

// montarBusqueda pone el buscador y sus botones: volver, las opciones y limpiar.
func (r *bandejaRenderer) montarBusqueda() {
	b := r.b
	r.busqueda = ui.NuevoBuscador(b.T.T("list.searchPlaceholder", nil))
	r.busqueda.AlCambiar(func(s string) {
		if b.AlBuscar != nil {
			b.AlBuscar(s)
		}
	})
	// «Limpiar búsqueda»: un `Button` fantasma `sm` con el aspa de 16 como hijo (no
	// `iconOnly`: lleva su `px-3`), que solo está con algo escrito.
	r.limpiar = ui.NuevoBoton("", func() {
		r.busqueda.PonerTexto("")
		if b.AlBuscar != nil {
			b.AlBuscar("")
		}
	}).Con(ui.Fantasma, ui.TallaSM)
	r.limpiar.Rotulo, r.limpiar.Icono, r.limpiar.TamIcono = b.T.T("list.clearSearch", nil), iconos.Cerrar, 16
	// «Opciones de búsqueda»: el embudo `iconOnly` que abre el panel. Va ANTES de
	// «Limpiar» para no cambiar de sitio cuando este aparece al escribir.
	r.opciones = botonIconoCabecera(b.T.T("list.searchOptions", nil), FiltroD, "", false, nil)
	r.opciones.AlPulsar = func() { b.abrirOpcionesBusqueda(r.opciones) }
	r.cerrarBusqueda = ui.EsAtras(ui.NuevoBotonIcono(iconos.ChevronIzquierda, b.T.T("list.closeSearch", nil), b.CerrarBusquedaMovil))
	r.cerrarBusqueda.TamIcono = 18
	r.cerrarBusqueda.Lado = ui.AltoCampo(ui.CampoMD)
	r.cerrarBusqueda.Hide()
}

func (r *bandejaRenderer) celdas() int { return len(r.elementos) }

func (r *bandejaRenderer) celdaDeConv(convIdx int) int {
	for i, el := range r.elementos {
		if !el.esGrupo && !el.esPie && el.indice == convIdx {
			return i
		}
	}
	return -1
}

// yDeCelda es dónde empieza una celda dentro de la lista.
func (r *bandejaRenderer) yDeCelda(idx int) float32 {
	base, y := AltoFilaConversacion(), float32(0)
	for i := range idx {
		if alto, propio := r.altos[i]; propio {
			y += alto
			continue
		}
		y += base
	}
	return y
}

// reconstruirElementos aplana las conversaciones con sus separadores cronológicos
// (`!pospuestos && conversations.length > 1` de MessageList.tsx) y el pie de carga.
func (r *bandejaRenderer) reconstruirElementos() {
	b := r.b
	n := len(b.Conversaciones)
	r.elementos = r.elementos[:0]
	agrupar := len(b.Vuelven) == 0 && n > 1
	ahora := b.ahora()
	var ultimo GrupoDeFecha
	for i, c := range b.Conversaciones {
		if agrupar {
			g := GrupoDeFechaDe(c.Ultimo.FechaDeOrden(), ahora)
			if b.Fijadas[c.HiloID] {
				g = GrupoFijadas
			}
			if i == 0 || g != ultimo {
				r.elementos = append(r.elementos, elementoLista{esGrupo: true, grupo: g})
				ultimo = g
			}
		}
		r.elementos = append(r.elementos, elementoLista{indice: i})
	}
	if b.HayMas && n > 0 {
		r.elementos = append(r.elementos, elementoLista{esPie: true})
	}
}

func (r *bandejaRenderer) MinSize() fyne.Size {
	return fyne.NewSize(ui.AnchoPanel, AltoCabeceraLista+altoFranjaBusqueda()+altoFranjaFiltros())
}

func (r *bandejaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *bandejaRenderer) Destroy()                     {}

func (r *bandejaRenderer) Layout(t fyne.Size) {
	b := r.b
	ui.FondoHastaElPie(b, r.fondo, t)
	if b.ModoMovil {
		r.layoutMovil(t)
		return
	}
	// El `border-e` del envoltorio: el panel mide 320 y la sección de dentro, 319.
	r.filete.Move(fyne.NewPos(t.Width-tema.Borde, 0))
	r.filete.Resize(fyne.NewSize(tema.Borde, t.Height))
	dentro := t.Width - tema.Borde

	// Con «Marcar todo como leído» las acciones no caben junto al título y bajan a una
	// segunda línea (el `flex-wrap` de SectionHeader): la cabecera crece con ellas.
	r.cabecera.Ancho = dentro
	altoCab := max(AltoCabeceraLista, r.cabecera.MinSize().Height)
	r.cabecera.Move(fyne.NewPos(0, 0))
	r.cabecera.Resize(fyne.NewSize(dentro, altoCab))
	y := altoCab

	// Franja de búsqueda sin borde (`px-4 py-1.5`), altura dinámica en táctil.
	hueco := tema.Espacio(2)
	mo, ml := r.opciones.MinSize(), r.limpiar.MinSize()
	botones := hueco + mo.Width
	if r.limpiar.Visible() {
		botones += hueco + ml.Width
	}
	altoBusq := altoFranjaBusqueda()
	altoCampo := ui.AltoCampo(ui.CampoMD)
	// `min-w-0 flex-1`: el campo se queda con todo lo que dejan sus botones.
	ancho := max(dentro-2*MargenBusqueda-botones, 0)
	r.busqueda.Move(fyne.NewPos(MargenBusqueda, y+(altoBusq-altoCampo)/2))
	r.busqueda.Resize(fyne.NewSize(ancho, altoCampo))
	x := MargenBusqueda + ancho + hueco
	r.opciones.Move(fyne.NewPos(x, y+(altoBusq-mo.Height)/2))
	r.opciones.Resize(mo)
	r.limpiar.Move(fyne.NewPos(x+mo.Width+hueco, y+(altoBusq-ml.Height)/2))
	r.limpiar.Resize(ml)
	y += altoBusq
	y = r.ponerFiltros(y, dentro)
	y = r.ponerAlcance(y, dentro)
	if r.seleccion.Visible() {
		altoSel := AltoBarraSeleccionActual()
		r.seleccion.Move(fyne.NewPos(0, y))
		r.seleccion.Resize(fyne.NewSize(dentro, altoSel))
		y += altoSel
	}

	y = r.ponerAvisos(y, dentro)

	alto := max(t.Height-y, 0)
	r.yLista, r.anchoLista = y, dentro
	r.reserva.Ajustar(0) // antes de los altos: les devuelve el suyo
	r.ajustarAltos(dentro)
	for _, o := range []fyne.CanvasObject{r.cuerpo, r.esqueleto} {
		o.Move(fyne.NewPos(0, y))
		o.Resize(fyne.NewSize(dentro, alto))
	}
	r.actualizarGrupoFijo()
	centrarVacio(r.vacio, fyne.NewPos(0, y), fyne.NewSize(dentro, alto))
}

// ponerAlcance coloca las dos opciones de dónde buscar.
func (r *bandejaRenderer) ponerAlcance(y, ancho float32) float32 {
	if !r.tiraAlcance.Visible() {
		return y
	}
	alto := ui.SueloTactil(altoBotonFiltro)
	r.tiraAlcance.Lado = alto
	r.tiraAlcance.Move(fyne.NewPos(MargenBusqueda, y+rellenoFiltros))
	r.tiraAlcance.Resize(fyne.NewSize(max(ancho-2*MargenBusqueda, 0), alto))
	return y + alto + 2*rellenoFiltros
}

// ponerAvisos coloca las franjas «Recordatorios» y «Sin respuesta» y devuelve dónde sigue la
// lista.
func (r *bandejaRenderer) ponerAvisos(y, ancho float32) float32 {
	for _, a := range []*avisosRespuesta{r.recordatorios, r.avisos} {
		if !a.Visible() {
			continue
		}
		alto := a.alto()
		a.Move(fyne.NewPos(0, y))
		a.Resize(fyne.NewSize(ancho, alto))
		y += alto
	}
	return y
}

// actualizarGrupoFijo mantiene pegado arriba el separador cronológico del tramo en curso
// cuando la lista se ha desplazado más allá del primero (`.sytue-mail-date-group`).
func (r *bandejaRenderer) actualizarGrupoFijo() {
	ocultar := func() {
		if r.grupoFijoVisible || r.grupoFijo.Visible() {
			r.grupoFijoVisible = false
			r.grupoFijo.Hide()
			canvas.Refresh(r.b)
		}
	}
	if r.b.Estado != Listo || len(r.gruposY) == 0 || r.anchoLista <= 0 {
		ocultar()
		return
	}
	off := r.lista.GetScrollOffset()
	if off <= 0.5 {
		ocultar()
		return
	}
	activo := r.gruposY[0].grupo
	for _, g := range r.gruposY {
		if g.y <= off+0.5 {
			activo = g.grupo
		} else {
			break
		}
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if r.grupoFijoVisible && r.grupoFijoActivo == activo &&
		r.grupoFijoY == r.yLista && r.grupoFijoAncho == r.anchoLista && r.grupoFijoVar == v {
		return
	}
	texto := r.b.T.T(rotuloGrupoFecha[activo], nil)
	cambiaTexto := !r.grupoFijoVisible || r.grupoFijo.Texto != texto || r.grupoFijoVar != v
	r.grupoFijoVisible, r.grupoFijoActivo = true, activo
	r.grupoFijoY, r.grupoFijoAncho, r.grupoFijoVar = r.yLista, r.anchoLista, v
	r.grupoFijo.Texto = texto
	r.grupoFijo.Move(fyne.NewPos(0, r.yLista))
	r.grupoFijo.Resize(fyne.NewSize(r.anchoLista, AltoGrupoFecha))
	r.grupoFijo.Show()
	if cambiaTexto {
		r.grupoFijo.Refresh()
	}
}

func (r *bandejaRenderer) layoutMovil(t fyne.Size) {
	b := r.b
	dentro := t.Width
	y := float32(0)
	mostrarBusqueda := b.BusquedaMovilAbierta || b.Consulta != ""
	if mostrarBusqueda {
		hueco := tema.Espacio(2)
		altoBusq := altoFranjaBusqueda()
		altoCampo := ui.AltoCampo(ui.CampoMD)
		mc := r.cerrarBusqueda.MinSize()
		mo, ml := r.opciones.MinSize(), r.limpiar.MinSize()
		x := MargenBusqueda
		r.cerrarBusqueda.Move(fyne.NewPos(x, y+(altoBusq-mc.Height)/2))
		r.cerrarBusqueda.Resize(mc)
		x += mc.Width + hueco
		der := hueco + mo.Width
		if r.limpiar.Visible() {
			der += hueco + ml.Width
		}
		anchoCampo := max(dentro-x-MargenBusqueda-der, 0)
		r.busqueda.Move(fyne.NewPos(x, y+(altoBusq-altoCampo)/2))
		r.busqueda.Resize(fyne.NewSize(anchoCampo, altoCampo))
		ox := x + anchoCampo + hueco
		r.opciones.Move(fyne.NewPos(ox, y+(altoBusq-mo.Height)/2))
		r.opciones.Resize(mo)
		r.limpiar.Move(fyne.NewPos(ox+mo.Width+hueco, y+(altoBusq-ml.Height)/2))
		r.limpiar.Resize(ml)
		y += altoBusq
		y = r.ponerAlcance(y, dentro)
	} else if !b.Buscando {
		r.tiraCategorias.Move(fyne.NewPos(MargenBusqueda, y+4))
		r.tiraCategorias.Resize(fyne.NewSize(max(dentro-2*MargenBusqueda, 0), altoChipCategoria()))
		y += 4 + altoChipCategoria() + 10
	}
	if r.seleccion.Visible() {
		altoSel := AltoBarraSeleccionActual()
		r.seleccion.Move(fyne.NewPos(0, y))
		r.seleccion.Resize(fyne.NewSize(dentro, altoSel))
		y += altoSel
	}
	y = r.ponerAvisos(y, dentro)
	alto := max(t.Height-y, 0)
	r.yLista, r.anchoLista = y, dentro
	r.reserva.Ajustar(0)
	r.ajustarAltos(dentro)
	if r.reserva.Activa() {
		// La pestaña del redactor minimizado flota encima de la barra de abajo: sin este
		// hueco de más, la última conversación se quedaría debajo.
		pie := ui.ReservaFlotante
		if b.ConMinimizado {
			pie += altoMinimizado + tema.Espacio(2)
		}
		r.lista.SetItemHeight(r.reserva.Largo(), pie)
	}
	for _, o := range []fyne.CanvasObject{r.cuerpo, r.esqueleto} {
		o.Move(fyne.NewPos(0, y))
		o.Resize(fyne.NewSize(dentro, alto))
	}
	r.actualizarGrupoFijo()
	centrarVacio(r.vacio, fyne.NewPos(0, y), fyne.NewSize(dentro, alto))
}

func (r *bandejaRenderer) pintarCategoriasMovil() {
	b := r.b
	enEntrada := b.enBandejaEntrada()
	extraActivo := b.Filtro.cruzaCategorias()
	catActiva := b.categoriaActiva()
	for i, cat := range CategoriasBandeja {
		ch := r.chipsCat[i]
		verlo(ch, enEntrada)
		ch.Activo = enEntrada && !extraActivo && catActiva == cat
		ch.ConPunto = enEntrada && cat != CategoriaPrincipal && b.CategoriaNoLeidos[cat] > 0
		ch.Refresh()
	}
	for i, f := range filtrosDeCategorias {
		ch := r.chipsCat[len(CategoriasBandeja)+i]
		verlo(ch, f != FiltroImportantes || b.ConImportantes)
		ch.Activo = b.Filtro == f
		ch.Refresh()
	}
	// El elegido, a la vista: «Boletines» filtraba la lista desde detrás del difuminado y
	// nada decía por qué faltaban conversaciones. Solo al cambiar: si no, cada refresco
	// desharía lo que la persona ha corrido.
	for _, ch := range r.chipsCat {
		if ch.Activo && ch != r.chipActivo {
			r.chipActivo, r.tiraCategorias.Elegido = ch, ch
			r.tiraCategorias.Refresh()
		}
	}
}

func (r *bandejaRenderer) actualizarCabecera() {
	b := r.b
	r.cabecera.Titulo = b.encabezado()
	// El conteo solo se pinta con datos: durante la carga no hay nada que contar, y
	// «0 conversaciones» mientras carga es información falsa. Con un filtro que no deja
	// ver nada se queda, a cero: sin su línea la franja subía 38 px bajo el cursor, y
	// volver a pulsar en el mismo sitio ya no quitaba el filtro.
	hayConteo := b.Estado == Listo && len(b.Conversaciones) > 0 || b.Estado == Vacio && b.Filtro != FiltroTodas
	r.conteo.Texto = ""
	if hayConteo {
		r.conteo.Texto = b.conteo()
	}
	verlo(r.conteo, hayConteo)
	// «Marcar todo como leído» y «Vaciar carpeta» van junto al conteo, en ese orden;
	// el segundo, solo donde borrar es definitivo.
	acciones := []fyne.CanvasObject{r.conteo}
	if hayConteo && b.ConLeerTodo && !b.Buscando {
		acciones = append(acciones, r.leerTodo)
	}
	if hayConteo && b.ConVaciar && !b.Buscando {
		acciones = append(acciones, r.vaciar)
	}
	r.ponerAccionesCabecera(acciones)
}

func (r *bandejaRenderer) sincronizarVisibilidad() {
	b := r.b
	mostrarBusquedaMovil := b.BusquedaMovilAbierta || b.Consulta != ""
	verlo(r.filete, !b.ModoMovil)
	verlo(r.cabecera, !b.ModoMovil)
	verlo(r.tiraFiltros, !b.ModoMovil)
	verlo(r.lineaFiltros, !b.ModoMovil)
	verlo(r.cerrarBusqueda, b.ModoMovil && mostrarBusquedaMovil)
	verlo(r.busqueda, !b.ModoMovil || mostrarBusquedaMovil)
	verlo(r.opciones, !b.ModoMovil || mostrarBusquedaMovil)
	verlo(r.limpiar, b.Consulta != "" && (!b.ModoMovil || mostrarBusquedaMovil))
	enCategorias := b.ModoMovil && !b.Buscando && !mostrarBusquedaMovil
	verlo(r.tiraCategorias, enCategorias)
	verlo(r.tiraAlcance, b.Buscando && b.CarpetaDeBusqueda != "")
	r.alcance[0].Activo, r.alcance[1].Activo = !b.SoloCarpeta, b.SoloCarpeta
	r.alcance[1].Texto = b.T.T("list.scopeFolder", i18n.Vars{"folder": b.CarpetaDeBusqueda})
	r.alcance[1].Nombre = r.alcance[1].Texto
	for _, a := range r.alcance {
		a.Refresh()
	}
}

func (r *bandejaRenderer) Refresh() {
	b := r.b
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.FillColor = tema.Color("surface", v)
	r.filete.FillColor = tema.Color("border", v)
	r.lineaFiltros.FillColor = tema.Color("border-subtle", v)
	r.pintarFiltros()
	r.pintarCategoriasMovil()
	r.actualizarCabecera()
	r.sincronizarVisibilidad()

	marcadas := b.CuantasMarcadas()
	r.marcadas, r.altosAlDia = marcadas, false
	r.reconstruirElementos()
	b.seguirAbierta()
	r.seleccion.Cuantas, r.seleccion.Todas = marcadas, marcadas > 0 && marcadas == len(b.Conversaciones)
	r.seleccion.Preparando = b.Preparando
	r.seleccion.TodasDestacadas = !slices.ContainsFunc(b.Conversaciones, func(c Conversacion) bool {
		return b.Marcadas[c.HiloID] && !c.Destacada
	})
	verlo(r.seleccion, !b.SoloLectura && (marcadas > 0 || b.Preparando != "") && b.Estado == Listo)

	r.recordatorios.poner(filasDeRecordatorio(b.Recordatorios))
	r.avisos.poner(filasSinRespuesta(b.SinRespuesta))
	if r.compacta != b.Compacta || r.esqMovil != b.ModoMovil {
		nuevo := nuevoEsqueleto(b.T.T("list.loading", nil), b.Compacta, b.ModoMovil)
		cambiar(r.objetos, r.esqueleto, nuevo)
		r.esqueleto, r.compacta, r.esqMovil = nuevo, b.Compacta, b.ModoMovil
	}
	// Un filtro que aún mira las páginas que faltan está cargando: «Nada de aquí cumple este
	// filtro» se dice cuando ya se sabe.
	cargando := b.Estado == Cargando || b.Estado == Vacio && b.CargandoMas
	verlo(r.esqueleto, cargando)
	verlo(r.cuerpo, b.Estado == Listo)
	if b.Estado != Listo {
		b.soltarFoco()
	}
	fin := !cargando && b.Estado != Listo
	verlo(r.vacio, fin)
	if fin {
		r.ponerVacio()
		ui.DejarSubirTeclas(r.vacio.Accion, r.vacio.AccionSecundaria)
	}

	for _, o := range r.objetos {
		if o.Visible() {
			o.Refresh()
		}
	}
	r.Layout(b.Size())
	canvas.Refresh(b)
}

// ponerAccionesCabecera cambia los botones de la cabecera. Con otras acciones, la cabecera
// se rehace para que su renderer pinte exactamente los controles actuales.
func (r *bandejaRenderer) ponerAccionesCabecera(acciones []fyne.CanvasObject) {
	if slices.Equal(acciones, r.cabecera.Acciones) {
		return
	}
	nueva := nuevaCabeceraLista(r.cabecera.Titulo, acciones...)
	cambiar(r.objetos, r.cabecera, nueva)
	r.cabecera = nueva
}

// ajustarAltos le da a cada celda su alto propio (separadores cronológicos, filas con
// etiquetas y filas móviles de 72 dp) y anota la posición Y de cada grupo para la
// cabecera pegajosa.
func (r *bandejaRenderer) ajustarAltos(ancho float32) {
	b := r.b
	if ancho <= 0 || (r.altosAlDia && ancho == r.anchoAltos && r.modoAltos == b.ModoMovil) {
		return
	}
	r.anchoAltos, r.modoAltos, r.altosAlDia = ancho, b.ModoMovil, true
	if r.altos == nil {
		r.altos = map[int]float32{}
	}
	base := AltoFilaConversacion()
	vistas := map[int]bool{}
	r.gruposY = r.gruposY[:0]
	var yAcum float32
	for idx, el := range r.elementos {
		alto := base
		switch {
		case el.esGrupo:
			r.gruposY = append(r.gruposY, grupoAncla{y: yAcum, grupo: el.grupo})
			alto = AltoGrupoFecha
		case !el.esPie && el.indice >= 0 && el.indice < len(b.Conversaciones):
			chips := EtiquetasDe(b.Conversaciones[el.indice], b.Etiquetas)
			if b.ModoMovil {
				alto = AltoFilaMovilCon(chips, ancho)
			} else if len(chips) > 0 {
				alto = AltoFilaCon(chips, AnchoTextoFila(ancho))
			}
			if b.Compacta {
				alto -= ahorroCompacta(b.ModoMovil)
			}
		}
		if alto != base {
			vistas[idx] = true
			if r.altos[idx] != alto {
				r.altos[idx] = alto
				r.lista.SetItemHeight(idx, alto)
			}
		}
		yAcum += alto
	}
	for idx := range r.altos {
		if !vistas[idx] {
			delete(r.altos, idx)
			r.lista.SetItemHeight(idx, base)
		}
	}
}

// puedeSeguirFiltro dice si el vacío puede pedir más páginas: tras el tope automático o si
// la última página falló quedando más (`onMasFiltro` de MailApp.tsx).
func (b *Bandeja) puedeSeguirFiltro() (func(), bool) {
	switch {
	case b.FiltroTope && b.AlSeguirFiltro != nil:
		return b.AlSeguirFiltro, true
	case b.FalloMas && b.HayMas && b.AlFinal != nil:
		return b.AlFinal, true
	}
	return nil, false
}

// salidaDelVacio es el botón del vacío de un filtro o de una búsqueda acotada: volver a verlo
// todo o, tras el tope de páginas automáticas (o un fallo de paginación), «Cargar más», que
// lo decide quien mira («Ver todas» sigue a mano pulsando el filtro activo de la franja).
func (b *Bandeja) salidaDelVacio(clave string, f func()) *ui.Boton {
	if mas, ok := b.puedeSeguirFiltro(); ok {
		clave, f = "common.loadMore", mas
	}
	return ui.NuevoBoton(b.T.T(clave, nil), f).Con(ui.Secundario, ui.TallaSM)
}

// ponerVacio escribe el estado que toca. Son CUATRO textos distintos y no uno: «no
// hay correos», «no hay resultados para “…”», «no he podido preguntar» y «no tienes
// permiso» dicen cosas distintas, y enseñar el primero cuando pasó el tercero es lo
// que hace que alguien deje de buscar un correo que sí existe.
func (r *bandejaRenderer) ponerVacio() {
	b, t := r.b, r.b.T
	var titulo, desc string
	var accion, segunda fyne.CanvasObject
	marca := ilustracionDeEstado(b.Estado)
	switch b.Estado {
	case Error:
		titulo = t.T("list.errorTitle", nil)
		desc = t.T("list.errorDescription", nil)
		accion = ui.NuevoBoton(t.T("common.retry", nil), b.AlReintentar).
			Con(ui.Secundario, ui.TallaSM)
	case SinConexion:
		// La web lo trae de `@sytue/shell`, que pinta el aviso de «sin conexión» en la
		// barra. Aquí no hay barra (es la exclusión de paridad escrita), así que el
		// aviso vive donde se busca el correo. Con su «Reintentar»: la red vuelve sin
		// avisar, y sin el botón la bandeja vacía se quedaba así hasta cambiar de carpeta.
		titulo = t.T("offline.status", nil)
		desc = t.T("offline.description", nil)
		accion = ui.NuevoBoton(t.T("common.retry", nil), b.AlReintentar).
			Con(ui.Secundario, ui.TallaSM)
	case SinPermiso:
		titulo = t.T("forbidden.title", nil)
		desc = t.T("forbidden.description", nil)
	case Vacio:
		if b.Buscando && b.SoloCarpeta {
			// Antes que el filtro: «En todo el correo» es la salida también con uno puesto, y
			// «Cargar más» va a su lado, no en su lugar.
			titulo = t.T("filter.emptyTitle", nil)
			desc = t.T("filter.emptyDescription", nil)
			marca = conIlustracion(iconos.VacioBusqueda)
			accion = ui.NuevoBoton(t.T("list.scopeAll", nil), func() { b.AlAcotar(false) }).
				Con(ui.Secundario, ui.TallaSM)
			if _, ok := b.puedeSeguirFiltro(); ok {
				accion, segunda = b.salidaDelVacio("", nil), accion
			}
			break
		}
		if b.Filtro != FiltroTodas && b.AlFiltrar != nil {
			// La lupa y no el sobre: no es que no haya correo, es que no se ha encontrado.
			titulo = t.T("filter.emptyTitle", nil)
			desc = t.T("filter.emptyDescription", nil)
			marca = conIlustracion(iconos.VacioBusqueda)
			accion = b.salidaDelVacio("filter.showAll", func() { b.AlFiltrar(FiltroTodas) })
			break
		}
		if b.Buscando {
			titulo = t.T("list.emptySearchTitle", i18n.Vars{"query": b.Consulta})
			desc = t.T("list.emptySearchDescription", nil)
			marca = conIlustracion(iconos.VacioBusqueda)
			accion = ui.NuevoBoton(t.T("list.clearSearch", nil), b.limpiarBuscador).
				Con(ui.Secundario, ui.TallaSM)
			break
		}
		if b.ModoMovil && b.enBandejaEntrada() && b.categoriaActiva() != CategoriaPrincipal && b.AlCategoria != nil {
			catNombre := t.T(claveCategoria[b.categoriaActiva()], nil)
			titulo = t.T("category.emptyTitle", i18n.Vars{"category": catNombre})
			desc = t.T("category.emptyDescription", nil)
			marca = conIlustracion(iconos.TodoHecho)
			accion = b.salidaDelVacio("category.backToPrimary", func() { b.AlCategoria(CategoriaPrincipal) })
			break
		}
		titulo, desc, marca, accion = b.vacioDeCarpeta(marca)
	case Cargando, Listo:
	}
	if nuevo := ponerEstado(r.vacio, &r.marcaVacio, titulo, desc, accion, marca, segunda); nuevo != r.vacio {
		cambiar(r.objetos, r.vacio, nuevo)
		r.vacio = nuevo
	}
}

// vacioDeCarpeta es lo que dice una carpeta en la que no hay nada, sin filtro ni búsqueda.
func (b *Bandeja) vacioDeCarpeta(marca marcaVacio) (titulo, desc string, _ marcaVacio, accion fyne.CanvasObject) {
	t := b.T
	titulo = t.T("list.emptyTitle", i18n.Vars{"folder": b.nombre()})
	desc = t.T("list.emptyDescription", nil)
	if _, ok := b.puedeSeguirFiltro(); ok { // quedan páginas: «estás al día» sería mentira
		return titulo, desc, marca, b.salidaDelVacio("", nil)
	}
	redactar := true
	if propio, hay := vaciosPorRol[b.Rol]; hay {
		titulo, desc, redactar = t.T(propio.titulo, nil), t.T(propio.desc, nil), propio.redactar
		marca = conIlustracion(propio.ilus)
	}
	if redactar {
		boton := ui.NuevoBoton(t.T("nav.compose", nil), b.AlRedactar).Con(ui.Primario, ui.TallaSM)
		boton.Icono = iconos.Mas // `leadingIcon={<Icon name="plus" />}`
		accion = boton
	}
	return titulo, desc, marca, accion
}

// vaciosPorRol es el vacío de las carpetas que dicen algo propio al quedarse sin nada
// (`VACIO_POR_ROL` de MessageList.tsx): Recibidos vacío es estar al día, con el dibujo
// de «hecho»; en Spam y la Papelera «Redactar» no pinta nada —nadie escribe un correo
// para que acabe ahí—. Las demás llevan el de siempre.
var vaciosPorRol = map[string]struct {
	titulo, desc string
	ilus         iconos.Ilustracion
	redactar     bool
}{
	"inbox": {"list.inboxEmptyTitle", "list.inboxEmptyDescription", iconos.TodoHecho, true},
	"junk":  {"list.junkEmptyTitle", "list.junkEmptyDescription", iconos.VacioMail, false},
	"trash": {"list.trashEmptyTitle", "list.trashEmptyDescription", iconos.VacioMail, false},
}

// Proporciones de las barras del esqueleto, las mismas `width` que escribe la web.
// Son fracciones de la columna de texto ENTERA: desde 7ee588aa la meta vive en la
// línea del remitente y las líneas 2 y 3 ocupan todo el ancho, como en la fila real.
const (
	parteL1Esqueleto   float32 = 0.45
	parteL2Esqueleto   float32 = 0.80
	parteL3Esqueleto   float32 = 0.65
	anchoMetaEsqueleto float32 = 36
)

// nuevoEsqueleto son las ocho filas grises de la carga, con la geometría de la fila real: en
// escritorio el punto, el avatar de 32 y tres líneas (dos en la compacta); en el teléfono, el
// avatar cuadrado de 40 y dos. La primera línea es `justify-between items-center` —el
// remitente al 45 % y la meta de 36 px a la derecha— y las demás, barras de 12 px con `mt-2`.
//
// Es `ui.FilasEsqueleto` con la receta de la bandeja: un solo latido para las ocho y un
// solo «Cargando conversaciones…», que es el `sr-only role="status"` de la web.
func nuevoEsqueleto(rotulo string, compacta, movil bool) *ui.FilasEsqueleto {
	const (
		altoL1 float32 = 14
		altoL2 float32 = 12
	)
	rc := ui.RecetaEsqueleto{
		Alto:           AltoEsqueleto,
		Izq:            ui.InicioFila() + PuntoSinLeer + HuecoDelantero,
		Der:            MargenFila,
		Delantero:      ui.MedidaAvatar(ui.AvatarSM),
		HuecoDelantero: HuecoBloque,
		Rayas: []ui.RayaEsqueleto{
			// El remitente no puede comerse la meta: en la web el `justify-between` con
			// `gap-3` encoge la barra antes que solaparlas.
			{Alto: altoL1, Partes: []float32{parteL1Esqueleto}, Cola: fyne.NewSize(anchoMetaEsqueleto, altoL2)},
			{Alto: altoL2, Partes: []float32{parteL2Esqueleto}},
			{Alto: altoL2, Partes: []float32{parteL3Esqueleto}},
		},
		HuecoRayas: 2 * 0.25 * tema.Rem, // el `mt-2` entre barras
	}
	if compacta {
		rc.Alto = AltoFilaCompacta
	}
	if movil {
		lado := ladoAvatarMovil()
		rc.Alto, rc.Izq, rc.Der = AltoFilaMovil, margenFilaMovil, margenFilaMovil
		rc.Delantero, rc.HuecoDelantero, rc.RadioDelantero = fyne.NewSquareSize(lado), huecoAvatarMovil, 0.26*lado
		if compacta {
			rc.Alto = altoFilaMovilCompacta
		}
	}
	if compacta || movil {
		rc.Rayas = rc.Rayas[:2]
	}
	f := ui.NuevasFilasEsqueleto(FilasEsqueleto, ui.DelanteroAvatar, len(rc.Rayas)).ConReceta(rc).ConRotulo(rotulo)
	f.Filete = !movil // el filete de la lista, que en el teléfono no lleva
	return f
}
