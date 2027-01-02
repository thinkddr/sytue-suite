// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"context"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/math/f64"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/api"
)

/*
La lupa del visor (`Lupa.tsx` de la web): una ventana que amplía lo que tiene debajo. Va con el
ratón, con las flechas o, con el dedo, arrastrándola. Lo que se hace con el ratón le llega al
documento, no a ella.
*/

const claveLupa = "pdfLupa"

// aumentos son los que se ofrecen, sobre el zoom que haya.
var aumentos = []int{2, 3, 4, 6, 8}

// pasoDeLupa es lo que la mueve una flecha; con Mayúsculas, cinco veces más.
const pasoDeLupa float32 = 10

// medidaDeLupa es lo que ocupa la ventana.
func medidaDeLupa() fyne.Size {
	if ui.EsTactil() {
		return fyne.NewSize(240, 160)
	}
	return fyne.NewSize(320, 200)
}

func leerAumento(guardado string) int {
	n, _ := strconv.Atoi(guardado)
	if !slices.Contains(aumentos, n) {
		return aumentos[0]
	}
	return n
}

// lupaDelVisor es la ventana. Con el ratón no ocupa sitio (se pinta fuera de su caja) para no
// quedarse lo que se pulsa debajo; con el dedo, el suyo, para arrastrarla.
type lupaDelVisor struct {
	widget.BaseWidget
	p *Pantalla
	// en es el centro, desde la esquina del desplazador.
	en       fyne.Position
	enfocada bool
	// nitida es la página dibujada a su aumento, ya girada: de cuál es y a qué escala. pidiendo
	// es la que viene de camino.
	nitida   image.Image
	de       dibujoDeLupa
	pidiendo dibujoDeLupa
}

type dibujoDeLupa struct {
	pagina, giro int
	escala       float64
	// version es la del documento: al cambiarlo, el dibujo de antes ya no vale.
	version int
	como    api.PDFComoSeVe
}

var (
	_ fyne.Focusable = (*lupaDelVisor)(nil)
	_ fyne.Draggable = (*lupaDelVisor)(nil)
)

// alternarLupa la pone, en medio de lo que se ve y con el teclado, o la quita.
func (p *Pantalla) alternarLupa() {
	if p.lupa != nil {
		p.lupa = nil
		p.Recomponer()
		return
	}
	t := p.desplazar.Size()
	p.lupa = &lupaDelVisor{p: p, en: fyne.NewPos(t.Width/2, t.Height/2)}
	p.lupa.ExtendBaseWidget(p.lupa)
	p.Recomponer()
	p.lupa.pedirNitida()
	if c := fyne.CurrentApp().Driver().CanvasForObject(p.lupa); c != nil {
		c.Focus(p.lupa)
	}
}

func (p *Pantalla) ponerAumento(n int) {
	p.aumento = n
	p.guardarJSON(claveLupa, n, false)
	p.Recomponer()
}

// refrescarLupa vuelve a mirar lo que tiene debajo: el documento se ha movido o es otro.
func (p *Pantalla) refrescarLupa() {
	if p.lupa != nil && p.enLaActiva() {
		p.lupa.Refresh()
		p.lupa.pedirNitida()
	}
}

// conLupa es el documento con la lupa encima, si se ha puesto.
func (p *Pantalla) conLupa(documento fyne.CanvasObject) fyne.CanvasObject {
	if p.lupa == nil || !p.enLaActiva() {
		return documento
	}
	// Recortada al visor: por arriba taparía la cinta, que es donde se quita.
	sobre := container.NewClip(container.NewWithoutLayout(p.lupa))
	if ui.EsTactil() {
		return container.NewStack(documento, sobre)
	}
	r := &rastroDeLupa{p: p}
	r.ExtendBaseWidget(r)
	return container.NewStack(documento, r, sobre)
}

// botonesDeLupa son los de la cinta: ponerla y, puesta, cuánto amplía.
func (b *Barra) botonesDeLupa() []fyne.CanvasObject {
	p := b.pant
	if p == nil {
		return nil
	}
	x := botonSimple(iconos.Lupa, b.t("pdf.loupe"), p.alternarLupa)
	x.Inerte = b.EnColumna
	x.FondoPulsado, x.Pulsado = "selected", p.lupa != nil
	if p.lupa == nil {
		return []fyne.CanvasObject{b.conPista(x)}
	}
	opciones := make([]string, len(aumentos))
	for i, n := range aumentos {
		opciones[i] = strconv.Itoa(n) + "×"
	}
	elegir := ui.NuevoSelectorDeFranja(b.t("pdf.loupe.zoom"), opciones, slices.Index(aumentos, p.aumento), func(i int) { p.ponerAumento(aumentos[i]) })
	return []fyne.CanvasObject{b.conPista(x), b.pista(elegir, b.t("pdf.loupe.zoom"))}
}

