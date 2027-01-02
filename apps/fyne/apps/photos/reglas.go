// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"reflect"
	"strconv"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/ayudas"
	"git.sytue.eu/sytue/one/apps/nucleo/trazo"
)

// # Las reglas
//
// La de arriba y la de un lado, alrededor de la foto (`Reglas.tsx`). De ellas se sacan las guías, y de la
// esquina en la que se juntan, el cero.

const (
	anchoDeRegla = 20
	// Lo que mide cada raya: la que lleva número, de lado a lado; la de la mitad, y las demás.
	rayaDelMedio, rayaMenor = 8, 4
	letraDeRegla            = 9
	// Dónde va el número: detrás de su raya, y con la línea de base a esa altura.
	trasLaRaya, baseDelNumero = 3, 9
)

// Cuál es cada una de las tres: el eje de las dos reglas, y la esquina.
const (
	laDeArriba = iota
	laDelLado
	laEsquina
)

// reglaDelLienzo es una de las dos, por su eje, o la esquina.
type reglaDelLienzo struct {
	widget.BaseWidget
	t   *taller
	eje int

	// Lo que se está arrastrando: `llevando` es que ya ha empezado.
	llevando, cancelada bool

	mu   sync.Mutex
	esta reglaPuesta
	// puntero es por dónde va, a lo largo de ella; −1, por ningún sitio.
	puntero float32
	r       *reglaRenderer
}

// reglaPuesta es lo que se dibuja: sus marcas en puntos desde su principio, y lo que ocupa la capa
// elegida.
type reglaPuesta struct {
	marcas []marcaPuesta
	suya   [2]float32
	hay    bool // la capa elegida ocupa algo
	tinta  color.NRGBA
	primar color.NRGBA
}

type marcaPuesta struct {
	en, raya float32
	numero   string
}

var (
	_ fyne.Widget         = (*reglaDelLienzo)(nil)
	_ fyne.Draggable      = (*reglaDelLienzo)(nil)
	_ fyne.DoubleTappable = (*reglaDelLienzo)(nil)
	_ fyne.Accessible     = (*reglaDelLienzo)(nil)
	_ desktop.Cursorable  = (*reglaDelLienzo)(nil)
)

// reglasDelLienzo son las tres piezas, que el taller conserva entre repintados: se arrastra desde ellas.
type reglasDelLienzo [3]*reglaDelLienzo

func (t *taller) lasReglas() *reglasDelLienzo {
	if t.reglas == nil {
		t.reglas = &reglasDelLienzo{}
		for i := range t.reglas {
			x := &reglaDelLienzo{t: t, eje: i, puntero: -1}
			x.ExtendBaseWidget(x)
			t.reglas[i] = x
		}
	}
	return t.reglas
}

// medirReglas las pone al día, si se ven.
func (t *taller) medirReglas() {
	if t.reglas != nil && t.a != nil && t.a.ed != nil && t.seVe(verReglas) {
		for _, x := range t.reglas {
			x.medir()
		}
	}
}

// senyalarEnLasReglas dice por dónde va el puntero, en partes del marco; nil, por ningún sitio.
func (t *taller) senyalarEnLasReglas(p *punto) {
	if t.reglas == nil {
		return
	}
	for eje, x := range t.reglas[:laEsquina] {
		x.puntero = -1
		if p != nil {
			en := t.a.ed.lienzo.desdeMarco(*p).Add(x.desde())
			x.puntero = [2]float32{en.X, en.Y}[eje]
		}
		if x.r != nil {
			x.r.senyalar()
		}
	}
}

// desde es dónde empieza el lienzo, contando desde ella.
func (x *reglaDelLienzo) desde() fyne.Position {
	return x.t.a.ed.lienzo.Position().Subtract(x.Position())
}

