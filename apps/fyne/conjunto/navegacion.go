// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package conjunto

import (
	"image/color"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/sesion"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// # La navegación entre secciones (ADR 0090)
//
// La excepción a «no hay selector de apps en Fyne» (CONVENTIONS §13.6), solo para los
// binarios de las tiendas de Apple. Se elige por el ANCHO, como todo lo demás de la
// suite, y no por el sistema:
//
//   - desde 768 (macOS, el iPad, el iPhone apaisado grande): un CARRIL de iconos a la
//     izquierda, bajo la barra, con Inicio y las secciones. Mide y se pinta como el del
//     ERP (`.erp-rail`: 72 de ancho, acciones de 44, `--sytue-rail-*`), con la marca de
//     cada producto en vez de un glifo y su nombre en la pista;
//   - por debajo (el iPhone): con cinco destinos o menos, una barra de PESTAÑAS abajo;
//     con más (Sytue One lleva diez con Inicio), Inicio con su rejilla es la portada y
//     la marca de la barra abre una HOJA de secciones;
//   - con `Config.SelectorSuperior` (Sytue Mail con Contacts): sin carril ni barra de
//     pestañas en ningún ancho; un único icono selector en la barra superior despliega
//     el menú de secciones (`ui.Menu`) sin restar sitio al contenido;
//   - en macOS, además, un menú «Secciones» con ⌘1…⌘9 (que valen en cualquier sistema
//     cuando la sección al frente no los usa).

// Medidas del carril: las del ERP (apps/erp/carril.go), medidas en la web.
const (
	anchoCarril      float32 = 4.5 * tema.Rem   // `width: 4.5rem`
	carrilPY         float32 = 1.5 * tema.Rem   // `padding-block: 1.5rem`
	huecoCarril      float32 = 0.625 * tema.Rem // `gap: 0.625rem`
	ladoAccion       float32 = 2.75 * tema.Rem  // 44: también el suelo táctil
	indicadorCarrilX float32 = -0.875 * tema.Rem
	indicadorCarrilY float32 = 0.5 * tema.Rem
	// anchoSeparador es la raya entre Inicio y las secciones.
	anchoSeparador float32 = 1.5 * tema.Rem
)

// Medidas de las pestañas y de la hoja.
const (
	// MaxPestanas es cuántos destinos caben en la barra de pestañas del teléfono; con
	// más, la hoja de secciones.
	MaxPestanas = 5
	// altoPestanas es la barra de pestañas sin el área segura: la marca de 24, su
	// rótulo de 12/16 y el aire, con cada pestaña por encima del suelo táctil de 44.
	altoPestanas float32 = 3.5 * tema.Rem
	// Teselas de la hoja: la marca del lanzador del Hub (40) con su rótulo debajo.
	anchoTesela float32 = 5 * tema.Rem
	altoTesela  float32 = 5.25 * tema.Rem
	// rebordePlaca es la placa blanca bajo la marca con el color «el de cada app»
	// (ui.RebordePlacaMarca).
	rebordePlaca = ui.RebordePlacaMarca
)

// destino es una entrada de la navegación: Inicio (la principal) o una sección.
type destino struct {
	producto string
	marca    iconos.Producto
	// nombre es lo que se lee a la vista («Inicio», «Docs»); rotulo el nombre accesible
	// («Inicio», «Sytue Docs»).
	nombre, rotulo string
}

// navegacion son las piezas que mueven entre secciones.
type navegacion struct {
	h        *anfitrion
	destinos []destino
	// enBarra: el selector va entero en la marca de la barra superior, sin carril ni
	// barra de pestañas (`Config.SelectorSuperior`).
	enBarra bool
	// carril y pestanas son nil con enBarra; sin él, carril va siempre y pestanas solo
	// con MaxPestanas destinos o menos (si no, nil y la hoja).
	carril, pestanas fyne.CanvasObject
	acciones         []*accionSeccion // las del carril y las de las pestañas
	hoja             *ui.Dialogo
	selector         *ui.Menu
}

func nuevaNavegacion(h *anfitrion, enBarra bool) *navegacion {
	n := &navegacion{h: h, enBarra: enBarra}
	for _, v := range h.secciones {
		d := destino{producto: v.sec.Producto, marca: v.sec.Marca, nombre: v.sec.Marca.NombreCorto(), rotulo: v.sec.Marca.Nombre()}
		if v.principal && v.sec.Producto == "one" {
			d.nombre = h.t.T("shell.sections.home", nil)
			d.rotulo = d.nombre
		}
		n.destinos = append(n.destinos, d)
	}
	if !enBarra {
		n.carril = n.armarCarril()
		if !n.conHoja() {
			n.pestanas = n.armarPestanas()
		}
	}
	for i, d := range n.destinos {
		if i < 9 {
			producto := d.producto
			h.atajoPropio(atajoDe(i), func() { h.irA(producto) })
		}
	}
	return n
}

// conHoja dice si en el teléfono se navega con la hoja de secciones en vez de pestañas.
func (n *navegacion) conHoja() bool { return !n.enBarra && len(n.destinos) > MaxPestanas }

// atajoDe es ⌘1…⌘9 (Ctrl fuera de Apple) para el destino `i`.
func atajoDe(i int) *desktop.CustomShortcut {
	return &desktop.CustomShortcut{KeyName: fyne.KeyName(strconv.Itoa(i + 1)), Modifier: fyne.KeyModifierShortcutDefault}
}

// marcar enciende el destino de `producto` en el carril y en las pestañas, y recoge el
// selector desplegable si seguía abierto tras un cambio por atajo o enlace.
func (n *navegacion) marcar(producto string) {
	if n.selector != nil && n.selector.Abierto() {
		n.selector.Cerrar()
	}
	for _, a := range n.acciones {
		if activa := a.destino.producto == producto; activa != a.Activa {
			a.Activa = activa
			a.Refresh()
		}
	}
}

// menu es «Secciones» de la barra de menús de macOS: un destino por fila, con su ⌘n y
// la marca de verificación en la que está al frente.
func (n *navegacion) menu() *fyne.Menu {
	filas := make([]*fyne.MenuItem, 0, len(n.destinos))
	for i, d := range n.destinos {
		producto := d.producto
		f := fyne.NewMenuItem(d.nombre, func() {
			n.h.irA(producto)
			sesion.MostrarVentana(n.h.w)
		})
		if i < 9 {
			f.Shortcut = atajoDe(i)
		}
		f.Checked = n.h.frente != nil && n.h.frente.sec.Producto == producto
		filas = append(filas, f)
	}
	return fyne.NewMenu(n.h.t.T("shell.sections", nil), filas...)
}

// ---- el carril ----

func (n *navegacion) armarCarril() fyne.CanvasObject {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	fondo := canvas.NewRectangle(fondoCarril(v))
	separador := canvas.NewRectangle(tema.Color("sidebar-border", v))
	hijos := make([]fyne.CanvasObject, 0, 2+len(n.destinos))
	hijos = append(hijos, fondo, separador)
	for _, d := range n.destinos {
		producto := d.producto
		a := nuevaAccion(d, enCarril, func() { n.h.irA(producto) })
		n.acciones = append(n.acciones, a)
		// El `title` de la web, con la pista de la suite: a la derecha, que encima se
		// saldría de la ventana. Sale con el puntero y con el foco.
		p := ui.NuevaPista(d.nombre, a)
		p.Derecha = true
		hijos = append(hijos, p)
	}
	columna := container.New(&columnaCarril{fondo: fondo, separador: separador}, hijos...)
	desplaza := container.NewVScroll(columna)
	ui.RevelarFocoEnScroll(desplaza, columna)
	return container.New(vistaCarril{}, desplaza)
}

// fondoCarril: en Carril, el del carril; en Marco no lleva, que el carril es parte del
// marco (`.sytue-frame .bg-rail`).
func fondoCarril(v tema.Variante) color.NRGBA {
	if tema.EsMarco() {
		return color.NRGBA{}
	}
	return tema.Color("rail", v)
}

// vistaCarril conserva el ancho del carril y deja recorrer las acciones con poco alto.
type vistaCarril struct{}

func (vistaCarril) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(anchoCarril, 0) }

