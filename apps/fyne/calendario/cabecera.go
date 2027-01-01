// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// La barra de control de la vista de Calendar (el `<header>` de CalendarApp.tsx).
//
// NO es `ui.CabeceraApp`: aquella es `SectionHeader` —icono, título y acciones a la
// derecha— y esta mete controles TAMBIÉN a la izquierda del título («Hoy», ‹, ›). Es
// bespoke en la web igual que aquí: no vive en `packages/ui`, sino dentro de la app.
// Lo que sí se comparte es la REGLA del alto, que es la misma:
//
//	max(min-h-12, contenido + 2 × py-2.5 + border-b)
//
// Con botones h-8=32, py-2.5=10 y borde de1 sale53, medido el2026-10-04
// en CalendarApp con raíz de16. Los48 del `min-h-12` viven en
// `ui.MinCabeceraApp` y se importan de allí para que no haya dos copias del número.
const (
	// AltoBotonCabecera es el `h-8` de los controles de esta barra.
	AltoBotonCabecera float32 = 8 * 0.25 * tema.Rem
	// LadoBotonIcono es el `h-8 w-8` de los botones de solo icono.
	LadoBotonIcono = AltoBotonCabecera
)

var (
	cabeceraPX   = tema.Espacio(4)   // px-4
	cabeceraPY   = tema.Espacio(2.5) // py-2.5
	huecoX       = tema.Espacio(3)   // gap-x-3
	huecoBotones = tema.Espacio(1)   // gap-1 dentro de cada grupo
)

// AltoCabeceraVista es la medida declarada, y la única cuenta: el renderer la llama y
// el guardián compara contra ella y contra los píxeles pintados.
func AltoCabeceraVista() float32 {
	return max(ui.MinCabeceraApp, max(AltoBotonCabecera, escalonTitulo().Linea)+2*cabeceraPY+tema.Borde)
}

// escalonTitulo es el del `<h1 class="sytue-h3">` de la cabecera, con la escala de la
// forma (y su peso, `ui.PesoTitulo(3)`). MEDIDO en la web el 2026-10-05, raíz de 16:
// 22 / 30 en 600. Fue `Texto2XL` (28 / 36) un día, sin medir: el título salía seis
// píxeles más grande que en la web.
func escalonTitulo() tema.Escalon { return ui.EscalonTitulo(3) }

// CabeceraVista es la barra: Hoy ‹ › · título · buscar · invitaciones · vista.
type CabeceraVista struct {
	widget.BaseWidget

	// Titulo es `titleFor(mode, cursor, locale)`, ya compuesto por la pantalla.
	Titulo string
	// Izquierda son «Hoy» y las dos flechas; Derecha, lo que va tras el título.
	Izquierda []fyne.CanvasObject
	Derecha   []fyne.CanvasObject

	// partida es que, aun por debajo de `md`, la barra se parte en filas: ver medirPara.
	partida bool
}

var _ fyne.Widget = (*CabeceraVista)(nil)

// anchoPartida y altoPartida son el hueco de una tableta o de un plegable abierto. En un
// iPad de pie, con el menú al lado, quedan 574 para la barra: la tira de una fila dejaba el
// conmutador de vista fuera de la pantalla, y ahí el alto sobra. Un teléfono tumbado es
// igual de ancho, pero no tiene alto que dar.
const (
	anchoPartida float32 = 560
	altoPartida  float32 = 480
)

// medirPara decide si la barra se parte, con lo que hay para ella y la vista de debajo.
func (c *CabeceraVista) medirPara(t fyne.Size) {
	c.partida = t.Width >= anchoPartida && t.Height >= altoPartida
}

// enTira es la fila única que se desliza (FILA_UNICA_EN_MOVIL de CalendarApp.tsx).
func (c *CabeceraVista) enTira(ancho float32) bool { return ancho < ui.Estrecho && !c.partida }

// NuevaCabeceraVista arma la barra.
func NuevaCabeceraVista(titulo string, izquierda, derecha []fyne.CanvasObject) *CabeceraVista {
	c := &CabeceraVista{Titulo: titulo, Izquierda: izquierda, Derecha: derecha}
	c.ExtendBaseWidget(c)
	return c
}

// AccessibilityLabel es el `<h1>` de la vista.
func (c *CabeceraVista) AccessibilityLabel() string { return c.Titulo }

// AccessibilityRole: encabezado, no control.
func (c *CabeceraVista) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleText }

