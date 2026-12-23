// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package cast

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// progresoVisor es la barra de posición: el deslizador de la suite con los capítulos
// marcados, el tramo que se repite y, al pasar por encima, el minuto y el capítulo.
type progresoVisor struct {
	ui.Deslizador
	capitulos []Capitulo
	tramo     Tramo
	// dentro y x son dónde está el puntero.
	dentro bool
	x      float32
}

func nuevoProgreso(d, pos time.Duration, rotulo string, buscar func(time.Duration)) *progresoVisor {
	p := &progresoVisor{}
	p.Max, p.Valor, p.Paso, p.Rotulo = max(d.Seconds(), 0.001), pos.Seconds(), 5, rotulo
	p.AlCambiar = func(s float64) { buscar(time.Duration(s * float64(time.Second))) }
	p.ExtendBaseWidget(p)
	return p
}

// AccessibilityLabel lee el minuto y el capítulo, no «83,00».
func (p *progresoVisor) AccessibilityLabel() string {
	return p.Rotulo + ": " + p.texto(time.Duration(p.Valor*float64(time.Second)))
}

func (p *progresoVisor) texto(en time.Duration) string {
	t := Duracion(en)
	if i := CapituloEn(p.capitulos, en); i >= 0 {
		t += " · " + p.capitulos[i].Titulo
	}
	return t
}

// xDe es dónde cae un instante, y enX al revés: el recorrido útil descuenta el pulgar.
func (p *progresoVisor) xDe(d time.Duration) float32 {
	f := min(max(d.Seconds()/p.Max, 0), 1)
	return ui.LadoPulgar/2 + float32(f)*max(p.Size().Width-ui.LadoPulgar, 0)
}

func (p *progresoVisor) enX(x float32) time.Duration {
	util := p.Size().Width - ui.LadoPulgar
	if util <= 0 {
		return 0
	}
	f := min(max((x-ui.LadoPulgar/2)/util, 0), 1)
	return time.Duration(float64(f) * p.Max * float64(time.Second))
}

// MouseIn, MouseMoved y MouseOut enseñan y quitan el minuto de debajo del puntero.
func (p *progresoVisor) MouseIn(e *desktop.MouseEvent) { p.MouseMoved(e) }

// MouseMoved lo sigue.
func (p *progresoVisor) MouseMoved(e *desktop.MouseEvent) {
	p.dentro, p.x = true, e.Position.X
	p.Refresh()
}

// MouseOut lo quita.
func (p *progresoVisor) MouseOut() { p.dentro = false; p.Refresh() }

// CreateRenderer pone lo de aquí encima de lo del deslizador.
func (p *progresoVisor) CreateRenderer() fyne.WidgetRenderer {
	r := &progresoRenderer{WidgetRenderer: p.Deslizador.CreateRenderer(), p: p}
	r.banda = canvas.NewRectangle(color.Transparent)
	r.globo = canvas.NewRectangle(color.Transparent)
	r.globo.CornerRadius = tema.Forma("radius-control")
	r.letra = ui.Texto("", tema.TextoXS, ui.Medio, color.White)
	for range p.capitulos {
		r.marcas = append(r.marcas, canvas.NewRectangle(color.Transparent))
	}
	r.componer()
	return r
}

type progresoRenderer struct {
	fyne.WidgetRenderer
	p      *progresoVisor
	banda  *canvas.Rectangle
	marcas []*canvas.Rectangle
	globo  *canvas.Rectangle
	letra  *canvas.Text
}

func (r *progresoRenderer) Objects() []fyne.CanvasObject {
	objs := append([]fyne.CanvasObject{}, r.WidgetRenderer.Objects()...)
	objs = append(objs, r.banda)
	for _, m := range r.marcas {
		objs = append(objs, m)
	}
	return append(objs, r.globo, r.letra)
}

func (r *progresoRenderer) Layout(t fyne.Size) {
	r.WidgetRenderer.Layout(t)
	r.componer()
}

func (r *progresoRenderer) Refresh() {
	r.WidgetRenderer.Refresh()
	r.componer()
	for _, o := range r.Objects() {
		o.Refresh()
	}
}

