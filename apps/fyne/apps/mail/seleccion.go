// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
)

// # La multiselección y la barra de lote (MessageList.tsx + BatchActionBar.tsx)
//
// NO es `ui.BarraDeLote`: esa es `BulkActionBar.tsx` de la suite, con rótulos y
// `flex-wrap`. La de Mail es propia en la web y se pinta distinta —«seleccionar
// todo» a la izquierda, iconos densos sin rótulo, un filete vertical y el aspa al
// final—, así que aquí también es propia. La paridad manda sobre la reutilización.
//
// De la hoja: la franja es `flex items-center gap-2 border-b bg-bg-subtle px-4 py-1.5`
// con la casilla de `h-4 w-4` y la barra `flex flex-1 items-center gap-0.5`: la cuenta
// en `text-sm font-medium` con su `mr-1`, el filete `mx-1 h-5 w-px`, los botones `sm`
// fantasma de solo icono (28) con el glifo de 16, un hueco que empuja y el aspa.
const (
	MargenBarraSeleccion  float32 = 4 * 0.25 * tema.Rem
	RellenoBarraSeleccion float32 = 1.5 * 0.25 * tema.Rem
	HuecoBarraSeleccion   float32 = 0.5 * 0.25 * tema.Rem
	margenCuentaLote      float32 = 1 * 0.25 * tema.Rem
	altoFileteLote        float32 = 5 * 0.25 * tema.Rem
)

// AltoBarraSeleccion es lo que ocupa la franja en escritorio: su `py-1.5`, el botón `sm`
// y el filete de abajo. Para el alto vivo (táctil incluido), ver AltoBarraSeleccionActual.
var AltoBarraSeleccion = 2*RellenoBarraSeleccion + ui.MedidaBoton("", ui.TallaSM, 1).Height + tema.Borde

// ladoCasillaSeleccion es `h-4 w-4 pointer-coarse:h-6 pointer-coarse:w-6` (16 / 24 px).
func ladoCasillaSeleccion() float32 {
	if esTactil() {
		return tema.Espacio(6)
	}
	return ui.LadoEleccion
}

// AltoBarraSeleccionActual calcula el alto actual de la barra de selección: crece con
// el suelo táctil (44 px de control) en pantalla táctil.
func AltoBarraSeleccionActual() float32 {
	control := max(ui.MedidaBoton("", ui.TallaSM, 1).Height, ladoCasillaSeleccion())
	return 2*RellenoBarraSeleccion + control + tema.Borde
}

// casillaSeleccion es el Checkbox de «seleccionar todo» de la barra de lote
// (`h-4 w-4 pointer-coarse:h-6 pointer-coarse:w-6`), pintado con `ui.NuevaPiezaCasilla`.
type casillaSeleccion struct {
	ui.Pulsable
	Marcada   bool
	Parcial   bool
	AlCambiar func(bool)
}

var _ fyne.Widget = (*casillaSeleccion)(nil)

func nuevaCasillaSeleccion(rotulo string, alCambiar func(bool)) *casillaSeleccion {
	c := &casillaSeleccion{AlCambiar: alCambiar}
	c.Nombre = rotulo
	c.AlPulsar = func() {
		c.Marcada = !c.Marcada
		c.Refresh()
		if c.AlCambiar != nil {
			c.AlCambiar(c.Marcada)
		}
	}
	c.ExtendBaseWidget(c)
	return c
}

func (c *casillaSeleccion) MinSize() fyne.Size {
	l := ladoCasillaSeleccion()
	return fyne.NewSquareSize(ui.SueloTactil(l))
}

func (c *casillaSeleccion) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	l := ladoCasillaSeleccion()
	r := &casillaSeleccionRenderer{
		c:     c,
		lado:  l,
		aro:   ui.NuevoAro(ui.RadioCasillaNativa, ui.SinHueco, v),
		pieza: ui.NuevaPiezaCasilla(l, false, false, v),
	}
	r.objetos = r.aro.Antes(r.pieza.Objetos()...)
	r.Refresh()
	return r
}

type casillaSeleccionRenderer struct {
	c       *casillaSeleccion
	lado    float32
	aro     *ui.Aro
	pieza   *ui.PiezaCasilla
	objetos []fyne.CanvasObject
}

func (r *casillaSeleccionRenderer) MinSize() fyne.Size           { return r.c.MinSize() }
func (r *casillaSeleccionRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *casillaSeleccionRenderer) Destroy()                     {}

