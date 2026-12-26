// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"sync"
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

// LienzoEditor es el `<canvas>` del editor con la capa de recorte encima: enseña la
// fuente (la previa del ORIGINAL con la geometría de la receta ya aplicada) con el color
// de la receta, encajada sin deformarse y sin crecer más que su tamaño natural
// (`max-h-full max-w-full object-contain`), y recibe el arrastre del recorte y el de la
// cortina (lienzo_gestos.go).
//
// El color se calcula EN CADA PINTADO sobre la fuente ya reducida a los píxeles de
// pantalla del hueco: en la web lo hace WebGL sobre la previa entera; aquí la CPU, pero
// sobre los píxeles que se ven, que es lo que deja arrastrar un deslizador sin tirones.
// La reducción se guarda por tamaño y solo se rehace al cambiar la geometría o el hueco.
type LienzoEditor struct {
	widget.BaseWidget

	mu      sync.Mutex
	fuente  *image.NRGBA
	receta  api.Receta
	fondo   FondoLienzo
	cacheW  int
	cacheH  int
	cacheDe *image.NRGBA
	cache   *image.NRGBA
	// pintada es la última foto que salió coloreada, de qué reducción y con qué receta: mover
	// el marco o la cortina repinta sin volver a calcular el color.
	pintada    *image.NRGBA
	pintadaDe  *image.NRGBA
	pintadaCon api.Receta
	cortina    bool
	division   float64

	// Recortando enciende la capa de recorte: el cursor en cruz y el arrastre.
	Recortando bool
	// Marco es el recorte en curso, en fracciones de la foto; nil, ninguno.
	Marco *Marco
	// Proporcion fija la del marco (0, libre).
	Proporcion float64
	// Cuadricula pone encima la de enderezar, mientras se mueve su deslizador.
	Cuadricula bool
	// AlMarco avisa de que el marco ha cambiado, para encender «Aplicar»; AlAplicar es
	// Intro con el foco en él.
	AlMarco, AlAplicar func()
	// Rotulo es el nombre accesible de lo que recibe el foco: el marco o la cortina.
	Rotulo func(cortina bool, division float64) string

	caja  fyne.Position
	tamPx fyne.Size
	mando *mandoLienzo
	raton fyne.Position
	// base es el marco que dejó la persona (AjustarProporcion).
	base Marco
	// El arrastre: qué se ha cogido, dónde se empezó y cómo estaba.
	gesto             string
	desde             fyne.Position
	activo, cancelado bool
	marcoAnterior     *Marco
	divisionAnterior  float64
}

var (
	_ fyne.Widget        = (*LienzoEditor)(nil)
	_ fyne.Draggable     = (*LienzoEditor)(nil)
	_ desktop.Cursorable = (*LienzoEditor)(nil)
	_ desktop.Hoverable  = (*LienzoEditor)(nil)
)

// NuevoLienzoEditor crea el lienzo vacío: la fuente llega con Poner.
func NuevoLienzoEditor() *LienzoEditor {
	l := &LienzoEditor{fondo: FondoCrema, base: marcoEntero}
	l.mando = nuevoMandoLienzo(l)
	l.ExtendBaseWidget(l)
	return l
}

// Poner cambia la fuente, la receta de color y el fondo, y repinta.
func (l *LienzoEditor) Poner(fuente *image.NRGBA, r api.Receta, fondo FondoLienzo) {
	l.mu.Lock()
	l.fuente, l.receta, l.fondo = fuente, r, fondo
	l.mu.Unlock()
	l.Refresh()
}

// Proporcionada es la proporción de la fuente (ancho, alto), o ceros sin fuente.
func (l *LienzoEditor) Proporcionada() (int, int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.fuente == nil {
		return 0, 0
	}
	return l.fuente.Rect.Dx(), l.fuente.Rect.Dy()
}

// fraccion es el punto del puntero en fracciones de la FOTO, acotado a 0..1: es el
// `fraccion(e)` de la web, que mide contra el rectángulo del `<canvas>`.
func (l *LienzoEditor) fraccion(p fyne.Position) (float64, float64) {
	if l.tamPx.Width <= 0 || l.tamPx.Height <= 0 {
		return 0, 0
	}
	x := float64((p.X - l.caja.X) / l.tamPx.Width)
	y := float64((p.Y - l.caja.Y) / l.tamPx.Height)
	return min(1, max(0, x)), min(1, max(0, y))
}

