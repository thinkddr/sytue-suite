// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

// paridad-web: apps/frontend/packages/ui/src/components/SectionHeader.tsx

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// La cabecera de una vista (SectionHeader.tsx): fondo de superficie, título en `sytue-h4` y
// un filete abajo. Es el patrón canónico del título de bandeja, lista o vista de cada
// app, y NO lleva el color del producto: ese vive en el menú y en la barra.
//
// Medida en producción, y con dos alturas que salen de la misma regla (las cifras, con
// el rem de 16):
//
//	48     «Recibidos · 17 sin leer» (Mail) y «Hoy · Ver el calendario» (Hub):
//	       el contenido (26) no llega al `min-h-12`, y el mínimo manda
//	53     la cabecera de Calendar, que mete un botón de 32: ahí manda el contenido
//
// O sea `max(48, contenido + py-2.5 × 2 + 1)`. Los 48 son `min-h-12` con el rem de 16,
// y el 1 es el `border-b`, que en `border-box` va DENTRO del alto.
var (
	cabeceraPX     = tema.Espacio(4)   // px-4
	cabeceraPYv    = tema.Espacio(2.5) // py-2.5
	huecoCab       = tema.Espacio(3)   // gap-x-3
	huecoAcc       = tema.Espacio(2)   // gap-2 entre acciones
	huecoLineasCab = tema.Espacio(2)   // gap-y-2 entre las dos líneas
)

// MinCabeceraApp es el `min-h-12`: 48 con el rem de 16.
const MinCabeceraApp = 3 * tema.Rem

// CabeceraApp es SectionHeader: icono opcional, título, subtítulo opcional y acciones
// a la derecha.
//
// Con `flex-wrap`: si el icono, el título a su ancho natural y las acciones no caben en
// una línea, las acciones BAJAN a una segunda, a la izquierda y a `gap-y-2` (7). Así la
// cabecera del panel de Contacts mide 76,25 a 1280 —1 + 2 × 8,75 + 22,75 + 7 + 28—, que
// es lo medido en producción, en vez de recortar el título a «Contac…». Y ahí abajo el
// `<div class="flex flex-wrap gap-2">` de las acciones vuelve a envolver ENTRE ELLAS si
// no caben en el ancho, cada línea a `gap-2`.
type CabeceraApp struct {
	pulsable

	// Titulo va en `sytue-h4`: 18/26 semi-negrita.
	Titulo string
	// Subtitulo va debajo, en `text-sm` apagado. Vacío, no ocupa.
	Subtitulo string
	// Icono es la marca de la izquierda, en una caja de 20. Puede ser nil. Lo pinta
	// quien lo trae, con su color: una marca de producto. Para un glifo va Glifo.
	Icono fyne.CanvasObject
	// Glifo es el icono del catálogo que la cabecera TIÑE, como la web: el `<span
	// class="text-text-muted">` de SectionHeader le da `currentColor`. Gana a Icono.
	Glifo *iconos.Dibujo
	// Vuelta es el botón de volver a la página de la que cuelga esta (un `IconButton` en el
	// `icon` de SectionHeader). Gana a los otros dos y, al revés que ellos, mide LO SUYO: va
	// centrado en la caja del icono y la rebasa, como en la web. Encogido a la caja, su
	// diana se quedaba en 20.
	Vuelta fyne.CanvasObject
	// Acciones son los botones de la derecha, separados por `gap-2`.
	Acciones []fyne.CanvasObject
	// Ancho es el que se usa para DECLARAR el alto, que con `flex-wrap` depende del
	// ancho. Con 0, el último que le dieron. Quien la pone en una columna de ancho
	// conocido —el panel de lista— lo dice aquí, como con `Parrafo.A`.
	Ancho float32
	// RadioArriba redondea las dos esquinas de arriba del fondo: dentro de una tarjeta
	// redondeada es el `overflow-hidden` de `Card` que la recorta en la web.
	RadioArriba float32
	// RepiteLaBarra: el título dice lo mismo que la barra del teléfono («Contactos» bajo
	// «Contactos»). En la barra única (estrecho, con la barra de la suite) no se pinta y
	// quedan las acciones; el nombre accesible sigue siendo el título. Es el
	// `repiteLaBarra` de SectionHeader.
	RepiteLaBarra bool
	// Sangria es el relleno de los lados. Con 0, el `px-4` de SectionHeader. Una página
	// cuya caja de contenido va más adentro (Cast: `px-4 sm:px-6`) le pone la suya, para
	// que el título y los botones vayan en la columna de las secciones.
	Sangria float32
}

