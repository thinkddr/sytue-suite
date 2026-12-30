// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image/color"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// pestanaPanel es un botón de la tira del panel: `text-2xs font-medium px-2.5 py-2
// border-b-2`, con el contador en `text-text-subtle ml-1` si hay algo que contar.
//
// Es de ESTA app y no del catálogo: `ui.Pestana` es la de `Tabs.tsx` —versalitas,
// `text-sm`, `px-3 py-2.5`— y esta no se le parece en nada salvo en el subrayado.
type pestanaPanel struct {
	ui.Pulsable
	rotulo string
	n      int
	activa bool
}

func nuevaPestanaPanel(rotulo string, n int, activa bool, alPulsar func()) *pestanaPanel {
	p := &pestanaPanel{rotulo: rotulo, n: n, activa: activa}
	p.Nombre, p.AlPulsar = rotulo, alPulsar
	p.ExtendBaseWidget(p)
	return p
}

// contador es el número tal cual se pinta; vacío si no hay nada que contar.
func (p *pestanaPanel) contador() string {
	if p.n <= 0 {
		return ""
	}
	return strconv.Itoa(p.n)
}

// medidaPestanaPanel es la ÚNICA cuenta de la pestaña: rótulo, `ml-1` y contador, con
// el `px-2.5`; y de alto, la caja de línea con `py-2` y el subrayado.
func medidaPestanaPanel(p *pestanaPanel) fyne.Size {
	ancho := ui.Medir(p.rotulo, tema.Texto2XS, ui.Medio).Width
	if c := p.contador(); c != "" {
		ancho += tema.Espacio(1) + ui.Medir(c, tema.Texto2XS, ui.Medio).Width
	}
	return fyne.NewSize(ancho+2*pestanaPX, ui.SueloTactil(tema.Texto2XS.Linea+2*pestanaPY+subrayadoPestana))
}

func (p *pestanaPanel) MinSize() fyne.Size { p.ExtendBaseWidget(p); return medidaPestanaPanel(p) }

func (p *pestanaPanel) tinta(v tema.Variante) color.NRGBA {
	if p.activa || p.Encima() {
		return tema.Color("text", v)
	}
	return tema.Color("text-muted", v)
}

func (p *pestanaPanel) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &pestanaPanelRenderer{
		p:        p,
		aro:      ui.NuevoAro(0, ui.SinHueco, v).Abierto(),
		rotulo:   ui.Texto(p.rotulo, tema.Texto2XS, ui.Medio, p.tinta(v)),
		numero:   ui.Texto(p.contador(), tema.Texto2XS, ui.Medio, tema.Color("text-subtle", v)),
		subrayar: canvas.NewRectangle(color.Transparent),
	}
	r.objetos = r.aro.Antes(r.rotulo, r.numero, r.subrayar)
	r.Refresh()
	return r
}

type pestanaPanelRenderer struct {
	p              *pestanaPanel
	aro            *ui.Aro
	rotulo, numero *canvas.Text
	subrayar       *canvas.Rectangle
	objetos        []fyne.CanvasObject
}

func (r *pestanaPanelRenderer) MinSize() fyne.Size           { return medidaPestanaPanel(r.p) }
func (r *pestanaPanelRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *pestanaPanelRenderer) Destroy()                     {}

func (r *pestanaPanelRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	y := (t.Height - subrayadoPestana - tema.Texto2XS.Linea) / 2
	ui.ColocarTexto(r.rotulo, tema.Texto2XS, pestanaPX, y)
	x := pestanaPX + ui.Medir(r.p.rotulo, tema.Texto2XS, ui.Medio).Width + tema.Espacio(1)
	ui.ColocarTexto(r.numero, tema.Texto2XS, x, y)
	r.subrayar.Move(fyne.NewPos(0, t.Height-subrayadoPestana))
	r.subrayar.Resize(fyne.NewSize(t.Width, subrayadoPestana))
}

