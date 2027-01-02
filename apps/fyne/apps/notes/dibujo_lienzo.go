// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"image"
	"image/color"
	"math"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/notes/dibujo"
	"git.sytue.eu/sytue/one/apps/nucleo/trazo"
)

// LA HOJA EN LA QUE SE DIBUJA. Con el ratón, con el dedo o con un lápiz: un Apple Pencil, un S Pen,
// un M-Pencil o un lápiz USI. Con el lápiz, además:
//
//   - el trazo es más ancho donde más se aprieta;
//   - la mano que lo sujeta no pinta: mientras se escribe la aparta el toolkit
//     ([mobile.PenTarget]), y desde que se usa un lápiz el dedo ya no dibuja, salvo que se pida;
//   - la goma del otro extremo borra, y el botón del lado también mientras se tiene pulsado;
//   - dos golpes en el cuerpo de un Apple Pencil cambian entre escribir y borrar.

// utilDibujo es con qué se dibuja.
type utilDibujo uint8

const (
	utilBoligrafo utilDibujo = iota
	utilRotulador
	utilGoma
)

// grosoresDibujo son los tres de cada útil, en puntos de pantalla: en el teléfono la hoja es más
// pequeña, pero la letra no. Los de la goma son lo que alcanza.
var grosoresDibujo = map[utilDibujo][3]float32{
	utilBoligrafo: {2, 4, 8},
	utilRotulador: {10, 18, 28},
	utilGoma:      {8, 16, 32},
}

const (
	// anchoSinPresion es la parte del grosor que pinta lo que no la mide, y masFinoEscribiendo, la
	// que queda apretando lo menos posible: una letra no se puede quedar en un hilo.
	anchoSinPresion    = 0.8
	masFinoEscribiendo = 0.3
	// fueraDeLaHoja es lo que se puede salir un trazo, para que se vea que sigue.
	fueraDeLaHoja = 50
	// pasosDibujo son los que se pueden deshacer.
	pasosDibujo = 200
)

type lienzoDibujo struct {
	widget.BaseWidget

	hoja dibujo.Dibujo
	// rotulo es el nombre accesible, ya traducido.
	rotulo string
	// altoMax es lo que cabe en la ventana; una hoja más alta se enseña entera, más estrecha.
	altoMax func() float32
	// alCambiar avisa de que hay algo que poner al día en la barra.
	alCambiar func()

	util   utilDibujo
	grosor int
	tinta  color.NRGBA

	pasado, futuro [][]dibujo.Trazo
	// vivo es el trazo que se está haciendo, y medida, que ya se sabe cuánto se aprieta. borrando es
	// la hoja de antes de pasar la goma.
	vivo     *dibujo.Trazo
	medida   bool
	borrando []dibujo.Trazo
	goma     bool
	ultimo   dibujo.Punto

	// apoyado es que hay un lápiz en la hoja; visto, que se ha usado alguno; conDedo, que aun así el
	// dedo dibuja. cancelado es que lo que queda del arrastre ya no cuenta.
	apoyado, visto, conDedo bool
	cancelado               bool
	enfocado                bool
}

var (
	_ fyne.Widget        = (*lienzoDibujo)(nil)
	_ fyne.Tappable      = (*lienzoDibujo)(nil)
	_ fyne.Draggable     = (*lienzoDibujo)(nil)
	_ fyne.Focusable     = (*lienzoDibujo)(nil)
	_ fyne.Shortcutable  = (*lienzoDibujo)(nil)
	_ fyne.Accessible    = (*lienzoDibujo)(nil)
	_ desktop.Cursorable = (*lienzoDibujo)(nil)
	_ mobile.PenTarget   = (*lienzoDibujo)(nil)
	_ mobile.PenTappable = (*lienzoDibujo)(nil)
	_ ui.ZonaSinAtras    = (*lienzoDibujo)(nil)
)

func nuevoLienzoDibujo(hoja dibujo.Dibujo, rotulo string, altoMax func() float32) *lienzoDibujo {
	l := &lienzoDibujo{hoja: hoja, rotulo: rotulo, altoMax: altoMax, tinta: tintasDibujo[0].color, grosor: 1}
	l.ExtendBaseWidget(l)
	return l
}