// px es la sangría de los lados: la propia o el `px-4`.
func (c *CabeceraApp) px() float32 {
	if c.Sangria > 0 {
		return c.Sangria
	}
	return cabeceraPX
}

// tituloVisible es el título que se pinta: ninguno si lo dice ya la barra única del
// teléfono (`repiteLaBarra && useBarraUnica()` de SectionHeader.tsx).
func (c *CabeceraApp) tituloVisible() string {
	if c.RepiteLaBarra {
		l := lienzoDe(c)
		if !conBarraUnica(l) {
			// Aún sin montar: quien reparte la columna la mide ANTES de colgarla (Contacts
			// guarda su alto en `franjas`), y sin lienzo no se sabe dónde va. Se mira la
			// ventana de la app con la barra de la suite, que es donde va a ir: con el título
			// contado, la franja reservaba la línea vacía aunque luego no se pintara.
			l = lienzoConBarraUnica()
		}
		if l != nil && AreaUtil(l).Width < Estrecho {
			return ""
		}
	}
	return c.Titulo
}

// conBarraUnica dice si ese lienzo lleva la barra de la suite que en el teléfono acoge a
// la de la app (`BarraUnicaContext`).
func conBarraUnica(l fyne.Canvas) bool {
	if l == nil {
		return false
	}
	b := barraSuiteDe(l)
	return b != nil && b.cabeceraMovilLimpia
}

// lienzoConBarraUnica es el de la primera ventana de la app montada bajo esa barra, o nil.
func lienzoConBarraUnica() fyne.Canvas {
	a := fyne.CurrentApp()
	if a == nil {
		return nil
	}
	for _, w := range a.Driver().AllWindows() {
		if conBarraUnica(w.Canvas()) {
			return w.Canvas()
		}
	}
	return nil
}

// EnBarraUnica dice si la app va bajo esa barra, aunque la pieza que pregunta aún no esté
// colgada: el `useBarraUnica()` de la web. Que la ventana sea de teléfono lo mira quien
// pregunta.
func EnBarraUnica() bool { return lienzoConBarraUnica() != nil }

var _ fyne.Widget = (*CabeceraApp)(nil)

// NuevaCabeceraApp crea la cabecera con su título.
func NuevaCabeceraApp(titulo string, acciones ...fyne.CanvasObject) *CabeceraApp {
	c := &CabeceraApp{Titulo: titulo, Acciones: acciones}
	c.Nombre = titulo
	c.ExtendBaseWidget(c)
	return c
}

// AccessibilityLabel es el título, que en la web es el encabezado de la vista.
func (c *CabeceraApp) AccessibilityLabel() string { return c.Titulo }

// AccessibilityRole: es el encabezado de la vista, no un control.
func (c *CabeceraApp) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleText }

// repartoCabecera es la geometría de `flex flex-wrap` a un ancho: si las acciones bajan,
// el alto de la línea del título y el de TODAS las de las acciones, que con su propio
// `flex-wrap` pueden ser varias. `filas` son cuántas acciones van en cada una.
type repartoCabecera struct {
	envuelve bool
	desliza  bool
	// soloAcciones: el título está escondido (lo dice la barra única) y no hay marca ni
	// subtítulo. Las acciones van en la PRIMERA línea, a la derecha, y no hay `min-h-12`
	// (`max-md:min-h-0 max-md:justify-end` de SectionHeader); sin acciones, no ocupa.
	soloAcciones   bool
	linea1, linea2 float32
	filas          []filaAcciones
	acciones       []fyne.CanvasObject
}

