// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"image/color"
	"math"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// Paridad web: la `BarraDeCuaderno` de NotesApp.tsx.

// LA BARRA DEL CUADERNO, medida en producción el 2026-09-21.
//
//	franja        min-h-12 → 48 de alto mínimo, `px-4 py-2 gap-2`, filete abajo   hoja
//	título        text-lg 15,75/22,75 peso 600                                    MEDIDO
//	filtro        21 × 182 (`max-w-52`), `px-1.5`                                 MEDIDO
//	desplegables  28 de alto, `px-3`, 11,38/15,75 peso 600, radio 6, borde 1      MEDIDO
//	iconos        24 × 24 (deshacer, rehacer, ajustes)                            MEDIDO
//	«Nueva nota»  28 de alto × 102                                                MEDIDO
//
// Los 28 y los 24 salen del catálogo sin tocar nada: `ui.TallaSM` es `h-8` (28) y
// `ui.LadoIconoSM` es 24. No hay una sola medida propia en este fichero, que es como
// tiene que ser.
const (
	// AltoBarra es el `min-h-12`. Mínimo: con la ventana estrecha el filtro baja a su
	// propia fila y la barra crece, igual que en la web.
	AltoBarra = 12 * 0.25 * tema.Rem
	// MargenBarra, MargenBarraAncha, RellenoBarra y HuecoBarra son `px-4 sm:px-6 py-3` y `gap-2`.
	MargenBarra      = 4 * 0.25 * tema.Rem
	MargenBarraAncha = 6 * 0.25 * tema.Rem
	RellenoBarra     = 3 * 0.25 * tema.Rem
	HuecoBarra       = 2 * 0.25 * tema.Rem
	// AnchoFiltro es `max-w-52` (13 rem): 182 medidos.
	AnchoFiltro = 52 * 0.25 * tema.Rem
	// GlifoBarra es el `size={16}` de los glifos de los desplegables, y GlifoAccion el
	// `size={16}` de los botones de icono.
	GlifoBarra  = 16
	GlifoAccion = 16
)