// CreateRenderer compone fondo, filete y título.
func (c *CabeceraVista) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &cabeceraVistaRenderer{
		c:      c,
		fondo:  canvas.NewRectangle(tema.Color("surface", v)),
		filete: canvas.NewRectangle(tema.Color("border", v)),
		// `.sytue-h3`: `--text-xl` en semi-negrita, con la escala y el peso de la forma.
		titulo: ui.Texto(c.Titulo, escalonTitulo(), ui.PesoTitulo(3), tema.Color("text", v)),
	}
	r.objetos = []fyne.CanvasObject{r.fondo, r.filete, r.titulo}
	r.objetos = append(r.objetos, c.Izquierda...)
	r.objetos = append(r.objetos, c.Derecha...)
	return r
}

type cabeceraVistaRenderer struct {
	c             *CabeceraVista
	fondo, filete *canvas.Rectangle
	titulo        *canvas.Text
	objetos       []fyne.CanvasObject
	tira          *ui.TiraDeslizable
	tituloMovil   *ui.Rotulo
}

func (r *cabeceraVistaRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, r.c.AltoPara(r.c.Size().Width))
}
func (r *cabeceraVistaRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *cabeceraVistaRenderer) Destroy()                     {}

// huecoFilas es el `gap-y-2` entre las filas cuando la barra se parte.
var huecoFilas = tema.Espacio(2)

// pieza es un elemento `flex` de la barra: el grupo de la izquierda cuenta como uno, el
// título como otro y cada control de la derecha, suelto.
type pieza struct {
	objs         []fyne.CanvasObject // el grupo de la izquierda; nil para el título
	ancho        float32
	titulo, auto bool // `auto` es el `ml-auto` del primero de la derecha
}

// piezas son los elementos en su orden, con su ancho de contenido.
func (c *CabeceraVista) piezas() []pieza {
	var out []pieza
	if len(c.Izquierda) > 0 {
		p := pieza{objs: c.Izquierda}
		for i, o := range c.Izquierda {
			if i > 0 {
				p.ancho += huecoBotones
			}
			p.ancho += o.MinSize().Width
		}
		out = append(out, p)
	}
	out = append(out, pieza{titulo: true, ancho: ui.Medir(c.Titulo, escalonTitulo(), ui.PesoTitulo(3)).Width})
	for i, o := range c.Derecha {
		out = append(out, pieza{objs: []fyne.CanvasObject{o}, ancho: o.MinSize().Width, auto: i == 0})
	}
	return out
}

// baseTitulo es el `basis-48` del título: lo que pide para no partir la barra. Una fecha
// larga («Miércoles, 23 de septiembre de 2026») se recorta antes que abrir otra fila.
var baseTitulo = tema.Espacio(48)

// filas es el `flex-wrap`: cada elemento va en la fila actual si cabe a su tamaño de
// contenido y, si no, abre una nueva. El título cuenta hasta su base.
func (c *CabeceraVista) filas(util float32) [][]pieza {
	piezas := c.piezas()
	var out [][]pieza
	fila := make([]pieza, 0, len(piezas))
	x := float32(0)
	for _, p := range piezas {
		ancho := p.ancho
		if p.titulo {
			ancho = min(ancho, baseTitulo)
		}
		if len(fila) > 0 && x+huecoX+ancho > util {
			out, fila, x = append(out, fila), nil, 0
		}
		if len(fila) > 0 {
			x += huecoX
		}
		fila = append(fila, p)
		x += ancho
	}
	if len(fila) > 0 {
		out = append(out, fila)
	}
	return out
}

// altoFila cuenta el tamaño real de los controles. En iOS los botones compartidos
// crecen hasta el objetivo táctil de 44: una tira fija de 32 los centraba en Y=-6 y
// recortaba también «Hoy», que comparte su grupo con las flechas.
func (c *CabeceraVista) altoFila() float32 {
	alto := max(AltoBotonCabecera, escalonTitulo().Linea)
	for _, grupo := range [][]fyne.CanvasObject{c.Izquierda, c.Derecha} {
		for _, o := range grupo {
			if o.Visible() {
				alto = max(alto, o.MinSize().Height)
			}
		}
	}
	return alto
}

// AltoPara es lo que mide la barra con ese ancho: `max(min-h-12, filas + py-2.5 +
// border-b)`. CalendarApp conserva una fila desplazable en móvil.
func (c *CabeceraVista) AltoPara(ancho float32) float32 {
	n := float32(1)
	if !c.enTira(ancho) {
		n = float32(len(c.filas(ancho - 2*cabeceraPX)))
	}
	alto := n*c.altoFila() + max(n-1, 0)*huecoFilas + 2*cabeceraPY + tema.Borde
	return max(ui.MinCabeceraApp, alto)
}