// medir hace sus marcas, y la repinta si han cambiado.
func (x *reglaDelLienzo) medir() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	nueva := reglaPuesta{tinta: tema.Color("text-muted", v), primar: tema.Color("primary", v)}
	l := x.t.a.ed.lienzo
	if x.eje != laEsquina && l.tamPx.Width > 0 && x.t.a.ed.original != nil {
		m, escala, cero := x.t.enQue(), x.t.escala(), x.t.elCeroDe()
		lado := [2]float64{float64(m.hoja.X), float64(m.hoja.Y)}[x.eje]
		en, tam := l.caja.Add(x.desde()), x.Size()
		desde, largo := float64([2]float32{en.X, en.Y}[x.eje]), float64([2]float32{tam.Width, tam.Height}[x.eje])
		compas := m.compas(x.eje, escala)
		for _, k := range ayudas.Marcas(-desde/escala, (largo-desde)/escala, cero[x.eje]*lado, m.unidadEn(x.eje), compas) {
			p := marcaPuesta{en: float32(desde + k.En*escala), raya: rayaMenor}
			switch {
			case k.Conta:
				p.raya, p.numero = anchoDeRegla, enLaRegla(x.t.a.v.T.Locale(), k.Valor)
			case compas.Partes%2 == 0 && esMedio(k.Valor, compas.Cada):
				p.raya = rayaDelMedio
			}
			nueva.marcas = append(nueva.marcas, p)
		}
		if capa := x.t.a.ed.elegida(); capa != nil {
			if o, hay := x.t.objeto(*capa); hay {
				nueva.hay = true
				nueva.suya = [2]float32{float32(desde + o.Caja[x.eje]*escala), float32(desde + o.Caja[x.eje+2]*escala)}
			}
		}
	}
	x.mu.Lock()
	otra := !reflect.DeepEqual(nueva, x.esta)
	x.esta = nueva
	x.mu.Unlock()
	if otra && x.r != nil {
		x.r.pinta.Refresh()
	}
}

// esMedio dice si cae justo a mitad de camino entre dos con número.
func esMedio(valor, cada float64) bool {
	return math.Abs(math.Mod(math.Abs(valor/cada), 1)-0.5) < 1e-6
}

// enLaRegla es un número con cuatro decimales como mucho, y sin separar los miles.
func enLaRegla(l i18n.Locale, v float64) string {
	s := strconv.FormatFloat(math.Abs(math.Round(v*1e4)/1e4), 'f', -1, 64)
	s = strings.Replace(s, ".", strings.Trim(i18n.FormatFixed(l, 1.5, 1), "15"), 1)
	if v < 0 {
		s = strings.TrimRight(i18n.FormatFixed(l, -1, 0), "1") + s
	}
	return s
}

// ---- Dibujarla ----

func (x *reglaDelLienzo) MinSize() fyne.Size { return fyne.NewSquareSize(anchoDeRegla) }

// AccessibilityRole y AccessibilityLabel: la esquina es un botón. Lo que se saca de las reglas se escribe
// en el panel.
func (x *reglaDelLienzo) AccessibilityRole() fyne.AccessibleRole {
	if x.eje == laEsquina {
		return fyne.AccessibleRoleButton
	}
	return fyne.AccessibleRoleContainer
}

func (x *reglaDelLienzo) AccessibilityLabel() string {
	if x.t.a == nil {
		return ""
	}
	if x.eje == laEsquina {
		return x.t.a.v.Traduce("editor.rulerOrigin")
	}
	return x.t.a.v.Traduce("editor.rulers")
}

type reglaRenderer struct {
	x             *reglaDelLienzo
	fondo, filete *canvas.Rectangle
	otroFilete    *canvas.Rectangle
	pinta         *canvas.Raster
	marca         *canvas.Rectangle
}