// Barra es la barra del cuaderno abierto: título, candado, filtro, orden, etiquetas,
// exportar, deshacer, rehacer, ajustes y «nueva nota».
//
// Como todo en este paquete es estado puro: se rellenan los campos y se pide `Objeto`.
type Barra struct {
	tr *i18n.Translator

	Cuaderno Cuaderno
	Filtro   string
	Orden    Orden
	// Etiquetas enciende el desplegable de «filtrar por etiqueta», que la web solo
	// pinta cuando hay alguna, y FiltroEstado es el estado por el que se filtra.
	Etiquetas    []api.Tag
	FiltroEstado string
	// AlaVista y Total son cuántas notas deja el filtro y cuántas hay sin él.
	AlaVista, Total int
	// Bloqueado es el cuaderno cifrado y cerrado; SinRed desactiva lo que escribe.
	Bloqueado bool
	SinRed    bool
	// Deshacer y Rehacer son la etiqueta de lo siguiente que se puede deshacer o
	// rehacer, vacía si no hay nada. Es lo que decide si el botón está inerte y lo que
	// va en su nombre accesible («Deshacer: mover»).
	Deshacer string
	Rehacer  string
	// Estrecha hace que el filtro abierto ocupe su propia fila. «Nueva nota» conserva
	// su texto, también en el teléfono; las herramientas secundarias van en «…».
	Estrecha bool
	// RepiteLaBarra es que el nombre del cuaderno ya lo dice la barra de la app: por
	// debajo de 768 la barra móvil —en el teléfono, la barra única— lleva el título, y
	// la franja dejaba «Mudanza» bajo «Mudanza». Entonces la franja no pinta el nombre
	// ni su emoji y quedan las acciones, como el `RepiteLaBarra` de `ui.CabeceraApp`.
	RepiteLaBarra bool

	AlFiltrar      func(string)
	AlOrdenar      func(Orden)
	AlFiltroEstado func(string)
	AlExportar     func(formato string, ver bool)
	AlDeshacer     func()
	AlRehacer      func()
	AlAjustes      func()
	// AlAtajos abre la hoja de «?» (atajos_app.go). Nil o en un aparato táctil, sin
	// teclado al que enseñársela, no sale.
	AlAtajos func()
	// AlCompartir es «Compartir con personas» del cuaderno: solo su dueño. Nil: no sale.
	AlCompartir func()
	// AlMoverCuaderno es «Mover cuaderno a…» del abierto. Nil: no sale (sin red, de
	// lectura, un día del diario o sin permiso para cambiarlo de padre).
	AlMoverCuaderno func()
	// Atras y Adelante son adónde llevan (recorrido.go), vacíos si no hay; AlIrA abre «Ir a».
	Atras, Adelante     string
	AlAtras, AlAdelante func()
	AlIrA               func()
	// ConSeleccion, ConTablero y ConDuplicar dicen si el «…» ofrece elegir varias notas
	// (seleccion.go), ver el cuaderno como tablero (tablero.go) y duplicarlo (duplicar.go).
	ConSeleccion, ConTablero, ConDuplicar bool
	AlSeleccionar, AlTablero, AlDuplicar  func()
	// Las que solo salen si están puestas: reemplazar en el cuaderno (reemplazar_cuaderno.go),
	// sus archivos (archivos.go), el tamaño del texto (tamano_texto.go), el modo concentración
	// (concentracion.go) y el bloqueo por inactividad (autobloqueo.go).
	AlRevision, AlBorrarCuaderno                                      func()
	AlReemplazar, AlArchivos, AlTamano, AlConcentrarse, AlAutobloqueo func()
	// AlFavorito lo pone o lo quita de favoritos, y Favorito dice si ya lo es.
	AlFavorito func()
	Favorito   bool
	// AlImagenLocal es «Añadir una imagen del equipo…» (Sytue Office, N-06), con su
	// rótulo. Nil: no sale.
	AlImagenLocal     func()
	RotuloImagenLocal string
	// AlImagenURL es «Añadir una imagen de una dirección web…» (Sytue Office,
	// imagen_url.go), con su rótulo. Nil: no sale.
	AlImagenURL     func()
	RotuloImagenURL string
	AlNuevaNota     func()
	AlDesbloquear   func()
	AlBloquear      func()
	// AlMenu abre un menú superpuesto. Lo pone la pantalla, que es quien tiene el
	// lienzo donde la capa se dibuja.
	AlMenu func(disparador fyne.CanvasObject, m *ui.Menu)

	// AlAbrirFiltro abre o cierra el filtro de texto de una PÁGINA (la lupa de `Acciones`):
	// lo pone la pantalla, que es quien repinta y da el foco al campo.
	AlAbrirFiltro func()
	// AlCerrarFiltro cierra el filtro abierto y limpia la consulta (el botón `close` en
	// línea junto al campo, como `NotesApp.tsx:3572-3583`).
	AlCerrarFiltro func()

	// filtro es el campo de filtrar, y es SIEMPRE el mismo: la pantalla se repinta con
	// cada letra, y un campo nuevo en cada repintado perdía el foco al teclear la
	// primera.
	filtro *ui.Entrada
	// lupa es el botón que abre el filtro, para devolverle el foco al cerrarlo.
	lupa *ui.BotonIcono
	// Filtrando es la lupa de una página abierta: con algo escrito el campo se queda
	// aunque se cierre, o no se sabría por qué faltan notas.
	Filtrando bool
	// foco recuerda sólo el último botón de esta barra que recibió el foco. Sobrevive
	// al repintado de sus controles: pulsar una herramienta no termina la nota abierta.
	foco fyne.Focusable
}

// enPagina dice si el cuaderno se pinta como PÁGINA: un día y un cuaderno en lista llevan
// su título en la página y sus acciones al lado, sin barra encima (NotesApp.tsx, `enDia`).
// La barra se queda donde las notas ocupan todo el ancho —columnas, lienzo libre, árbol—
// y en un cuaderno cifrado, que necesita a la vista el botón del candado.
func enPagina(c Cuaderno) bool {
	return c.ID != "" && !c.Cifrado && (c.Crudo.DailyDate != "" || c.Vista == Lista)
}

// NuevaBarra crea la barra.
func NuevaBarra(tr *i18n.Translator) *Barra { return &Barra{tr: tr, Orden: OrdenManual} }

