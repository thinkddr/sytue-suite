// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	ventanas "git.sytue.eu/sytue/one/apps/fyne/ventana"
	motor "git.sytue.eu/sytue/one/apps/nucleo/pdf"
)

// El PDF, página a página y a toda la pantalla, para enseñarlo: `Presentacion.tsx`. Va en su
// propia ventana, como la de Diapos, y con sus mismas teclas; al salir se vuelve a la
// página en que se quedó. Cada página entra con el efecto que diga el documento
// (transiciones.go) y, si dice cuánto se queda, pasa sola.

// calmaDeRueda es lo que se espera tras pasar con la rueda: el panel táctil manda decenas
// de giros por gesto.
const calmaDeRueda = 350 * time.Millisecond

type presentacion struct {
	widget.BaseWidget
	p       *Pantalla
	doc     *Documento
	w       fyne.Window
	paginas []Pagina
	n       int

	// dibujos son la que se ve y sus vecinas, a la escala de la ventana; nil es que se ha
	// pedido y no ha llegado, y rotas, las que no se han podido dibujar.
	dibujos map[int]image.Image
	rotas   map[int]bool
	escala  float64
	girada  time.Time

	va     *paso       // el efecto en marcha
	reloj  *time.Timer // el de la que pasa sola
	parada bool        // que no pasen solas

	ctx   context.Context
	parar context.CancelFunc

	foto   *canvas.Image
	efecto *canvas.Raster
	hueco  *canvas.Text
	cuenta *canvas.Text
	mandos [3]*mandoDePase
	pausa  *mandoDePase // nil si ninguna pasa sola
	pie    *fyne.Container
}

// paso es una página entrando con su efecto.
type paso struct {
	de      motor.Transicion
	sale    int
	antes   image.Image // la que se va
	anim    *fyne.Animation
	hecho   float64
	lienzo  *image.RGBA
	laminas [2]*image.RGBA // la que entra y la que se va
}

// presentar abre la presentación por la página que se mira.
func (p *Pantalla) presentar() {
	if p.presenta != nil || p.Contenido == nil || p.doc == nil || len(p.Contenido.Paginas) == 0 {
		return
	}
	p.pararBajada()
	x := nuevaPresentacion(p)
	p.presenta = x
	x.w = fyne.CurrentApp().NewWindow(p.t("slides.present"))
	x.w.SetPadded(false)
	x.w.SetContent(x)
	x.w.Canvas().SetOnTypedKey(func(e *fyne.KeyEvent) { x.tecla(e.Name) })
	ui.AlAtras(x.w.Canvas(), func() bool { x.salir(); return true })
	ventanas.PantallaEncendida(fyne.CurrentApp(), "presentar-certipdf", true)
	x.w.SetOnClosed(x.alCerrarse)
	x.w.SetFullScreen(true)
	x.w.Show()
}

func nuevaPresentacion(p *Pantalla) *presentacion {
	x := &presentacion{
		p: p, doc: p.doc, paginas: p.Contenido.Paginas,
		n:       min(max(p.PaginaActual, 1), len(p.Contenido.Paginas)),
		dibujos: map[int]image.Image{}, rotas: map[int]bool{},
	}
	x.ctx, x.parar = context.WithCancel(p.ctx)
	mando := func(i iconos.Icono, clave string, f func()) *mandoDePase {
		return nuevoMandoDePase(func(e *fyne.KeyEvent) { x.tecla(e.Name) }, i, p.t(clave), f)
	}
	x.mandos = [3]*mandoDePase{
		mando(iconos.ChevronIzquierda, "pdf.page.prev", func() { x.ir(x.n - 1) }),
		mando(iconos.ChevronDerecha, "pdf.page.next", func() { x.ir(x.n + 1) }),
		mando(iconos.Cerrar, "slides.present.exit", x.salir),
	}
	if !ui.MenosMovimiento() && slices.ContainsFunc(x.paginas, func(p Pagina) bool { return p.Transicion != nil && p.Transicion.Espera > 0 }) {
		x.pausa = mando(iconos.Pausa, "slides.presenter.pause", x.alternarPausa)
	}
	x.ExtendBaseWidget(x)
	return x
}

// salir cierra la ventana; lo demás lo hace alCerrarse, se cierre como se cierre.
func (x *presentacion) salir() { x.w.Close() }

func (x *presentacion) alCerrarse() {
	ventanas.PantallaEncendida(fyne.CurrentApp(), "presentar-certipdf", false)
	x.parar()
	x.dejarPaso()
	x.contarEspera()
	p := x.p
	if p.presenta == x {
		p.presenta = nil
	}
	if p.doc == x.doc {
		p.irSinApuntar(x.n)
		p.Recomponer()
	}
}