// MinSize no impone nada: el ancho lo da el hueco, y el alto sale de él ([lienzoDibujo.AltoPara]).
func (l *lienzoDibujo) MinSize() fyne.Size {
	l.ExtendBaseWidget(l)
	return fyne.NewSquareSize(1)
}

// AltoPara guarda la proporción de la hoja mientras quepa.
func (l *lienzoDibujo) AltoPara(ancho float32) float32 {
	return min(ancho*l.hoja.Alto/l.hoja.Ancho, l.altoMax())
}

// sitio es dónde está la hoja dentro del hueco, centrada, y cuántos puntos mide una unidad suya.
func (l *lienzoDibujo) sitio() (fyne.Position, fyne.Size, float32) {
	t := l.Size()
	k := min(t.Width/l.hoja.Ancho, t.Height/l.hoja.Alto)
	tam := fyne.NewSize(l.hoja.Ancho*k, l.hoja.Alto*k)
	return fyne.NewPos((t.Width-tam.Width)/2, (t.Height-tam.Height)/2), tam, k
}

func (l *lienzoDibujo) enHoja(p fyne.Position, ancho float32) dibujo.Punto {
	en, _, k := l.sitio()
	return dibujo.Punto{
		X: max(-fueraDeLaHoja, min(l.hoja.Ancho+fueraDeLaHoja, (p.X-en.X)/k)),
		Y: max(-fueraDeLaHoja, min(l.hoja.Alto+fueraDeLaHoja, (p.Y-en.Y)/k)), Ancho: ancho,
	}
}

// ---- Dibujar ----

// apretando es la parte del grosor que pinta esa presión; cero si no se sabe.
func apretando(presion float32) float32 {
	if presion <= 0 {
		return 0
	}
	return masFinoEscribiendo + (1-masFinoEscribiendo)*float32(trazo.Ancho(presion))
}

// empezar apoya la punta.
func (l *lienzoDibujo) empezar(p fyne.Position, presion float32, goma bool) {
	_, tam, k := l.sitio()
	if tam.Width <= 0 || k <= 0 {
		return
	}
	l.enfocar()
	l.goma, l.medida = goma || l.util == utilGoma, false
	l.ultimo = l.enHoja(p, 0)
	if l.goma {
		l.borrando = l.hoja.Trazos
		l.borrar(l.ultimo)
		l.Refresh()
		return
	}
	l.vivo = &dibujo.Trazo{Color: l.tinta, Grosor: grosoresDibujo[l.util][l.grosor] / k, Rotulador: l.util == utilRotulador}
	l.sumar(p, presion)
	l.Refresh()
}

// seguir lleva la punta.
func (l *lienzoDibujo) seguir(p fyne.Position, presion float32) {
	switch {
	case l.goma:
		l.borrar(l.enHoja(p, 0))
	case l.vivo != nil:
		l.sumar(p, presion)
	}
}

// sumar añade un punto al trazo. Lo que se aprieta no siempre se sabe al apoyar ni al levantar: ahí
// vale lo de al lado.
func (l *lienzoDibujo) sumar(p fyne.Position, presion float32) {
	t := l.vivo
	ancho := apretando(presion)
	switch {
	case t.Rotulador:
		ancho = 1 // la punta es plana
	case ancho > 0 && !l.medida:
		l.medida = true
		for i := range t.Puntos {
			t.Puntos[i].Ancho = ancho
		}
	case ancho > 0:
	case l.medida:
		ancho = t.Puntos[len(t.Puntos)-1].Ancho
	default:
		ancho = anchoSinPresion
	}
	t.Puntos = append(t.Puntos, l.enHoja(p, ancho))
}

// borrar quita los trazos enteros por los que pasa la goma.
func (l *lienzoDibujo) borrar(hasta dibujo.Punto) {
	_, _, k := l.sitio()
	radio := grosoresDibujo[utilGoma][l.grosor] / k / 2
	toca := func(t dibujo.Trazo) bool { return t.Toca(l.ultimo, hasta, radio) }
	if slices.ContainsFunc(l.hoja.Trazos, toca) {
		l.hoja.Trazos = slices.DeleteFunc(slices.Clone(l.hoja.Trazos), toca)
	}
	l.ultimo = hasta
}