// Objeto arma la franja entera.
func (b *Barra) Objeto(v tema.Variante) fyne.CanvasObject {
	t := b.tr.T
	piezas := []fyne.CanvasObject{}

	if b.Cuaderno.Emoji != "" && !b.RepiteLaBarra {
		piezas = append(piezas, ui.Texto(b.Cuaderno.Emoji, tema.TextoLG, ui.SemiNegrita,
			tema.Color("text", v)))
	}
	// El nombre CEDE (`min-w-0 truncate`): una caja de línea que recorta con elipsis.
	// En un diario el título es el día y ya lo escribe la página (`sr-only` en la web).
	// Vacío, la caja sigue empujando las acciones a la derecha (`mr-auto`).
	nombre := b.Cuaderno.Titulo
	if b.Cuaderno.Crudo.DailyDate != "" || b.RepiteLaBarra {
		nombre = ""
	}
	piezas = append(piezas, lineaTok(nombre, tema.TextoLG, ui.SemiNegrita, "text", v))

	// El candado solo existe en un cuaderno cifrado, y dice lo CONTRARIO de su estado:
	// cerrado ofrece abrirlo y abierto ofrece cerrarlo ya.
	var candado fyne.CanvasObject
	if b.Cuaderno.Cifrado {
		clave, accion := "crypto.lockNow", b.AlBloquear
		if b.Bloqueado {
			clave, accion = "crypto.unlock", b.AlDesbloquear
		}
		bt := ui.NuevoBoton(t(clave, nil), func() { llamar0(accion) })
		bt.Variante, bt.Talla = ui.Fantasma, ui.TallaSM
		bt.Icono, bt.TamIcono = iconos.Candado, GlifoBarra
		bt.AlEnfocar = func() { b.foco = bt }
		candado = bt
	}

	nueva := ui.NuevoBoton(t("note.new", nil), func() { llamar0(b.AlNuevaNota) })
	nueva.Talla, nueva.Icono, nueva.TamIcono = ui.TallaSM, iconos.Mas, GlifoBarra
	nueva.Inerte = b.Bloqueado || b.SinRed
	nueva.AlEnfocar = func() { b.foco = nueva }

	// El título es `mr-auto flex min-w-0 items-center gap-2`: el emoji y el nombre juntos,
	// y todo lo que sobre de la primera fila detrás de él.
	titulo := container.New(&filaElastica{hueco: HuecoBarra, elastico: len(piezas) - 1}, piezas...)
	acciones, grupoFiltro := b.accionesConFiltro()
	items := sinNil(append(append([]fyne.CanvasObject{titulo, candado}, acciones...), nueva))
	entera := -1
	if b.Estrecha && grupoFiltro != nil {
		items = append(slices.DeleteFunc(items, func(o fyne.CanvasObject) bool { return o == grupoFiltro }), grupoFiltro)
		entera = len(items) - 1
	}
	fondo := canvas.NewRectangle(tema.Color("surface", v))
	filete := canvas.NewRectangle(tema.Color("border-subtle", v))
	px, py := float32(MargenBarraAncha), float32(RellenoBarra)
	if b.Estrecha {
		px = MargenBarra
	}
	if b.RepiteLaBarra {
		py = tema.Espacio(2) // `max-md:py-2`: sin título, solo quedan las acciones
	}
	flex := &barraFlex{
		entera: entera, px: px, py: py, hueco: HuecoBarra,
		minAlto: AltoBarra, auto: true,
	}
	return container.New(flex, append([]fyne.CanvasObject{fondo, filete}, items...)...)
}

// campoFiltro es el campo de filtrar, creado una sola vez. El texto solo cambia
// tecleando —la web tampoco lo vacía al cambiar de cuaderno—, así que `Filtro` se lee al
// crearlo y después manda el campo.
func (b *Barra) campoFiltro() *ui.Entrada {
	if b.filtro == nil {
		b.filtro = ui.NuevaEntrada(b.tr.T("filter.placeholder", nil)).Con(ui.CampoSM)
		b.filtro.Ancho, b.filtro.Busqueda = AnchoFiltro, true
		b.filtro.PonerTexto(b.Filtro)
		b.filtro.AlCambiar(func(s string) { llamar1(b.AlFiltrar, s) })
		// Escape lo vacía y lo cierra, y el foco vuelve a la lupa que lo abrió.
		b.filtro.AlTeclear = func(k *fyne.KeyEvent) bool {
			if k.Name != fyne.KeyEscape {
				return false
			}
			c := fyne.CurrentApp().Driver().CanvasForObject(b.filtro)
			b.cerrarFiltro()
			if c != nil && b.lupa != nil {
				c.Focus(b.lupa)
			}
			return true
		}
	}
	return b.filtro
}

// VaciarFiltro deja el filtro de texto en blanco, también en el campo si ya existe.
func (b *Barra) VaciarFiltro() {
	b.Filtro, b.Filtrando = "", false
	if b.filtro != nil {
		b.filtro.PonerTexto("")
	}
}