func (x *presentacion) ir(n int) {
	if n = min(max(n, 1), len(x.paginas)); n == x.n {
		return
	}
	x.dejarPaso() // pasar a mitad de un efecto no espera a que acabe
	sale, antes := x.n, x.dibujos[x.n]
	x.n = n
	if x.conEfecto() {
		x.pasarDe(sale, antes, *x.paginas[n-1].Transicion)
	}
	x.pedir()
	x.Refresh()
	x.contarEspera()
}

// conEfecto dice si la de ahora entra con el suyo: sin dibujar aún, no habría qué enseñar.
func (x *presentacion) conEfecto() bool {
	t := x.paginas[x.n-1].Transicion
	return t != nil && t.Estilo != "" && t.Segundos > 0 && x.dibujos[x.n] != nil && !ui.MenosMovimiento()
}

// pasarDe arranca el efecto con que entra la de ahora.
func (x *presentacion) pasarDe(sale int, antes image.Image, t motor.Transicion) {
	va := &paso{de: t, sale: sale, antes: antes}
	va.anim = fyne.NewAnimation(time.Duration(t.Segundos*float64(time.Second)), func(a float32) {
		if x.va != va {
			return
		}
		if va.hecho = float64(a); a >= 1 {
			x.dejarPaso()
			x.Refresh()
			x.contarEspera()
			return
		}
		x.efecto.Refresh()
	})
	va.anim.Curve = fyne.AnimationLinear
	x.va = va
	va.anim.Start()
}

func (x *presentacion) dejarPaso() {
	if x.va != nil {
		x.va.anim.Stop()
		x.va = nil
	}
}

// generarPaso es el fotograma de ahora, a píxel de dispositivo.
func (x *presentacion) generarPaso(w, h int) image.Image {
	va := x.va
	if va == nil || w < 1 || h < 1 {
		return image.NewRGBA(image.Rect(0, 0, 1, 1))
	}
	if va.lienzo == nil || va.lienzo.Rect.Dx() != w || va.lienzo.Rect.Dy() != h {
		va.lienzo = image.NewRGBA(image.Rect(0, 0, w, h))
		de := func(n int, dibujo image.Image) *image.RGBA {
			pos, m := x.cajaDe(n, fyne.NewSize(float32(w), float32(h)))
			return lamina(dibujo, w, h, image.Rect(int(pos.X+0.5), int(pos.Y+0.5), int(pos.X+m.Width+0.5), int(pos.Y+m.Height+0.5)))
		}
		va.laminas = [2]*image.RGBA{de(x.n, x.dibujos[x.n]), de(va.sale, va.antes)}
	}
	pintarFotograma(va.lienzo, va.laminas[0], va.laminas[1], fotogramaDe(va.de, va.hecho))
	return va.lienzo
}

// contarEspera pone a contar lo que se queda la página, desde que se ve entera.
func (x *presentacion) contarEspera() {
	if x.reloj != nil {
		x.reloj.Stop()
		x.reloj = nil
	}
	t := x.paginas[x.n-1].Transicion
	if x.ctx.Err() != nil || t == nil || t.Espera <= 0 || x.pausa == nil || x.parada || x.va != nil || x.dibujos[x.n] == nil {
		return
	}
	var suyo *time.Timer
	suyo = time.AfterFunc(time.Duration(t.Espera*float64(time.Second)), func() {
		fyne.Do(func() {
			if x.reloj == suyo {
				x.ir(x.n + 1)
			}
		})
	})
	x.reloj = suyo
}

func (x *presentacion) alternarPausa() {
	x.parada = !x.parada
	x.pausa.icono, x.pausa.Nombre = iconos.Pausa, x.p.t("slides.presenter.pause")
	if x.parada {
		x.pausa.icono, x.pausa.Nombre = iconos.Reproducir, x.p.t("slides.presenter.resume")
	}
	x.pausa.Refresh()
	x.contarEspera()
}

// tecla son las de la presentación de Diapos.
func (x *presentacion) tecla(k fyne.KeyName) {
	switch k { //nolint:exhaustive // las demás teclas no pasan página
	case fyne.KeyRight, fyne.KeyDown, fyne.KeyPageDown, fyne.KeySpace, fyne.KeyReturn, fyne.KeyEnter:
		x.ir(x.n + 1)
	case fyne.KeyLeft, fyne.KeyUp, fyne.KeyPageUp, fyne.KeyBackspace:
		x.ir(x.n - 1)
	case fyne.KeyHome:
		x.ir(1)
	case fyne.KeyEnd:
		x.ir(len(x.paginas))
	case fyne.KeyEscape:
		x.salir()
	}
}

// Tapped pasa de página: los botones frenan el suyo.
func (x *presentacion) Tapped(*fyne.PointEvent) { x.ir(x.n + 1) }