func (r *pestanaPanelRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r.rotulo.Color = r.p.tinta(v)
	r.rotulo.Refresh()
	r.numero.Color = tema.Color("text-subtle", v)
	r.numero.Refresh()
	// `border-accent` en la abierta; en las demás, `border-transparent`: el subrayado
	// está siempre, y por eso cambiar de pestaña no mueve el rótulo.
	r.subrayar.FillColor = color.Transparent
	if r.p.activa {
		r.subrayar.FillColor = tema.Color("accent", v)
	}
	r.subrayar.Refresh()
	r.aro.Pintar(v)
	r.aro.Ver(r.p.Enfocado())
	r.Layout(r.p.Size())
}

// filaIndice es una entrada del índice en lectura, o de lo que va plegado debajo: `rounded py-1
// text-xs`, el título recortado y la página a la derecha en `text-2xs`. Un marcador SIN destino se
// enseña igual, en `text-muted` y con lo que haría si se sabe, y no se puede pulsar: el documento
// dice que ahí hay un capítulo, y esconderlo dejaría un índice con huecos que nadie sabría explicar.
type filaIndice struct {
	ui.Pulsable
	m     Marcador
	ancho float32
	// px es su relleno a los lados, y actual, que es el de lo que se está viendo.
	px     float32
	actual bool
	// nota es lo que hace el que no va a una página, y fuera, que abre una web.
	nota  string
	fuera bool
	// detalle va debajo del título, en las líneas que ocupe, y dedo da a la fila el alto que pide.
	detalle string
	dedo    bool
}

// radioFila es `rounded` a secas: `var(--radius)`, que la hoja de la suite no redefine
// y Tailwind deja en 0,25rem. 3,5 px, no los 4 de `rounded-sm`.
var radioFila float32 = 0.25 * tema.Rem

func nuevaFilaIndice() *filaIndice {
	f := &filaIndice{px: tema.Espacio(2)}
	f.ExtendBaseWidget(f)
	return f
}

// AltoFilaIndice es `py-1` sobre la caja de línea de `text-xs`: 21.
func AltoFilaIndice() float32 { return tema.TextoXS.Linea + 2*tema.Espacio(1) }

func (f *filaIndice) MinSize() fyne.Size {
	f.ExtendBaseWidget(f)
	alto := AltoFilaIndice() + f.altoDelDetalle(f.ancho)
	if f.dedo {
		alto = ui.SueloTactil(alto)
	}
	return fyne.NewSize(f.ancho, alto)
}

func (f *filaIndice) altoDelDetalle(ancho float32) float32 {
	return ui.AltoParrafo(&ui.Parrafo{Texto: f.detalle, Escalon: tema.Texto2XS}, ancho-2*f.px)
}

// alFinal es lo que va a la derecha: su página o lo que haría.
func (f *filaIndice) alFinal() string {
	if f.m.Pagina < 0 {
		return f.nota
	}
	return strconv.Itoa(f.m.Pagina + 1)
}

// letraDelMarcador es la que le puso su autor.
func letraDelMarcador(m Marcador) ui.Peso {
	switch {
	case m.Negrita && m.Cursiva:
		return ui.NegritaCursiva
	case m.Cursiva:
		return ui.Cursiva
	case m.Negrita:
		return ui.SemiNegrita
	}
	return ui.Normal
}

// El color de un marcador va en un punto (`h-2 w-2 mr-1.5`) y no en la letra, que con el tema
// oscuro no se leería.
var ladoDelPunto, huecoDelPunto = tema.Espacio(2), tema.Espacio(1.5)

// tamFlecha es la de lo que se abre fuera.
const tamFlecha float32 = 12

func (f *filaIndice) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	r := &filaIndiceRenderer{
		f:       f,
		aro:     ui.NuevoAro(radioFila, ui.SinHueco, v).Abierto(),
		caja:    ui.NuevaCaja(color.NRGBA{}, color.NRGBA{}, radioFila),
		titulo:  ui.Texto(f.m.Titulo, tema.TextoXS, ui.Normal, tema.Color("text", v)),
		numero:  ui.Texto("", tema.Texto2XS, ui.Normal, tema.Color("text-muted", v)),
		detalle: ui.NuevoParrafo(f.detalle, tema.Texto2XS, ui.Normal, "text-subtle", v),
		punto:   canvas.NewCircle(color.Transparent),
		flecha:  iconos.Trazo(iconos.FlechaArribaDerecha, tamFlecha, "text-muted", v),
	}
	r.objetos = r.aro.Antes(append(r.caja.Objetos(), r.punto, r.titulo, r.numero, r.flecha.Objeto(), r.detalle)...)
	r.Refresh()
	return r
}