// hojaDebajo es la que tiene debajo o, si está en un hueco, la más cercana.
func (l *lupaDelVisor) hojaDebajo() *Hoja {
	var cual *Hoja
	cerca := float32(math.MaxFloat32)
	for _, h := range l.p.hojas {
		o := l.p.origenDeHoja(h)
		ancho, alto := MedidaPapel(h.vista(), h.zoom)
		dx := max(o.X-l.en.X, l.en.X-o.X-ancho, 0)
		dy := max(o.Y-l.en.Y, l.en.Y-o.Y-alto, 0)
		if d := dx*dx + dy*dy; d < cerca {
			cual, cerca = h, d
		}
	}
	return cual
}

// mover la lleva ahí, sin salirse de lo que se ve.
func (l *lupaDelVisor) mover(en fyne.Position) {
	t := l.p.desplazar.Size()
	l.en = fyne.NewPos(min(max(en.X, 0), t.Width), min(max(en.Y, 0), t.Height))
	l.Refresh()
	l.pedirNitida()
}

// pedirNitida pide la página de debajo dibujada a su aumento; hasta que llega, amplía la que hay.
func (l *lupaDelVisor) pedirNitida() {
	p, doc, h := l.p, l.p.doc, l.hojaDebajo()
	if doc == nil || h == nil {
		return
	}
	quiere := dibujoDeLupa{h.Numero(), p.giro, p.escalaPara(h.pagina, h.zoom*float64(p.aumento)), p.versionTramos, p.comoSeVe()}
	if quiere == l.de || l.pidiendo != (dibujoDeLupa{}) {
		return
	}
	l.pidiendo = quiere
	go func() {
		ctx, parar := context.WithTimeout(p.ctx, plazo)
		defer parar()
		imgs, err := doc.Vistas(ctx, quiere.pagina, quiere.pagina, quiere.escala, quiere.como)
		img := imgs[quiere.pagina]
		if img != nil && quiere.giro != 0 {
			img = girarImagen(img, quiere.giro)
		}
		fyne.Do(func() {
			defer p.avisarRed()
			if p.lupa != l || p.doc != doc {
				return
			}
			// Si no se pudo, se queda con la que hay, sin volver a pedirla.
			l.pidiendo, l.nitida, l.de = dibujoDeLupa{}, img, quiere
			l.Refresh()
			if err == nil {
				l.pedirNitida() // mientras venía ha podido cambiar de página
			}
		})
	}()
}

// generar pinta lo que se ve en ella, a los píxeles que pide el lienzo.
func (l *lupaDelVisor) generar(w, alto int) image.Image {
	dst := image.NewRGBA(image.Rect(0, 0, max(w, 1), max(alto, 1)))
	h := l.hojaDebajo()
	if h == nil || w <= 0 || alto <= 0 {
		return dst
	}
	h.mu.Lock()
	entintada := h.entintada != nil
	h.mu.Unlock()
	src := l.nitida
	esa := l.de.pagina == h.Numero() && l.de.giro == l.p.giro && l.de.version == l.p.versionTramos && l.de.como == l.p.comoSeVe()
	if entintada || src == nil || !esa {
		h.mu.Lock()
		src = h.dibujoGirado()
		h.mu.Unlock()
	}
	o := l.p.origenDeHoja(h)
	ancho, altoPapel := MedidaPapel(h.vista(), h.zoom)
	// Píxeles de la lupa por píxel de pantalla, y la esquina de la página en ella.
	k := float64(w) / float64(medidaDeLupa().Width) * float64(l.p.aumento)
	x0, y0 := float64(w)/2-float64(l.en.X-o.X)*k, float64(alto)/2-float64(l.en.Y-o.Y)*k
	hoja := image.Rect(int(math.Round(x0)), int(math.Round(y0)),
		int(math.Round(x0+float64(ancho)*k)), int(math.Round(y0+float64(altoPapel)*k))).Intersect(dst.Bounds())
	xdraw.Draw(dst, hoja, image.White, image.Point{}, xdraw.Src)
	if src != nil {
		b := src.Bounds()
		s := float64(ancho) * k / float64(b.Dx())
		xdraw.ApproxBiLinear.Transform(dst, f64.Aff3{s, 0, x0 - float64(b.Min.X)*s, 0, s, y0 - float64(b.Min.Y)*s}, src, b, xdraw.Over, nil)
	}
	if q, ok := dst.SubImage(hoja).(*image.RGBA); ok && !hoja.Empty() && !entintada {
		pintarPapel(q, h.papel)
	}
	return dst
}