// Scrolled pasa con la rueda, de una en una.
func (x *presentacion) Scrolled(e *fyne.ScrollEvent) {
	if e.Scrolled.DY == 0 || time.Since(x.girada) < calmaDeRueda {
		return
	}
	x.girada = time.Now()
	if e.Scrolled.DY < 0 {
		x.ir(x.n + 1)
	} else {
		x.ir(x.n - 1)
	}
}

// cajaDe es la página, entera y centrada.
func (x *presentacion) cajaDe(n int, t fyne.Size) (fyne.Position, fyne.Size) {
	pag := x.paginas[n-1]
	k := min(float64(t.Width)/pag.Ancho, float64(t.Height)/pag.Alto)
	m := fyne.NewSize(float32(pag.Ancho*k), float32(pag.Alto*k))
	return fyne.NewPos((t.Width-m.Width)/2, (t.Height-m.Height)/2), m
}

// escalaDe es a cuántos píxeles por punto se pide esa página para que llegue a píxel de
// dispositivo, sin pasar del tope del motor.
func (x *presentacion) escalaDe(pag Pagina) float64 {
	t, lienzo := x.Size(), float64(1)
	if x.w != nil {
		lienzo = float64(x.w.Canvas().Scale())
	}
	e := min(float64(t.Width)/pag.Ancho, float64(t.Height)/pag.Alto) * lienzo
	return max(min(e, math.Sqrt(pixelesMaximo*0.95/(pag.Ancho*pag.Alto)), 16), 0.1)
}

// pedir pide la que se ve y la siguiente: pasar de página no debe enseñar un hueco.
func (x *presentacion) pedir() {
	if x.Size().Width < 1 || x.Size().Height < 1 {
		return
	}
	// Otra medida de ventana: lo dibujado ya no está a su píxel.
	if e := x.escalaDe(x.paginas[x.n-1]); x.escala == 0 {
		x.escala = e
	}
	for n := range x.dibujos {
		if n < x.n-1 || n > x.n+1 {
			delete(x.dibujos, n) // a toda la pantalla cada una son decenas de megas
		}
	}
	for n := x.n; n <= min(x.n+1, len(x.paginas)); n++ {
		if _, pedida := x.dibujos[n]; !pedida {
			x.dibujos[n] = nil
			x.traer(n)
		}
	}
}

func (x *presentacion) traer(n int) {
	escala, como := x.escalaDe(x.paginas[n-1]), x.p.comoSeVe()
	go func() {
		ctx, parar := context.WithTimeout(x.ctx, plazo)
		defer parar()
		imgs, err := x.doc.Vistas(ctx, n, n, escala, como)
		fyne.Do(func() {
			defer x.p.avisarRed()
			if x.ctx.Err() != nil {
				return
			}
			if _, sigue := x.dibujos[n]; !sigue {
				return // se ha pasado de largo
			}
			x.dibujos[n] = imgs[n]
			x.rotas[n] = err != nil || imgs[n] == nil
			if n == x.n {
				x.Refresh()
				x.contarEspera()
			}
		})
	}()
}

func (x *presentacion) CreateRenderer() fyne.WidgetRenderer {
	negro := canvas.NewRectangle(color.Black)
	x.foto = canvas.NewImageFromImage(nil)
	x.foto.FillMode = canvas.ImageFillStretch
	papel := canvas.NewRectangle(color.White)
	x.efecto = canvas.NewRaster(x.generarPaso)
	x.hueco = ui.Texto("", tema.TextoSM, ui.Normal, color.Black)
	x.cuenta = ui.Texto("", tema.TextoSM, ui.Normal, color.White)
	pastilla := canvas.NewRectangle(color.NRGBA{A: 217}) // `bg-black/85`
	pastilla.CornerRadius = canvas.RadiusMaximum
	mandos := []fyne.CanvasObject{x.mandos[0], container.NewCenter(x.cuenta), x.mandos[1]}
	if x.pausa != nil {
		mandos = append(mandos, x.pausa)
	}
	x.pie = container.NewStack(pastilla, container.New(ui.Margen{Izq: tema.Espacio(2), Der: tema.Espacio(2), Arr: tema.Espacio(1), Abj: tema.Espacio(1)},
		container.New(filaCentrada{hueco: tema.Espacio(1)}, append(mandos, x.mandos[2])...)))
	r := &pintaPresentacion{x: x, papel: papel, objs: []fyne.CanvasObject{negro, papel, x.hueco, x.foto, x.efecto, x.pie}}
	r.Refresh()
	return r
}

type pintaPresentacion struct {
	x      *presentacion
	papel  *canvas.Rectangle
	medida fyne.Size
	objs   []fyne.CanvasObject
}