// Layout coloca cada fila centrada en su alto de 28; el `ml-auto` empuja al margen
// derecho el primer control de la derecha y todo lo que le sigue en su fila.
func (r *cabeceraVistaRenderer) Layout(t fyne.Size) {
	r.fondo.Resize(t)
	r.filete.Move(fyne.NewPos(0, t.Height-tema.Borde))
	r.filete.Resize(fyne.NewSize(t.Width, tema.Borde))
	util := t.Width - 2*cabeceraPX
	if r.c.enTira(t.Width) {
		r.colocarMovil(t)
		return
	}
	r.colocarFilas(t, util)
}

func (r *cabeceraVistaRenderer) crearTiraMovil() {
	c := r.c
	r.tituloMovil = ui.NuevoRotulo(c.Titulo, escalonTitulo(), ui.PesoTitulo(3), "text")
	objetos := []fyne.CanvasObject{}
	if len(c.Izquierda) > 0 {
		objetos = append(objetos, container.New(ui.FilaAuto{Hueco: huecoBotones, Derecha: len(c.Izquierda)}, c.Izquierda...))
	}
	objetos = append(objetos, r.tituloMovil)
	objetos = append(objetos, c.Derecha...)
	r.tira = ui.NuevaTiraDeslizable(c.altoFila(), huecoX, objetos...)
	r.tira.Difuminar = "surface"
	r.tira.AnchoPropio = true
	for _, objeto := range objetos {
		mostrar := func() {
			if r.c.enTira(r.c.Size().Width) {
				r.tira.Mostrar(objeto)
			}
		}
		if p, es := objeto.(*ui.Pista); es {
			objeto = p.Hijo // «Buscar» va dentro de la pista que dice su tecla
		}
		switch o := objeto.(type) {
		case *ui.BotonIcono:
			o.AlEnfocar = mostrar
		case *pildoraNavegacion:
			o.ponerAlEnfocar(mostrar)
		case *fyne.Container:
			for _, hijo := range o.Objects {
				switch b := hijo.(type) {
				case *ui.BotonIcono:
					b.AlEnfocar = mostrar
				case *pildoraNavegacion:
					b.ponerAlEnfocar(mostrar)
				case *botonInvitaciones:
					b.alEnfocar = mostrar
				}
			}
		case *botonInvitaciones:
			o.alEnfocar = mostrar
		case *ui.Segmentado:
			o.AlEnfocar = mostrar
		}
	}
}

func (r *cabeceraVistaRenderer) colocarMovil(t fyne.Size) {
	if r.tira == nil {
		r.crearTiraMovil()
	}
	// FILA_UNICA_EN_MOVIL de CalendarApp.tsx: conservar una fila y alcanzar
	// todos los controles con la tira compartida, sin consumir más alto. El
	// `overflow-x-auto` va en la barra misma, así que la tira es la barra entera
	// (menos su `border-b`) y el `px-4 py-2.5` es su Relleno: el aro de foco del
	// conmutador cabe en él en vez de quedarse cortado.
	r.tituloMovil.Texto = r.c.Titulo
	r.tituloMovil.Refresh()
	r.objetos = []fyne.CanvasObject{r.fondo, r.filete, r.tira}
	r.tira.Relleno = fyne.NewSize(cabeceraPX, cabeceraPY)
	r.tira.Move(fyne.NewPos(0, 0))
	r.tira.Lado = r.c.altoFila()
	r.tira.Resize(fyne.NewSize(t.Width, max(t.Height-tema.Borde, r.tira.MinSize().Height)))
	// Los controles son los mismos del reparto de escritorio. Volver al MISMO
	// ancho no dispara Resize: hay que recuperar sus coordenadas dentro de la tira
	// y, en el grupo izquierdo, dentro del contenedor que los vuelve a agrupar.
	r.tira.Refresh()
	for _, o := range r.tira.Objetos {
		o.Refresh()
	}
}

func (r *cabeceraVistaRenderer) colocarFilas(t fyne.Size, util float32) {
	c := r.c
	r.objetos = []fyne.CanvasObject{r.fondo, r.filete, r.titulo}
	r.objetos = append(r.objetos, c.Izquierda...)
	r.objetos = append(r.objetos, c.Derecha...)
	filas := c.filas(util)
	altoFila := c.altoFila()
	// Con una sola fila, la barra se centra en su alto (el `min-h-12` puede darle más).
	y := cabeceraPY
	if len(filas) == 1 {
		y = (t.Height - tema.Borde - altoFila) / 2
	}
	for _, fila := range filas {
		usado := float32(0)
		for i, p := range fila {
			if i > 0 {
				usado += huecoX
			}
			usado += p.ancho
		}
		libre := max(util-usado, 0)
		centro := y + altoFila/2
		x := cabeceraPX
		for i, p := range fila {
			if i > 0 {
				x += huecoX
			}
			if p.auto {
				x += libre
			}
			if p.titulo {
				// Lo que sobre de la fila, sin pasarse de su contenido.
				ancho := min(p.ancho, max(p.ancho-(usado-util), 0))
				ui.Truncar(r.titulo, c.Titulo, escalonTitulo(), ui.PesoTitulo(3), ancho)
				ui.ColocarTexto(r.titulo, escalonTitulo(), x, centro-escalonTitulo().Linea/2)
				x += ancho
				continue
			}
			for j, o := range p.objs {
				if j > 0 {
					x += huecoBotones
				}
				m := o.MinSize()
				o.Move(fyne.NewPos(x, centro-m.Height/2))
				o.Resize(m)
				x += m.Width
			}
		}
		y += altoFila + huecoFilas
	}
}