// CreateRenderer arma el fondo del lienzo, la foto, la sombra y la capa de recorte.
func (l *LienzoEditor) CreateRenderer() fyne.WidgetRenderer {
	// La foto lleva `shadow-sm`, la UTILIDAD: en oscuro, la tinta del claro.
	r := &lienzoEditorRenderer{l: l, sombra: ui.NuevaSombraUtilidad(tema.SombraSM, 0)}
	r.fondo = canvas.NewRectangle(color.NRGBA{})
	r.damero = canvas.NewRaster(func(w, h int) image.Image {
		css := math.Float32frombits(r.anchoCSS.Load())
		if css <= 0 {
			return image.NewNRGBA(image.Rect(0, 0, w, h))
		}
		return pintarDameroCon(w, h, 8*float32(w)/css)
	})
	r.foto = canvas.NewRaster(r.generar)
	negro := color.NRGBA{A: 140} // el negro al 55 % de la web
	for i := range r.velo {
		r.velo[i] = canvas.NewRectangle(negro)
	}
	r.borde = canvas.NewRectangle(color.NRGBA{})
	r.borde.StrokeColor, r.borde.StrokeWidth = color.NRGBA{R: 255, G: 255, B: 255, A: 255}, 2
	// Blanca con sombra negra: se ve sobre una foto clara y sobre una oscura.
	for i := range r.lineas {
		tinta := color.NRGBA{A: 89}
		if i%2 == 1 {
			tinta = color.NRGBA{R: 255, G: 255, B: 255, A: 153}
		}
		r.lineas[i] = canvas.NewRectangle(tinta)
	}
	for i := range r.asas {
		r.asas[i] = nuevaAsaPintada()
	}
	r.sombraLinea = canvas.NewRectangle(color.NRGBA{A: 102})
	r.linea = canvas.NewRectangle(color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	r.disco = nuevaAsaPintada()
	r.iconoCortina = iconos.DeSVG([]byte(svgCortina), fyne.NewSize(ladoIconoCortina, ladoIconoCortina))
	r.Refresh()
	return r
}

// divisiones es el `grid-cols-6 grid-rows-6` de la cuadrícula de enderezar, y tercios, las
// del marco del recorte.
const (
	divisiones = 6
	tercios    = 3
)

type lienzoEditorRenderer struct {
	l      *LienzoEditor
	sombra *ui.Sombra
	fondo  *canvas.Rectangle
	damero *canvas.Raster
	foto   *canvas.Raster
	velo   [4]*canvas.Rectangle
	borde  *canvas.Rectangle
	// lineas son las cinco verticales y las cinco horizontales de la cuadrícula, cada una
	// detrás de su sombra.
	lineas [4 * (divisiones - 1)]*canvas.Rectangle
	asas   [len(asasMarco)]*canvas.Circle
	// La cortina: su línea con sombra y el disco con las dos flechas.
	sombraLinea, linea *canvas.Rectangle
	disco              *canvas.Circle
	iconoCortina       *iconos.Dibujo
	anchoCSS           atomic.Uint32 // lo escribe quien coloca y lo lee quien pinta
}

func (r *lienzoEditorRenderer) MinSize() fyne.Size { return fyne.NewSize(0, 0) }
func (r *lienzoEditorRenderer) Destroy()           {}

func (r *lienzoEditorRenderer) Objects() []fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, 0, 14+len(r.lineas)+len(r.asas))
	objs = append(objs, r.sombra.Objeto(), r.fondo, r.damero, r.foto, r.velo[0], r.velo[1], r.velo[2], r.velo[3], r.borde)
	for _, l := range r.lineas {
		objs = append(objs, l)
	}
	for _, a := range r.asas {
		objs = append(objs, a)
	}
	return append(objs, r.sombraLinea, r.linea, r.disco, r.iconoCortina.Objeto(), r.l.mando)
}

// generar es la foto a los píxeles de pantalla que se le piden, con su color.
func (r *lienzoEditorRenderer) generar(w, h int) image.Image {
	l := r.l
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.fuente == nil || w <= 0 || h <= 0 {
		return image.NewNRGBA(image.Rect(0, 0, max(w, 1), max(h, 1)))
	}
	if l.cache == nil || l.cacheW != w || l.cacheH != h || l.cacheDe != l.fuente {
		red := image.NewNRGBA(image.Rect(0, 0, w, h))
		if l.fuente.Rect.Dx() == w && l.fuente.Rect.Dy() == h {
			draw.Draw(red, red.Rect, l.fuente, image.Point{}, draw.Src)
		} else {
			escalador(l.fuente.Rect, w, h).Scale(red, red.Rect, l.fuente, l.fuente.Rect, draw.Src, nil)
		}
		l.cache, l.cacheW, l.cacheH, l.cacheDe = red, w, h, l.fuente
	}
	if l.pintadaDe != l.cache || !l.pintadaCon.Igual(l.receta) {
		l.pintada, l.pintadaDe, l.pintadaCon = colorear(l.cache, l.receta), l.cache, l.receta
	}
	if !l.cortina || l.Recortando {
		return l.pintada
	}
	// A la izquierda de la cortina, la misma foto sin el color.
	junta := image.NewNRGBA(l.pintada.Rect)
	corte := 4 * int(math.Round(l.division*float64(w)))
	for y := range h {
		i := y * junta.Stride
		copy(junta.Pix[i:i+corte], l.cache.Pix[y*l.cache.Stride:])
		copy(junta.Pix[i+corte:i+4*w], l.pintada.Pix[y*l.pintada.Stride+corte:])
	}
	return junta
}