// filaAcciones es una línea de acciones de la segunda fila: cuántas y cuánto mide.
type filaAcciones struct {
	n    int
	alto float32
}

// marca es lo que va a la izquierda del título: el glifo que tiñe la cabecera o el
// objeto que trae su color.
func (c *CabeceraApp) marca() fyne.CanvasObject {
	if c.Vuelta != nil {
		return c.Vuelta
	}
	if c.Glifo != nil {
		return c.Glifo.Objeto()
	}
	return c.Icono
}

// envolverAcciones reparte las acciones en líneas de `ancho` como su `flex flex-wrap
// gap-2`: cada una entra en la línea si cabe con su hueco, y si no abre otra.
func envolverAcciones(acciones []fyne.CanvasObject, ancho float32) []filaAcciones {
	anchos := make([]float32, len(acciones))
	for i, a := range acciones {
		anchos[i] = a.MinSize().Width
	}
	lineas := RepartirEnLineas(anchos, ancho, func(int) float32 { return huecoAcc })
	filas := make([]filaAcciones, len(lineas))
	for n, l := range lineas {
		filas[n].n = len(l)
		for _, i := range l {
			filas[n].alto = max(filas[n].alto, acciones[i].MinSize().Height)
		}
	}
	return filas
}

// techoSubtitulo es el `max-w-xs` (20rem) del subtítulo de SectionHeader.tsx: lo más que
// PIDE el subtítulo al decidir si las acciones bajan de fila. Sin techo, uno de frase
// entera —más ancho que la ventana— las mandaba abajo aunque el título cupiera de sobra,
// y la cabecera salía en dos pisos también en escritorio. Lo que OCUPA no cambia: llena
// el hueco hasta las acciones y ahí se recorta (ver Layout). En un teléfono, 20rem ya
// no caben junto a un botón y las acciones siguen bajando, como antes.
var techoSubtitulo = tema.Espacio(80)

func repartir(c *CabeceraApp, ancho float32) repartoCabecera {
	r := repartoCabecera{acciones: c.Acciones}
	// Al cambiar la selección, las acciones ocultas tampoco deben reservar
	// un hueco ni mandar el resto a una segunda fila en escritorio.
	if !EsTactil() {
		r.acciones = visibles(c.Acciones)
	}
	grupo := medidaAccionesCabecera(r.acciones)
	acciones := grupo.Width
	r.linea2 = grupo.Height
	interior := max(ancho-2*c.px(), 0)
	titulo := c.tituloVisible()
	if c.RepiteLaBarra && titulo == "" && c.Subtitulo == "" && c.marca() == nil {
		// El título ya lo dice la barra única. Las acciones son la única fila.
		r.soloAcciones = true
		r.linea1, r.linea2 = r.linea2, 0
		r.desliza = len(r.acciones) > 0 && ancho > 0 && acciones > interior
		return r
	}
	r.linea1 = EscalonTitulo(4).Linea
	if c.Subtitulo != "" {
		r.linea1 += tema.TextoSM.Linea
	}
	natural := Medir(titulo, EscalonTitulo(4), PesoTitulo(4)).Width
	if c.Subtitulo != "" {
		natural = max(natural, min(Medir(c.Subtitulo, tema.TextoSM, Normal).Width, techoSubtitulo))
	}
	if c.marca() != nil {
		r.linea1 = max(r.linea1, CajaIcono)
		natural += CajaIcono + huecoCab
	}
	r.envuelve = len(r.acciones) > 0 && ancho > 0 && natural+huecoCab+acciones > interior
	// EN TÁCTIL las acciones que no caben NO se reparten en líneas: van en una
	// tira deslizable (la misma pieza de BarraDeLote), que es como la web las
	// pone en móvil. Apilar dos o tres filas de botones sobre la lista robaba
	// la pantalla que la lista venía a usar. `linea2` ya quedó arriba con el
	// alto del botón más alto, que es el de la tira.
	//
	// Y TAMBIÉN CON PUNTERO cuando una acción sola ya no cabe en la línea: las acciones
	// de una app que van en UN grupo (las de Contacts: libreta, etiqueta, duplicados e
	// «Importar / Exportar») no se pueden repartir entre ellas, y el grupo se salía de la
	// columna de 320 por encima del lector (auditoría del 2026-11-24). En la tira se
	// recortan, se alcanzan con la rueda y el tabulador, y el difuminado dice que hay más.
	if r.envuelve && (EsTactil() || algunaNoCabe(r.acciones, interior)) {
		r.desliza = true
		r.filas = nil
		return r
	}
	if !r.envuelve {
		r.linea1, r.linea2 = max(r.linea1, r.linea2), 0
		return r
	}
	r.filas = envolverAcciones(r.acciones, interior)
	r.linea2 = 0
	for i, f := range r.filas {
		if i > 0 {
			r.linea2 += huecoAcc // `gap-2`, que también es el de filas
		}
		r.linea2 += f.alto
	}
	return r
}

