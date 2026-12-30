// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image"
	"image/color"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/driver/mobile"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/trazo"
)

// # La misma foto, desde otro sitio
//
// El plano del navegador, que la enseña entera con lo que se ve en la mesa marcado, y la segunda vista,
// que la enseña por su cuenta. Las dos copian lo que pinta la mesa: no la revelan otra vez.

// copiaDelLienzo es lo que tienen en común. Se apunta en la mesa, que la repinta con ella.
type copiaDelLienzo struct {
	widget.BaseWidget
	l *LienzoEditor
	// caja es dónde cae la foto, en puntos; encima, lo que se dibuja sobre ella, con esos píxeles por
	// punto, y colocar, cómo se mira de qué lado.
	caja    recuadroDeFoto
	encima  func(m *image.RGBA, k float32)
	colocar func(todo fyne.Size) recuadroDeFoto
}

func (c *copiaDelLienzo) nacer(l *LienzoEditor, yo fyne.Widget) {
	c.l = l
	c.ExtendBaseWidget(yo)
	l.copias = append(l.copias, c)
}

// quitar la borra de la mesa.
func (c *copiaDelLienzo) quitar() {
	c.l.copias = slices.DeleteFunc(slices.Clone(c.l.copias), func(x *copiaDelLienzo) bool { return x == c })
}

// largo es el de la foto entera como se ve en ella, en puntos.
func (c *copiaDelLienzo) largo() float64 { return float64(max(c.caja.ancho, c.caja.alto)) }

func (c *copiaDelLienzo) generar(w, h int) image.Image {
	l := c.l
	l.mu.Lock()
	defer l.mu.Unlock()
	ancho := c.Size().Width
	if l.fuente == nil || l.hueco.ancho <= 0 || c.caja.ancho <= 0 || ancho <= 0 || w <= 1 || h <= 1 {
		return image.NewNRGBA(image.Rect(0, 0, 1, 1))
	}
	k, sitio := float32(w)/ancho, c.caja
	sitio.x, sitio.y, sitio.ancho, sitio.alto = sitio.x*k, sitio.y*k, sitio.ancho*k, sitio.alto*k
	m := l.mirando(sitio, k).en(w, h)
	if c.encima != nil {
		c.encima(m, k)
	}
	return m
}

// CreateRenderer: solo la foto; lo de encima va en ella.
func (c *copiaDelLienzo) CreateRenderer() fyne.WidgetRenderer {
	r := &copiaRenderer{c: c, foto: canvas.NewRaster(c.generar)}
	return r
}

type copiaRenderer struct {
	c    *copiaDelLienzo
	foto *canvas.Raster
}

func (r *copiaRenderer) MinSize() fyne.Size           { return fyne.Size{} }
func (r *copiaRenderer) Destroy()                     {}
func (r *copiaRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.foto} }

func (r *copiaRenderer) Layout(t fyne.Size) {
	caja := r.c.colocar(t)
	r.c.l.mu.Lock()
	r.c.caja = caja
	r.c.l.mu.Unlock()
	r.foto.Resize(t)
}

func (r *copiaRenderer) Refresh() {
	r.Layout(r.c.Size())
	r.foto.Refresh()
}

// ---- El plano ----

// planoDeLaFoto es la foto entera, con lo de fuera de lo que se ve velado. Se va a donde se toca, y lo que
// se ve se lleva arrastrando o con las flechas.
type planoDeLaFoto struct {
	copiaDelLienzo
	Rotulo string

	enfocado bool
	// cogido es que se está llevando, y desde es lo que hay del puntero al centro de lo que se ve, en
	// partes de la foto.
	cogido bool
	desde  punto
}

var (
	_ fyne.Tappable      = (*planoDeLaFoto)(nil)
	_ fyne.Draggable     = (*planoDeLaFoto)(nil)
	_ fyne.Focusable     = (*planoDeLaFoto)(nil)
	_ desktop.Mouseable  = (*planoDeLaFoto)(nil)
	_ desktop.Cursorable = (*planoDeLaFoto)(nil)
)

// grosorDeLoQueSeVe es el de su contorno.
const grosorDeLoQueSeVe = 1.5

func nuevoPlanoDeLaFoto(l *LienzoEditor) *planoDeLaFoto {
	p := &planoDeLaFoto{}
	p.colocar = func(t fyne.Size) recuadroDeFoto { return recuadroDeFoto{0, 0, t.Width, t.Height, 0} }
	p.encima = p.marcar
	p.nacer(l, p)
	return p
}