// conservaEdicion reconoce las herramientas de la barra, incluido el editor interno
// del filtro. El foco puede quedarse en el control: no se devuelve al cuerpo mientras
// la persona lo esté usando.
func (b *Barra) conservaEdicion(f fyne.Focusable) bool {
	return f != nil && (f == b.foco || b.filtro != nil && b.filtro.Enfocado())
}

// menuIcono es un botón de icono con un glifo de esta app que abre un menú.
func (b *Barra) menuIcono(d, rotulo string, menu func() *ui.Menu) *ui.BotonIcono {
	var bt *ui.BotonIcono
	bt = b.accionPropia(d, rotulo, false, func() {
		if m := menu(); m != nil && b.AlMenu != nil {
			b.AlMenu(bt, m)
		}
	})
	return bt
}

// Acciones agrupa las herramientas del cuaderno: filtro, exportar y «…». En un día
// o una lista acompaña al título de la página; en las demás vistas, a «Nueva nota».
func (b *Barra) Acciones(_ tema.Variante) []fyne.CanvasObject {
	out, _ := b.accionesConFiltro()
	return out
}

func (b *Barra) accionesConFiltro() ([]fyne.CanvasObject, fyne.CanvasObject) {
	t := b.tr.T
	var (
		out         []fyne.CanvasObject
		grupoFiltro fyne.CanvasObject
		cuantas     fyne.CanvasObject
	)
	if strings.TrimSpace(b.Filtro) != "" || b.FiltroEstado != "" {
		cuantas = container.New(ui.Fila{}, lineaTok(t("filter.shown", i18n.Vars{"count": b.AlaVista, "total": b.Total}),
			tema.TextoXS, ui.Normal, "text-muted", tema.De(fyne.CurrentApp().Settings().ThemeVariant())))
	}
	switch {
	case b.Filtrando || b.Filtro != "":
		cerrar := ui.NuevoBotonIcono(iconos.Cerrar, t("common.close", nil), b.cerrarFiltro)
		cerrar.Lado, cerrar.TamIcono = ui.LadoIconoSM, GlifoAccion
		cerrar.AlEnfocar = func() { b.foco = cerrar }
		grupoFiltro = container.New(&filaElastica{hueco: tema.Espacio(1), elastico: 1}, cerrar, b.campoFiltro())
		if cuantas != nil && b.Estrecha { // en el teléfono, debajo del campo
			grupoFiltro = container.New(ui.Columna{Hueco: tema.Espacio(1)}, grupoFiltro, cuantas)
			cuantas = nil
		}
		out = append(out, grupoFiltro)
	case b.Cuaderno.Crudo.DailyDate == "":
		lupa := ui.NuevoBotonIcono(iconos.Buscar, t("filter.placeholder", nil), func() { llamar0(b.AlAbrirFiltro) })
		lupa.Lado, lupa.TamIcono = ui.LadoIconoSM, GlifoAccion
		lupa.AlEnfocar = func() { b.foco = lupa }
		b.lupa = lupa
		out = append(out, lupa)
	}
	if cuantas != nil {
		out = append(out, container.New(ui.Margen{Izq: tema.Espacio(1), Der: tema.Espacio(1)}, cuantas))
	}
	out = append(out, b.menuIcono(BajarD, t("export.label", nil), b.menuExportar))
	var mas *ui.BotonIcono
	mas = ui.NuevoBotonIcono(iconos.Puntos, t("common.more", nil), func() {
		if b.AlMenu != nil {
			b.AlMenu(mas, b.menuMas())
		}
	})
	mas.Lado, mas.TamIcono = ui.LadoIconoSM, GlifoAccion
	mas.AlEnfocar = func() { b.foco = mas }
	if e := b.nombreFiltrado(); e != "" {
		// Con el menú cerrado no se ve que hay un estado filtrando: lo dice un punto, y el nombre.
		mas.Rotulo = t("common.more", nil) + ". " + t("tags.filterBy", nil) + ": " + e
		return append(out, container.New(puntoEnEsquina{}, mas,
			punto(ladoPuntoFiltro, tema.Color("primary", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))))), grupoFiltro
	}
	return append(out, mas), grupoFiltro
}

// nombreFiltrado es el nombre del estado por el que se filtra, o vacío.
func (b *Barra) nombreFiltrado() string {
	for _, tag := range b.Etiquetas {
		for _, st := range tag.States {
			if b.FiltroEstado != "" && st.ID == b.FiltroEstado {
				return st.Name
			}
		}
	}
	return ""
}

// cerrarFiltro vacía el filtro de texto y esconde el campo.
func (b *Barra) cerrarFiltro() {
	if b.AlCerrarFiltro != nil {
		b.AlCerrarFiltro()
		return
	}
	b.VaciarFiltro()
	llamar1(b.AlFiltrar, "")
}