func medidaAccionesCabecera(objetos []fyne.CanvasObject) fyne.Size {
	var tam fyne.Size
	for i, a := range objetos {
		m := a.MinSize()
		if i > 0 {
			tam.Width += huecoAcc
		}
		tam.Width += m.Width
		tam.Height = max(tam.Height, m.Height)
	}
	return tam
}

// algunaNoCabe dice si alguna acción, sola, es más ancha que la línea.
func algunaNoCabe(acciones []fyne.CanvasObject, ancho float32) bool {
	for _, a := range acciones {
		if a.MinSize().Width > ancho {
			return true
		}
	}
	return false
}

// MedidaCabeceraApp es lo que ocupa: el `min-h-12` o, si el contenido pasa de ahí, el
// contenido con su relleno y su filete. Con las acciones en su segunda fila, las dos
// líneas y su `gap-y-2`.
func MedidaCabeceraApp(c *CabeceraApp) fyne.Size {
	ancho := c.Ancho
	if ancho == 0 {
		ancho = c.Size().Width
	}
	r := repartir(c, ancho)
	if r.soloAcciones {
		if len(r.acciones) == 0 {
			return fyne.NewSize(0, 0) // `max-md:hidden`
		}
		return fyne.NewSize(0, r.linea1+2*cabeceraPYv+tema.Borde)
	}
	contenido := r.linea1
	if r.envuelve {
		contenido += huecoLineasCab + r.linea2
	}
	alto := max(MinCabeceraApp, contenido+2*cabeceraPYv+tema.Borde)
	return fyne.NewSize(0, alto)
}

// CreateRenderer construye fondo, filete, título y subtítulo.
func (c *CabeceraApp) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &cabeceraRenderer{
		c:      c,
		fondo:  canvas.NewRectangle(tema.Color("surface", v)),
		filete: canvas.NewRectangle(tema.Color("border", v)),
		titulo: Texto(c.Titulo, EscalonTitulo(4), PesoTitulo(4), tema.Color("text", v)),
	}
	// El subtítulo existe SIEMPRE, escondido si va vacío: con él creado solo cuando ya
	// venía, un subtítulo que llegaba después —el recuento de una lista al cargar— no
	// se pintaba nunca.
	r.subtitulo = Texto(c.Subtitulo, tema.TextoSM, Normal, tema.Color("text-muted", v))
	r.objetos = []fyne.CanvasObject{r.fondo, r.filete, r.titulo, r.subtitulo}
	if o := c.marca(); o != nil {
		r.objetos = append(r.objetos, o)
	}
	if c.Glifo != nil && c.Vuelta == nil {
		c.Glifo.Tenir("text-muted", v)
	}
	r.objetosFijos = len(r.objetos)
	// El reparto manda aquí OTRA VEZ y con el ancho de la medida: dice si las
	// acciones van sueltas a la derecha o en la tira deslizable de táctil.
	rep := repartir(c, func() float32 {
		if c.Ancho > 0 {
			return c.Ancho
		}
		return c.Size().Width
	}())
	if rep.desliza {
		r.prepararTira(rep)
	}
	r.objetos = append(r.objetos, c.Acciones...)
	return r
}