// marcar vela lo que no se ve en la mesa, y rodea lo que sí.
func (p *planoDeLaFoto) marcar(m *image.RGBA, k float32) {
	w, h := float32(m.Rect.Dx()), float32(m.Rect.Dy())
	todo := recuadroDeFoto{0, 0, w, h, 0}
	ve := make([][2]float32, 0, 5)
	for _, e := range p.l.mirada().loQueSeVe(p.l.hueco) {
		ve = append(ve, todo.en(e))
	}
	q := &pluma{Pluma: trazo.Nueva(m.Rect.Dx(), m.Rect.Dy()), escala: k}
	q.Img = m
	q.Empezar()
	contorno(q, [][2]float32{{-1, -1}, {w + 1, -1}, {w + 1, h + 1}, {-1, h + 1}})
	contorno(q, [][2]float32{ve[3], ve[2], ve[1], ve[0]}) // al revés: es un agujero
	q.Rellenar(color.NRGBA{A: 115})
	q.trazar(append(ve, ve[0]), grosorDeLoQueSeVe*k, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, false)
	if p.enfocado { // por dentro: lo de fuera lo recorta la tarjeta
		borde := k
		q.trazar([][2]float32{{borde, borde}, {w - borde, borde}, {w - borde, h - borde}, {borde, h - borde}}, 2*k,
			tema.Color("focus-ring", tema.De(fyne.CurrentApp().Settings().ThemeVariant())), true)
	}
}

func contorno(q *pluma, puntos [][2]float32) {
	q.Ras.MoveTo(puntos[0][0], puntos[0][1])
	for _, p := range puntos[1:] {
		q.Ras.LineTo(p[0], p[1])
	}
	q.Ras.ClosePath()
}

func (p *planoDeLaFoto) centro() punto { return p.l.mirada().deMesa(p.l.hueco, punto{}) }

func (p *planoDeLaFoto) ir(a punto) {
	p.l.mirar(func(v mirada, h huecoDeFoto) mirada { return h.mirandoA(a, v.Z, v.Giro) })
}

func (p *planoDeLaFoto) enLaFoto(q fyne.Position) punto {
	t := p.Size()
	return punto{float64(q.X / max(t.Width, 1)), float64(q.Y / max(t.Height, 1))}
}

// coger es pulsar ahí. Fuera de lo que se ve, se va allí.
func (p *planoDeLaFoto) coger(q fyne.Position) {
	p.cogido, p.desde = true, punto{}
	en, ve := p.enLaFoto(q), p.l.mirada().loQueSeVe(p.l.hueco)
	for i, a := range ve {
		if b := ve[(i+1)%4]; (b[0]-a[0])*(en[1]-a[1])-(b[1]-a[1])*(en[0]-a[0]) < 0 {
			p.ir(en)
			return
		}
	}
	c := p.centro()
	p.desde = punto{c[0] - en[0], c[1] - en[1]}
}

// MouseDown lo coge y MouseUp lo suelta.
func (p *planoDeLaFoto) MouseDown(e *desktop.MouseEvent) {
	if c := fyne.CurrentApp().Driver().CanvasForObject(p); c != nil {
		c.Focus(p)
	}
	p.coger(e.Position)
}

// MouseUp lo suelta.
func (p *planoDeLaFoto) MouseUp(*desktop.MouseEvent) { p.cogido = false }

// Tapped es para el dedo: con el ratón ya se ha ido.
func (p *planoDeLaFoto) Tapped(e *fyne.PointEvent) {
	p.coger(e.Position)
	p.cogido = false
}

// Dragged lo lleva.
func (p *planoDeLaFoto) Dragged(e *fyne.DragEvent) {
	if !p.cogido {
		p.coger(e.Position.Subtract(e.Dragged))
	}
	en := p.enLaFoto(e.Position)
	p.ir(punto{en[0] + p.desde[0], en[1] + p.desde[1]})
}

// DragEnd lo suelta.
func (p *planoDeLaFoto) DragEnd() { p.cogido = false }

// SinAtras: se arrastra hasta los lados.
func (p *planoDeLaFoto) SinAtras() bool { return true }

// Cursor es la mano.
func (p *planoDeLaFoto) Cursor() desktop.Cursor { return desktop.PointerCursor }

// FocusGained y FocusLost ponen y quitan el aro.
func (p *planoDeLaFoto) FocusGained() { p.enfocado = true; p.Refresh() }

// FocusLost lo quita.
func (p *planoDeLaFoto) FocusLost() { p.enfocado = false; p.Refresh() }

// TypedRune no escribe nada.
func (p *planoDeLaFoto) TypedRune(rune) {}

// pasoDelPlano es lo que se anda con cada flecha, en partes de lo que se ve.
const pasoDelPlano = 0.2

// TypedKey: las flechas lo llevan.
func (p *planoDeLaFoto) TypedKey(e *fyne.KeyEvent) {
	if ui.SubirEscape(p, e) {
		return
	}
	va := map[fyne.KeyName]punto{fyne.KeyLeft: {-1, 0}, fyne.KeyRight: {1, 0}, fyne.KeyUp: {0, -1}, fyne.KeyDown: {0, 1}}[e.Name]
	if va == (punto{}) {
		return
	}
	c, paso := p.centro(), pasoDelPlano/p.l.mirada().Z
	p.ir(punto{c[0] + va[0]*paso, c[1] + va[1]*paso})
}