func (r *casillaSeleccionRenderer) asegurarLado(v tema.Variante) {
	l := ladoCasillaSeleccion()
	if l == r.lado {
		return
	}
	r.lado = l
	r.pieza = ui.NuevaPiezaCasilla(l, false, false, v)
	r.objetos = r.aro.Antes(r.pieza.Objetos()...)
}

func (r *casillaSeleccionRenderer) Layout(t fyne.Size) {
	l := r.lado
	pos := fyne.NewPos(max((t.Width-l)/2, 0), max((t.Height-l)/2, 0))
	r.pieza.Colocar(pos)
	r.aro.ColocarEn(pos, fyne.NewSize(l, l))
}

func (r *casillaSeleccionRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.asegurarLado(v)
	r.pieza.Pintar(ui.EstadoCasilla{
		Marcada: r.c.Marcada,
		Parcial: r.c.Parcial,
		Encima:  r.c.Encima(),
	}, v)
	r.aro.Pintar(v)
	r.aro.Ver(r.c.Enfocado())
	r.Layout(r.c.Size())
}

// Lote son las acciones sobre la selección, con el mismo contrato que Acciones: nil
// esconde el botón.
type Lote struct {
	Leer, NoLeer                     func()
	Archivar, Papelera, Spam, Purgar func()
	// Destacar pone la estrella a todas, o la quita si ya la llevan todas.
	Destacar func()
	// Etiquetar pone la etiqueta a la selección, o la quita si ya la llevan todas, y
	// EstadoDeEtiqueta dice si la llevan todas o algunas. CrearEtiqueta abre el diálogo de
	// etiquetas; nil, no se ofrece.
	Etiquetar        func(etiqueta string)
	EstadoDeEtiqueta func(etiqueta string) (todas, algunas bool)
	Etiquetas        []Etiqueta
	CrearEtiqueta    func()
	// Mover lleva la selección a una de sus Destinos, que dependen de lo que esté marcado:
	// las carpetas de una cuenta no son las de otra.
	Mover    func(Carpeta)
	Destinos func() []Carpeta
	// Descargar baja los originales en un ZIP.
	Descargar func()
	// Elegir marca las visibles que cumplan algo, en vez de lo marcado, y Hay dice si alguna
	// lo cumple.
	Elegir func(cumple func(Conversacion) bool)
	Hay    func(cumple func(Conversacion) bool) bool
	// Todas es la casilla de «seleccionar todo» y Quitar, el aspa.
	Todas, Quitar func()
}

// BarraSeleccion es la franja que aparece al marcar alguna conversación.
type BarraSeleccion struct {
	widget.BaseWidget
	T *i18n.Translator
	// Cuantas son las marcadas de entre las visibles, y Todas si lo están todas.
	Cuantas int
	Todas   bool
	// TodasDestacadas dice que la estrella las quita en vez de ponerlas.
	TodasDestacadas bool
	// Preparando sustituye al recuento mientras se prepara una descarga: no se puede hacer
	// nada más con la selección hasta que acabe o se cancele con el aspa.
	Preparando string
	Lote       *Lote

	clave             string
	mover, etiquetar  *ui.Boton
	abrirMenuDeEtiq   func()
	abrirMenuCarpetas func()
}

// AbrirMover abre «Mover la selección a…» (la tecla «v»); `false`, no se ofrece.
func (b *BarraSeleccion) AbrirMover() bool {
	if !b.Visible() || b.mover == nil || b.mover.Inerte {
		return false
	}
	b.abrirMenuCarpetas()
	return true
}

// AbrirEtiquetar abre el menú de etiquetas del lote (la tecla «l»).
func (b *BarraSeleccion) AbrirEtiquetar() bool {
	if !b.Visible() || b.etiquetar == nil || b.etiquetar.Inerte {
		return false
	}
	b.abrirMenuDeEtiq()
	return true
}

var _ fyne.Widget = (*BarraSeleccion)(nil)

func nuevaBarraSeleccion(t *i18n.Translator, l *Lote) *BarraSeleccion {
	b := &BarraSeleccion{T: t, Lote: l}
	b.ExtendBaseWidget(b)
	return b
}

// AccessibilityLabel es el `aria-label` de la `Toolbar`.
func (b *BarraSeleccion) AccessibilityLabel() string { return b.T.T("batch.toolbar", nil) }