// Refresh repinta con los tokens del tema.
func (r *cabeceraVistaRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.FillColor = tema.Color("surface", v)
	r.filete.FillColor = tema.Color("border", v)
	r.titulo.Color = tema.Color("text", v)
	for _, o := range r.objetos {
		o.Refresh()
	}
}

// ---- El conmutador de vista ----

// Vista es la vista activa: mes, semana, varios días, día o agenda.
type Vista uint8

// Las cinco vistas, en el orden en que la web las pinta.
const (
	VistaMes Vista = iota
	VistaSemana
	VistaDias
	VistaDia
	VistaAgenda
)

// NuevoGrupoVista es el conmutador Mes · Semana · 3 días · Día · Agenda: el `SelectorVista` de
// la web, que es el `SegmentedControl` mediano de `@sytue/ui`. Aquí es `ui.Segmentado`
// en su talla `SegmentoMD` (`h-7`, `text-sm` seminegrita, `gap-0.5`, la elegida sobre
// `surface` en `primary-text`), y no una copia propia: era la segunda receta de la misma
// píldora, con un botón enfocable por vista y sin flechas.
//
// En el cajón del teléfono va con `Rejilla = 2`: en una fila el grupo llega a 294 en
// finés y a 290 en búlgaro y el cajón deja 244; en dos columnas cada opción trunca antes que
// desbordar.
//
// La elegida es `Vista(g.Elegida)`: las opciones van en el orden de las vistas.
func NuevoGrupoVista(nombre string, rotulos [5]string, activa Vista, alElegir func(Vista)) *ui.Segmentado {
	g := ui.NuevoSegmentado(nombre, rotulos[:], func(i int) {
		// Por tabla y no con Vista(i): las opciones son las cinco vistas, en su orden.
		vistas := [...]Vista{VistaMes, VistaSemana, VistaDias, VistaDia, VistaAgenda}
		if alElegir != nil && i >= 0 && i < len(vistas) {
			alElegir(vistas[i])
		}
	})
	g.Talla = ui.SegmentoMD
	g.Elegida = int(activa)
	return g
}

// BotonIconoCabecera es el `HEADER_ICON_BTN` de CalendarApp.tsx:
//
//	grid h-8 w-8 place-items-center rounded-control text-text
//	hover:bg-surface-sunken active:bg-surface-sunken sytue-focus-ring
//
// En la web es una clase escrita a mano y no `Button.tsx`: un cuadrado sin relleno con
// la tinta del texto. Es `ui.BotonIcono` con esos tokens. Con el fantasma de `ui.Boton`
// el glifo salía en `primary-text` y, sobre papel, la lupa se rellenaba de azul; y el
// hover era `bg-subtle` y no `surface-sunken`.
//
// Con el dedo conserva el suelo de 44 que ya tenía como botón.
func BotonIconoCabecera(i iconos.Icono, nombre string, alPulsar func()) *ui.BotonIcono {
	b := ui.NuevoBotonIcono(i, nombre, alPulsar)
	b.Lado = ui.SueloTactil(LadoBotonIcono)
	b.TamIcono = TamGlifoCabecera
	b.Trazo, b.TrazoEncima = "text", ""
	b.FondoEncima, b.FondoActivo, b.FondoPulsado = "surface-sunken", "surface-sunken", ""
	return b
}

// TamGlifoCabecera es el `size` de los iconos de esta barra: las flechas van al 20 por
// defecto de Icon.tsx y la lupa a 18 (`<Icon name="search" size={18} />`).
const TamGlifoCabecera float32 = 20

// botonInvitaciones es el `<button>` de «Invitaciones» de la cabecera, escrito a mano en
// CalendarApp.tsx y no con `Button`: el contador de pendientes va DENTRO del botón, tras
// el rótulo, y no suelto a su lado.
//
//	border-border-strong text-text inline-flex h-8 items-center gap-1.5 rounded-md
//	border px-3 text-sm font-semibold hover:bg-surface-sunken
//	<Icon users 16/> {rótulo} <Badge count class="ml-1">{n}</Badge>
type botonInvitaciones struct {
	widget.BaseWidget
	rotulo, pendientes string
	n                  int
	alPulsar           func()
	alEnfocar          func()

	encima, enfocado bool
}

