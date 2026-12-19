// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"image"
	"image/color"
	"slices"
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

// La columna de la lista (`MessageList.tsx`), medida en producción a 1280×800:
//
//	panel      280 de ancho (`md:w-80`) con su filete a la derecha → 279 de interior
//	cabecera   42 (`min-h-12`), título `sytue-h4` (15,75/22,75) y el conteo a la
//	           derecha en `text-xs`; su `border-b` va DENTRO de los 42
//	búsqueda   `px-4 py-2.5` y un campo de 184 × 31,5 → la franja mide 50
//	lista      empieza en y = 148 (56 + 42 + 50) y cada fila mide 83
//
// El campo de búsqueda mide 184 y NO el ancho del panel: es el tamaño intrínseco de
// un `<input>` (el `size` por defecto), porque el `flex-1` de la web va en el
// envoltorio y no llega al control. Se copia como está: la referencia es lo que la
// web PINTA, no lo que parecía que iba a pintar.
const (
	// MargenBusqueda es el `px-4` de la franja de búsqueda y RellenoBusqueda su
	// `py-2.5`.
	MargenBusqueda  float32 = 4 * 0.25 * tema.Rem
	RellenoBusqueda float32 = 2.5 * 0.25 * tema.Rem
	// AnchoBusqueda es el ancho MEDIDO del campo (184).
	AnchoBusqueda float32 = 184
)

// AltoBusqueda es lo que ocupa la franja con su filete: 50, medido.
var AltoBusqueda = 2*RellenoBusqueda + ui.AltoCampo(ui.CampoMD) + tema.Borde

// AltoCabeceraLista es el `min-h-12` de SectionHeader: 42, medido.
var AltoCabeceraLista float32 = ui.MinCabeceraApp

// FilasEsqueleto son las ocho filas de carga que pinta la web.
const FilasEsqueleto = 8

// AltoEsqueleto es el alto de una fila del esqueleto: `h-[83px]`, la MISMA
// geometría que la fila real para que el layout no salte al llegar los datos.
//
// Fue 83 hasta que la web lo corrigió (era la cuenta de la fila con el rem de 16), y
// aquí se había copiado el 83 tal cual. Lo ata `TestElEsqueletoMideLaFila` contra el
// literal de `MessageList.tsx`, para que no vuelva a quedarse atrás.
const AltoEsqueleto float32 = 83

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
	// cambio.
	Filtro    FiltroRapido
	AlFiltrar func(FiltroRapido)
	// Logo es el logo del remitente de una dirección si ya ha llegado (Buzon.LogoDe);
	// nil, o un Logo nil, deja las iniciales.
	Logo func(correo string) image.Image
	// FiltroTope dice que el filtro ya pidió sus páginas automáticas sin encontrar
	// nada y quedan más: el vacío ofrece «Cargar más» (AlSeguirFiltro).
	FiltroTope     bool
	AlSeguirFiltro func()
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
	// Acciones son las del triaje de cada fila (las monta el Buzón según la vista), y
	// Etiquetas el registro con el que se pintan sus chips.
	Acciones  *Acciones
	Etiquetas []Etiqueta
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

	AlElegir func(Conversacion)
	// AlMarcar es la casilla de una fila: su índice en el orden visible, que es con lo
	// que se arma el rango de Mayúsculas + clic.
	AlMarcar     func(c Conversacion, indice int)
	AlBuscar     func(string)
	AlRedactar   func()
	AlReintentar func()
	r            *bandejaRenderer

	// AlFinal pide la página siguiente. Se llama FUERA del reciclado de la lista
	// (`fyne.Do`): repintar la bandeja desde dentro de su propio `UpdateItem` es
	// reentrar en el layout que la está pintando.
	AlFinal func()
	// Refresco shares the mailbox request lifecycle with pull-to-refresh.
	Refresco ui.RefrescoLista
}

var _ fyne.Widget = (*Bandeja)(nil)