type cabeceraRenderer struct {
	c                 *CabeceraApp
	fondo, filete     *canvas.Rectangle
	titulo, subtitulo *canvas.Text
	// Se conserva la tira al cambiar de orientación, pero solo se pinta cuando las
	// acciones no caben. En la vista ancha vuelven a colgar directo de la cabecera.
	tira                   *TiraDeslizable
	desliza                bool
	objetosFijos           int
	objetos, objetosEnTira []fyne.CanvasObject
}

func (r *cabeceraRenderer) MinSize() fyne.Size { return MedidaCabeceraApp(r.c) }
func (r *cabeceraRenderer) Objects() []fyne.CanvasObject {
	if r.desliza {
		return r.objetosEnTira
	}
	return r.objetos
}
func (r *cabeceraRenderer) Destroy() {}

func (r *cabeceraRenderer) prepararTira(rep repartoCabecera) {
	r.desliza = rep.desliza
	if r.tira != nil && r.tira.Visible() != rep.desliza {
		// Los callbacks de foco siguen unidos a la tira cuando las acciones vuelven
		// a la cabecera ancha. Ocultarla evita que les cambie las coordenadas desde allí.
		if rep.desliza {
			r.tira.Show()
		} else {
			r.tira.Hide()
		}
	}
	if !rep.desliza || r.tira != nil {
		return
	}
	r.tira = NuevaTiraDeslizable(max(rep.linea1, rep.linea2), huecoAcc, r.c.Acciones...)
	r.tira.AnchoPropio = true
	if !EsTactil() {
		// La tira recorta en sus cuatro bordes. El foco de teclado de la
		// primera y la última acción debe caber también al desplazarse.
		const aro = ConHueco + grosorAro
		r.tira.Relleno = fyne.NewSize(aro, aro)
	}
	// Lo que no cabe se funde con el fondo de la cabecera: «Importar / Exportar» cortado
	// a tijera parecía un botón roto, no uno que sigue a la derecha.
	r.tira.Difuminar = "surface"
	r.objetosEnTira = append(append([]fyne.CanvasObject{}, r.objetos[:r.objetosFijos]...), r.tira)
}