var (
	_ fyne.Tappable     = (*botonInvitaciones)(nil)
	_ fyne.Focusable    = (*botonInvitaciones)(nil)
	_ desktop.Hoverable = (*botonInvitaciones)(nil)
)

func nuevoBotonInvitaciones(rotulo string, n int, pendientes string, alPulsar func()) *botonInvitaciones {
	b := &botonInvitaciones{rotulo: rotulo, n: n, pendientes: pendientes, alPulsar: alPulsar}
	b.ExtendBaseWidget(b)
	return b
}

func (b *botonInvitaciones) Tapped(*fyne.PointEvent) {
	if b.alPulsar != nil {
		b.alPulsar()
	}
}

func (b *botonInvitaciones) FocusGained() {
	b.enfocado = true
	b.Refresh()
	if b.alEnfocar != nil {
		b.alEnfocar()
	}
}
func (b *botonInvitaciones) FocusLost()     { b.enfocado = false; b.Refresh() }
func (b *botonInvitaciones) TypedRune(rune) {}
func (b *botonInvitaciones) TypedKey(e *fyne.KeyEvent) {
	pulsarConTecla(b, e, func() { b.Tapped(nil) })
}
func (b *botonInvitaciones) MouseIn(*desktop.MouseEvent)    { b.encima = true; b.Refresh() }
func (b *botonInvitaciones) MouseMoved(*desktop.MouseEvent) {}
func (b *botonInvitaciones) MouseOut()                      { b.encima = false; b.Refresh() }

// AccessibilityLabel: el rótulo y, con pendientes, el «2 pendientes» de la insignia.
func (b *botonInvitaciones) AccessibilityLabel() string {
	if b.n > 0 {
		return b.rotulo + ", " + b.pendientes
	}
	return b.rotulo
}

func (b *botonInvitaciones) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleButton
}

// MedidaBotonInvitaciones es la ÚNICA cuenta del ancho: borde, `px-3`, el icono, el
// `gap-1.5`, el rótulo y, con pendientes, otro `gap-1.5`, el `ml-1` y la insignia.
func MedidaBotonInvitaciones(rotulo string, n int) fyne.Size {
	ancho := 2*tema.Borde + 2*tema.Espacio(3) + 16 + espacio1p5 + ui.Medir(rotulo, tema.TextoSM, ui.SemiNegrita).Width
	if n > 0 {
		ancho += espacio1p5 + tema.Espacio(1) + ui.NuevoContador(contar(n)).MinSize().Width
	}
	return fyne.NewSize(ancho, ui.SueloTactil(AltoBotonCabecera))
}

func (b *botonInvitaciones) MinSize() fyne.Size {
	return MedidaBotonInvitaciones(b.rotulo, b.n)
}

func (b *botonInvitaciones) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &invitacionesRenderer{
		b:     b,
		caja:  ui.NuevaCaja(tema.Color("surface", v), tema.Color("border-strong", v), tema.Forma("radius-control")),
		icono: iconos.Trazo(iconos.Usuarios, 16, "text", v),
		texto: ui.Texto(b.rotulo, tema.TextoSM, ui.SemiNegrita, tema.Color("text", v)),
		aro:   ui.NuevoAro(tema.Forma("radius-control"), 0, v),
	}
	r.objetos = append(r.caja.Objetos(), r.texto, r.icono.Objeto())
	r.objetos = r.aro.Antes(r.objetos...)
	if b.n > 0 {
		r.contador = ui.NuevoContador(contar(b.n))
		r.objetos = append(r.objetos, r.contador)
	}
	r.Refresh()
	return r
}

type invitacionesRenderer struct {
	b        *botonInvitaciones
	caja     *ui.Caja
	icono    *iconos.Dibujo
	texto    *canvas.Text
	contador *ui.Contador
	aro      *ui.Aro
	objetos  []fyne.CanvasObject
}

func (r *invitacionesRenderer) MinSize() fyne.Size           { return r.b.MinSize() }
func (r *invitacionesRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *invitacionesRenderer) Destroy()                     {}

func (r *invitacionesRenderer) Layout(t fyne.Size) {
	r.caja.Redimensionar(t)
	x := tema.Borde + tema.Espacio(3)
	r.icono.Colocar(x, (t.Height-16)/2, 16)
	x += 16 + espacio1p5
	ui.ColocarTexto(r.texto, tema.TextoSM, x, (t.Height-tema.TextoSM.Linea)/2)
	x += ui.Medir(r.b.rotulo, tema.TextoSM, ui.SemiNegrita).Width
	if r.contador != nil {
		x += espacio1p5 + tema.Espacio(1)
		m := r.contador.MinSize()
		r.contador.Move(fyne.NewPos(x, (t.Height-m.Height)/2))
		r.contador.Resize(m)
	}
	r.aro.Colocar(t)
}