func (vistaCarril) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	objs[0].Move(fyne.Position{})
	objs[0].Resize(t)
}

// columnaCarril coloca [fondo, separador, Inicio, las secciones…] desde el
// `padding-block`, con la raya entre Inicio y las demás.
type columnaCarril struct {
	fondo, separador *canvas.Rectangle
}

func (l *columnaCarril) MinSize(objs []fyne.CanvasObject) fyne.Size {
	n := float32(len(objs) - 2)
	return fyne.NewSize(anchoCarril, 2*carrilPY+n*ladoAccion+n*huecoCarril+tema.Borde)
}

func (l *columnaCarril) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	l.fondo.FillColor = fondoCarril(v)
	l.fondo.Refresh()
	l.fondo.Move(fyne.Position{})
	l.fondo.Resize(t)
	l.separador.FillColor = tema.Color("sidebar-border", v)
	l.separador.Refresh()
	x, y := (t.Width-ladoAccion)/2, carrilPY
	for i, o := range objs[2:] {
		o.Move(fyne.NewPos(x, y))
		o.Resize(fyne.NewSize(ladoAccion, ladoAccion))
		y += ladoAccion + huecoCarril
		if i == 0 {
			l.separador.Move(fyne.NewPos((t.Width-anchoSeparador)/2, y-huecoCarril/2))
			l.separador.Resize(fyne.NewSize(anchoSeparador, tema.Borde))
			y += tema.Borde
		}
	}
	esconder(l.separador, len(objs) < 4)
}