// NuevaBandeja crea la columna con su traductor.
func NuevaBandeja(t *i18n.Translator, l i18n.Locale) *Bandeja {
	b := &Bandeja{T: t, Locale: l, Ahora: time.Now, Marcadas: map[string]bool{}, Lote: &Lote{}}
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

// EnfocarBusqueda es el atajo «/»: el cursor al campo de búsqueda.
func (b *Bandeja) EnfocarBusqueda() {
	if b.r == nil {
		return
	}
	if c := fyne.CurrentApp().Driver().CanvasForObject(b); c != nil {
		c.Focus(b.r.busqueda)
	}
}

// VerFila trae a la vista la fila i: bajar con j más allá de lo visible no puede ser
// navegar a ciegas.
func (b *Bandeja) VerFila(i int) {
	if b.r != nil && i >= 0 && i < len(b.Conversaciones) {
		b.r.lista.ScrollTo(i)
	}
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
	if sinLeer > 0 {
		return b.T.T("list.unreadCount", i18n.Vars{"count": sinLeer})
	}
	return b.T.T("list.conversationCount", i18n.Vars{"count": n})
}

// CreateRenderer compone cabecera, búsqueda y cuerpo.
func (b *Bandeja) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &bandejaRenderer{
		b:             b,
		fondo:         canvas.NewRectangle(tema.Color("surface", v)),
		filete:        canvas.NewRectangle(tema.Color("border", v)),
		lineaBusqueda: canvas.NewRectangle(tema.Color("border", v)),
		lineaFiltros:  canvas.NewRectangle(tema.Color("border", v)),
		conteo:        ui.NuevoRotulo("", tema.TextoXS, ui.Normal, "text-subtle"),
	}
	r.vaciar = nuevoBotonVaciar(b.T.T("purge.emptyFolder", nil), func() {
		if b.AlVaciar != nil {
			b.AlVaciar()
		}
	})
	r.leerTodo = nuevoBotonLeerTodo(b.T.T("list.markAllRead", nil), func() {
		if b.AlLeerTodo != nil {
			b.AlLeerTodo()
		}
	})
	r.cabecera = ui.NuevaCabeceraApp(b.encabezado(), r.conteo)
	r.busqueda = ui.NuevoBuscador(b.T.T("list.searchPlaceholder", nil))
	r.busqueda.Ancho = AnchoBusqueda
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
	r.seleccion = nuevaBarraSeleccion(b.T, b.Lote)
	r.filtros = b.botonesFiltro()
	filtrosObjs := make([]fyne.CanvasObject, len(r.filtros))
	for i, f := range r.filtros {
		filtrosObjs[i] = f
	}
	r.tiraFiltros = ui.NuevaTiraDeslizable(ui.SueloTactil(ui.MedidaBoton("", ui.TallaXS, 0).Height), huecoFiltros, filtrosObjs...)

	// Cada celda es una fila de conversación y, escondido, el pie de «Cargar más», que
	// solo se ve en la celda de después de la última cuando quedan páginas (pielista.go).
	var lista *widget.List
	lista = widget.NewList(
		b.celdas,
		func() fyne.CanvasObject {
			f := NuevaFilaConversacion()
			// La rueda vertical sobre la tira de triaje sigue siendo de la lista.
			f.AlDesplazarV = func(e *fyne.ScrollEvent) { lista.ScrollToOffset(lista.GetScrollOffset() - e.Scrolled.DY) }
			t := b.T
			pie := nuevoPieLista(t.T("list.loadingMoreShort", nil), t.T("list.loadingMore", nil), t.T("common.loadMore", nil), func() {
				if b.AlFinal != nil {
					b.AlFinal()
				}
			})
			pie.Hide()
			return container.NewStack(f, pie)
		},
		func(i widget.ListItemID, o fyne.CanvasObject) {
			f, pie := celdaDe(o)
			if f == nil || i < 0 || i >= b.celdas() {
				return
			}
			if b.HayMas && !b.CargandoMas && b.AlFinal != nil && i >= len(b.Conversaciones)-casiAlFinal {
				fyne.Do(b.AlFinal)
			}
			if i == len(b.Conversaciones) {
				f.Hide()
				pie.Poner(b.CargandoMas)
				pie.Show()
				return
			}
			pie.Hide()
			f.Show()
			b.rellenar(f, i, b.Conversaciones[i])
		},
	)
	r.lista = lista
	// Una fila vacía al final en el teléfono: «Redactar» flotante tapaba la última.
	r.reserva = ui.ReservarEnLista(lista)
	r.cuerpo = ui.EnvolverLista(lista)

	r.esqueleto = nuevoEsqueleto(b.T.T("list.loading", nil))
	r.vacio = ui.NuevoVacio("", "")
	b.r = r
	r.objetos = []fyne.CanvasObject{
		r.fondo, r.cabecera, r.busqueda, r.opciones, r.limpiar, r.lineaBusqueda, r.lineaFiltros, r.tiraFiltros,
	}
	r.objetos = append(r.objetos, r.seleccion, r.cuerpo, r.esqueleto, r.vacio, r.filete)
	r.Refresh()
	return r
}