// ladoPuntoFiltro es el punto del «…» que avisa de un filtro.
const ladoPuntoFiltro = 6

// puntoEnEsquina pone el segundo objeto en la esquina de arriba a la derecha del primero, que
// es quien da la medida.
type puntoEnEsquina struct{}

func (puntoEnEsquina) MinSize(objs []fyne.CanvasObject) fyne.Size { return objs[0].MinSize() }
func (puntoEnEsquina) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	m := objs[1].MinSize()
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(t)
	objs[1].Move(fyne.NewPos(t.Width-m.Width-tema.Espacio(1), (t.Height-objs[0].MinSize().Height)/2+tema.Espacio(1)))
	objs[1].Resize(m)
}

// entradasDeEtiquetas son las del «…» que filtran por el estado de una etiqueta, tras su raya.
func (b *Barra) entradasDeEtiquetas() []fyne.CanvasObject {
	if len(b.Etiquetas) == 0 {
		return nil
	}
	t := b.tr.T
	es := []fyne.CanvasObject{
		ui.NuevoSeparadorMenu(),
		ui.NuevoElementoMenu(t("tags.filterBy", nil)+": "+t("filter.all", nil), iconos.Ninguno, func() { llamar1(b.AlFiltroEstado, "") }),
	}
	for _, tag := range b.Etiquetas {
		for _, st := range tag.States {
			e := ui.NuevoElementoMenu(tag.Name+": "+st.Name, iconos.Ninguno, func() { llamar1(b.AlFiltroEstado, st.ID) })
			e.Marcada = b.FiltroEstado == st.ID
			e.PuntoColor, e.TamIcono = tonoO(st.Color, color.NRGBA{}), ui.LadoPuntoMenu
			es = append(es, e)
		}
	}
	return es
}

// menuMas es el «…» de una página: deshacer y rehacer si los hay, el orden, las etiquetas
// si existen, compartir y los ajustes.
//
//nolint:gocyclo // Las entradas del menú en su orden, cada una con su condición.
func (b *Barra) menuMas() *ui.Menu {
	t := b.tr.T
	var es []fyne.CanvasObject
	if b.Deshacer != "" {
		es = append(es, ui.NuevoElementoMenu(t("history.undoOf", i18n.Vars{"action": b.Deshacer}), iconos.Ninguno, func() { llamar0(b.AlDeshacer) }))
	}
	if b.Rehacer != "" {
		es = append(es, ui.NuevoElementoMenu(t("history.redoOf", i18n.Vars{"action": b.Rehacer}), iconos.Ninguno, func() { llamar0(b.AlRehacer) }))
	}
	if len(es) > 0 {
		es = append(es, ui.NuevoSeparadorMenu())
	}
	entrada := func(rotulo string, f func()) {
		es = append(es, ui.NuevoElementoMenu(rotulo, iconos.Ninguno, func() { llamar0(f) }))
	}
	if b.Atras != "" {
		entrada(t("nav.back", nil)+": "+recortado(b.Atras, 40), b.AlAtras)
	}
	if b.Adelante != "" {
		entrada(t("nav.forward", nil)+": "+recortado(b.Adelante, 40), b.AlAdelante)
	}
	if b.AlIrA != nil {
		entrada(t("quickOpen.title", nil), b.AlIrA)
		es = append(es, ui.NuevoSeparadorMenu())
	}
	if b.ConSeleccion {
		entrada(t("select.start", nil), b.AlSeleccionar)
	}
	if b.ConTablero {
		entrada(t("board.open", nil), b.AlTablero)
	}
	opcional := func(clave string, f func()) {
		if f != nil {
			entrada(t(clave, nil), f)
		}
	}
	opcional("replaceAll.title", b.AlReemplazar)
	opcional("notebook.review", b.AlRevision)
	opcional("notebook.files", b.AlArchivos)
	if b.ConSeleccion || b.ConTablero || b.AlReemplazar != nil || b.AlArchivos != nil {
		es = append(es, ui.NuevoSeparadorMenu())
	}
	for _, o := range Ordenes {
		e := ui.NuevoElementoMenu(t(o.ClaveI18n(), nil), iconos.Ninguno, func() { llamar1(b.AlOrdenar, o) })
		e.Marcada = b.Orden == o
		es = append(es, e)
	}
	es = append(append(es, b.entradasDeEtiquetas()...), ui.NuevoSeparadorMenu())
	opcional("note.textSize", b.AlTamano)
	opcional("note.focusMode", b.AlConcentrarse)
	if b.AlTamano != nil || b.AlConcentrarse != nil {
		es = append(es, ui.NuevoSeparadorMenu())
	}
	if b.AlImagenLocal != nil {
		es = append(es, ui.NuevoElementoMenu(b.RotuloImagenLocal, iconos.Ninguno, func() { llamar0(b.AlImagenLocal) }))
	}
	if b.AlImagenURL != nil {
		es = append(es, ui.NuevoElementoMenu(b.RotuloImagenURL, iconos.Ninguno, func() { llamar0(b.AlImagenURL) }))
	}
	if b.AlCompartir != nil {
		es = append(es, ui.NuevoElementoMenu(t("sharePeople.open", nil), iconos.Ninguno, func() { llamar0(b.AlCompartir) }))
	}
	if b.AlMoverCuaderno != nil {
		es = append(es, ui.NuevoElementoMenu(t("notebook.moveTo", nil), iconos.Ninguno, func() { llamar0(b.AlMoverCuaderno) }))
	}
	if b.ConDuplicar {
		entrada(t("notebook.duplicate", nil), b.AlDuplicar)
	}
	opcional(claveFavorito(b.Favorito), b.AlFavorito)
	opcional("crypto.autoLock", b.AlAutobloqueo)
	es = append(es, ui.NuevoElementoMenu(t("notebook.settings", nil), iconos.Ninguno, func() { llamar0(b.AlAjustes) }))
	if b.AlBorrarCuaderno != nil {
		e := ui.NuevoElementoMenu(t("notebook.delete", nil), iconos.Ninguno, b.AlBorrarCuaderno)
		e.Peligro = true
		es = append(es, e)
	}
	// La hoja de «?», también a la vista: quien no sabe que «?» la abre no la encuentra.
	if b.AlAtajos != nil && !ui.EsTactil() {
		es = append(es, ui.NuevoSeparadorMenu(), ui.NuevoElementoMenu(t("editor.shortcuts", nil), iconos.Ninguno, b.AlAtajos))
	}
	return ui.NuevoMenu(es...)
}

