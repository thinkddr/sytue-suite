// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package docus

import (
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/editor/dibujo"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/escena"
)

// El lienzo del editor de dibujo: pinta la escena y los marcos de lo elegido, y pasa a la
// sesión ([estadoDibujo]) el ratón, el dedo y el teclado, en unidades de la escena.

// Las medidas de `DibujoEditor.tsx`, en pantalla.
const (
	// AnchoMaxLienzoDibujo es el `max-w-[960px]`.
	AnchoMaxLienzoDibujo float32 = 960
	ladoAsaDibujo        float32 = 9
	grosorMarcoDibujo    float32 = 1.5
	toleranciaDibujo     float32 = 5
)

type lienzoDibujo struct {
	widget.BaseWidget

	d *estadoDibujo
	// rotulo es el nombre accesible, ya traducido; detrás va lo que haya elegido.
	rotulo string
	// alCambiar avisa de que la sesión ha cambiado, fuera de un gesto o al acabarlo.
	alCambiar func()

	enfocado bool
	// porRaton: el gesto llegó con MouseDown, y el Tapped que lo sigue no es otro. Con el
	// dedo no hay MouseDown.
	porRaton bool
	// ultimo es el último punto del arrastre: DragEnd no trae ninguno.
	ultimo fyne.Position
	// encima es el asa que hay bajo el puntero, para su cursor.
	encima asaDibujo
}

var (
	_ fyne.Widget         = (*lienzoDibujo)(nil)
	_ fyne.Tappable       = (*lienzoDibujo)(nil)
	_ fyne.Draggable      = (*lienzoDibujo)(nil)
	_ fyne.Focusable      = (*lienzoDibujo)(nil)
	_ fyne.Shortcutable   = (*lienzoDibujo)(nil)
	_ fyne.Tabbable       = (*lienzoDibujo)(nil)
	_ fyne.Accessible     = (*lienzoDibujo)(nil)
	_ desktop.Mouseable   = (*lienzoDibujo)(nil)
	_ desktop.Hoverable   = (*lienzoDibujo)(nil)
	_ desktop.Cursorable  = (*lienzoDibujo)(nil)
	_ ui.ZonaSinAtras     = (*lienzoDibujo)(nil)
	_ fyne.WidgetRenderer = (*lienzoDibujoRenderer)(nil)
)

func nuevoLienzoDibujo(d *estadoDibujo, rotulo string, alCambiar func()) *lienzoDibujo {
	l := &lienzoDibujo{d: d, rotulo: rotulo, alCambiar: alCambiar}
	l.ExtendBaseWidget(l)
	return l
}

// MinSize no impone nada: el ancho lo da el hueco, y el alto sale de él ([AltoPara]).
func (l *lienzoDibujo) MinSize() fyne.Size {
	l.ExtendBaseWidget(l)
	return fyne.NewSquareSize(1)
}

// AltoPara guarda la proporción de la escena.
func (l *lienzoDibujo) AltoPara(ancho float32) float32 {
	e := l.d.escena()
	return ancho * float32(e.Alto/e.Ancho)
}

// escala son los puntos de pantalla de una unidad de la escena.
func (l *lienzoDibujo) escala() float32 {
	if w := l.Size().Width; w > 0 {
		return w / float32(l.d.escena().Ancho)
	}
	return 1
}

func (l *lienzoDibujo) enEscena(p fyne.Position) escena.Punto {
	k := l.escala()
	return escena.Punto{X: float64(p.X / k), Y: float64(p.Y / k)}
}

// tolerancia es la del puntero en unidades de la escena.
func (l *lienzoDibujo) tolerancia() float64 { return float64(toleranciaDibujo / l.escala()) }