// acabar levanta la punta y apunta el paso.
func (l *lienzoDibujo) acabar() {
	antes := l.hoja.Trazos
	switch {
	case l.goma:
		antes = l.borrando
	case l.vivo != nil:
		l.vivo.Puntos = dibujo.Aligerar(l.vivo.Puntos)
		l.hoja.Trazos = append(slices.Clip(antes), *l.vivo)
	}
	l.soltar()
	if len(antes) != len(l.hoja.Trazos) {
		l.apuntar(antes)
	}
	l.Refresh()
}

// cancelar deja la hoja como estaba al apoyar la punta.
func (l *lienzoDibujo) cancelar() {
	if l.goma {
		l.hoja.Trazos = l.borrando
	}
	l.soltar()
	l.Refresh()
}

func (l *lienzoDibujo) soltar() { l.vivo, l.borrando, l.goma, l.medida = nil, nil, false, false }

func (l *lienzoDibujo) enCurso() bool { return l.vivo != nil || l.goma }

func (l *lienzoDibujo) apuntar(antes []dibujo.Trazo) {
	l.pasado = append(l.pasado, antes)
	if sobran := len(l.pasado) - pasosDibujo; sobran > 0 {
		l.pasado = slices.Delete(l.pasado, 0, sobran)
	}
	l.futuro = nil
	llamar0(l.alCambiar)
}

func (l *lienzoDibujo) deshacer() { l.volver(&l.pasado, &l.futuro) }
func (l *lienzoDibujo) rehacer()  { l.volver(&l.futuro, &l.pasado) }

func (l *lienzoDibujo) volver(de, a *[][]dibujo.Trazo) {
	n := len(*de) - 1
	if n < 0 || l.enCurso() {
		return
	}
	*a = append(*a, l.hoja.Trazos)
	l.hoja.Trazos, *de = (*de)[n], (*de)[:n]
	llamar0(l.alCambiar)
	l.Refresh()
}

func (l *lienzoDibujo) vaciar() {
	if len(l.hoja.Trazos) == 0 || l.enCurso() {
		return
	}
	antes := l.hoja.Trazos
	l.hoja.Trazos = nil
	l.apuntar(antes)
	l.Refresh()
}

// ---- El ratón y el dedo ----

// elDedoNoPinta: la mano que escribe con un lápiz se apoya en la hoja también cuando el lápiz está
// en el aire.
func (l *lienzoDibujo) elDedoNoPinta() bool {
	return l.apoyado || l.visto && !l.conDedo && ui.EsTactil()
}

// Tapped es un punto.
func (l *lienzoDibujo) Tapped(e *fyne.PointEvent) {
	if l.elDedoNoPinta() || l.enCurso() {
		return
	}
	l.empezar(e.Position, 0, false)
	l.acabar()
}

// Dragged empieza un trazo o lo alarga.
func (l *lienzoDibujo) Dragged(e *fyne.DragEvent) {
	if l.cancelado || l.elDedoNoPinta() {
		return
	}
	if !l.enCurso() {
		l.empezar(e.Position.Subtract(e.Dragged), 0, false)
	}
	l.seguir(e.Position, 0)
	l.Refresh()
}

// DragEnd lo cierra.
func (l *lienzoDibujo) DragEnd() {
	if !l.cancelado && !l.apoyado && l.enCurso() {
		l.acabar()
	}
	l.cancelado = false
}

// CancelarArrastre deja lo que hubiera antes de él.
func (l *lienzoDibujo) CancelarArrastre() {
	if l.apoyado || !l.enCurso() {
		return
	}
	l.cancelar()
	l.cancelado = true
}

// SinAtras: un trazo que empieza en el borde es un trazo, y no «volver».
func (l *lienzoDibujo) SinAtras() bool { return true }

// Cursor es una cruz.
func (l *lienzoDibujo) Cursor() desktop.Cursor { return desktop.CrosshairCursor }

// ---- El lápiz ----

// PenDown lo apoya. La mano suele llegar antes: lo que hubiera pintado se deshace.
func (l *lienzoDibujo) PenDown(e *mobile.PenEvent) bool {
	l.CancelarArrastre()
	l.apoyado = true
	if !l.visto {
		l.visto = true
		llamar0(l.alCambiar)
	}
	l.empezar(e.Position, e.Pressure, e.Tool == mobile.PenEraser || e.Button)
	return true
}