// CreateRenderer es el fondo, sus filetes, las marcas y por dónde va el puntero.
func (x *reglaDelLienzo) CreateRenderer() fyne.WidgetRenderer {
	liso := func() *canvas.Rectangle { return canvas.NewRectangle(color.Transparent) }
	r := &reglaRenderer{x: x, fondo: liso(), filete: liso(), otroFilete: liso(), marca: liso()}
	r.pinta = canvas.NewRaster(func(w, h int) image.Image {
		x.mu.Lock()
		defer x.mu.Unlock()
		return x.esta.dibujar(w, h, x.eje, float32(min(w, h))/anchoDeRegla)
	})
	x.r = r
	r.colores()
	r.senyalar()
	return r
}

func (r *reglaRenderer) colores() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.FillColor, r.marca.FillColor = tema.Color("surface", v), tema.Color("primary", v)
	r.filete.FillColor, r.otroFilete.FillColor = tema.Color("border", v), tema.Color("border", v)
}

func (r *reglaRenderer) Layout(t fyne.Size) {
	r.fondo.Resize(t)
	r.pinta.Resize(t)
	r.filete.Hidden, r.otroFilete.Hidden = r.x.eje == laDelLado, r.x.eje == laDeArriba
	r.filete.Move(fyne.NewPos(0, t.Height-tema.Borde))
	r.filete.Resize(fyne.NewSize(t.Width, tema.Borde))
	r.otroFilete.Move(fyne.NewPos(t.Width-tema.Borde, 0))
	r.otroFilete.Resize(fyne.NewSize(tema.Borde, t.Height))
	r.x.t.medirReglas()
}

func (*reglaRenderer) MinSize() fyne.Size { return fyne.NewSquareSize(anchoDeRegla) }

func (r *reglaRenderer) Refresh() {
	r.colores()
	r.x.medir()
	for _, o := range r.Objects() {
		o.Refresh()
	}
}

func (*reglaRenderer) Destroy() {}

func (r *reglaRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.fondo, r.pinta, r.filete, r.otroFilete, r.marca}
}

func (r *reglaRenderer) senyalar() {
	p, t := r.x.puntero, r.x.Size()
	largo := [2]float32{t.Width, t.Height}[r.x.eje%laEsquina]
	r.marca.Hidden = p < 0 || p > largo || ui.EsTactil()
	if r.x.eje == laDeArriba {
		r.marca.Move(fyne.NewPos(redondo(p-0.5), 0))
		r.marca.Resize(fyne.NewSize(1, anchoDeRegla))
	} else {
		r.marca.Move(fyne.NewPos(0, redondo(p-0.5)))
		r.marca.Resize(fyne.NewSize(anchoDeRegla, 1))
	}
	r.marca.Refresh()
}

// dibujar hace la de arriba; la del lado es la misma, girada un cuarto de vuelta hacia atrás.
func (s reglaPuesta) dibujar(w, h, eje int, escala float32) *image.RGBA {
	p := &pluma{Pluma: trazo.Nueva(w, h), escala: escala}
	en := func(largo, ancho float32) trazo.Punto {
		if eje == laDeArriba {
			return trazo.Punto{largo * escala, ancho * escala}
		}
		return trazo.Punto{ancho * escala, largo * escala}
	}
	if eje == laEsquina { // una cruz a trazos: de ahí se saca el cero
		p.Empezar()
		for _, k := range [...]float32{4, 7.5, 11, 14.5} {
			hasta := min(k+2, 16)
			p.fina(trazo.Punto{k * escala, 13 * escala}, trazo.Punto{hasta * escala, 13 * escala}, 1)
			p.fina(trazo.Punto{13 * escala, k * escala}, trazo.Punto{13 * escala, hasta * escala}, 1)
		}
		p.Rellenar(s.tinta)
		return p.Img
	}
	if s.hay {
		p.Empezar()
		for i, q := range [...]trazo.Punto{en(s.suya[0], 0), en(s.suya[1], 0), en(s.suya[1], anchoDeRegla), en(s.suya[0], anchoDeRegla)} {
			if i == 0 {
				p.Ras.MoveTo(q[0], q[1])
			} else {
				p.Ras.LineTo(q[0], q[1])
			}
		}
		p.Ras.ClosePath()
		p.Rellenar(conVelo(s.primar, 0.2))
	}
	p.Empezar()
	for _, m := range s.marcas {
		p.fina(en(m.en, anchoDeRegla), en(m.en, anchoDeRegla-m.raya), 1)
	}
	p.Rellenar(conVelo(s.tinta, 0.6))
	s.numeros(p.Img, eje, escala)
	return p.Img
}

