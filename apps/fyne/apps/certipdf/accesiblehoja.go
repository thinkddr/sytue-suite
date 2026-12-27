// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image/color"
	"slices"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// Las etiquetas sobre su página: la caja del elemento elegido en el panel «Accesibilidad» y, si
// se pide, las de todos los de primer nivel con el orden en que se leen.

func (a *panelAccesible) contarBloques() {
	a.bloques = nil
	if a.verTodas {
		a.bloques = bloquesPorPagina(a.informe.Elementos)
	}
}

// etiquetasALaVista es el panel si es el que está abierto y ya se ha leído, o nil.
func (p *Pantalla) etiquetasALaVista() *panelAccesible {
	if p.panel == nil || p.panel.on != PanelAccesibilidad || p.panel.accesibleP == nil || p.panel.accesibleP.informe == nil {
		return nil
	}
	return p.panel.accesibleP
}

func esDeEtiquetas(op string) bool { return op == "etiquetar" || op == "etiquetas" }

// conservarElDibujo: ni las etiquetas ni el texto reconocido ni las acciones cambian lo que se ve, y
// la página no se vuelve a dibujar.
func (p *Pantalla) conservarElDibujo(op string) {
	p.mismoDibujo = nil
	if esDeEtiquetas(op) || slices.Contains([]string{opCorregirTexto, opCambiarDestino, opCambiarArticulo, opQuitarAcciones, "escala-pagina"}, op) {
		p.mismoDibujo = p.doc
	}
}

// marcasDeEtiquetas son las que caen en esa página. Sin dibujar no se ponen todas: un documento
// largo tiene miles.
func (p *Pantalla) marcasDeEtiquetas(pag Pagina) []Marca {
	a := p.etiquetasALaVista()
	if a == nil {
		return nil
	}
	var out []Marca
	if p.imagenes[pag.Numero] != nil {
		for _, b := range a.bloques[pag.Numero-1] {
			out = append(out, Marca{Rect: b.caja, objeto: a.cajaDe(b)})
		}
	}
	if a.elegido >= 0 {
		if e := a.informe.Elementos[a.elegido]; e.Pagina == pag.Numero-1 {
			x := &cajaDeEtiqueta{dibujoDeCaja: dibujoDeCaja{papel: p.papel}}
			x.ExtendBaseWidget(x)
			out = append(out, Marca{Rect: e.Caja, objeto: x})
		}
	}
	c := pag.Caja
	return slices.DeleteFunc(out, func(m Marca) bool {
		// De lo que cae fuera de lo que se enseña no se pinta nada: iría sobre la hoja de al lado.
		r := m.Rect
		return r[0] >= r[2] || r[1] >= r[3] || r[0] >= c[2] || r[2] <= c[0] || r[1] >= c[3] || r[3] <= c[1]
	})
}

func (a *panelAccesible) cajaDe(b bloque) fyne.CanvasObject {
	p := a.l.pant
	d := dibujoDeCaja{n: strconv.Itoa(b.n), papel: p.papel}
	if !a.conMano {
		x := &cajaDeEtiqueta{dibujoDeCaja: d}
		x.ExtendBaseWidget(x)
		return x
	}
	x := &cajaPulsable{dibujoDeCaja: d}
	x.Nombre = rotuloDeBloque(b.n, nombreDeEtiqueta(a.como(b.i).Tipo, a.l.t))
	x.AlPulsar = func() { p.pulsarEtiqueta(b.i) }
	x.ExtendBaseWidget(x)
	return x
}

// refrescarEtiquetas las vuelve a poner en esas páginas (desde 0), o en todas.
func (p *Pantalla) refrescarEtiquetas(paginas ...int) {
	for h := range p.todasLasHojas() {
		if len(paginas) > 0 && !slices.Contains(paginas, h.pagina.Numero-1) {
			continue
		}
		m := p.marcasDe(h.pagina)
		if len(m) > 0 || len(h.marcas) > 0 {
			h.PonerMarcas(m)
		}
	}
}

// etiquetasAlDia: con otra herramienta que la mano las cajas solo se ven, o se comerían el
// gesto; y con otro papel son de otro color.
func (p *Pantalla) etiquetasAlDia() {
	a, mano := p.etiquetasALaVista(), p.herramientaDeHojas() == Mano
	if a != nil && (a.conMano != mano || a.papel != p.papel) {
		a.conMano, a.papel = mano, p.papel
		p.refrescarEtiquetas()
	}
}

