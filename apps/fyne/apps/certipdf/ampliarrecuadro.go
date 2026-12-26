// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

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

// «Ampliar un recuadro» (`AmpliarRecuadro.tsx` de la web): se dibuja uno sobre la ventana y la vista
// se amplía hasta que la llene. Mide en la ventana y no en la hoja, así que da igual que la vista
// esté girada o partida.

// botonDeRecuadro coge la herramienta, o vuelve a la mano: en el teléfono no hay Escape.
func (b *Barra) botonDeRecuadro() fyne.CanvasObject {
	puesta := b.Herramienta == Ampliar
	x := botonSimple(iconos.AmpliarRecuadro, b.t("pdf.zoom.marquee"), func() {
		if puesta {
			b.coger(Mano)
			return
		}
		b.coger(Ampliar)
	})
	x.FondoPulsado, x.Pulsado, x.Inerte = "selected", puesta && !b.EnColumna, b.EnColumna
	return b.conPista(x)
}

// herramientaDeHojas es la que tienen las hojas: ampliar es solo mirar, y siguen como con la mano.
func (p *Pantalla) herramientaDeHojas() Herramienta {
	if p.barra.Herramienta == Ampliar {
		return Mano
	}
	return p.barra.Herramienta
}

// conAmpliar pone encima de esa ventana, la activa o no, lo que recoge el recuadro. Las reglas
// quedan libres.
func (p *Pantalla) conAmpliar(ventana fyne.CanvasObject) fyne.CanvasObject {
	if p.barra.Herramienta != Ampliar {
		return ventana
	}
	if p.ampliar == nil {
		p.ampliar = &tapaDeAmpliar{p: p, v: p.ventana}
		p.ampliar.ExtendBaseWidget(p.ampliar)
	}
	var m ui.Margen
	if p.conReglas() {
		m.Izq, m.Arr = gruesoDeRegla, gruesoDeRegla
	}
	return container.NewStack(ventana, container.New(m, p.ampliar))
}

// ampliarHasta pone ese zoom y lleva a `a` lo que hay en `de`, dos puntos de la ventana.
func (p *Pantalla) ampliarHasta(zoom float64, de, a fyne.Position) {
	p.pararSalto()
	p.Ajuste = AjusteLibre
	p.ponerZoomY(acotarZoom(zoom), p.anclarEn(de, a))
	p.alDesplazar()
	p.Recomponer()
}

// tapaDeAmpliar cubre una ventana. La rueda pasa a lo de debajo.
type tapaDeAmpliar struct {
	widget.BaseWidget
	p *Pantalla
	v *ventana
	// desde es dónde se empezó, si se está arrastrando, y recuadro, lo que va.
	desde     *fyne.Position
	recuadro  trozoDeVentana
	cancelado bool
}

var (
	_ fyne.Draggable     = (*tapaDeAmpliar)(nil)
	_ fyne.Tappable      = (*tapaDeAmpliar)(nil)
	_ desktop.Cursorable = (*tapaDeAmpliar)(nil)
)

// Cursor es la cruz de dibujar.
func (t *tapaDeAmpliar) Cursor() desktop.Cursor { return desktop.CrosshairCursor }

// Dragged lleva la esquina al puntero.
func (t *tapaDeAmpliar) Dragged(e *fyne.DragEvent) {
	if t.cancelado {
		return
	}
	if t.desde == nil {
		t.desde = new(e.Position.SubtractXY(e.Dragged.DX, e.Dragged.DY))
	}
	t.recuadro = recuadroEntre(t.Size(), *t.desde, e.Position)
	t.Refresh()
}

// DragEnd amplía hasta que lo dibujado llene la ventana; si apenas se ha movido, es un toque.
func (t *tapaDeAmpliar) DragEnd() {
	desde, r := t.desde, t.recuadro
	t.soltar()
	t.cancelado = false
	if desde == nil {
		return
	}
	t.enSuVentana(func(p *Pantalla) {
		if z := r.zoom(p.Zoom, t.Size()); z > 0 {
			medio := func(en fyne.Position, mide fyne.Size) fyne.Position {
				return en.AddXY(mide.Width/2, mide.Height/2)
			}
			p.ampliarHasta(z, medio(r.en, r.mide), medio(fyne.Position{}, t.Size()))
			return
		}
		t.paso(p, *desde)
	})
}

// CancelarArrastre lo deja sin dibujar.
func (t *tapaDeAmpliar) CancelarArrastre() {
	t.cancelado = t.desde != nil
	t.soltar()
}

func (t *tapaDeAmpliar) soltar() {
	t.desde, t.recuadro = nil, trozoDeVentana{}
	t.Refresh()
}

// Tapped amplía un paso en ese punto y, con Mayúsculas, lo reduce.
func (t *tapaDeAmpliar) Tapped(e *fyne.PointEvent) {
	t.enSuVentana(func(p *Pantalla) { t.paso(p, e.Position) })
}

func (t *tapaDeAmpliar) paso(p *Pantalla, en fyne.Position) {
	paso := float64(pasoZoom)
	if mayusculas() {
		paso = -paso
	}
	p.ampliarHasta(p.Zoom+paso, en, en)
}

// enSuVentana la activa antes.
func (t *tapaDeAmpliar) enSuVentana(f func(*Pantalla)) {
	t.p.activar(t.v)
	if t.p.activa == t.v {
		f(t.p)
	}
}

// CreateRenderer pinta el recuadro mientras se dibuja.
func (t *tapaDeAmpliar) CreateRenderer() fyne.WidgetRenderer {
	r := &tapaDeAmpliarRenderer{t: t, raya: canvas.NewRectangle(color.Transparent)}
	r.WidgetRenderer = widget.NewSimpleRenderer(container.NewWithoutLayout(r.raya))
	r.Refresh()
	return r
}

type tapaDeAmpliarRenderer struct {
	fyne.WidgetRenderer
	t    *tapaDeAmpliar
	raya *canvas.Rectangle
}

// Layout la deja donde esté.
func (r *tapaDeAmpliarRenderer) Layout(fyne.Size) { r.Refresh() }

// Refresh la lleva al recuadro.
func (r *tapaDeAmpliarRenderer) Refresh() {
	r.raya.Hidden = r.t.desde == nil
	c := tema.Color("primary", tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	r.raya.StrokeColor, r.raya.StrokeWidth = c, 1
	c.A = 0x1a
	r.raya.FillColor = c
	r.raya.Move(r.t.recuadro.en)
	r.raya.Resize(r.t.recuadro.mide)
	r.raya.Refresh()
}