// AccessibilityRole implementa fyne.Accessible.
func (b *BarraSeleccion) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleContainer
}

func (b *BarraSeleccion) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &barraSeleccionRenderer{
		b:       b,
		fondo:   canvas.NewRectangle(tema.Color("bg-subtle", v)),
		filete:  canvas.NewRectangle(tema.Color("border", v)),
		divisor: canvas.NewRectangle(tema.Color("border", v)),
		cuenta:  ui.Texto("", tema.TextoSM, ui.Medio, tema.Color("text", v)),
	}
	r.casilla = nuevaCasillaSeleccion(b.T.T("list.selectAll", nil), func(bool) {
		if b.Lote.Todas != nil {
			b.Lote.Todas()
		}
	})
	r.elegir = ui.NuevoBoton(b.T.T("select.menu", nil), func() { r.menuElegir().Mostrar(r.elegir) }).Con(ui.Fantasma, ui.TallaSM)
	r.elegir.Rotulo, r.elegir.SoloIcono, r.elegir.Icono, r.elegir.TamIcono = r.elegir.Texto, true, iconos.ChevronAbajo, 14
	r.Refresh()
	return r
}

type barraSeleccionRenderer struct {
	b                      *BarraSeleccion
	fondo, filete, divisor *canvas.Rectangle
	cuenta                 *canvas.Text
	casilla                *casillaSeleccion
	elegir                 *ui.Boton
	acciones               []*ui.Boton
	tira                   *ui.TiraDeslizable
	cerrar                 *ui.Boton
	objetos                []fyne.CanvasObject
}

func (r *barraSeleccionRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, AltoBarraSeleccionActual())
}
func (r *barraSeleccionRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *barraSeleccionRenderer) Destroy()                     {}

// Layout reparte de izquierda a derecha, y el aspa a la derecha del todo: el
// `<span class="flex-1" />` se lleva lo que sobre.
//
// Si no cabe todo, el aspa se queda en su sitio y los botones van en una tira que se
// desplaza de lado sin barra (con seis acciones en 280 no cabe «Etiquetar»): se llega
// a ellos con la rueda, el gesto o el tabulador, y no se esconde ninguno.
func (r *barraSeleccionRenderer) Layout(t fyne.Size) {
	r.fondo.Resize(t)
	r.filete.Move(fyne.NewPos(0, t.Height-tema.Borde))
	r.filete.Resize(fyne.NewSize(t.Width, tema.Borde))
	contenido := t.Height - tema.Borde
	centro := func(alto float32) float32 { return (contenido - alto) / 2 }
	lado := ui.MedidaBoton("", ui.TallaSM, 1).Height
	ladoCas := ladoCasillaSeleccion()

	x := MargenBarraSeleccion
	ui.ColocarDiana(r.casilla, fyne.NewPos(x, centro(ladoCas)), fyne.NewSquareSize(ladoCas))
	x += ladoCas
	r.elegir.Move(fyne.NewPos(x, centro(lado)))
	r.elegir.Resize(fyne.NewSize(lado, lado))
	x += lado + HuecoBarraSeleccion

	ui.ColocarTexto(r.cuenta, tema.TextoSM, x, centro(tema.TextoSM.Linea))
	x += ui.Medir(r.cuenta.Text, tema.TextoSM, ui.Medio).Width + margenCuentaLote + HuecoBarraSeleccion
	x += margenCuentaLote
	r.divisor.Move(fyne.NewPos(x, centro(altoFileteLote)))
	r.divisor.Resize(fyne.NewSize(tema.Borde, altoFileteLote))
	x += tema.Borde + margenCuentaLote + HuecoBarraSeleccion

	fin := t.Width - MargenBarraSeleccion
	r.cerrar.Move(fyne.NewPos(fin-lado, centro(lado)))
	r.cerrar.Resize(fyne.NewSize(lado, lado))
	tope := fin - lado - HuecoBarraSeleccion
	r.tira.Lado = lado
	r.tira.Move(fyne.NewPos(x, centro(lado)))
	r.tira.Resize(fyne.NewSize(max(min(tope-x, r.tira.AnchoContenido()), 0), lado))
}