// AccessibilityLabel dice qué es, cuánto amplía y cómo se maneja.
func (l *lupaDelVisor) AccessibilityLabel() string {
	return l.p.t("pdf.loupe") + ", " + strconv.Itoa(l.p.aumento) + "×. " + l.p.t("pdf.loupe.help")
}

// FocusGained la marca con el anillo.
func (l *lupaDelVisor) FocusGained() { l.enfocada = true; l.Refresh() }

// FocusLost le quita el anillo.
func (l *lupaDelVisor) FocusLost() { l.enfocada = false; l.Refresh() }

// TypedRune cambia el aumento con + y −.
func (l *lupaDelVisor) TypedRune(r rune) {
	i := slices.Index(aumentos, l.p.aumento)
	switch r {
	case '+':
		i++
	case '-':
		i--
	default:
		return
	}
	if i >= 0 && i < len(aumentos) {
		l.p.ponerAumento(aumentos[i])
	}
}

// TypedKey la mueve con las flechas y la quita con Escape. En el borde, lo que se mueve es el
// documento.
func (l *lupaDelVisor) TypedKey(e *fyne.KeyEvent) {
	paso := pasoDeLupa
	if mayusculas() {
		paso *= 5
	}
	va := l.en
	switch e.Name {
	case fyne.KeyLeft:
		va.X -= paso
	case fyne.KeyRight:
		va.X += paso
	case fyne.KeyUp:
		va.Y -= paso
	case fyne.KeyDown:
		va.Y += paso
	case fyne.KeyEscape:
		l.p.alternarLupa()
		return
	default:
		teclaAjena(l.p, l, e)
		return
	}
	l.mover(va)
	if sobra := va.Subtract(l.en); !sobra.IsZero() {
		l.p.desplazar.ScrollToOffset(l.p.desplazar.Offset.Add(sobra))
		l.p.alDesplazar()
	}
}

// Dragged la lleva con el dedo.
func (l *lupaDelVisor) Dragged(e *fyne.DragEvent) { l.mover(l.en.Add(e.Dragged)) }

// DragEnd no hace nada: se queda donde se deja.
func (l *lupaDelVisor) DragEnd() {}

func (l *lupaDelVisor) CreateRenderer() fyne.WidgetRenderer {
	r := &lupaRenderer{l: l, dibujo: canvas.NewRaster(l.generar), fondo: canvas.NewRectangle(nil), borde: canvas.NewRectangle(color.Transparent)}
	r.colocar()
	return r
}

type lupaRenderer struct {
	l            *lupaDelVisor
	fondo, borde *canvas.Rectangle
	dibujo       *canvas.Raster
}

func (r *lupaRenderer) MinSize() fyne.Size { return fyne.Size{} }
func (r *lupaRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.fondo, r.dibujo, r.borde}
}
func (r *lupaRenderer) Destroy()         {}
func (r *lupaRenderer) Layout(fyne.Size) {}
func (r *lupaRenderer) Refresh() {
	r.colocar()
	r.dibujo.Refresh()
	canvas.Refresh(r.l)
}

// colocar pone la ventana con su centro en el puntero.
func (r *lupaRenderer) colocar() {
	l, t := r.l, medidaDeLupa()
	esquina := l.en.SubtractXY(t.Width/2, t.Height/2)
	desde := fyne.Position{}
	if ui.EsTactil() {
		l.Resize(t)
		l.Move(esquina)
	} else {
		desde = esquina
	}
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.fondo.FillColor = tema.Color("bg-subtle", v)
	r.borde.StrokeColor, r.borde.StrokeWidth = tema.Color("border-strong", v), 2
	if l.enfocada {
		r.borde.StrokeColor = tema.Color("focus-ring", v)
	}
	for _, o := range r.Objects() {
		o.Move(desde)
		o.Resize(t)
	}
}

// rastroDeLupa sigue al ratón por el documento. Solo eso: lo que se pulsa, se arrastra o se
// desplaza pasa a lo de debajo.
type rastroDeLupa struct {
	widget.BaseWidget
	p *Pantalla
}

var _ desktop.Hoverable = (*rastroDeLupa)(nil)

// MouseIn la lleva a donde entra.
func (r *rastroDeLupa) MouseIn(e *desktop.MouseEvent) { r.MouseMoved(e) }

// MouseOut la deja donde estaba.
func (r *rastroDeLupa) MouseOut() {}

// MouseMoved la lleva al puntero, y también lo que se esté dibujando por puntos debajo.
func (r *rastroDeLupa) MouseMoved(e *desktop.MouseEvent) {
	r.p.lupa.mover(e.Position)
	for _, h := range r.p.hojas {
		h.seguir(e.Position.Subtract(r.p.origenDeHoja(h)))
	}
}

// CreateRenderer no pinta nada.
func (r *rastroDeLupa) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Transparent))
}