// pulsarEtiqueta elige el de esa caja; en el teléfono, donde el panel tapa el documento, lo abre.
func (p *Pantalla) pulsarEtiqueta(i int) {
	p.panel.accesibleP.elegir(i, false)
	if p.enCajon() || p.PanelAbierto || p.anchoVentana() >= Estrecho {
		return
	}
	p.PanelAbierto = true
	p.Recomponer()
}

// dibujoDeCaja es el recuadro de un elemento: el del elegido o, con su número a la izquierda,
// el de uno de todos.
type dibujoDeCaja struct {
	n     string
	papel papel
}

func (d dibujoDeCaja) pintor(encima func() bool) fyne.WidgetRenderer {
	r := &cajaDeEtiquetaRenderer{
		dibujoDeCaja: d, encima: encima,
		caja: canvas.NewRectangle(color.Transparent), chapa: canvas.NewRectangle(color.Transparent),
		numero: ui.Texto(d.n, tema.Texto2XS, ui.SemiNegrita, color.Black),
	}
	r.Refresh()
	return r
}

type cajaDeEtiqueta struct {
	widget.BaseWidget
	dibujoDeCaja
}

func (x *cajaDeEtiqueta) CreateRenderer() fyne.WidgetRenderer {
	return x.pintor(func() bool { return false })
}

// cajaPulsable es la que al pulsarla elige el elemento.
type cajaPulsable struct {
	ui.Pulsable
	dibujoDeCaja
}

func (x *cajaPulsable) CreateRenderer() fyne.WidgetRenderer { return x.pintor(x.Encima) }

// Disabled: con el teclado se recorren en la lista del panel; aquí serían cientos de paradas.
func (*cajaPulsable) Disabled() bool { return true }

// Enable y Disable no hacen nada.
func (*cajaPulsable) Enable()  {}
func (*cajaPulsable) Disable() {}

type cajaDeEtiquetaRenderer struct {
	dibujoDeCaja
	encima      func() bool
	caja, chapa *canvas.Rectangle
	numero      *canvas.Text
}

func (r *cajaDeEtiquetaRenderer) MinSize() fyne.Size { return fyne.Size{} }
func (r *cajaDeEtiquetaRenderer) Destroy()           {}
func (r *cajaDeEtiquetaRenderer) Objects() []fyne.CanvasObject {
	if r.n == "" {
		return []fyne.CanvasObject{r.caja}
	}
	return []fyne.CanvasObject{r.caja, r.chapa, r.numero}
}

func (r *cajaDeEtiquetaRenderer) Layout(t fyne.Size) {
	r.caja.Resize(t)
	alto := tema.Espacio(3.5)
	ancho := max(ui.Medir(r.n, tema.Texto2XS, ui.SemiNegrita).Width+2*tema.Espacio(1), alto)
	x := -ancho - tema.Espacio(0.5)
	r.chapa.CornerRadius = alto / 2
	r.chapa.Move(fyne.NewPos(x, 0))
	r.chapa.Resize(fyne.NewSize(ancho, alto))
	ui.ColocarTexto(r.numero, tema.Texto2XS, x+(ancho-ui.Medir(r.n, tema.Texto2XS, ui.SemiNegrita).Width)/2, (alto-tema.Texto2XS.Linea)/2)
}

func (r *cajaDeEtiquetaRenderer) Refresh() {
	v, a := varianteDeAhora(), r.papel.acento()
	r.caja.StrokeColor, r.caja.StrokeWidth = color.NRGBA{R: a.R, G: a.G, B: a.B, A: 153}, tema.Borde
	r.caja.FillColor = color.Transparent
	switch {
	case r.n == "":
		r.caja.StrokeColor, r.caja.StrokeWidth, r.caja.FillColor = a, 2, color.NRGBA{R: a.R, G: a.G, B: a.B, A: 26}
	case r.encima():
		r.caja.FillColor = color.NRGBA{R: a.R, G: a.G, B: a.B, A: 38}
	}
	r.chapa.FillColor, r.numero.Color = tema.Color("primary", v), tema.Color("on-primary", v)
	for _, o := range r.Objects() {
		o.Refresh()
	}
}