// claveBotones dice qué botones hay: si no cambia, no se rehacen.
func (b *BarraSeleccion) claveBotones() string {
	l := b.Lote
	return fmt.Sprintf("%v%v%v%v%v%v%v%v%v%v%v%v", l.Leer != nil, l.NoLeer != nil, l.Archivar != nil, l.Papelera != nil,
		l.Spam != nil, l.Purgar != nil, l.conEtiquetas(), l.Destacar != nil, b.TodasDestacadas,
		len(l.destinos()) > 0, l.Descargar != nil, b.Preparando != "")
}

func (l *Lote) conEtiquetas() bool {
	return l.Etiquetar != nil && (len(l.Etiquetas) > 0 || l.CrearEtiqueta != nil)
}

func (l *Lote) destinos() []Carpeta {
	if l.Mover == nil || l.Destinos == nil {
		return nil
	}
	return l.Destinos()
}

// botonLote es un `BarAction`: fantasma, `sm`, solo icono y el glifo de 16.
func botonLote(rotulo, d string, alPulsar func()) *ui.Boton {
	b := ui.NuevoBoton(rotulo, alPulsar).Con(ui.Fantasma, ui.TallaSM)
	b.Rotulo, b.SoloIcono, b.TamIcono = rotulo, true, TallaGlifoLector
	b.Glifo = Glifo(d, TallaGlifoLector, "primary-text", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	return b
}

// montar rehace los botones en el orden de BatchActionBar.tsx.
func (r *barraSeleccionRenderer) montar() {
	t, l := r.b.T, r.b.Lote
	r.acciones = r.acciones[:0]
	// El manejador se lee AL PULSAR y no al montar: el Buzón rehace el Lote en cada
	// vista y los botones solo se rehacen cuando cambia cuáles hay.
	poner := func(h func(*Lote) func(), clave, d string) {
		if h(l) != nil {
			r.acciones = append(r.acciones, botonLote(t.T(clave, nil), d, func() {
				if f := h(r.b.Lote); f != nil {
					f()
				}
			}))
		}
	}
	poner(func(l *Lote) func() { return l.Leer }, "action.markRead", LeidoD)
	poner(func(l *Lote) func() { return l.NoLeer }, "action.markUnread", SinLeerD)
	if l.Destacar != nil {
		clave, glifo := "action.star", Glifo
		if r.b.TodasDestacadas {
			clave, glifo = "action.unstar", GlifoRelleno
		}
		poner(func(l *Lote) func() { return l.Destacar }, clave, EstrellaD)
		r.acciones[len(r.acciones)-1].Glifo = glifo(EstrellaD, TallaGlifoLector, "primary-text",
			tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	}
	poner(func(l *Lote) func() { return l.Archivar }, "action.archive", ArchivarD)
	poner(func(l *Lote) func() { return l.Papelera }, "action.trash", PapeleraD)
	poner(func(l *Lote) func() { return l.Spam }, "action.spam", SpamD)
	// En la Papelera «mover a la papelera» no dice nada: lo que hace falta es borrar.
	poner(func(l *Lote) func() { return l.Purgar }, "action.purge", PapeleraD)
	r.b.mover, r.b.etiquetar = nil, nil
	if len(l.destinos()) > 0 {
		r.b.abrirMenuCarpetas = func() {
			l := r.b.Lote
			menuDeCarpetas(t, t.T("batch.moveSelection", nil), l.destinos(), func(c Carpeta) { l.Mover(c) }).Mostrar(r.b.mover)
		}
		r.b.mover = botonLote(t.T("batch.moveSelection", nil), CarpetaD, func() { r.b.abrirMenuCarpetas() })
		r.acciones = append(r.acciones, r.b.mover)
	}
	if l.conEtiquetas() {
		r.b.abrirMenuDeEtiq = func() { r.menuEtiquetas().Mostrar(r.b.etiquetar) }
		r.b.etiquetar = botonLote(t.T("batch.labelSelection", nil), EtiquetaD, func() { r.b.abrirMenuDeEtiq() })
		r.acciones = append(r.acciones, r.b.etiquetar)
	}
	poner(func(l *Lote) func() { return l.Descargar }, "batch.download", DescargaD)
	for _, b := range r.acciones {
		b.Inerte = r.b.Preparando != ""
	}
	r.elegir.Inerte = r.b.Preparando != ""
	claveCerrar := "batch.clear"
	if r.b.Preparando != "" {
		claveCerrar = "common.cancel"
	}
	r.cerrar = ui.NuevoBoton(t.T(claveCerrar, nil), func() {
		if q := r.b.Lote.Quitar; q != nil {
			q()
		}
	}).Con(ui.Fantasma, ui.TallaSM)
	r.cerrar.Rotulo, r.cerrar.SoloIcono, r.cerrar.Icono, r.cerrar.TamIcono = r.cerrar.Texto, true, iconos.Cerrar, 16

	botones := make([]fyne.CanvasObject, 0, len(r.acciones))
	for _, b := range r.acciones {
		botones = append(botones, b)
	}
	r.tira = ui.NuevaTiraDeslizable(ui.MedidaBoton("", ui.TallaSM, 1).Height, HuecoBarraSeleccion, botones...)
	r.tira.Difuminar = "bg-subtle"
	r.objetos = []fyne.CanvasObject{r.fondo, r.filete, r.casilla, r.elegir, r.cuenta, r.divisor, r.tira, r.cerrar}
	ui.DejarSubirTeclas(r.objetos...)
}

// seleccionPorEstado son las filas de «Seleccionar…»: su clave y qué conversaciones marca.
var seleccionPorEstado = []struct {
	clave  string
	cumple func(Conversacion) bool
}{
	{"select.all", func(Conversacion) bool { return true }},
	{"select.none", nil},
	{"select.read", func(c Conversacion) bool { return !c.SinLeer }},
	{"filter.unread", func(c Conversacion) bool { return c.SinLeer }},
	{"filter.starred", func(c Conversacion) bool { return c.Destacada }},
}

// menuElegir es «Seleccionar…»: sustituye lo marcado por lo que diga la fila, de lo cargado.
func (r *barraSeleccionRenderer) menuElegir() *ui.Menu {
	l, t := r.b.Lote, r.b.T
	els := make([]fyne.CanvasObject, 0, len(seleccionPorEstado))
	for _, s := range seleccionPorEstado {
		it := ui.NuevoElementoMenu(t.T(s.clave, nil), iconos.Ninguno, func() {
			switch {
			case s.cumple == nil && l.Quitar != nil:
				l.Quitar()
			case s.cumple != nil && l.Elegir != nil:
				l.Elegir(s.cumple)
			}
		})
		it.Inerte = s.cumple != nil && l.Hay != nil && !l.Hay(s.cumple)
		els = append(els, it)
	}
	m := ui.NuevoMenu(els...)
	m.Rotulo = t.T("select.menu", nil)
	return m
}

// menuEtiquetas es «Etiquetar la selección»: un tic en la que llevan todas, que pulsada se
// quita, y una raya en la que llevan algunas, que se pone al resto.
func (r *barraSeleccionRenderer) menuEtiquetas() *ui.Menu {
	l := r.b.Lote
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	els := make([]fyne.CanvasObject, 0, len(l.Etiquetas))
	for _, e := range l.Etiquetas {
		it := ui.NuevoElementoMenu(e.Nombre, iconos.Ninguno, func() { l.Etiquetar(e.ID) })
		it.Glifo = iconos.TrazoDeRutaRelleno(circulo, puntoMenu, ColorEtiqueta(e.Color, v))
		it.TamIcono, it.TintaTic = puntoMenu, "primary-text"
		if l.EstadoDeEtiqueta != nil {
			todas, algunas := l.EstadoDeEtiqueta(e.ID)
			it.Marcada, it.Parcial = todas || algunas, !todas
		}
		els = append(els, it)
	}
	if l.CrearEtiqueta != nil {
		els = append(els, elementoCrearEtiqueta(r.b.T, l.CrearEtiqueta))
	}
	m := ui.NuevoMenu(els...)
	m.Rotulo = r.b.T.T("batch.labelSelection", nil)
	return m
}

func (r *barraSeleccionRenderer) Refresh() {
	b := r.b
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	if k := b.claveBotones(); k != b.clave || r.objetos == nil {
		b.clave = k
		r.montar()
	}
	r.fondo.FillColor = tema.Color("bg-subtle", v)
	r.filete.FillColor = tema.Color("border", v)
	r.divisor.FillColor = tema.Color("border", v)
	r.cuenta.Text = b.T.T("batch.selected", i18n.Vars{"count": b.Cuantas})
	if b.Preparando != "" {
		r.cuenta.Text = b.Preparando
	}
	r.cuenta.Color = tema.Color("text", v)
	r.casilla.Marcada, r.casilla.Parcial = b.Todas, b.Cuantas > 0 && !b.Todas
	for _, o := range r.objetos {
		o.Refresh()
	}
	if t := b.Size(); t.Width > 0 {
		r.Layout(t)
	}
}

// ---- El estado de la selección, en el Buzón ----

// marcarFila es `toggleSelect`: conmuta una conversación y fija el ancla; con
// Mayúsculas, AÑADE el rango visible desde el ancla hasta esta.
func (b *Buzon) marcarFila(c Conversacion, i int) {
	m := b.P.Bandeja.Marcadas
	convs := b.P.Bandeja.Conversaciones
	switch {
	case ui.Mayus() && b.ancla >= 0:
		lo, hi := min(b.ancla, i), max(b.ancla, i)
		for j := lo; j <= hi && j < len(convs); j++ {
			m[convs[j].HiloID] = true
		}
	case m[c.HiloID]:
		delete(m, c.HiloID)
	default:
		m[c.HiloID] = true
	}
	if !ui.Mayus() {
		b.ancla = i
	}
	b.pintarSeleccion()
}

// marcarTodas es `toggleSelectAll`: si están todas, ninguna; si no, todas las
// VISIBLES.
func (b *Buzon) marcarTodas() {
	convs := b.P.Bandeja.Conversaciones
	todas := len(convs) > 0 && b.P.Bandeja.CuantasMarcadas() == len(convs)
	b.P.Bandeja.Marcadas = map[string]bool{}
	if !todas {
		for _, c := range convs {
			b.P.Bandeja.Marcadas[c.HiloID] = true
		}
	}
	b.ancla = -1
	b.pintarSeleccion()
}

// quitarSeleccion es `clearSelection`.
func (b *Buzon) quitarSeleccion() {
	b.P.Bandeja.Marcadas = map[string]bool{}
	b.ancla = -1
	b.pintarSeleccion()
}

func (b *Buzon) pintarSeleccion() {
	if b.externa != nil && b.externa.Mezclada() {
		b.ponerLote()
	}
	b.P.Bandeja.Refresh()
}

// seleccionadas son las conversaciones marcadas de entre las visibles.
func (b *Buzon) seleccionadas() []Conversacion {
	var out []Conversacion
	for _, c := range b.P.Bandeja.Conversaciones {
		if b.P.Bandeja.Marcadas[c.HiloID] {
			out = append(out, c)
		}
	}
	return out
}

// ponerLote monta las acciones de la barra con las mismas reglas que el triaje de
// una conversación: cada una reusa el camino en lote del triaje, aplicado a todos los
// mensajes de todas las elegidas.
func (b *Buzon) ponerLote() {
	l := b.P.Bandeja.Lote
	a := b.P.Acciones
	*l = Lote{Todas: b.marcarTodas, Quitar: b.quitarSeleccion, Elegir: b.elegirPorEstado, Hay: func(f func(Conversacion) bool) bool {
		return slices.ContainsFunc(b.P.Bandeja.Conversaciones, f)
	}}
	if b.bajada != nil {
		l.Quitar = b.cancelarBajada
	}
	if b.P.Bandeja.SoloLectura {
		return
	}
	l.Etiquetas = a.Etiquetas
	l.Leer = func() { b.marcarSeleccion(api.MailFlagSeen, true, "error.seen") }
	l.NoLeer = func() { b.marcarSeleccion(api.MailFlagSeen, false, "error.seen") }
	l.Destacar = func() {
		todas := !slices.ContainsFunc(b.seleccionadas(), func(c Conversacion) bool { return !c.Destacada })
		b.marcarSeleccion(api.MailFlagFlagged, !todas, "error.star")
	}
	destino := func(h func(Conversacion), rol string) func() {
		if h == nil {
			return nil
		}
		// En una vista externa, cada hilo a la carpeta de ese rol de su cuenta.
		if b.externa != nil && b.consulta == "" {
			return func() { b.moverPorRol(b.seleccionadas(), rol) }
		}
		c, _ := b.carpetaDeRol(rol)
		return func() { b.moverConvs(b.seleccionadas(), c) }
	}
	l.Archivar = destino(a.Archivar, "archive")
	l.Papelera = destino(a.Papelera, "trash")
	l.Spam = destino(a.Spam, "junk")
	if a.Purgar != nil {
		l.Purgar = func() { b.pedirPurga(b.seleccionadas()) }
	}
	// Las etiquetas son de Sytue: una carpeta externa no las lleva.
	if b.externa == nil || b.consulta != "" || b.externa.Mezclada() {
		l.Etiquetar, l.EstadoDeEtiqueta = b.etiquetarSeleccion, b.estadoDeEtiqueta
		if !b.P.Menu.SinConexion {
			l.CrearEtiqueta = b.crearEtiqueta
		}
	}
	l.Mover, l.Destinos = b.moverSeleccion, b.destinosDeSeleccion
	// Los originales son los del buzón de Sytue (`descargable` de MailApp.tsx): en el buzón
	// unificado se ofrece si todo lo marcado es de Sytue.
	if !b.sinRed && (b.externa == nil || (b.externa.Mezclada() && !slices.ContainsFunc(b.seleccionadas(), func(c Conversacion) bool { return esExterno(c.Ultimo.ID) }))) {
		l.Descargar = b.descargarSeleccion
	}
}

// botonGlifo es un botón de la cabecera de la lista con glifo: un `Button` fantasma
// `sm` cuyo único hijo es un `<span class="inline-flex gap-1.5">` con el glifo de 14 y
// el rótulo, en la tinta del botón. El botón de `ui` pone el rótulo en `text` con
// `gap-2`, así que aquí se pinta el botón SIN rótulo —su caja, su hover y su foco— y
// el contenido va encima, en primitivas que no se llevan el clic.
//
// Son dos: «Vaciar carpeta» (la papelera en `text-danger-text`) y «Marcar todo como
// leído» (el sobre abierto en la tinta del fantasma, `text-primary-text`).
type botonGlifo struct {
	widget.BaseWidget
	boton  *ui.Boton
	texto  string
	tinta  string
	glifo  *iconos.Dibujo
	rotulo *canvas.Text
}

func nuevoBotonVaciar(texto string, alPulsar func()) *botonGlifo {
	return nuevoBotonGlifo(texto, PapeleraD, "danger-text", alPulsar)
}

// nuevoBotonLeerTodo es «Marcar todo como leído»: `<Glyph name="read" size={14} />`.
func nuevoBotonLeerTodo(texto string, alPulsar func()) *botonGlifo {
	return nuevoBotonGlifo(texto, LeidoD, "primary-text", alPulsar)
}

func nuevoBotonGlifo(texto, d, tinta string, alPulsar func()) *botonGlifo {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	b := &botonGlifo{
		texto:  texto,
		tinta:  tinta,
		glifo:  Glifo(d, tallaGlifoVaciar, tinta, v),
		rotulo: ui.Texto(texto, tema.TextoSM, ui.PesoRotulo, tema.Color(tinta, v)),
	}
	b.boton = ui.NuevoBoton("", alPulsar).Con(ui.Fantasma, ui.TallaSM)
	b.boton.Rotulo = texto
	b.boton.Ancho = MedidaBotonVaciar(texto).Width
	b.ExtendBaseWidget(b)
	return b
}

const (
	tallaGlifoVaciar float32 = 14
	huecoVaciar      float32 = 1.5 * 0.25 * tema.Rem
)

// MedidaBotonVaciar es el `px-3` y el contenido: glifo, `gap-1.5` y rótulo. Vale para
// los dos botones de la cabecera.
func MedidaBotonVaciar(texto string) fyne.Size {
	ancho := 2*tema.Espacio(3) + tallaGlifoVaciar + huecoVaciar + ui.Medir(texto, tema.TextoSM, ui.PesoRotulo).Width
	return fyne.NewSize(ancho, ui.MedidaBoton("", ui.TallaSM, 1).Height)
}

func (b *botonGlifo) CreateRenderer() fyne.WidgetRenderer {
	return &botonGlifoRenderer{b: b, objetos: []fyne.CanvasObject{b.boton, b.glifo.Objeto(), b.rotulo}}
}

type botonGlifoRenderer struct {
	b       *botonGlifo
	objetos []fyne.CanvasObject
}

func (r *botonGlifoRenderer) MinSize() fyne.Size           { return MedidaBotonVaciar(r.b.texto) }
func (r *botonGlifoRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *botonGlifoRenderer) Destroy()                     {}
func (r *botonGlifoRenderer) Layout(t fyne.Size) {
	r.b.boton.Resize(t)
	x := tema.Espacio(3)
	r.b.glifo.Colocar(x, (t.Height-tallaGlifoVaciar)/2, tallaGlifoVaciar)
	ui.ColocarTexto(r.b.rotulo, tema.TextoSM, x+tallaGlifoVaciar+huecoVaciar, (t.Height-tema.TextoSM.Linea)/2)
}

func (r *botonGlifoRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.b.glifo.Tenir(r.b.tinta, v)
	r.b.rotulo.Color = tema.Color(r.b.tinta, v)
	for _, o := range r.objetos {
		o.Refresh()
	}
}

// ---- Vaciar carpeta ----

// pedirVaciado abre la confirmación de «Vaciar carpeta», que dice cuántos van a caer y
// de dónde.
func (b *Buzon) pedirVaciado() {
	lienzo := b.P.Lienzo()
	c, hay := b.carpetaActual()
	if lienzo == nil || !hay {
		return
	}
	t := b.P.T
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	cuerpo := ui.NuevoParrafo(t.T("purge.emptyFolderBody", i18n.Vars{"count": c.Total, "name": b.P.Bandeja.Titulo}),
		tema.TextoSM, ui.Normal, "text", v).A(AnchoCuerpoDialogo(ui.DialogoSM, lienzo.Size().Width))
	var d *ui.Dialogo
	var boton *ui.Boton
	d = ui.Confirmacion(t.T("purge.emptyFolder", nil), t.T("common.cancel", nil), t.T("purge.emptyFolder", nil), true,
		cuerpo, func() {
			if boton == nil || !boton.Cargando {
				d.Cerrar()
			}
		}, func() { b.vaciar(c, d, boton) })
	d.RotuloCerrar = t.T("ui.close", nil)
	boton = botonConfirmar(d)
	d.Mostrar(lienzo)
}

// carpetaActual es la carpeta de la vista, con sus números.
func (b *Buzon) carpetaActual() (Carpeta, bool) {
	id := b.carpetaVista()
	for _, m := range b.carpetas {
		if m.ID == id && id != "" {
			return carpetaDe(m), true
		}
	}
	return Carpeta{}, false
}

// vaciar es `vaciarCarpeta`: junta todas las páginas de la carpeta y las elimina de una
// vez, que en la bóveda es una operación del servidor por tanda.
func (b *Buzon) vaciar(c Carpeta, d *ui.Dialogo, boton *ui.Boton) {
	if boton != nil {
		boton.Cargando = true
		boton.Refresh()
	}
	pedir(b, func(ctx context.Context) (int, error) {
		var ids []string
		cursor := ""
		for {
			pagina, siguiente, err := b.S.Messages(ctx, c.ID, cursor, 100)
			if err != nil {
				return 0, err
			}
			for _, m := range pagina {
				ids = append(ids, m.ID)
			}
			if siguiente == "" || siguiente == cursor || len(pagina) == 0 {
				break
			}
			cursor = siguiente
		}
		if len(ids) == 0 {
			return 0, nil
		}
		return b.S.DeleteMany(ctx, ids)
	}, func(borrados int, err error) {
		if d != nil {
			d.Cerrar()
		}
		b.cargarLista()
		b.refrescarContadores()
		b.cargarCuota()
		if err != nil {
			b.avisarNoEliminado("purge.emptyFailed", borrados, err)
			return
		}
		b.avisar(ui.AvisoExito, "purge.emptied", i18n.Vars{"count": borrados})
	})
}

// avisarNoEliminado es el aviso de un borrado que no se hizo entero: cuántos sí cayeron o,
// si no cayó ninguno, el porqué del servicio cuando es una retención legal (`avisoDeNegarse`).
func (b *Buzon) avisarNoEliminado(clave string, hechos int, err error) {
	desc := ""
	var e *api.Error
	switch {
	case hechos > 0:
		desc = b.P.T.T("purge.done", i18n.Vars{"count": hechos})
	case api.IsPQVaultCode(err, api.CodePQVaultLegalHold) && errors.As(err, &e):
		desc = e.Message()
	}
	b.P.Avisar(ui.AvisoPeligro, b.P.T.T(clave, nil), desc)
}

// botonVaciarVisible dice si la cabecera ofrece «Vaciar carpeta»: en Papelera y Spam,
// fuera de la búsqueda y con algo dentro.
func (b *Buzon) botonVaciarVisible() bool {
	c, hay := b.carpetaActual()
	rol := strings.ToLower(c.Rol)
	return hay && !b.P.Bandeja.SoloLectura && (rol == "trash" || rol == "junk") && c.Total > 0
}