// recortado es `s` en `n` letras como mucho, con su «…».
func recortado(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return strings.TrimSpace(string(r[:n-1])) + "…"
	}
	return s
}

// accionPropia es un botón de icono de 24 con un glifo de esta app.
func (b *Barra) accionPropia(d, rotulo string, inerte bool, alPulsar func()) *ui.BotonIcono {
	bt := ui.NuevoBotonIcono(iconos.Ninguno, rotulo, func() {
		if !inerte {
			llamar0(alPulsar)
		}
	})
	bt.Glifo = iconos.TrazoDeRuta(d, GlifoAccion, tema.Color("text", tema.Claro))
	bt.Lado, bt.TamIcono = ui.LadoIconoSM, GlifoAccion
	// `disabled:opacity-40`: el glifo al 40 % y el botón sin puntero ni foco.
	bt.Inerte = inerte
	bt.AlEnfocar = func() { b.foco = bt }
	return bt
}

// menuExportar son los cinco formatos y, separada, la vista previa.
//
// Solo el PDF se abre para VER, y es deliberado: lo pinta el visor del navegador o del
// sistema, que es un proceso aparte. Es la misma regla que la web.
func (b *Barra) menuExportar() *ui.Menu {
	elementos := make([]fyne.CanvasObject, 0, len(FormatosExport)+2)
	// Desde la barra se BAJAN los cinco, el PDF también: verlo es la entrada de abajo.
	for _, f := range FormatosExport {
		elementos = append(elementos, ui.NuevoElementoMenu(b.tr.T("export."+f.ID, nil),
			iconos.Ninguno, func() { llamar2(b.AlExportar, f.ID, false) }))
	}
	elementos = append(elementos, ui.NuevoSeparadorMenu(),
		ui.NuevoElementoMenu(b.tr.T("export.view", nil), iconos.Ninguno,
			func() { llamar2(b.AlExportar, "pdf", true) }))
	return ui.NuevoMenu(elementos...)
}

// franja coloca el fondo, las dos filas y el filete de abajo.
//
// Es `flex flex-wrap items-center gap-2 px-4 py-2 border-b`: el título a la izquierda
// con `mr-auto` y el resto pegado a la derecha, y el filete SIN ocupar sitio en la
// altura del contenido, como un `border-b` de CSS.
type franja struct{}

var _ fyne.Layout = (*franja)(nil)