// Layout coloca icono, bloque de texto y acciones, centrados en su línea
// (`items-center`); con `flex-wrap`, las acciones en la segunda, a la izquierda.
func (r *cabeceraRenderer) Layout(t fyne.Size) {
	c := r.c
	r.fondo.Resize(t)
	r.fondo.TopLeftCornerRadius, r.fondo.TopRightCornerRadius = c.RadioArriba, c.RadioArriba
	r.filete.Move(fyne.NewPos(0, t.Height-tema.Borde))
	// Sin alto (el título lo dice la barra y no hay acciones) no se pinta ni el filete,
	// que quedaría un píxel por encima, sobre lo de arriba.
	r.filete.Hidden = t.Height < tema.Borde
	r.filete.Resize(fyne.NewSize(t.Width, tema.Borde))

	rep := repartir(c, t.Width)
	r.prepararTira(rep)
	contenido := rep.linea1
	if rep.envuelve {
		contenido += huecoLineasCab + rep.linea2
	}
	y1 := (t.Height - tema.Borde - contenido) / 2 // arriba de la primera línea
	x := c.px()
	if o := c.marca(); o != nil {
		// `grid h-5 w-5 place-items-center`: el glifo, a su tamaño, centrado en la caja.
		m := fyne.NewSize(CajaIcono, CajaIcono)
		switch {
		case c.Vuelta != nil:
			m = c.Vuelta.MinSize()
		case c.Glifo != nil:
			m = c.Glifo.Medida()
		}
		centro := y1 + rep.linea1/2
		if !EsTactil() && c.Vuelta == nil && c.Subtitulo != "" && c.Titulo != "" {
			// El icono identifica el título. El texto secundario empieza
			// en la misma columna sin desplazarlo entre los dos renglones.
			centro -= tema.TextoSM.Linea / 2
		}
		o.Move(fyne.NewPos(x+(CajaIcono-m.Width)/2, centro-m.Height/2))
		o.Resize(m)
		x += CajaIcono + huecoCab
	}
	der := t.Width - c.px()
	switch {
	case rep.desliza:
		yt, h := y1, rep.linea1
		if !rep.soloAcciones {
			yt, h = y1+rep.linea1+huecoLineasCab, rep.linea2
		}
		// El aro cabe en el relleno vertical de la cabecera sin cambiar
		// la altura declarada ni el centro de las acciones.
		aire := r.tira.Relleno.Height
		r.tira.Move(fyne.NewPos(c.px(), yt-aire))
		r.tira.Resize(fyne.NewSize(max(t.Width-2*c.px(), 0), h+2*aire))
	case rep.envuelve:
		y2, i := y1+rep.linea1+huecoLineasCab, 0
		for _, f := range rep.filas {
			xa := c.px()
			for _, a := range rep.acciones[i : i+f.n] {
				m := a.MinSize()
				a.Move(fyne.NewPos(xa, y2+(f.alto-m.Height)/2))
				a.Resize(m)
				xa += m.Width + huecoAcc
			}
			i += f.n
			y2 += f.alto + huecoAcc
		}
	default:
		for _, v := range slices.Backward(rep.acciones) {
			m := v.MinSize()
			der -= m.Width
			v.Move(fyne.NewPos(der, y1+(rep.linea1-m.Height)/2))
			v.Resize(m)
			der -= huecoAcc
		}
		if len(rep.acciones) > 0 {
			der -= huecoCab - huecoAcc
		}
	}
	bloque := EscalonTitulo(4).Linea
	if c.Subtitulo != "" {
		bloque += tema.TextoSM.Linea
	}
	y := y1 + (rep.linea1-bloque)/2
	r.titulo.Text = recorta(c.tituloVisible(), EscalonTitulo(4), PesoTitulo(4), der-x)
	ColocarTexto(r.titulo, EscalonTitulo(4), x, y)
	r.subtitulo.Hidden = c.Subtitulo == ""
	r.subtitulo.Text = recorta(c.Subtitulo, tema.TextoSM, Normal, der-x)
	ColocarTexto(r.subtitulo, tema.TextoSM, x, y+EscalonTitulo(4).Linea)
}

// Refresh repinta con los tokens del tema actual y RECOLOCA.
//
// Lo segundo no es una precaución: el título se escribe en Layout —se recorta al hueco
// que dejan las acciones— y Fyne solo llama a Layout cuando cambia el tamaño. Sin esto,
// la cabecera de una bandeja que cambia de carpeta seguía diciendo la de antes, y su
// conteo «1 sin leer» después de leerlo (medido en la captura de Mail con datos).
func (r *cabeceraRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.FillColor = tema.Color("surface", v)
	r.fondo.Refresh()
	r.filete.FillColor = tema.Color("border", v)
	r.filete.Refresh()
	r.titulo.Color = tema.Color("text", v)
	r.subtitulo.Color = tema.Color("text-muted", v)
	if r.c.Glifo != nil {
		r.c.Glifo.Tenir("text-muted", v)
	}
	if r.desliza && !EsTactil() {
		// La tira refresca a los hijos y los recoloca también cuando aparece
		// una acción o cambia de ancho sin redimensionar la propia tira.
		r.tira.Refresh()
	} else {
		for _, a := range r.c.Acciones {
			a.Refresh()
		}
	}
	r.Layout(r.c.Size())
	r.titulo.Refresh()
	r.subtitulo.Refresh()
}