// Refresh: el `hover:bg-surface-sunken` de la cabecera.
func (r *invitacionesRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	fondo := tema.Color("surface", v)
	if r.b.encima {
		fondo = tema.Color("surface-sunken", v)
	}
	r.caja.Pintar(fondo, tema.Color("border-strong", v))
	r.icono.Tenir("text", v) // el modo puede cambiar con la app abierta
	r.texto.Color = tema.Color("text", v)
	r.texto.Refresh()
	r.aro.Ver(r.b.enfocado)
}

// ---- La píldora unida «[Hoy | ‹ | ›]» ----

// tamIconoPildoraNav es el `size={16}` de los chevrones dentro de la píldora de
// navegación (`CalendarApp.tsx:1402,1414`).
const tamIconoPildoraNav float32 = 16

// pildoraNavegacion es la píldora unida `[Hoy | ‹ | ›]` de `CalendarApp.tsx:1376-1416`:
//
//	border-border-strong divide-border rounded-control inline-flex items-center
//	divide-x overflow-hidden border bg-[var(--sytue-surface)] shadow-[var(--shadow-xs)]
type pildoraNavegacion struct {
	widget.BaseWidget

	rotuloHoy string
	hoy       *segmentoNavegacion
	antes     *segmentoNavegacion
	despues   *segmentoNavegacion
	// alto sobrescribe `ui.SueloTactil(AltoBotonCabecera)` cuando es > 0 (pruebas de 44 dp).
	alto float32
}

var _ fyne.Widget = (*pildoraNavegacion)(nil)

func nuevaPildoraNavegacion(
	rotuloHoy string, alIrHoy func(),
	rotuloAntes string, alAntes func(),
	rotuloDespues string, alDespues func(),
) *pildoraNavegacion {
	p := &pildoraNavegacion{
		rotuloHoy: rotuloHoy,
		hoy:       nuevoSegmentoNavegacion(rotuloHoy, iconos.Ninguno, -1, alIrHoy),
		antes:     nuevoSegmentoNavegacion(rotuloAntes, iconos.ChevronIzquierda, 0, alAntes),
		despues:   nuevoSegmentoNavegacion(rotuloDespues, iconos.ChevronDerecha, 1, alDespues),
	}
	p.ExtendBaseWidget(p)
	return p
}

// nuevaPildoraFlechas es la misma píldora solo con `[‹ | ›]`, para la subcabecera de la
// vista de varios días en el teléfono (donde «Hoy» ya está en la barra móvil).
func nuevaPildoraFlechas(
	rotuloAntes string, alAntes func(),
	rotuloDespues string, alDespues func(),
) *pildoraNavegacion {
	p := &pildoraNavegacion{
		antes:   nuevoSegmentoNavegacion(rotuloAntes, iconos.ChevronIzquierda, -1, alAntes),
		despues: nuevoSegmentoNavegacion(rotuloDespues, iconos.ChevronDerecha, 1, alDespues),
	}
	p.ExtendBaseWidget(p)
	return p
}

func (p *pildoraNavegacion) ponerAlEnfocar(fn func()) {
	if p.hoy != nil {
		p.hoy.alEnfocar = fn
	}
	p.antes.alEnfocar = fn
	p.despues.alEnfocar = fn
}

func (p *pildoraNavegacion) altoEfectivo() float32 {
	if p.alto > 0 {
		return p.alto
	}
	return ui.SueloTactil(AltoBotonCabecera)
}

// MedidaPildoraNavegacion es la única fuente de verdad del tamaño de la píldora `[Hoy|‹|›]`
// (o `[‹|›]` cuando `rotuloHoy == ""`).
func MedidaPildoraNavegacion(rotuloHoy string, alto float32) fyne.Size {
	if alto <= 0 {
		alto = ui.SueloTactil(AltoBotonCabecera)
	}
	ladoFlecha := alto
	if rotuloHoy == "" {
		return fyne.NewSize(2*tema.Borde+ladoFlecha+tema.Borde+ladoFlecha, alto)
	}
	anchoHoy := 2*tema.Espacio(3) + ui.Medir(rotuloHoy, tema.TextoSM, ui.SemiNegrita).Width
	ancho := 2*tema.Borde + anchoHoy + tema.Borde + ladoFlecha + tema.Borde + ladoFlecha
	return fyne.NewSize(ancho, alto)
}

func (p *pildoraNavegacion) MinSize() fyne.Size {
	return MedidaPildoraNavegacion(p.rotuloHoy, p.altoEfectivo())
}