func (f *franja) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) < 4 {
		return fyne.Size{}
	}
	izq, der := objs[1].MinSize(), objs[2].MinSize()
	alto := max(izq.Height, der.Height) + 2*RellenoBarra
	return fyne.NewSize(izq.Width+der.Width+2*MargenBarra+HuecoBarra,
		max(alto, AltoBarra)+tema.Borde)
}

func (f *franja) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if len(objs) < 4 {
		return
	}
	fondo, izq, der, filete := objs[0], objs[1], objs[2], objs[3]
	fondo.Move(fyne.NewPos(0, 0))
	fondo.Resize(t)
	filete.Move(fyne.NewPos(0, t.Height-tema.Borde))
	filete.Resize(fyne.NewSize(t.Width, tema.Borde))

	cuerpo := t.Height - tema.Borde
	mi, md := izq.MinSize(), der.MinSize()
	// El título CEDE y los controles NO: en un `justify-between` sin esto manda quien
	// tenga el texto más largo, y un cuaderno con nombre largo empujaba «Nueva nota»
	// fuera de la barra.
	anchoIzq := max(t.Width-2*MargenBarra-HuecoBarra-md.Width, 0)
	izq.Move(fyne.NewPos(MargenBarra, (cuerpo-mi.Height)/2))
	izq.Resize(fyne.NewSize(min(mi.Width, anchoIzq), mi.Height))
	der.Move(fyne.NewPos(max(t.Width-MargenBarra-md.Width, MargenBarra), (cuerpo-md.Height)/2))
	der.Resize(md)
}

// barraFlex es la barra del cuaderno: `flex min-h-12 flex-wrap items-center gap-2 px-4
// py-2 border-b`. Los hijos van en fila y BAJAN a la siguiente cuando no caben; en la
// primera, el título (`mr-auto`) se queda a la izquierda y lo demás a la derecha, y en las
// siguientes todo va a la izquierda, que es lo que hace el navegador. El `gap` vale en los
// dos ejes. `entera` es el hijo con `basis-full`: ocupa su fila de lado a lado.
//
// El alto depende del ancho, así que la barra lo dice con `AltoPara` y quien la apila lo
// pregunta con el ancho de verdad (ver `pilaElastica`).
//
// Es también la barra de formato del editor (`flex flex-wrap items-center gap-0.5 px-1.5
// py-1 border-b`), sin `mr-auto` y sin alto mínimo.
type barraFlex struct {
	entera        int
	px, py, hueco float32
	minAlto       float32
	auto          bool
	// filaUnica pone todo en una fila, que se desplaza de lado en vez de envolver: la
	// barra de formato en el teléfono (`FILA_UNICA_EN_MOVIL` de la web, hasta `md`).
	filaUnica func() bool
}

// unaFila dice si la barra va en una fila.
func (f *barraFlex) unaFila() bool { return f.filaUnica != nil && f.filaUnica() }

// Los dos primeros hijos son el fondo y el filete; los demás, lo que va en la fila.
func (f *barraFlex) items(objs []fyne.CanvasObject) []fyne.CanvasObject {
	if len(objs) < 2 {
		return nil
	}
	return objs[2:]
}

// lineas reparte los hijos en filas dentro de `cabe`.
func (f *barraFlex) lineas(items []fyne.CanvasObject, cabe float32) [][]int {
	var out [][]int
	var fila []int
	var x float32
	if f.unaFila() {
		cabe = float32(math.Inf(1))
	}
	for i, o := range items {
		w := o.MinSize().Width
		if i == f.entera {
			if len(fila) > 0 {
				out = append(out, fila)
			}
			out, fila, x = append(out, []int{i}), nil, 0
			continue
		}
		if len(fila) > 0 && x+f.hueco+w > cabe {
			out, fila, x = append(out, fila), nil, 0
		}
		if len(fila) > 0 {
			x += f.hueco
		}
		fila, x = append(fila, i), x+w
	}
	if len(fila) > 0 {
		out = append(out, fila)
	}
	return out
}

func altoFila(items []fyne.CanvasObject, fila []int) float32 {
	var alto float32
	for _, i := range fila {
		alto = max(alto, items[i].MinSize().Height)
	}
	return alto
}

// AltoPara es el alto de la barra con ese ancho: las filas, sus huecos, el `py-2` y el
// filete, y nunca menos que `min-h-12`.
func (f *barraFlex) AltoPara(objs []fyne.CanvasObject, ancho float32) float32 {
	if ancho <= 0 {
		ancho = 1e6 // sin colocar todavía: todo en una fila
	}
	items := f.items(objs)
	var alto float32
	for i, fila := range f.lineas(items, ancho-2*f.px) {
		if i > 0 {
			alto += f.hueco
		}
		alto += altoFila(items, fila)
	}
	return max(alto+2*f.py, f.minAlto) + tema.Borde
}