// asaEn es el asa que hay en ese punto de la pantalla. Con el dedo el blanco es mayor que lo
// pintado: 9 px no se aciertan con el pulgar.
func (l *lienzoDibujo) asaEn(p fyne.Position) asaDibujo {
	caja, ok := l.d.cajaConAsas()
	if !ok || l.d.herr != herrSeleccionar {
		return ""
	}
	k, r := l.escala(), (ladoAsaDibujo+grosorMarcoDibujo)/2
	if ui.EsTactil() {
		// Sin comerse la caja: en el centro queda sitio para moverla.
		r = max(r, min(ui.SueloTactilBarra/2, float32(min(caja.W, caja.H))*k/4))
	}
	mejor, dist := asaDibujo(""), float32(math.MaxFloat32)
	for _, a := range l.d.asas() {
		dx, dy := float32(a.en.X)*k-p.X, float32(a.en.Y)*k-p.Y
		// Las de una caja pequeña se pisan con el dedo: manda la más cercana.
		if d := dx*dx + dy*dy; max(dx, -dx) <= r && max(dy, -dy) <= r && d < dist {
			mejor, dist = a.asa, d
		}
	}
	return mejor
}

// ---- el ratón y el dedo ----

// enfocar se queda con el teclado. En el teléfono solo suelta el campo en el que se escribía:
// [ui.Enfocar] no abre el teclado en pantalla para algo que no escribe.
func (l *lienzoDibujo) enfocar() {
	if c := fyne.CurrentApp().Driver().CanvasForObject(l); c != nil && c.Focused() != fyne.Focusable(l) {
		ui.Enfocar(c, l)
	}
}

// empezar enfoca antes que nada: el campo en el que se escribía suelta entonces su valor, y el
// gesto parte ya de él.
func (l *lienzoDibujo) empezar(p fyne.Position, sumar bool) {
	l.enfocar()
	l.ultimo = p
	l.d.pulsar(l.enEscena(p), l.asaEn(p), l.tolerancia(), sumar)
	l.Refresh()
}

func (l *lienzoDibujo) terminar(p fyne.Position) {
	if l.d.gesto == nil {
		return
	}
	l.d.soltar(l.enEscena(p))
	l.cambio()
}

func (l *lienzoDibujo) cambio() {
	l.Refresh()
	if l.alCambiar != nil {
		l.alCambiar()
	}
}

// modSumar son las teclas que añaden a la selección: Mayús, Ctrl o Cmd.
const modSumar = fyne.KeyModifierShift | fyne.KeyModifierControl | fyne.KeyModifierSuper

// sumando dice si alguna está pulsada ahora, para quien no recibe el evento del ratón.
func sumando() bool {
	d, ok := fyne.CurrentApp().Driver().(desktop.Driver)
	return ok && d.CurrentKeyModifiers()&modSumar != 0
}

func (l *lienzoDibujo) MouseDown(ev *desktop.MouseEvent) {
	if ev.Button != desktop.MouseButtonPrimary {
		return
	}
	l.porRaton = true
	l.empezar(ev.Position, ev.Modifier&modSumar != 0)
}

func (l *lienzoDibujo) MouseUp(ev *desktop.MouseEvent) {
	if ev.Button == desktop.MouseButtonPrimary {
		l.terminar(ev.Position)
	}
}

// Tapped es el toque del dedo, que no trae MouseDown.
func (l *lienzoDibujo) Tapped(ev *fyne.PointEvent) {
	if l.porRaton {
		l.porRaton = false
		return
	}
	l.empezar(ev.Position, false)
	l.terminar(ev.Position)
}

func (l *lienzoDibujo) Dragged(ev *fyne.DragEvent) {
	if l.d.gesto == nil {
		if l.porRaton { // cancelado con Escape: lo que quede de arrastre no hace nada
			return
		}
		l.empezar(ev.Position.Subtract(ev.Dragged), false)
	}
	l.ultimo = ev.Position
	l.d.arrastrar(l.enEscena(ev.Position), l.tolerancia())
	l.Refresh()
}

// DragEnd cierra el gesto del dedo, y el del ratón si se soltó fuera del lienzo.
func (l *lienzoDibujo) DragEnd() {
	l.porRaton = false
	l.terminar(l.ultimo)
}