// PenMoved lo lleva, también por donde ha pasado desde el último aviso.
func (l *lienzoDibujo) PenMoved(e *mobile.PenEvent) {
	if !l.apoyado || !l.enCurso() {
		return
	}
	for _, m := range e.Earlier {
		l.seguir(m.Position, m.Pressure)
	}
	l.seguir(e.Position, e.Pressure)
	l.Refresh()
}

// PenUp lo levanta.
func (l *lienzoDibujo) PenUp(e *mobile.PenEvent) {
	if !l.apoyado {
		return
	}
	l.PenMoved(e)
	l.apoyado = false
	if l.enCurso() {
		l.acabar()
	}
}

// PenCancelled lo quita sin dejar nada.
func (l *lienzoDibujo) PenCancelled(*mobile.PenEvent) {
	if !l.apoyado {
		return
	}
	l.apoyado = false
	if l.enCurso() {
		l.cancelar()
	}
}

// PenDoubleTapped son dos golpes en su cuerpo: de escribir a borrar, y al revés.
func (l *lienzoDibujo) PenDoubleTapped() {
	if l.apoyado {
		return
	}
	if l.util == utilGoma {
		l.util = utilBoligrafo
	} else {
		l.util = utilGoma
	}
	llamar0(l.alCambiar)
}

// ---- El teclado: solo los atajos; lo demás está en la barra ----

func (l *lienzoDibujo) enfocar() {
	if c := fyne.CurrentApp().Driver().CanvasForObject(l); c != nil && c.Focused() != fyne.Focusable(l) {
		ui.Enfocar(c, l)
	}
}

// FocusGained enseña el aro.
func (l *lienzoDibujo) FocusGained() { l.enfocado = true; l.Refresh() }

// FocusLost lo quita.
func (l *lienzoDibujo) FocusLost() { l.enfocado = false; l.Refresh() }

// TypedRune no escribe nada.
func (l *lienzoDibujo) TypedRune(rune) {}

// TypedKey tampoco: Escape y «atrás» son del diálogo que haya.
func (l *lienzoDibujo) TypedKey(k *fyne.KeyEvent) { ui.SubirEscape(l, k) }

// TypedShortcut es deshacer y rehacer.
func (l *lienzoDibujo) TypedShortcut(s fyne.Shortcut) {
	switch x := s.(type) {
	case *fyne.ShortcutUndo:
		l.deshacer()
	case *fyne.ShortcutRedo:
		l.rehacer()
	case *desktop.CustomShortcut:
		if x.KeyName == fyne.KeyZ && x.Modifier == fyne.KeyModifierShortcutDefault|fyne.KeyModifierShift {
			l.rehacer()
		}
	}
}

// AccessibilityLabel es su nombre. Lo que se dibuja se cuenta con el pie de la imagen, en la nota.
func (l *lienzoDibujo) AccessibilityLabel() string { return l.rotulo }

// AccessibilityRole es un contenedor.
func (l *lienzoDibujo) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleContainer }

// ---- Pintar ----

func (l *lienzoDibujo) CreateRenderer() fyne.WidgetRenderer {
	r := &lienzoDibujoRenderer{l: l, marco: canvas.NewRectangle(color.Transparent), goma: canvas.NewCircle(color.Transparent)}
	r.hechos = canvas.NewRaster(r.pintarHechos)
	r.vivo = canvas.NewRaster(r.pintarVivo)
	r.goma.StrokeWidth = 1
	r.goma.StrokeColor = color.NRGBA{A: 160}
	r.Refresh()
	return r
}

// lienzoDibujoRenderer tiene aparte el trazo que se está haciendo, en una imagen de su tamaño: es lo
// único que se manda a la pantalla mientras se dibuja.
type lienzoDibujoRenderer struct {
	l            *lienzoDibujo
	hechos, vivo *canvas.Raster
	marco        *canvas.Rectangle
	goma         *canvas.Circle

	// capa es lo ya pintado y pintados, qué trazos hay en ella.
	capa     *image.RGBA
	pintados []dibujo.Trazo
	// vivoEn es la esquina de su imagen, en puntos de la hoja.
	vivoEn fyne.Position
}

func (r *lienzoDibujoRenderer) MinSize() fyne.Size { return r.l.MinSize() }
func (r *lienzoDibujoRenderer) Destroy()           {}
func (r *lienzoDibujoRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.hechos, r.vivo, r.goma, r.marco}
}