var letraDeReglas = sync.OnceValue(func() *opentype.Font {
	f, _ := opentype.Parse(tema.Regular.Content()) // va dentro del programa: si no se lee, van sin números
	return f
})

func (s reglaPuesta) numeros(img *image.RGBA, eje int, escala float32) {
	fuente := letraDeReglas()
	if fuente == nil {
		return
	}
	cara, err := opentype.NewFace(fuente, &opentype.FaceOptions{Size: letraDeRegla * float64(escala), DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		return
	}
	defer func() { _ = cara.Close() }()
	base, alto := int(redondo(baseDelNumero*escala)), int(math.Ceil(anchoDeRegla*float64(escala)))
	for _, m := range s.marcas {
		if m.numero == "" {
			continue
		}
		d := font.Drawer{Src: image.NewUniform(s.tinta), Face: cara}
		ancho := d.MeasureString(m.numero).Ceil()
		letrero := image.NewRGBA(image.Rect(0, 0, ancho, alto))
		d.Dst, d.Dot = letrero, fixed.P(0, base)
		d.DrawString(m.numero)
		if eje == laDeArriba {
			calcar(img, letrero, int(redondo((m.en+trasLaRaya)*escala)), 0)
			continue
		}
		// Se lee de abajo arriba, y acaba donde empieza la raya.
		tumbado := image.NewRGBA(image.Rect(0, 0, alto, ancho))
		for y := range alto {
			for x := range ancho {
				tumbado.SetRGBA(y, ancho-1-x, letrero.RGBAAt(x, y))
			}
		}
		calcar(img, tumbado, 0, int(redondo((m.en-trasLaRaya)*escala))-ancho)
	}
}

func calcar(en, que *image.RGBA, x, y int) {
	draw.Draw(en, que.Rect.Add(image.Pt(x, y)), que, image.Point{}, draw.Over)
}

// ---- Sacar de ella una guía ----

func (x *reglaDelLienzo) Cursor() desktop.Cursor {
	return [...]desktop.Cursor{desktop.VResizeCursor, desktop.HResizeCursor, desktop.CrosshairCursor}[x.eje]
}

// Dragged saca de la de arriba una horizontal; de la del lado, una vertical, y de la esquina, el cero.
func (x *reglaDelLienzo) Dragged(e *fyne.DragEvent) {
	if !x.llevando {
		que := [...]int{guiaHorizontal, guiaVertical, elCero}[x.eje]
		x.cancelada = !x.t.empezarEnLaRegla(que)
		x.llevando = true
	}
	if !x.cancelada {
		p := x.t.a.ed.lienzo.enMarco(e.Position.Subtract(x.desde()))
		x.t.seguir(p)
		x.t.senyalarEnLasReglas(&p)
	}
}

// DragEnd la deja donde esté.
func (x *reglaDelLienzo) DragEnd() {
	if x.llevando && !x.cancelada {
		x.t.soltar()
	}
	x.llevando, x.cancelada = false, false
}

// CancelarArrastre deja las guías como estaban.
func (x *reglaDelLienzo) CancelarArrastre() {
	if x.llevando && !x.cancelada {
		x.cancelada = true
		x.t.anular()
	}
}

// SinAtras: arrastrar desde el borde es sacar una guía.
func (*reglaDelLienzo) SinAtras() bool { return true }

// DoubleTapped en la esquina devuelve el cero a la de la foto.
func (x *reglaDelLienzo) DoubleTapped(*fyne.PointEvent) {
	if x.eje == laEsquina && x.t.editor() != nil {
		x.t.ponerElCero(punto{})
	}
}