// CancelarArrastre deja sin efecto el gesto que el sistema interrumpe.
func (l *lienzoDibujo) CancelarArrastre() {
	if l.d.cancelar() {
		l.cambio()
	}
}

// SinAtras: un trazo que empieza en el borde de la pantalla es un trazo, no «atrás».
func (l *lienzoDibujo) SinAtras() bool { return true }

func (l *lienzoDibujo) MouseIn(ev *desktop.MouseEvent)    { l.encima = l.asaEn(ev.Position) }
func (l *lienzoDibujo) MouseMoved(ev *desktop.MouseEvent) { l.encima = l.asaEn(ev.Position) }
func (l *lienzoDibujo) MouseOut()                         { l.encima = "" }

// Cursor es la cruz con una herramienta que dibuja, y el de estirar sobre un asa.
func (l *lienzoDibujo) Cursor() desktop.Cursor {
	switch {
	case l.d.herr != herrSeleccionar:
		return desktop.CrosshairCursor
	case l.encima == "e" || l.encima == "w":
		return desktop.HResizeCursor
	case l.encima == "n" || l.encima == "s":
		return desktop.VResizeCursor
	case l.encima != "":
		return desktop.CrosshairCursor // Fyne no tiene el de las esquinas
	}
	return desktop.DefaultCursor
}

// ---- el teclado ----

func (l *lienzoDibujo) FocusGained() { l.enfocado = true; l.Refresh() }

func (l *lienzoDibujo) FocusLost() {
	l.enfocado = false
	l.d.enTirador = ""
	l.d.cancelar()
	l.Refresh()
}

// TypedRune: los corchetes recorren los objetos, que es como se eligen sin ratón.
func (l *lienzoDibujo) TypedRune(r rune) {
	switch r {
	case '[':
		l.d.recorrer(-1)
	case ']':
		l.d.recorrer(1)
	default:
		return
	}
	l.cambio()
}

// pasoDeTab es hacia dónde lleva el tabulador ahora: con Mayús, hacia atrás.
func pasoDeTab() int {
	if ui.MayusculasPulsadas() {
		return -1
	}
	return 1
}

// AcceptsTab: el tabulador pasa por los tiradores amarillos de la forma elegida, como en la web,
// y sale del lienzo cuando no quedan.
func (l *lienzoDibujo) AcceptsTab() bool {
	_, ok := l.d.tiradorJunto(pasoDeTab())
	return ok
}

// teclaDeTirador es el tabulador entre los tiradores y las flechas que mueven el que tiene el
// teclado. Falso si la tecla no era para ellos.
func (l *lienzoDibujo) teclaDeTirador(tecla fyne.KeyName) bool {
	if tecla == fyne.KeyTab {
		return l.d.pasarDeTirador(pasoDeTab())
	}
	v, ok := dibujo.PasoTirador(tecla, ui.MayusculasPulsadas())
	return ok && l.d.empujarTirador(v/float64(l.escala()))
}

func (l *lienzoDibujo) TypedKey(ev *fyne.KeyEvent) {
	if l.teclaDeTirador(ev.Name) {
		l.cambio()
		return
	}
	paso := 1.0
	if ui.MayusculasPulsadas() {
		paso = 10
	}
	switch ev.Name {
	case fyne.KeyLeft:
		l.d.mover(-paso, 0)
	case fyne.KeyRight:
		l.d.mover(paso, 0)
	case fyne.KeyUp:
		l.d.mover(0, -paso)
	case fyne.KeyDown:
		l.d.mover(0, paso)
	case fyne.KeyDelete, fyne.KeyBackspace:
		l.d.borrar()
	case fyne.KeyReturn, fyne.KeyEnter:
		l.d.colocarEnCentro()
	default:
		// Escape suelta lo que haya a medias: el gesto, la herramienta, el tirador y la
		// selección, en ese orden. Sin nada que soltar, es del diálogo.
		if !ui.EsCierre(ev) || !l.d.soltarAlgo() {
			ui.SubirEscape(l, ev)
			return
		}
	}
	l.cambio()
}