func esconder(o fyne.CanvasObject, si bool) {
	if si {
		o.Hide()
	} else {
		o.Show()
	}
}

// ---- las pestañas ----

func (n *navegacion) armarPestanas() fyne.CanvasObject {
	fondo := canvas.NewRectangle(color.NRGBA{})
	filete := canvas.NewRectangle(color.NRGBA{})
	hijos := make([]fyne.CanvasObject, 0, 2+len(n.destinos))
	hijos = append(hijos, fondo, filete)
	for _, d := range n.destinos {
		producto := d.producto
		a := nuevaAccion(d, enPestanas, func() { n.h.irA(producto) })
		n.acciones = append(n.acciones, a)
		hijos = append(hijos, a)
	}
	return container.New(&filaPestanas{fondo: fondo, filete: filete}, hijos...)
}

// filaPestanas coloca [fondo, filete, las pestañas…] a partes iguales. El fondo baja
// hasta el borde de la pantalla por el área segura de abajo (el indicador de inicio del
// iPhone), como la barra de la suite sube por la de arriba.
type filaPestanas struct {
	fondo, filete *canvas.Rectangle
}

func (l *filaPestanas) MinSize(objs []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(float32(len(objs)-2)*ladoAccion, altoPestanas)
}

func (l *filaPestanas) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	token := "rail"
	if tema.EsMarco() {
		token = "frame-from"
	}
	l.fondo.FillColor = tema.Color(token, v)
	l.fondo.Refresh()
	l.fondo.Move(fyne.Position{})
	l.fondo.Resize(fyne.NewSize(t.Width, t.Height+areaSeguraAbajo(l.fondo)))
	l.filete.FillColor = ui.BordeSobre("sidebar-border", token, v)
	l.filete.Refresh()
	l.filete.Move(fyne.Position{})
	l.filete.Resize(fyne.NewSize(t.Width, tema.Borde))
	pestanas := objs[2:]
	ancho := t.Width / float32(max(len(pestanas), 1))
	for i, o := range pestanas {
		o.Move(fyne.NewPos(float32(i)*ancho, 0))
		o.Resize(fyne.NewSize(ancho, t.Height))
	}
}