// celdas es el largo de la lista: las conversaciones y, si quedan páginas, el pie.
func (b *Bandeja) celdas() int {
	n := len(b.Conversaciones)
	if b.HayMas && n > 0 {
		n++
	}
	return n
}

// celdaDe saca de una celda reciclada su fila y su pie.
func celdaDe(o fyne.CanvasObject) (*FilaConversacion, *pieLista) {
	c, ok := o.(*fyne.Container)
	if !ok || len(c.Objects) != 2 {
		return nil, nil
	}
	f, _ := c.Objects[0].(*FilaConversacion)
	pie, _ := c.Objects[1].(*pieLista)
	if f == nil || pie == nil {
		return nil, nil
	}
	return f, pie
}

// rellenar es el `UpdateItem`: pone en la fila reciclada todo lo que depende del
// idioma, que es de la app y no del widget.
func (b *Bandeja) rellenar(f *FilaConversacion, i int, c Conversacion) {
	asunto := c.Ultimo.Asunto
	if asunto == "" {
		asunto = b.T.T("common.noSubject", nil)
	}
	f.ConCasilla = !b.SoloLectura
	f.Abierta = c.HiloID == b.AbiertaID
	f.Marcada = b.Marcadas[c.HiloID]
	f.SeleccionActiva = !b.SoloLectura && b.seleccionActiva()
	f.SinLeerTexto = b.T.T("list.unreadPrefix", nil)
	f.RespondidaTexto = b.T.T("list.answered", nil)
	f.T = b.T
	f.Acciones = nil
	if !b.SoloLectura {
		f.Acciones = b.Acciones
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
	fecha := FechaCorta(b.Locale, c.Ultimo.FechaDeOrden(), b.Ahora())
	vuelve, pospuesta := b.Vuelven[c.HiloID]
	if pospuesta {
		fecha = FechaCorta(b.Locale, vuelve.In(time.Local), b.Ahora())
	}
	f.Pospuesta = pospuesta
	f.Vuelta = !pospuesta && !c.Ultimo.Vuelto.IsZero()
	f.VueltaTexto = ""
	if f.Vuelta {
		f.VueltaTexto = b.T.T("snooze.returned", i18n.Vars{"date": FechaLarga(b.Locale, c.Ultimo.Vuelto.In(time.Local))})
	}
	f.Poner(c, quien, asunto, fecha)
}

type bandejaRenderer struct {
	b                                          *Bandeja
	fondo, filete, lineaBusqueda, lineaFiltros *canvas.Rectangle
	filtros                                    []*ui.Boton
	tiraFiltros                                *ui.TiraDeslizable
	cabecera                                   *ui.CabeceraApp
	conteo                                     *ui.Rotulo
	busqueda                                   *ui.Entrada
	opciones                                   *ui.Boton
	limpiar                                    *ui.Boton
	vaciar, leerTodo                           *botonGlifo
	seleccion                                  *BarraSeleccion
	lista                                      *widget.List
	reserva                                    *ui.ReservaEnLista
	cuerpo                                     fyne.CanvasObject
	esqueleto                                  *ui.FilasEsqueleto
	vacio                                      *ui.Vacio
	marcaVacio                                 marcaVacio // con qué se pintó `vacio`
	objetos                                    []fyne.CanvasObject
	// altos son las filas a las que se ha dado un alto propio (las que llevan chips),
	// para devolverlas a los 83 cuando dejan de llevarlos.
	altos map[int]float32
	// marcadas es CuantasMarcadas() del último Refresh: lo leen las filas al rellenarse.
	marcadas int
	// anchoAltos es el ancho con el que se ajustaron los altos y altosAlDia dice que la
	// lista no ha cambiado desde entonces: ajustarlos recorre TODAS las conversaciones,
	// y Layout llega con cada fotograma que recoloca la bandeja, no solo al cambiar.
	anchoAltos float32
	altosAlDia bool
}

func (r *bandejaRenderer) MinSize() fyne.Size {
	return fyne.NewSize(ui.AnchoPanelBase, AltoCabeceraLista+AltoBusqueda+AltoFiltros)
}

func (r *bandejaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *bandejaRenderer) Destroy()                     {}

func (r *bandejaRenderer) Layout(t fyne.Size) {
	r.fondo.Resize(t)
	// El `border-e` del envoltorio: el panel mide 280 y la sección de dentro, 279.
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

	// Los botones van con `gap-2` detrás del campo, centrados en la franja
	// (`items-center`). El campo mide sus 184 mientras quepa; si no, encoge, como el
	// envoltorio `min-w-0` del Input de la web.
	hueco := tema.Espacio(2)
	mo, ml := r.opciones.MinSize(), r.limpiar.MinSize()
	botones := hueco + mo.Width
	if r.limpiar.Visible() {
		botones += hueco + ml.Width
	}
	// En el teléfono, a todo lo que queda (`ui.AnchoBuscador`): con los 184 de escritorio
	// el campo se quedaba a media fila.
	ancho := ui.AnchoBuscador(r.busqueda, AnchoBusqueda, dentro-2*MargenBusqueda-botones)
	r.busqueda.Move(fyne.NewPos(MargenBusqueda, y+RellenoBusqueda))
	r.busqueda.Resize(fyne.NewSize(ancho, ui.AltoCampo(ui.CampoMD)))
	x := MargenBusqueda + ancho + hueco
	r.opciones.Move(fyne.NewPos(x, y+(AltoBusqueda-tema.Borde-mo.Height)/2))
	r.opciones.Resize(mo)
	r.limpiar.Move(fyne.NewPos(x+mo.Width+hueco, y+(AltoBusqueda-tema.Borde-ml.Height)/2))
	r.limpiar.Resize(ml)
	r.lineaBusqueda.Move(fyne.NewPos(0, y+AltoBusqueda-tema.Borde))
	r.lineaBusqueda.Resize(fyne.NewSize(dentro, tema.Borde))
	y += AltoBusqueda
	y = r.ponerFiltros(y, dentro)
	if r.seleccion.Visible() {
		r.seleccion.Move(fyne.NewPos(0, y))
		r.seleccion.Resize(fyne.NewSize(dentro, AltoBarraSeleccion))
		y += AltoBarraSeleccion
	}

	alto := max(t.Height-y, 0)
	r.reserva.Ajustar(0) // antes de los altos: les devuelve el suyo
	r.ajustarAltos(dentro)
	for _, o := range []fyne.CanvasObject{r.cuerpo, r.esqueleto} {
		o.Move(fyne.NewPos(0, y))
		o.Resize(fyne.NewSize(dentro, alto))
	}
	centrarVacio(r.vacio, fyne.NewPos(0, y), fyne.NewSize(dentro, alto))
}

func (r *bandejaRenderer) Refresh() {
	b := r.b
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.FillColor = tema.Color("surface", v)
	r.filete.FillColor = tema.Color("border", v)
	// Sin raya intermedia bajo la búsqueda: una sola división bajo los filtros rápidos.
	r.lineaBusqueda.FillColor = color.NRGBA{}
	r.lineaFiltros.FillColor = tema.Color("border-subtle", v)
	r.pintarFiltros()

	r.cabecera.Titulo = b.encabezado()
	// El conteo solo se pinta con datos: durante la carga no hay nada que contar, y
	// «0 conversaciones» mientras carga es información falsa.
	hayConteo := b.Estado == Listo && len(b.Conversaciones) > 0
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
	verlo(r.limpiar, b.Consulta != "")
	marcadas := b.CuantasMarcadas()
	r.marcadas, r.altosAlDia = marcadas, false
	r.seleccion.Cuantas, r.seleccion.Todas = marcadas, marcadas > 0 && marcadas == len(b.Conversaciones)
	verlo(r.seleccion, !b.SoloLectura && marcadas > 0 && b.Estado == Listo)

	verlo(r.esqueleto, b.Estado == Cargando)
	verlo(r.cuerpo, b.Estado == Listo)
	fin := b.Estado != Cargando && b.Estado != Listo
	verlo(r.vacio, fin)
	if fin {
		r.ponerVacio()
	}

	r.lista.Refresh()
	for _, o := range r.objetos {
		o.Refresh()
	}
	r.Layout(b.Size())
}

// ponerAccionesCabecera cambia los botones de la cabecera. Cambiar `Acciones` a secas no
// basta: CabeceraApp arma la lista de lo que pinta al crear su renderer, así que un botón
// que llegaba después se colocaba (el conteo le hacía sitio) pero no se pintaba ni
// recibía el clic. Le pasaba a «Vaciar carpeta» al entrar en la Papelera: el hueco
// estaba y el botón no. Con otras acciones, la cabecera se rehace.
func (r *bandejaRenderer) ponerAccionesCabecera(acciones []fyne.CanvasObject) {
	if slices.Equal(acciones, r.cabecera.Acciones) {
		return
	}
	nueva := ui.NuevaCabeceraApp(r.cabecera.Titulo, acciones...)
	cambiar(r.objetos, r.cabecera, nueva)
	r.cabecera = nueva
}

// ajustarAltos le da a cada fila con etiquetas el alto que le piden sus chips, que es
// lo único de la fila que no mide siempre 83. `widget.List` aplica a todas el
// mínimo de la plantilla, así que la excepción se declara fila a fila.
func (r *bandejaRenderer) ajustarAltos(ancho float32) {
	b := r.b
	if ancho <= 0 || (r.altosAlDia && ancho == r.anchoAltos) {
		return
	}
	r.anchoAltos, r.altosAlDia = ancho, true
	if r.altos == nil {
		r.altos = map[int]float32{}
	}
	vistas := map[int]bool{}
	for i, c := range b.Conversaciones {
		chips := EtiquetasDe(c, b.Etiquetas)
		if len(chips) == 0 {
			continue
		}
		alto := AltoFilaCon(chips, AnchoTextoFila(ancho))
		vistas[i] = true
		if r.altos[i] != alto {
			r.altos[i] = alto
			r.lista.SetItemHeight(i, alto)
		}
	}
	for i := range r.altos {
		if !vistas[i] {
			delete(r.altos, i)
			r.lista.SetItemHeight(i, AltoFilaConversacion())
		}
	}
}

// ponerVacio escribe el estado que toca. Son CUATRO textos distintos y no uno: «no
// hay correos», «no hay resultados para “…”», «no he podido preguntar» y «no tienes
// permiso» dicen cosas distintas, y enseñar el primero cuando pasó el tercero es lo
// que hace que alguien deje de buscar un correo que sí existe.
func (r *bandejaRenderer) ponerVacio() {
	b, t := r.b, r.b.T
	var titulo, desc string
	var accion fyne.CanvasObject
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
		if b.Filtro != FiltroTodas && b.AlFiltrar != nil {
			// La lupa y no el sobre: no es que no haya correo, es que no se ha encontrado.
			titulo = t.T("filter.emptyTitle", nil)
			desc = t.T("filter.emptyDescription", nil)
			marca = conIlustracion(iconos.VacioBusqueda)
			accion = ui.NuevoBoton(t.T("filter.showAll", nil), func() { b.AlFiltrar(FiltroTodas) }).
				Con(ui.Secundario, ui.TallaSM)
			// Tras el tope de páginas automáticas, seguir buscando lo decide quien mira:
			// «Ver todas» sigue a mano pulsando el filtro activo de la franja.
			if b.FiltroTope && b.AlSeguirFiltro != nil {
				accion = ui.NuevoBoton(t.T("common.loadMore", nil), b.AlSeguirFiltro).
					Con(ui.Secundario, ui.TallaSM)
			}
			break
		}
		if b.Buscando {
			titulo = t.T("list.emptySearchTitle", i18n.Vars{"query": b.Consulta})
			desc = t.T("list.emptySearchDescription", nil)
			marca = conIlustracion(iconos.VacioBusqueda)
			break
		}
		titulo = t.T("list.emptyTitle", i18n.Vars{"folder": b.nombre()})
		desc = t.T("list.emptyDescription", nil)
		redactar := true
		if propio, hay := vaciosPorRol[b.Rol]; hay {
			titulo, desc, redactar = t.T(propio.titulo, nil), t.T(propio.desc, nil), propio.redactar
			marca = conIlustracion(propio.ilus)
		}
		if redactar && !b.SoloLectura {
			boton := ui.NuevoBoton(t.T("nav.compose", nil), b.AlRedactar).Con(ui.Primario, ui.TallaSM)
			boton.Icono = iconos.Mas // `leadingIcon={<Icon name="plus" />}`
			accion = boton
		}
	case Cargando, Listo:
	}
	if nuevo := ponerEstado(r.vacio, &r.marcaVacio, titulo, desc, accion, marca); nuevo != r.vacio {
		cambiar(r.objetos, r.vacio, nuevo)
		r.vacio = nuevo
	}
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

// nuevoEsqueleto son las ocho filas grises de la carga, con la geometría de la fila
// real: `h-[83px] gap-3 px-3` con el punto de 7, el avatar de 40 y una columna `flex-1`
// cuya primera línea es `justify-between items-center` (remitente al 45 % y meta de
// 36 px a la derecha, centrada con él) y después dos barras de 12 px al 80 % y 65 % de
// la columna, con el `mt-2` entre ellas. Todo se centra en la caja de CONTENIDO, que
// es la fila menos su `border-b`.
//
// Es `ui.FilasEsqueleto` con la receta de la bandeja: un solo latido para las ocho y un
// solo «Cargando conversaciones…», que es el `sr-only role="status"` de la web.
func nuevoEsqueleto(rotulo string) *ui.FilasEsqueleto {
	const (
		altoL1 float32 = 14
		altoL2 float32 = 12
	)
	f := ui.NuevasFilasEsqueleto(FilasEsqueleto, ui.DelanteroAvatar, 3).ConReceta(ui.RecetaEsqueleto{
		Alto:           AltoEsqueleto,
		Izq:            ui.InicioFila() + PuntoSinLeer + HuecoDelantero,
		Der:            MargenFila,
		Delantero:      ui.MedidaAvatar(ui.AvatarMD),
		HuecoDelantero: HuecoBloque,
		Rayas: []ui.RayaEsqueleto{
			// El remitente no puede comerse la meta: en la web el `justify-between` con
			// `gap-3` encoge la barra antes que solaparlas.
			{Alto: altoL1, Partes: []float32{parteL1Esqueleto}, Cola: fyne.NewSize(anchoMetaEsqueleto, altoL2)},
			{Alto: altoL2, Partes: []float32{parteL2Esqueleto}},
			{Alto: altoL2, Partes: []float32{parteL3Esqueleto}},
		},
		HuecoRayas: 2 * 0.25 * tema.Rem, // el `mt-2` entre barras
	}).ConRotulo(rotulo)
	f.Filete = true // el `divide-y` de la lista
	return f
}