func (l *lienzoDibujo) TypedShortcut(s fyne.Shortcut) {
	switch a := s.(type) {
	case *fyne.ShortcutUndo:
		l.d.deshacer()
	case *fyne.ShortcutRedo:
		l.d.rehacer()
	case *desktop.CustomShortcut:
		mayus := a.Modifier&fyne.KeyModifierShift != 0
		if a.Modifier&(fyne.KeyModifierControl|fyne.KeyModifierSuper) == 0 || a.Modifier&fyne.KeyModifierAlt != 0 {
			return
		}
		switch {
		case a.KeyName == fyne.KeyZ && !mayus:
			l.d.deshacer()
		case a.KeyName == fyne.KeyZ, a.KeyName == fyne.KeyY:
			l.d.rehacer()
		case a.KeyName == fyne.KeyG && mayus:
			l.d.desagrupar()
		case a.KeyName == fyne.KeyG:
			l.d.agrupar()
		default:
			return
		}
	default:
		return
	}
	l.cambio()
}

// AccessibilityLabel dice también qué hay elegido: Fyne no tiene regiones vivas en las que
// anunciarlo, como hace la web.
func (l *lienzoDibujo) AccessibilityLabel() string {
	ids := l.d.seleccion()
	if len(ids) == 0 {
		return l.rotulo
	}
	nombres := make([]string, 0, len(ids))
	for _, id := range ids {
		if v, ok := escena.Buscar(l.d.escena(), id); ok {
			nombres = append(nombres, l.d.nombreDe(v.Nodo))
		}
	}
	if a, ok := l.d.conTeclado(); ok {
		n, _ := strconv.Atoi(strings.TrimPrefix(string(a.asa), tirador))
		nombres = append(nombres, l.d.tr("slides.shape.adjust", i18n.Vars{"n": n + 1}))
	}
	return l.rotulo + ": " + strings.Join(nombres, ", ")
}

// AccessibilityRole: Fyne no tiene el `application` de la web; es una zona con lo suyo dentro.
func (l *lienzoDibujo) AccessibilityRole() fyne.AccessibleRole {
	return fyne.AccessibleRoleContainer
}

// ---- la pintura ----

func (l *lienzoDibujo) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &lienzoDibujoRenderer{l: l, aro: ui.NuevoAro(0, ui.SinHueco, v).Abierto(), fondo: canvas.NewRectangle(color.NRGBA{}), imagen: &canvas.Image{FillMode: canvas.ImageFillStretch, ScaleMode: canvas.ImageScaleSmooth}, marco: canvas.NewRectangle(color.NRGBA{})}
	r.fondo.StrokeWidth, r.marco.StrokeWidth = tema.Borde, 1
	r.Refresh()
	return r
}

type lienzoDibujoRenderer struct {
	l      *lienzoDibujo
	aro    *ui.Aro
	fondo  *canvas.Rectangle
	imagen *canvas.Image
	// marcos son los de lo elegido, uno por objeto; se guardan de un repintado al siguiente
	// porque cada uno es una textura.
	marcos []*ui.BordeDiscontinuo
	asas   []*canvas.Rectangle
	marco  *canvas.Rectangle
	objs   []fyne.CanvasObject

	// Lo que se pintó la última vez: lo demás no obliga a rasterizar la escena.
	pintada *escena.Escena
	tinta   color.NRGBA
	tam     image.Point
}

func (r *lienzoDibujoRenderer) MinSize() fyne.Size           { return fyne.NewSquareSize(1) }
func (r *lienzoDibujoRenderer) Objects() []fyne.CanvasObject { return r.objs }
func (r *lienzoDibujoRenderer) Destroy()                     {}
func (r *lienzoDibujoRenderer) Layout(fyne.Size)             { r.Refresh() }