// componer coloca las marcas, el tramo y el globo.
func (r *progresoRenderer) componer() {
	p, t := r.p, r.p.Size()
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	pulgar := p.xDe(time.Duration(p.Valor * float64(time.Second)))
	// El tramo, como una banda sobre el carril; con solo el principio puesto, una raya.
	r.banda.Hidden = !p.tramo.HayA
	if p.tramo.HayA {
		a, b := p.xDe(p.tramo.A), p.xDe(p.tramo.A)
		if p.tramo.HayB {
			b = p.xDe(p.tramo.B)
		}
		r.banda.FillColor = tema.Color("warning", v)
		r.banda.Move(fyne.NewPos(a-1, (t.Height-ui.AltoCarrilDeslizador)/2-3))
		r.banda.Resize(fyne.NewSize(b-a+2, 3))
	}
	for i, m := range r.marcas {
		x := p.xDe(p.capitulos[i].Inicio)
		// El primero es el principio de la barra: ahí no hay nada que separar.
		m.Hidden = p.capitulos[i].Inicio == 0 || (x > pulgar-ui.LadoPulgar/2 && x < pulgar+ui.LadoPulgar/2)
		m.FillColor = tema.Color("surface", v)
		m.Move(fyne.NewPos(x-1, (t.Height-ui.AltoCarrilDeslizador)/2))
		m.Resize(fyne.NewSize(2, ui.AltoCarrilDeslizador))
	}
	r.globo.Hidden, r.letra.Hidden = !p.dentro, !p.dentro
	if !p.dentro {
		return
	}
	margen := tema.Espacio(2)
	r.globo.FillColor, r.letra.Color = tema.Color("text", v), tema.Color("surface", v)
	ui.Truncar(r.letra, p.texto(p.enX(p.x)), tema.TextoXS, ui.Medio, max(t.Width-2*margen, 0))
	ancho := ui.Medir(r.letra.Text, tema.TextoXS, ui.Medio).Width
	alto := tema.TextoXS.Linea + tema.Espacio(1)
	// Encima de la barra y sin salirse de ella por los lados.
	x := min(max(p.x-ancho/2-margen, 0), max(t.Width-ancho-2*margen, 0))
	y := (t.Height-ui.LadoPulgar)/2 - alto - tema.Espacio(1)
	r.globo.Move(fyne.NewPos(x, y))
	r.globo.Resize(fyne.NewSize(ancho+2*margen, alto))
	ui.ColocarTexto(r.letra, tema.TextoXS, x+margen, y+tema.Espacio(0.5))
}

// fraseVisor es el subtítulo, abajo en el centro del cuadro: texto blanco sobre negro,
// que se lee encima de cualquier imagen y no cambia con el tema.
type fraseVisor struct {
	widget.BaseWidget
	texto string
}

func nuevaFrase() *fraseVisor {
	f := &fraseVisor{}
	f.ExtendBaseWidget(f)
	return f
}

func (f *fraseVisor) poner(texto string) {
	if texto == f.texto {
		return
	}
	f.texto = texto
	f.Refresh()
}

// CreateRenderer: la caja y el párrafo.
func (f *fraseVisor) CreateRenderer() fyne.WidgetRenderer {
	caja := canvas.NewRectangle(color.NRGBA{A: 191}) // bg-black/75
	caja.CornerRadius = tema.Forma("radius-control")
	letra := ui.NuevoParrafoConTinta("", tema.TextoSM, ui.Medio, color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	r := &fraseRenderer{f: f, caja: caja, letra: letra}
	r.Refresh()
	return r
}

type fraseRenderer struct {
	f     *fraseVisor
	caja  *canvas.Rectangle
	letra *ui.Parrafo
}

func (r *fraseRenderer) MinSize() fyne.Size { return fyne.Size{} }
func (r *fraseRenderer) Destroy()           {}
func (r *fraseRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.caja, r.letra}
}

func (r *fraseRenderer) Refresh() {
	r.letra.Texto = r.f.texto
	r.Layout(r.f.Size())
	r.caja.Refresh()
	r.letra.Refresh()
}

func (r *fraseRenderer) Layout(t fyne.Size) {
	si := r.f.texto != "" && t.Width > 0
	r.caja.Hidden, r.letra.Hidden = !si, !si
	if !si {
		return
	}
	r.letra.Escalon = tema.TextoSM
	switch {
	case t.Width >= 56*tema.Rem: // @4xl
		r.letra.Escalon = tema.Texto2XL
	case t.Width >= anchoConVolumen:
		r.letra.Escalon = tema.TextoLG
	}
	mx, my := tema.Espacio(2), tema.Espacio(1)
	cabe := max(t.Width-2*tema.Espacio(3)-2*mx, 0)
	ancho := float32(0)
	for _, l := range ui.LineasDe(r.letra, cabe) {
		ancho = max(ancho, ui.Medir(l, r.letra.Escalon, ui.Medio).Width)
	}
	ancho = min(ancho+1, cabe)
	alto := ui.AltoParrafo(r.letra, ancho)
	x, y := (t.Width-ancho)/2, t.Height-tema.Espacio(4)-my-alto
	r.caja.Move(fyne.NewPos(x-mx, y-my))
	r.caja.Resize(fyne.NewSize(ancho+2*mx, alto+2*my))
	r.letra.Move(fyne.NewPos(x, y))
	r.letra.Resize(fyne.NewSize(ancho, alto))
}