// Layout encaja la foto: `object-contain` y nunca más grande que su tamaño natural, en
// píxeles de CSS, que es lo que mide un `<canvas>` de N píxeles sin estilo de tamaño.
func (r *lienzoEditorRenderer) Layout(t fyne.Size) {
	l := r.l
	fw, fh := l.Proporcionada()
	var pos fyne.Position
	var tam fyne.Size
	if fw > 0 && fh > 0 {
		k := min(1, t.Width/float32(fw), t.Height/float32(fh))
		tam = fyne.NewSize(float32(fw)*k, float32(fh)*k)
		pos = fyne.NewPos((t.Width-tam.Width)/2, (t.Height-tam.Height)/2)
	}
	l.mu.Lock()
	l.caja, l.tamPx = pos, tam
	l.mu.Unlock()
	r.anchoCSS.Store(math.Float32bits(tam.Width))
	for _, o := range []fyne.CanvasObject{r.fondo, r.damero, r.foto} {
		o.Move(pos)
		o.Resize(tam)
	}
	r.sombra.Ajustar(pos, tam, tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	r.colocarCortina(pos, tam)

	// La capa de recorte: el `shadow-[0_0_0_9999px_rgba(0,0,0,0.55)]` es un velo sobre lo
	// que NO es el marco, y el marco lleva `border-2 border-white`. Como en la web, no pasa
	// de la foto: el panel lleva «Aplicar el recorte» y tiene que verse encendido.
	ver := l.Recortando && l.Marco != nil
	for _, v := range r.velo {
		v.Hidden = !ver
	}
	r.borde.Hidden = !ver
	if _, cortina := l.Cortina(); l.mando.Hidden != (!ver && !cortina) {
		l.mando.Hidden = !ver && !cortina
		l.mando.Refresh()
	}
	if !ver {
		r.colocarAsas(pos, tam, false)
		n := 0
		if l.Cuadricula && !l.Recortando {
			n = divisiones
		}
		r.colocarCuadricula(pos, tam, n)
		return
	}
	pMarco, tMarco := l.rectMarco()
	// En puntos enteros: con fracciones, entre un velo y el siguiente quedaba una raya de
	// lado a lado de la ventana.
	x0, y0 := redondo(pMarco.X), redondo(pMarco.Y)
	x1, y1 := redondo(pMarco.X+tMarco.Width), redondo(pMarco.Y+tMarco.Height)
	pMarco, tMarco = fyne.NewPos(x0, y0), fyne.NewSize(x1-x0, y1-y0)
	r.colocarCuadricula(pMarco, tMarco, tercios)
	r.colocarAsas(pMarco, tMarco, true)
	colocar := func(o fyne.CanvasObject, x, y, w, h float32) {
		o.Move(fyne.NewPos(x, y))
		o.Resize(fyne.NewSize(max(w, 0), max(h, 0)))
	}
	fx0, fy0 := redondo(pos.X), redondo(pos.Y)
	fx1, fy1 := redondo(pos.X+tam.Width), redondo(pos.Y+tam.Height)
	colocar(r.velo[0], fx0, fy0, fx1-fx0, y0-fy0)
	colocar(r.velo[1], fx0, y1, fx1-fx0, fy1-y1)
	colocar(r.velo[2], fx0, y0, x0-fx0, y1-y0)
	colocar(r.velo[3], x1, y0, fx1-x1, y1-y0)
	// El trazo de Fyne va CENTRADO en el borde (regla 4 de ui.go); el `border-2` de CSS,
	// por dentro: se mete un píxel para que los dos caigan en la caja.
	colocar(r.borde, x0+1, y0+1, x1-x0-2, y1-y0-2)
}

func redondo(v float32) float32 { return float32(math.Round(float64(v))) }

// colocarCuadricula parte esa caja en n×n con sus líneas; 0, ninguna.
func (r *lienzoEditorRenderer) colocarCuadricula(pos fyne.Position, tam fyne.Size, n int) {
	for i, l := range r.lineas {
		l.Hidden = i/4+1 >= n || tam.Width <= 0
		if l.Hidden {
			continue
		}
		sombra := float32(1 - i%2) // un píxel a la derecha y abajo de su línea
		k := float32(i/4+1) / float32(n)
		if i/2%2 == 0 {
			l.Move(pos.AddXY(tam.Width*k-tema.Borde+sombra, 0))
			l.Resize(fyne.NewSize(tema.Borde, tam.Height))
		} else {
			l.Move(pos.AddXY(0, tam.Height*k-tema.Borde+sombra))
			l.Resize(fyne.NewSize(tam.Width, tema.Borde))
		}
	}
}

// Refresh repinta con el fondo elegido y el color de la receta.
func (r *lienzoEditorRenderer) Refresh() {
	l := r.l
	l.mu.Lock()
	fondo := l.fondo
	l.mu.Unlock()
	r.fondo.FillColor = fondo.colorFondo()
	r.damero.Hidden = fondo != FondoDamero
	r.Layout(l.Size())
	for _, o := range r.Objects() {
		o.Refresh()
	}
}