// areaSeguraAbajo es lo que el sistema reserva bajo el contenido en un teléfono.
func areaSeguraAbajo(o fyne.CanvasObject) float32 {
	if !ui.EsTactil() {
		return 0
	}
	c := fyne.CurrentApp().Driver().CanvasForObject(o)
	if c == nil {
		return 0
	}
	pos, tam := c.InteractiveArea()
	return max(c.Size().Height-pos.Y-tam.Height, 0)
}

// ---- la hoja de secciones ----

// abrirHoja abre, desde la marca de la barra, la hoja con Inicio y las secciones: en el
// teléfono es una hoja que sube desde abajo, con su asa (ui.Dialogo).
func (n *navegacion) abrirHoja() {
	c := n.h.w.Canvas()
	if n.hoja != nil && n.hoja.Abierto() {
		return
	}
	teselas := make([]fyne.CanvasObject, 0, len(n.destinos))
	for _, d := range n.destinos {
		producto := d.producto
		a := nuevaAccion(d, enHoja, func() {
			n.hoja.Cerrar()
			n.h.irA(producto)
		})
		a.Activa = n.h.frente != nil && n.h.frente.sec.Producto == producto
		teselas = append(teselas, a)
	}
	cols := 4
	if c.Size().Width < 4*anchoTesela+3*tema.Espacio(2)+2*tema.Espacio(6) {
		cols = 3
	}
	cuerpo := container.New(ui.Rejilla{Fijas: cols, Hueco: tema.Espacio(2)}, teselas...)
	n.hoja = ui.NuevoDialogo(n.h.t.T("shell.sections", nil), cuerpo)
	n.hoja.RotuloCerrar = n.h.t.T("ui.close", nil)
	n.hoja.Mostrar(c)
}

// ---- el selector compacto en la barra superior ----