// AccessibilityRole es la de lo que se maneja.
func (p *planoDeLaFoto) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

// AccessibilityLabel dice para qué es.
func (p *planoDeLaFoto) AccessibilityLabel() string { return strings.TrimSpace(p.Rotulo) }

// ---- La segunda vista ----

// segundaVista enseña la foto a la vez de otra manera, para retocar de cerca y ver el conjunto.
type segundaVista struct {
	copiaDelLienzo
	mirilla
	// alColocar avisa de que se ve desde otro sitio, y puesta es el último.
	alColocar func()
	puesta    mirilla

	dedos  dosDedos
	cogida bool
	de     mirada
	desde  fyne.Position
}

var (
	_ fyne.Draggable     = (*segundaVista)(nil)
	_ fyne.Scrollable    = (*segundaVista)(nil)
	_ fyne.Tappable      = (*segundaVista)(nil)
	_ mobile.Touchable   = (*segundaVista)(nil)
	_ mobile.Movable     = (*segundaVista)(nil)
	_ desktop.Cursorable = (*segundaVista)(nil)
)

func nuevaSegundaVista(l *LienzoEditor) *segundaVista {
	s := &segundaVista{mirilla: mirilla{suya: deEntrada}}
	s.copiaDelLienzo.colocar = func(t fyne.Size) recuadroDeFoto {
		fw, fh := l.Proporcionada()
		if fw <= 0 || fh <= 0 {
			return recuadroDeFoto{}
		}
		w, h := float32(fw), float32(fh)
		pos, tam := s.mirilla.colocar(t, w, h, min(1, t.Width/w, t.Height/h), false)
		if otra := s.mirilla != s.puesta; otra && s.alColocar != nil {
			s.puesta = s.mirilla
			s.alColocar()
		}
		return recuadroDeFoto{pos.X, pos.Y, tam.Width, tam.Height, s.suya.Giro}
	}
	s.nacer(l, s)
	return s
}

func (s *segundaVista) mirada() mirada     { return s.suya }
func (s *segundaVista) recta() bool        { return false }
func (s *segundaVista) densidad() float64  { return s.l.densidad() }
func (s *segundaVista) porCiento() float64 { return s.hueco.porCiento(s.suya.Z, s.densidad()) }
func (s *segundaVista) masCerca() float64  { return s.masDeCerca(s.densidad()) }

func (s *segundaVista) mirar(como func(mirada, huecoDeFoto) mirada) {
	nueva, cambia := s.cambiada(como, false)
	if !cambia {
		return
	}
	s.suya = nueva
	s.Refresh()
	if s.l.Cerca != nil {
		s.l.Cerca() // puede necesitar más píxeles que la mesa
	}
}

// Scrolled es la rueda.
func (s *segundaVista) Scrolled(e *fyne.ScrollEvent) {
	conLaRueda(s, float64(e.Scrolled.DY), s.desdeElCentro(e.Position))
}

// Dragged la lleva.
func (s *segundaVista) Dragged(e *fyne.DragEvent) {
	if s.dedos.pellizcado {
		return
	}
	if !s.cogida {
		s.cogida, s.de, s.desde = true, s.suya, e.Position.Subtract(e.Dragged)
	}
	s.mirar(func(v mirada, h huecoDeFoto) mirada {
		de := s.de
		de.Giro = v.Giro
		return de.corrida(h, float64(e.Position.X-s.desde.X), float64(e.Position.Y-s.desde.Y))
	})
}

// DragEnd la suelta.
func (s *segundaVista) DragEnd() {
	s.cogida = false
	s.dedos.levantarTodos()
}

// SinAtras: se arrastra hasta los lados.
func (s *segundaVista) SinAtras() bool { return true }

// Tapped no hace nada, y no es de la mesa que tiene debajo.
func (s *segundaVista) Tapped(*fyne.PointEvent) {}

// Cursor es la mano.
func (s *segundaVista) Cursor() desktop.Cursor { return desktop.PointerCursor }

// TouchDown apunta un dedo: el segundo deja lo que hacía el primero.
func (s *segundaVista) TouchDown(e *mobile.TouchEvent) {
	if s.dedos.bajar(e, &s.mirilla, s.suya) {
		s.cogida = false
	}
}

// TouchMoved lo sigue.
func (s *segundaVista) TouchMoved(e *mobile.TouchEvent) { s.dedos.llevar(e, &s.mirilla, s) }

// TouchUp y TouchCancel lo levantan.
func (s *segundaVista) TouchUp(e *mobile.TouchEvent) { s.dedos.levantar(e) }

// TouchCancel es que se ha ido de ella.
func (s *segundaVista) TouchCancel(e *mobile.TouchEvent) { s.dedos.levantar(e) }

var _ = [...]seMira{(*LienzoEditor)(nil), (*segundaVista)(nil)}