func (f *barraFlex) MinSize(objs []fyne.CanvasObject) fyne.Size {
	var ancho float32
	for i, o := range f.items(objs) {
		if f.unaFila() {
			if i > 0 {
				ancho += f.hueco
			}
			ancho += o.MinSize().Width
			continue
		}
		ancho = max(ancho, o.MinSize().Width)
	}
	return fyne.NewSize(ancho+2*f.px, f.AltoPara(objs, 1280))
}

func (f *barraFlex) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	if len(objs) < 2 {
		return
	}
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(t)
	objs[1].Move(fyne.NewPos(0, t.Height-tema.Borde))
	objs[1].Resize(fyne.NewSize(t.Width, tema.Borde))
	items := f.items(objs)
	cabe := t.Width - 2*f.px
	lineas := f.lineas(items, cabe)
	// Las filas van centradas en el alto que tenga la barra (`items-center` con
	// `min-h-12`).
	var total float32
	for i, fila := range lineas {
		if i > 0 {
			total += f.hueco
		}
		total += altoFila(items, fila)
	}
	y := max((t.Height-tema.Borde-total)/2, f.py)
	for n, fila := range lineas {
		alto := altoFila(items, fila)
		var usado float32
		for k, i := range fila {
			if k > 0 {
				usado += f.hueco
			}
			usado += items[i].MinSize().Width
		}
		x := f.px
		for k, i := range fila {
			o := items[i]
			m := o.MinSize()
			w := m.Width
			switch {
			case i == f.entera:
				w = cabe
			case f.auto && n == 0 && k == 0 && i == 0 && usado > cabe:
				// El título cede (`min-w-0 truncate`) cuando la fila no le deja sitio.
				w = max(m.Width-(usado-cabe), 0)
			}
			o.Move(fyne.NewPos(x, y+(alto-m.Height)/2))
			o.Resize(fyne.NewSize(w, m.Height))
			x += w + f.hueco
			if f.auto && n == 0 && k == 0 && i == 0 && usado < cabe {
				x += cabe - usado // `mr-auto`
			}
		}
		y += alto + f.hueco
	}
}

// altoParaAncho lo cumplen los layouts cuyo alto depende del ancho (lo que envuelve).
type altoParaAncho interface {
	AltoPara(objs []fyne.CanvasObject, ancho float32) float32
}

// altoDe es el alto que ocupa un hijo con ese ancho: el que diga su layout si envuelve,
// y si no, su mínimo.
func altoDe(o fyne.CanvasObject, ancho float32) float32 {
	if t, ok := o.(*Tarjeta); ok {
		return MedidaTarjetaNota(t, ancho).Height
	}
	if c, ok := o.(*fyne.Container); ok {
		if a, ok := c.Layout.(altoParaAncho); ok {
			return a.AltoPara(c.Objects, ancho)
		}
	}
	return ui.AltoA(o, ancho)
}

// pilaElastica es `ui.Pila` preguntando a cada hijo su alto CON el ancho de verdad: la
// barra que envuelve mide una fila o dos según la ventana, y con su mínimo a ciegas o
// sobraba una franja o se montaba encima del lienzo.
type pilaElastica struct{ elastico int }

func (p pilaElastica) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return ui.Pila{Elastico: p.elastico}.MinSize(objs)
}

func (p pilaElastica) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	var fijo float32
	for i, o := range objs {
		if i != p.elastico && o.Visible() {
			fijo += altoDe(o, t.Width)
		}
	}
	var y float32
	for i, o := range objs {
		if !o.Visible() {
			continue
		}
		alto := altoDe(o, t.Width)
		if i == p.elastico {
			alto = max(t.Height-fijo, 0)
		}
		o.Move(fyne.NewPos(0, y))
		o.Resize(fyne.NewSize(t.Width, alto))
		y += alto
	}
}

// sinNil quita los huecos de una lista con opcionales, que es lo que deja un `? :` de
// la web al no pintar algo.
func sinNil(objs []fyne.CanvasObject) []fyne.CanvasObject {
	out := objs[:0]
	for _, o := range objs {
		if o != nil {
			out = append(out, o)
		}
	}
	return out
}

func llamar2[A, B any](f func(A, B), a A, b B) {
	if f != nil {
		f(a, b)
	}
}