// abrirSelector despliega o cierra el menú de secciones anclado al botón de la marca en
// la barra superior (`Config.SelectorSuperior`). En escritorio sale como desplegable
// bajo la marca y en el teléfono `ui.Menu` lo presenta como hoja inferior.
func (n *navegacion) abrirSelector() {
	if n.selector != nil && n.selector.Abierto() {
		n.selector.Cerrar()
		return
	}
	ancla := n.h.barra.DisparadorMarca()
	if ancla == nil {
		return
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	elementos := make([]fyne.CanvasObject, 0, len(n.destinos))
	for _, d := range n.destinos {
		producto := d.producto
		activa := n.h.frente != nil && n.h.frente.sec.Producto == producto
		e := ui.NuevoElementoMenu(d.nombre, iconos.Ninguno, func() { n.h.irA(producto) })
		e.Rotulo = d.rotulo
		e.Glifo = iconos.Marca(d.marca, iconos.TallaMD, v)
		e.TamIcono = iconos.TallaMD
		e.Marcada = activa
		e.Actual = activa
		elementos = append(elementos, e)
	}
	m := ui.NuevoMenu(elementos...)
	m.AlInicio = true
	m.Rotulo = n.h.t.T("shell.sections", nil)
	n.selector = m
	m.Mostrar(ancla)
}

// ---- una acción: en el carril, en las pestañas o en la hoja ----

type formaAccion int

const (
	enCarril formaAccion = iota
	enPestanas
	enHoja
)

// accionSeccion lleva a un destino: la marca de su producto y, fuera del carril, su
// nombre debajo.
type accionSeccion struct {
	ui.Pulsable
	destino destino
	forma   formaAccion
	// Activa es `aria-current="page"`: la sección al frente.
	Activa bool
}

var _ fyne.Widget = (*accionSeccion)(nil)

func nuevaAccion(d destino, f formaAccion, alPulsar func()) *accionSeccion {
	a := &accionSeccion{destino: d, forma: f}
	a.Nombre, a.AlPulsar = d.rotulo, alPulsar
	a.ExtendBaseWidget(a)
	return a
}

// ladoMarca: la de la barra en el carril, la de un rótulo en las pestañas y la del
// lanzador del Hub en la hoja.
func (a *accionSeccion) ladoMarca() float32 {
	switch a.forma {
	case enCarril:
		return iconos.MarcaMD
	case enPestanas:
		return iconos.MarcaSM
	default: // enHoja
		return iconos.MarcaLG
	}
}

func (a *accionSeccion) MinSize() fyne.Size {
	a.ExtendBaseWidget(a)
	switch a.forma {
	case enCarril:
		return fyne.NewSize(ladoAccion, ladoAccion)
	case enPestanas:
		return fyne.NewSize(ladoAccion, altoPestanas)
	default: // enHoja
		return fyne.NewSize(anchoTesela, altoTesela)
	}
}

func (a *accionSeccion) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	radio := tema.Forma("radius-nav")
	aro := "sidebar-focus"
	if a.forma == enHoja {
		aro, radio = "focus-ring", tema.RadioMD
	}
	r := &accionRenderer{
		a:      a,
		aro:    ui.NuevoAroCon(aro, radio, ui.SinHueco, v),
		caja:   ui.NuevaCaja(color.NRGBA{}, color.NRGBA{}, radio),
		barra:  ui.NuevaCaja(color.NRGBA{}, color.NRGBA{}, 0),
		placa:  canvas.NewRectangle(color.NRGBA{}),
		dibujo: iconos.Marca(a.destino.marca, a.ladoMarca(), v),
		rotulo: ui.Texto(a.destino.nombre, tema.TextoXS, ui.Normal, color.NRGBA{}),
	}
	r.placa.CornerRadius = tema.RadioMD
	r.objetos = append(r.aro.Objetos(), r.caja.Objetos()...)
	r.objetos = append(r.objetos, r.barra.Objetos()...)
	r.objetos = append(r.objetos, r.placa, r.dibujo.Objeto(), r.rotulo)
	r.Refresh() // regla 7 de `ui.go`
	return r
}

type accionRenderer struct {
	a       *accionSeccion
	aro     *ui.Aro
	caja    *ui.Caja
	barra   *ui.Caja // «estás aquí» del carril en Marco
	placa   *canvas.Rectangle
	dibujo  *iconos.Dibujo
	rotulo  *canvas.Text
	objetos []fyne.CanvasObject
}

func (r *accionRenderer) MinSize() fyne.Size           { return r.a.MinSize() }
func (r *accionRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *accionRenderer) Destroy()                     {}