func (r *lienzoDibujoRenderer) Refresh() {
	l, t := r.l, r.l.Size()
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	primario := tema.Color("primary", v)
	r.fondo.FillColor, r.fondo.StrokeColor = tema.Color("surface", v), tema.Color("border", v)
	r.fondo.Resize(t)
	r.imagen.Resize(t)
	r.pintar(t, tema.Color("text", v))

	r.objs = append(r.objs[:0], r.aro.Objetos()...)
	r.objs = append(r.objs, r.fondo, r.imagen)
	k := l.escala()
	e := l.d.escena()
	ids := l.d.seleccion()
	for i, id := range ids {
		c, ok := escena.CajaMundo(e, id)
		if !ok {
			continue
		}
		for len(r.marcos) <= i {
			r.marcos = append(r.marcos, ui.NuevoBordeDiscontinuo(grosorMarcoDibujo, 0, "primary"))
		}
		// El trazo va centrado en la caja, y con una línea recta dentro no se queda en nada.
		const m = grosorMarcoDibujo / 2
		r.marcos[i].Move(fyne.NewPos(float32(c.X)*k-m, float32(c.Y)*k-m))
		r.marcos[i].Resize(fyne.NewSize(max(float32(c.W)*k, 0)+2*m, max(float32(c.H)*k, 0)+2*m))
		r.objs = append(r.objs, r.marcos[i])
	}
	asas := l.d.asas()
	conTeclado, _ := l.d.conTeclado()
	for i, a := range slices.Backward(asas) { // las primeras, encima
		for len(r.asas) < len(asas) {
			r.asas = append(r.asas, canvas.NewRectangle(color.NRGBA{}))
		}
		lado := ladoAsaDibujo + grosorMarcoDibujo // el trazo del SVG va a caballo del borde
		o := r.asas[i]
		o.FillColor, o.StrokeColor, o.CornerRadius = tema.Color("surface", v), primario, 0
		o.StrokeWidth = grosorMarcoDibujo
		if strings.HasPrefix(string(a.asa), tirador) {
			o.FillColor, o.StrokeColor, o.CornerRadius = tema.Color("card-solid-amber", v), tema.Color("on-card-solid-amber", v), lado/2
		}
		if a.asa == conTeclado.asa { // el del teclado, con un aro del color del foco
			o.StrokeColor, o.StrokeWidth = primario, 2*grosorMarcoDibujo
		}
		o.Move(fyne.NewPos(float32(a.en.X)*k-lado/2, float32(a.en.Y)*k-lado/2))
		o.Resize(fyne.NewSquareSize(lado))
		r.objs = append(r.objs, o)
	}
	if m := l.d.marco; m != nil {
		r.marco.StrokeColor, r.marco.FillColor = primario, conAlfa(primario, 0.1)
		r.marco.Move(fyne.NewPos(float32(m.X)*k, float32(m.Y)*k))
		r.marco.Resize(fyne.NewSize(float32(m.W)*k, float32(m.H)*k))
		r.objs = append(r.objs, r.marco)
	}
	r.aro.Colocar(t)
	r.aro.Pintar(v)
	r.aro.Ver(l.enfocado)
	canvas.Refresh(l)
}

func conAlfa(c color.NRGBA, a float32) color.NRGBA {
	c.A = uint8(float32(c.A) * a)
	return c
}

// pintar rasteriza la escena si ha cambiado algo de ella. Durante un gesto va a un píxel por
// punto, que en una pantalla densa es la cuarta parte del trabajo; al soltar vuelve a nítida.
func (r *lienzoDibujoRenderer) pintar(t fyne.Size, tinta color.NRGBA) {
	densidad := float32(1)
	if c := fyne.CurrentApp().Driver().CanvasForObject(r.l); c != nil && r.l.d.borrador == nil {
		densidad = max(1, min(c.Scale(), escalaRaster))
	}
	tam := image.Pt(int(t.Width*densidad), int(t.Height*densidad))
	e := r.l.d.escena()
	if e == r.pintada && tinta == r.tinta && tam == r.tam || tam.X <= 0 || tam.Y <= 0 {
		return
	}
	r.pintada, r.tinta, r.tam = e, tinta, tam
	if img := pintarEscena(e, tinta, tam.X, tam.Y); img != nil {
		r.imagen.Image = img
	}
	r.imagen.Refresh()
}