func (p *pildoraNavegacion) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	radio := tema.Forma("radius-control")
	r := &pildoraNavegacionRenderer{
		p:      p,
		sombra: ui.NuevaSombra(tema.SombraXS, radio),
		caja:   ui.NuevaCaja(tema.Color("surface", v), tema.Color("border-strong", v), radio),
		div2:   canvas.NewRectangle(tema.Color("border", v)),
	}
	r.objetos = append([]fyne.CanvasObject{r.sombra.Objeto()}, r.caja.Objetos()...)
	if p.hoy != nil {
		r.div1 = canvas.NewRectangle(tema.Color("border", v))
		r.objetos = append(r.objetos, p.hoy, r.div1)
	}
	r.objetos = append(r.objetos, p.antes, r.div2, p.despues)
	r.Refresh()
	return r
}

type pildoraNavegacionRenderer struct {
	p          *pildoraNavegacion
	sombra     *ui.Sombra
	caja       *ui.Caja
	div1, div2 *canvas.Rectangle
	objetos    []fyne.CanvasObject
}

func (r *pildoraNavegacionRenderer) MinSize() fyne.Size           { return r.p.MinSize() }
func (r *pildoraNavegacionRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *pildoraNavegacionRenderer) Destroy()                     {}

func (r *pildoraNavegacionRenderer) Layout(t fyne.Size) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.sombra.Ajustar(fyne.Position{}, t, v)
	r.caja.Redimensionar(t)
	altoInt := max(t.Height-2*tema.Borde, 0)
	ladoFlecha := r.p.altoEfectivo()
	x, y := tema.Borde, tema.Borde

	if r.p.hoy != nil {
		anchoHoy := max(t.Width-4*tema.Borde-2*ladoFlecha, 0)
		r.p.hoy.Move(fyne.NewPos(x, y))
		r.p.hoy.Resize(fyne.NewSize(anchoHoy, altoInt))
		x += anchoHoy

		r.div1.Move(fyne.NewPos(x, y))
		r.div1.Resize(fyne.NewSize(tema.Borde, altoInt))
		x += tema.Borde
	}

	r.p.antes.Move(fyne.NewPos(x, y))
	r.p.antes.Resize(fyne.NewSize(ladoFlecha, altoInt))
	x += ladoFlecha

	r.div2.Move(fyne.NewPos(x, y))
	r.div2.Resize(fyne.NewSize(tema.Borde, altoInt))
	x += tema.Borde

	r.p.despues.Move(fyne.NewPos(x, y))
	r.p.despues.Resize(fyne.NewSize(ladoFlecha, altoInt))
}

func (r *pildoraNavegacionRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.sombra.Ajustar(fyne.Position{}, r.p.Size(), v)
	r.caja.Pintar(tema.Color("surface", v), tema.Color("border-strong", v))
	borde := tema.Color("border", v)
	if r.div1 != nil {
		r.div1.FillColor = borde
		r.div1.Refresh()
	}
	r.div2.FillColor = borde
	r.div2.Refresh()
	if r.p.hoy != nil {
		r.p.hoy.Refresh()
	}
	r.p.antes.Refresh()
	r.p.despues.Refresh()
}

// segmentoNavegacion es uno de los tres botones («Hoy», «‹», «›») dentro de la píldora.
type segmentoNavegacion struct {
	widget.BaseWidget
	rotulo           string
	icono            iconos.Icono
	lado             int // -1 izquierdo, 0 centro, 1 derecho
	alPulsar         func()
	alEnfocar        func()
	encima, enfocado bool
	// pista es el `title=` del botón —«Siguiente (N)»—: las flechas son solo un glifo.
	pista  string
	titulo alPasar
}

var (
	_ fyne.Tappable     = (*segmentoNavegacion)(nil)
	_ fyne.Focusable    = (*segmentoNavegacion)(nil)
	_ desktop.Hoverable = (*segmentoNavegacion)(nil)
)

func nuevoSegmentoNavegacion(rotulo string, icono iconos.Icono, lado int, alPulsar func()) *segmentoNavegacion {
	s := &segmentoNavegacion{rotulo: rotulo, icono: icono, lado: lado, alPulsar: alPulsar, titulo: alPasar{Abajo: true}}
	s.ExtendBaseWidget(s)
	return s
}

func (s *segmentoNavegacion) Tapped(*fyne.PointEvent) {
	s.titulo.cerrar()
	if s.alPulsar != nil {
		s.alPulsar()
	}
}