func (r *accionRenderer) Layout(t fyne.Size) {
	lado := r.a.ladoMarca()
	r.aro.Colocar(t)
	var marca fyne.Position
	rotuloY := float32(-1) // -1: debajo de la marca, con su aire
	switch r.a.forma {
	case enCarril:
		r.caja.Redimensionar(t)
		marca = fyne.NewPos((t.Width-lado)/2, (t.Height-lado)/2)
		// La barra va FUERA de la acción, en el borde del carril.
		ancho := tema.Forma("rail-indicator")
		ui.MoverCaja(r.barra, fyne.NewPos(indicadorCarrilX, indicadorCarrilY),
			fyne.NewSize(ancho, max(t.Height-2*indicadorCarrilY, 0)))
	case enPestanas:
		// La píldora de la activa, detrás de la marca (la de Material y la de iOS 26), y
		// el rótulo justo debajo, centrados JUNTOS en la barra: con la píldora a 6 de
		// arriba, la línea del rótulo llegaba al último píxel y la letra quedaba a 3 del
		// borde de la pantalla.
		pildora := fyne.NewSize(lado+2*tema.Espacio(3), lado+2*tema.Espacio(1))
		arriba := max((t.Height-pildora.Height-tema.TextoXS.Linea)/2, 0)
		ui.MoverCaja(r.caja, fyne.NewPos((t.Width-pildora.Width)/2, arriba), pildora)
		marca = fyne.NewPos((t.Width-lado)/2, arriba+tema.Espacio(1))
		rotuloY = arriba + pildora.Height
	default:
		r.caja.Redimensionar(t)
		marca = fyne.NewPos((t.Width-lado)/2, tema.Espacio(3))
	}
	r.dibujo.Colocar(marca.X, marca.Y, lado)
	r.placa.Move(fyne.NewPos(marca.X-rebordePlaca, marca.Y-rebordePlaca))
	r.placa.Resize(fyne.NewSize(lado+2*rebordePlaca, lado+2*rebordePlaca))
	if r.a.forma == enCarril {
		return
	}
	escalon := tema.TextoXS
	ui.Truncar(r.rotulo, r.a.destino.nombre, escalon, ui.Normal, max(t.Width-tema.Espacio(1), 0))
	ancho := ui.Medir(r.rotulo.Text, escalon, ui.Normal).Width
	if rotuloY < 0 {
		rotuloY = marca.Y + lado + tema.Espacio(1.5)
	}
	ui.ColocarTexto(r.rotulo, escalon, (t.Width-ancho)/2, rotuloY)
}

// Refresh pinta el estado: reposo, puntero encima o activa.
func (r *accionRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	a := r.a
	fondo, tinta := color.NRGBA{}, tema.Color("sidebar-fg-muted", v)
	switch a.forma {
	case enCarril:
		switch {
		case a.Activa:
			fondo = tema.Color("rail-active-bg", v)
		case a.Encima():
			fondo = tema.Color("rail-item-hover", v)
		default:
			fondo = tema.Color("rail-item-bg", v)
		}
	case enPestanas:
		switch {
		case a.Activa:
			fondo, tinta = tema.Color("nav-active-bg", v), tema.Color("nav-active-fg", v)
		case a.Encima():
			fondo = tema.Color("sidebar-hover-bg", v)
		}
	default:
		tinta = tema.Color("text", v)
		switch {
		case a.Activa:
			fondo = tema.Color("selected", v)
		case a.Encima():
			fondo = tema.Color("menu-hover", v)
		}
	}
	radio := tema.Forma("radius-nav")
	if a.forma == enHoja {
		radio = tema.RadioMD
	}
	r.aro.CambiarRadio(radio)
	r.aro.Ver(a.Enfocado())
	r.aro.Pintar(v)
	r.caja.CambiarRadio(radio) // también en pestañas: fueron píldora hasta el 2026-12-20
	r.caja.Pintar(fondo, color.NRGBA{})
	// Sin ancho tampoco tiene color: a un rectángulo de ancho 0 el pintor de GL le deja
	// una raya (ver `barraActiva` en ui/menu.go).
	indicador := color.NRGBA{}
	if a.forma == enCarril && a.Activa && tema.Forma("rail-indicator") > 0 {
		indicador = tema.Color("sidebar-indicator", v)
	}
	r.barra.CambiarRadio(tema.Forma("rail-indicator") / 2)
	r.barra.Pintar(indicador, color.NRGBA{})
	// La placa blanca, como la de la marca de la barra: con el color «el de cada app»
	// el carril es del color de la tesela y sin ella se fundiría.
	r.placa.FillColor = tema.Color("neutral-0", v)
	r.placa.Hidden = a.forma == enHoja || tema.ColorElegido() != tokens.ColorDeCadaApp
	r.placa.Refresh()
	r.dibujo.TenirCon(tema.Color("product-tile-ring", v))
	r.rotulo.Color = tinta
	r.rotulo.Hidden = a.forma == enCarril
	r.rotulo.Refresh()
	r.Layout(a.Size())
}