func (r *pintaPresentacion) MinSize() fyne.Size           { return fyne.NewSize(1, 1) }
func (r *pintaPresentacion) Objects() []fyne.CanvasObject { return r.objs }
func (r *pintaPresentacion) Destroy()                     {}

func (r *pintaPresentacion) Layout(t fyne.Size) {
	x := r.x
	if t != r.medida {
		r.medida = t
		x.dibujos, x.rotas = map[int]image.Image{}, map[int]bool{}
		x.pedir()
	}
	r.objs[0].Resize(t)
	x.efecto.Resize(t)
	pos, m := x.cajaDe(x.n, t)
	for _, o := range []fyne.CanvasObject{r.papel, x.foto} {
		o.Move(pos)
		o.Resize(m)
	}
	h := x.hueco.MinSize()
	x.hueco.Move(fyne.NewPos((t.Width-h.Width)/2, (t.Height-h.Height)/2))
	x.hueco.Resize(h)
	p := x.pie.MinSize()
	x.pie.Move(fyne.NewPos((t.Width-p.Width)/2, t.Height-p.Height-tema.Espacio(3)))
	x.pie.Resize(p)
}

func (r *pintaPresentacion) Refresh() {
	x := r.x
	img := x.dibujos[x.n]
	x.foto.Image, x.foto.Hidden = img, img == nil
	x.efecto.Hidden = x.va == nil
	x.hueco.Hidden = img != nil
	x.hueco.Text = x.p.t("pdf.page.loading")
	if x.rotas[x.n] {
		x.hueco.Text = x.p.t("pdf.page.failed")
	}
	x.cuenta.Text = strconv.Itoa(x.n) + " / " + strconv.Itoa(len(x.paginas))
	x.mandos[0].Inerte, x.mandos[1].Inerte = x.n <= 1, x.n >= len(x.paginas)
	r.Layout(x.Size())
	for _, o := range r.objs {
		o.Refresh()
	}
	for _, m := range x.mandos {
		m.Refresh()
	}
	if x.pausa != nil {
		x.pausa.Refresh()
	}
}

// mandoDePase es un botón de la pastilla: blanco sobre negro en los dos temas, y de 44
// siempre, que se usa de lejos. Las teclas que no son suyas siguen siendo de lo que manda.
type mandoDePase struct {
	ui.Pulsable
	icono  iconos.Icono
	teclas func(*fyne.KeyEvent)
}

func nuevoMandoDePase(teclas func(*fyne.KeyEvent), i iconos.Icono, rotulo string, f func()) *mandoDePase {
	m := &mandoDePase{teclas: teclas, icono: i}
	m.Nombre, m.AlPulsar = rotulo, f
	m.ExtendBaseWidget(m)
	return m
}

func (m *mandoDePase) TypedKey(e *fyne.KeyEvent) {
	if ui.SubirEscape(m, e) {
		return
	}
	if e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter {
		m.Tapped(nil)
		return
	}
	m.teclas(e)
}

func (m *mandoDePase) CreateRenderer() fyne.WidgetRenderer {
	r := &pintaMando{m: m, fondo: canvas.NewCircle(color.Transparent), glifo: iconos.TrazoConTinta(m.icono, glifoDePase, blancoDePase)}
	r.Refresh()
	return r
}

const glifoDePase = 18

var blancoDePase = color.NRGBA{R: 255, G: 255, B: 255, A: 255}

type pintaMando struct {
	m     *mandoDePase
	fondo *canvas.Circle
	glifo *iconos.Dibujo
}

func (r *pintaMando) MinSize() fyne.Size {
	return fyne.NewSize(ui.SueloTactilBarra, ui.SueloTactilBarra)
}

func (r *pintaMando) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.fondo, r.glifo.Objeto()}
}
func (r *pintaMando) Destroy() {}

func (r *pintaMando) Layout(t fyne.Size) {
	r.fondo.Resize(t)
	r.glifo.Colocar((t.Width-glifoDePase)/2, (t.Height-glifoDePase)/2, glifoDePase)
}

func (r *pintaMando) Refresh() {
	tinta, velo, aro := blancoDePase, color.NRGBA{}, float32(0)
	switch {
	case r.m.Inerte:
		tinta.A = 102 // `disabled:opacity-40`
	case r.m.Encima():
		velo = color.NRGBA{R: 255, G: 255, B: 255, A: 38}
	}
	if r.m.Enfocado() && !r.m.Inerte {
		aro = 2
	}
	r.fondo.FillColor, r.fondo.StrokeColor, r.fondo.StrokeWidth = velo, blancoDePase, aro
	r.fondo.Refresh()
	r.glifo.Cambiar(r.m.icono, tinta)
}