func (s *segmentoNavegacion) FocusGained() {
	s.enfocado = true
	s.Refresh()
	if s.alEnfocar != nil {
		s.alEnfocar()
	}
}
func (s *segmentoNavegacion) FocusLost()     { s.enfocado = false; s.Refresh() }
func (s *segmentoNavegacion) TypedRune(rune) {}
func (s *segmentoNavegacion) TypedKey(e *fyne.KeyEvent) {
	pulsarConTecla(s, e, func() { s.Tapped(nil) })
}
func (s *segmentoNavegacion) MouseIn(*desktop.MouseEvent)    { s.encima = true; s.Refresh() }
func (s *segmentoNavegacion) MouseMoved(*desktop.MouseEvent) {}
func (s *segmentoNavegacion) MouseOut()                      { s.encima = false; s.Refresh() }
func (s *segmentoNavegacion) AccessibilityLabel() string     { return s.rotulo }
func (s *segmentoNavegacion) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleButton
}

func (s *segmentoNavegacion) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	radioInt := max(tema.Forma("radius-control")-tema.Borde, 0)
	r := &segmentoNavegacionRenderer{
		s:     s,
		fondo: canvas.NewRectangle(color.NRGBA{}),
		aro:   ui.NuevoAro(0, ui.SinHueco, v).Abierto(),
	}
	if s.lado != 0 {
		r.fondo.CornerRadius = radioInt
		r.parche = canvas.NewRectangle(color.NRGBA{})
		r.objetos = append(r.objetos, r.fondo, r.parche)
	} else {
		r.objetos = append(r.objetos, r.fondo)
	}
	if s.icono != iconos.Ninguno {
		r.icono = iconos.Trazo(s.icono, tamIconoPildoraNav, "text-muted", v)
		r.objetos = append(r.objetos, r.icono.Objeto())
	} else {
		r.texto = ui.Texto(s.rotulo, tema.TextoSM, ui.SemiNegrita, tema.Color("text", v))
		r.objetos = append(r.objetos, r.texto)
	}
	r.objetos = append(r.objetos, r.aro.Objetos()...)
	r.Refresh()
	return r
}

type segmentoNavegacionRenderer struct {
	s       *segmentoNavegacion
	fondo   *canvas.Rectangle
	parche  *canvas.Rectangle
	icono   *iconos.Dibujo
	texto   *canvas.Text
	aro     *ui.Aro
	objetos []fyne.CanvasObject
}

func (r *segmentoNavegacionRenderer) MinSize() fyne.Size {
	alto := max(ui.SueloTactil(AltoBotonCabecera)-2*tema.Borde, 0)
	if r.s.icono != iconos.Ninguno {
		return fyne.NewSize(ui.SueloTactil(AltoBotonCabecera), alto)
	}
	return fyne.NewSize(2*tema.Espacio(3)+ui.Medir(r.s.rotulo, tema.TextoSM, ui.SemiNegrita).Width, alto)
}
func (r *segmentoNavegacionRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *segmentoNavegacionRenderer) Destroy()                     {}

func (r *segmentoNavegacionRenderer) Layout(t fyne.Size) {
	r.fondo.Resize(t)
	if r.parche != nil {
		mitad := t.Width / 2
		if r.s.lado < 0 {
			r.parche.Move(fyne.NewPos(mitad, 0))
			r.parche.Resize(fyne.NewSize(t.Width-mitad, t.Height))
		} else {
			r.parche.Move(fyne.NewPos(0, 0))
			r.parche.Resize(fyne.NewSize(mitad, t.Height))
		}
	}
	if r.icono != nil {
		r.icono.Colocar((t.Width-tamIconoPildoraNav)/2, (t.Height-tamIconoPildoraNav)/2, tamIconoPildoraNav)
	}
	if r.texto != nil {
		w := ui.Truncar(r.texto, r.s.rotulo, tema.TextoSM, ui.SemiNegrita, max(t.Width-2*tema.Espacio(3), 0))
		ui.ColocarTexto(r.texto, tema.TextoSM, (t.Width-w)/2, (t.Height-tema.TextoSM.Linea)/2)
	}
	r.aro.Colocar(t)
}

func (r *segmentoNavegacionRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	var fondo color.Color = color.NRGBA{}
	if r.s.encima {
		fondo = tema.Color("surface-sunken", v)
	}
	r.fondo.FillColor = fondo
	r.fondo.Refresh()
	if r.parche != nil {
		r.parche.FillColor = fondo
		r.parche.Refresh()
	}
	if r.icono != nil {
		tinta := "text-muted"
		if r.s.encima {
			tinta = "text"
		}
		r.icono.Tenir(tinta, v)
	}
	if r.texto != nil {
		r.texto.Color = tema.Color("text", v)
		r.texto.Refresh()
	}
	r.aro.Ver(r.s.enfocado)
	r.objetos = r.s.titulo.poner(r.objetos, r.s.encima, r.s.pista, r.s.Size())
}