type filaIndiceRenderer struct {
	f              *filaIndice
	aro            *ui.Aro
	caja           *ui.Caja
	titulo, numero *canvas.Text
	detalle        *ui.Parrafo
	punto          *canvas.Circle
	flecha         *iconos.Dibujo
	objetos        []fyne.CanvasObject
}

func (r *filaIndiceRenderer) MinSize() fyne.Size           { return r.f.MinSize() }
func (r *filaIndiceRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *filaIndiceRenderer) Destroy()                     {}

// Layout: lo del final pegado al relleno de la derecha y, tras el punto de su color, el título en lo
// que queda, con el `gap-2` entre los dos.
//
// ponytail: los dos textos van centrados en su caja de línea (de 16 px en los dos) y no
// alineados por la línea base (`items-baseline`); con Figtree eso deja el número unas
// tres décimas de píxel más alto que en la web.
func (r *filaIndiceRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.caja.Redimensionar(t)
	x, y, derecha := r.f.px, tema.Espacio(1), t.Width-r.f.px
	alto := r.f.altoDelDetalle(t.Width)
	if r.f.dedo {
		y = (t.Height - tema.TextoXS.Linea - alto) / 2
	}
	r.detalle.Move(fyne.NewPos(x, y+tema.TextoXS.Linea))
	r.detalle.Resize(fyne.NewSize(derecha-x, alto))
	if n := r.f.alFinal(); n != "" {
		derecha -= ui.Medir(n, tema.Texto2XS, ui.Normal).Width
		ui.ColocarTexto(r.numero, tema.Texto2XS, derecha, y)
		derecha -= tema.Espacio(2)
	} else if r.f.fuera {
		derecha -= tamFlecha
		r.flecha.Colocar(derecha, y+(tema.TextoXS.Linea-tamFlecha)/2, tamFlecha)
		derecha -= tema.Espacio(2)
	}
	if !r.punto.Hidden {
		r.punto.Move(fyne.NewPos(x, y+(tema.TextoXS.Linea-ladoDelPunto)/2))
		r.punto.Resize(fyne.NewSquareSize(ladoDelPunto))
		x += ladoDelPunto + huecoDelPunto
	}
	ui.Truncar(r.titulo, r.f.m.Titulo, tema.TextoXS, letraDelMarcador(r.f.m), max(derecha-x, 0))
	ui.ColocarTexto(r.titulo, tema.TextoXS, x, y)
}

func (r *filaIndiceRenderer) Refresh() {
	v := varianteDeAhora()
	fondo, tinta := color.NRGBA{}, tema.Color("text", v)
	switch {
	case r.f.actual:
		fondo = tema.Color("selected", v)
	case r.f.Encima() && !r.f.Inerte:
		fondo = tema.Color("bg-subtle", v)
	}
	if r.f.Inerte {
		tinta = tema.Color("text-muted", v)
	}
	r.caja.Pintar(fondo, color.NRGBA{})
	r.titulo.Color, r.titulo.FontSource = tinta, letraDelMarcador(r.f.m).Cara()
	r.titulo.Refresh()
	tono, hay := tokens.TonoDeUsuario(r.f.m.Color)
	if r.punto.Hidden = !hay; hay {
		r.punto.FillColor = tono.NRGBA()
	}
	r.punto.Refresh()
	r.numero.Text, r.numero.Color = r.f.alFinal(), tema.Color("text-muted", v)
	r.numero.Refresh()
	r.flecha.Ver(r.f.fuera)
	r.flecha.Tenir("text-muted", v)
	r.detalle.Texto = r.f.detalle
	r.detalle.Refresh()
	r.aro.Pintar(v)
	r.aro.Ver(r.f.Enfocado())
	r.Layout(r.f.Size())
}