func (r *lienzoDibujoRenderer) Layout(fyne.Size) {
	en, tam, k := r.l.sitio()
	r.hechos.Move(en)
	r.hechos.Resize(tam)
	r.marco.Move(en)
	r.marco.Resize(tam)
	r.colocarVivo(en, tam, k)
}

// colocarVivo ajusta su imagen a lo que ocupa, a saltos para no cambiarla de tamaño en cada punto.
func (r *lienzoDibujoRenderer) colocarVivo(en fyne.Position, tam fyne.Size, k float32) {
	t := r.l.vivo
	if t == nil {
		r.vivo.Hide()
		return
	}
	const salto = 64
	abajo := func(v float32) float32 { return max(0, float32(math.Floor(float64(v*k/salto)))*salto) }
	arriba := func(v, tope float32) float32 { return min(tope, float32(math.Ceil(float64(v*k/salto)))*salto) }
	x0, y0, x1, y1 := t.Caja()
	r.vivoEn = fyne.NewPos(abajo(x0), abajo(y0))
	r.vivo.Move(en.Add(r.vivoEn))
	r.vivo.Resize(fyne.NewSize(max(1, arriba(x1, tam.Width)-r.vivoEn.X), max(1, arriba(y1, tam.Height)-r.vivoEn.Y)))
	r.vivo.Show()
}

func (r *lienzoDibujoRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.marco.StrokeColor, r.marco.StrokeWidth = tema.Color("border", v), tema.Borde
	if r.l.enfocado && !ui.EsTactil() {
		r.marco.StrokeColor, r.marco.StrokeWidth = tema.Color("focus-ring", v), tema.AnilloFoco
	}
	r.marco.CornerRadius = 0
	r.marco.Refresh()
	en, tam, k := r.l.sitio()
	r.colocarVivo(en, tam, k)
	if r.l.vivo != nil {
		r.vivo.Refresh()
	}
	if !r.alDia() {
		r.hechos.Refresh()
	}
	r.goma.Hidden = !r.l.goma
	if r.l.goma {
		lado := grosoresDibujo[utilGoma][r.l.grosor]
		r.goma.Resize(fyne.NewSquareSize(lado))
		r.goma.Move(en.AddXY(r.l.ultimo.X*k-lado/2, r.l.ultimo.Y*k-lado/2))
	}
	r.goma.Refresh()
}

// esElMismo: los trazos hechos no se cambian, así que basta con mirar dónde están sus puntos.
func esElMismo(a, b dibujo.Trazo) bool { return &a.Puntos[0] == &b.Puntos[0] }

// alDia dice si la capa enseña justo lo que hay en la hoja.
func (r *lienzoDibujoRenderer) alDia() bool {
	return r.capa != nil && slices.EqualFunc(r.pintados, r.l.hoja.Trazos, esElMismo)
}

// pintarHechos añade a la capa los trazos nuevos, o la rehace si falta alguno. Un rotulador va
// debajo de la tinta, y también la rehace.
func (r *lienzoDibujoRenderer) pintarHechos(w, h int) image.Image {
	todos, n := r.l.hoja.Trazos, len(r.pintados)
	rotulador := func(t dibujo.Trazo) bool { return t.Rotulador }
	if r.capa == nil || r.capa.Rect.Dx() != w || r.capa.Rect.Dy() != h ||
		len(todos) < n || !slices.EqualFunc(r.pintados, todos[:n], esElMismo) || slices.ContainsFunc(todos[n:], rotulador) {
		r.capa = image.NewRGBA(image.Rect(0, 0, w, h))
		r.l.hoja.Pintar(r.capa)
	} else {
		for _, t := range todos[n:] {
			t.Pintar(r.capa, float32(w)/r.l.hoja.Ancho, 0, 0)
		}
	}
	r.pintados = todos
	return r.capa
}

func (r *lienzoDibujoRenderer) pintarVivo(w, h int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	if t := r.l.vivo; t != nil {
		_, _, k := r.l.sitio()
		pantalla := float32(w) / r.vivo.Size().Width
		t.Pintar(img, k*pantalla, r.vivoEn.X*pantalla, r.vivoEn.Y*pantalla)
	}
	return img
}
