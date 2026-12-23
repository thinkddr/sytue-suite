// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package certipdf

import (
	"image/color"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
)

// El orden de lectura: hasta 20.000 elementos, de los que solo se montan los que se ven y el
// elegido. La lista es una sola parada del tabulador y dentro mandan las flechas.

// filasDeUnaVez es lo que se baja o se sube con Av Pág y Re Pág.
const filasDeUnaVez = 10

type listaAccesible struct {
	a    *panelAccesible
	caja *fyne.Container
	// filas son las montadas, por su puesto, y puestas, esos puestos en orden.
	filas   map[int]*filaDeLista
	puestas []int
	// desde es la primera que se ve.
	desde int
}

func nuevaListaAccesible(a *panelAccesible) *listaAccesible {
	l := &listaAccesible{a: a, filas: map[int]*filaDeLista{}}
	l.caja = container.New(l)
	return l
}

func (l *listaAccesible) alto() float32 { return ui.SueloTactil(tema.Espacio(7)) }

func (l *listaAccesible) total() int {
	if l.a.informe == nil {
		return 0
	}
	return len(l.a.informe.Elementos)
}

// MinSize es la lista entera, montada o no.
func (l *listaAccesible) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(anchoUtil(), float32(l.total())*l.alto())
}

func (l *listaAccesible) Layout(_ []fyne.CanvasObject, t fyne.Size) {
	for i, f := range l.filas {
		f.Move(fyne.NewPos(0, float32(i)*l.alto()))
		f.Resize(fyne.NewSize(t.Width, l.alto()))
	}
	l.montar()
}

// arriba es dónde empieza dentro de lo que se desplaza.
func (l *listaAccesible) arriba() float32 {
	y := l.caja.Position().Y
	if l.a.orden != nil {
		y += l.a.orden.Position().Y
	}
	if l.a.cuerpo != nil {
		y += l.a.cuerpo.Position().Y
	}
	return y
}

// montar pone las filas que se ven, y siempre la elegida, que es la que lleva el teclado.
func (l *listaAccesible) montar() {
	s := l.a.l.desplazador
	if s == nil || l.total() == 0 {
		l.vaciar()
		return
	}
	y := s.Offset.Y - l.arriba()
	l.desde = min(max(int(y/l.alto()), 0), l.total()-1)
	hasta := min(max(int((y+s.Size().Height)/l.alto()), 0), l.total()-1)
	var puestas []int
	for i := l.desde; i <= hasta; i++ {
		puestas = append(puestas, i)
	}
	if e := l.a.elegido; e >= 0 && !slices.Contains(puestas, e) {
		puestas = append(puestas, e)
		// Un lector de pantalla las recorre como están puestas.
		slices.Sort(puestas)
	}
	if slices.Equal(puestas, l.puestas) {
		return
	}
	filas, objs := make(map[int]*filaDeLista, len(puestas)), make([]fyne.CanvasObject, 0, len(puestas))
	for _, i := range puestas {
		f := l.filas[i]
		if f == nil {
			f = nuevaFilaDeLista(l, i)
		}
		f.Move(fyne.NewPos(0, float32(i)*l.alto()))
		f.Resize(fyne.NewSize(l.caja.Size().Width, l.alto()))
		filas[i], objs = f, append(objs, f)
	}
	l.filas, l.puestas, l.caja.Objects = filas, puestas, objs
	canvas.Refresh(l.caja)
}

func (l *listaAccesible) vaciar() {
	l.filas, l.puestas, l.caja.Objects = map[int]*filaDeLista{}, nil, nil
}

// cambiar es otro informe: la fila elegida es la misma, en su puesto nuevo, y conserva el foco.
func (l *listaAccesible) cambiar(antes, ahora int) {
	f := l.filas[antes]
	l.vaciar()
	if f != nil && ahora >= 0 {
		f.i = ahora
		f.leer()
		l.filas[ahora] = f
	}
}

func (l *listaAccesible) refrescar(cuales ...int) {
	for _, i := range cuales {
		if f := l.filas[i]; f != nil {
			f.leer()
		}
	}
}

// parada es la fila en la que para el tabulador: la elegida o, sin ella, la primera que se ve.
func (l *listaAccesible) parada() int {
	if l.a.elegido >= 0 {
		return l.a.elegido
	}
	return l.desde
}

// ver desplaza lo justo para que se vea la i.
func (l *listaAccesible) ver(i int) {
	s := l.a.l.desplazador
	if i < 0 || s == nil {
		return
	}
	y := l.arriba() + float32(i)*l.alto()
	switch {
	case y < s.Offset.Y:
		s.ScrollToOffset(fyne.NewPos(0, y))
	case y+l.alto() > s.Offset.Y+s.Size().Height:
		s.ScrollToOffset(fyne.NewPos(0, y+l.alto()-s.Size().Height))
	}
	l.montar()
}

func (l *listaAccesible) enfocar(i int) {
	if f := l.filas[i]; f != nil {
		l.a.enfocar(f)
	} else if c := l.a.lienzo(); c != nil {
		c.Unfocus()
	}
}

// tecla elige con las flechas, y dice si era suya.
func (l *listaAccesible) tecla(i int, k fyne.KeyName) bool {
	els, a := l.a.informe.Elementos, i
	switch k {
	case fyne.KeyDown:
		a++
	case fyne.KeyUp:
		a--
	case fyne.KeyPageDown:
		a += filasDeUnaVez
	case fyne.KeyPageUp:
		a -= filasDeUnaVez
	case fyne.KeyHome:
		a = 0
	case fyne.KeyEnd:
		a = len(els) - 1
	case fyne.KeyLeft:
		// Al que lo lleva, y al primero de los que lleva.
		a = max(padreDe(els, i), 0)
	case fyne.KeyRight:
		if finDe(els, i) > i+1 {
			a++
		}
	default:
		return false
	}
	l.a.elegir(min(max(a, 0), len(els)-1), true)
	l.enfocar(l.a.elegido)
	return true
}

// ---- Una fila ----

// filaAccesible es un renglón que se pulsa: algo apagado, el texto recortado y, a la derecha,
// un detalle.
type filaAccesible struct {
	ui.Pulsable
	ancho, sangria          float32
	apagado, texto, detalle string
	elegida                 bool
}

func nuevaFilaAccesible(ancho float32) *filaAccesible {
	f := &filaAccesible{ancho: ancho, sangria: tema.Espacio(2)}
	f.ExtendBaseWidget(f)
	return f
}

// nombrar la anuncia con todo lo que dice, y la vuelve a pintar.
func (f *filaAccesible) nombrar() {
	f.Nombre = ""
	for _, x := range []string{f.apagado, f.texto, f.detalle} {
		if x != "" && f.Nombre != "" {
			f.Nombre += ". "
		}
		f.Nombre += x
	}
	f.Refresh()
}

func (f *filaAccesible) MinSize() fyne.Size {
	return fyne.NewSize(f.ancho, ui.SueloTactil(tema.Espacio(7)))
}

func (f *filaAccesible) CreateRenderer() fyne.WidgetRenderer {
	v := varianteDeAhora()
	texto := func(token string) *canvas.Text { return ui.Texto("", tema.TextoXS, ui.Normal, tema.Color(token, v)) }
	r := &filaAccesibleRenderer{
		f: f, aro: ui.NuevoAro(radioFila, ui.SinHueco, v).Abierto(), fondo: ui.NuevaCaja(color.NRGBA{}, color.NRGBA{}, radioFila),
		apagado: texto("text-muted"), texto: texto("text"), detalle: texto("text-subtle"),
	}
	r.objetos = r.aro.Antes(append(r.fondo.Objetos(), r.apagado, r.texto, r.detalle)...)
	r.Refresh()
	return r
}

type filaAccesibleRenderer struct {
	f                       *filaAccesible
	aro                     *ui.Aro
	fondo                   *ui.Caja
	apagado, texto, detalle *canvas.Text
	objetos                 []fyne.CanvasObject
}

func (r *filaAccesibleRenderer) MinSize() fyne.Size           { return r.f.MinSize() }
func (r *filaAccesibleRenderer) Objects() []fyne.CanvasObject { return r.objetos }
func (r *filaAccesibleRenderer) Destroy()                     {}

func (r *filaAccesibleRenderer) Layout(t fyne.Size) {
	r.aro.Colocar(t)
	r.fondo.Redimensionar(t)
	f, hueco := r.f, tema.Espacio(2)
	y := (t.Height - tema.TextoXS.Linea) / 2
	x, derecha := f.sangria, t.Width-tema.Espacio(1)
	if f.detalle != "" {
		w := ui.Truncar(r.detalle, f.detalle, tema.TextoXS, ui.Normal, t.Width/2)
		ui.ColocarTexto(r.detalle, tema.TextoXS, derecha-w, y)
		derecha -= w + hueco
	}
	if f.apagado != "" {
		w := ui.Truncar(r.apagado, f.apagado, tema.TextoXS, ui.Normal, max(derecha-x, 0))
		ui.ColocarTexto(r.apagado, tema.TextoXS, x, y)
		x += w + hueco
	}
	ui.Truncar(r.texto, f.texto, tema.TextoXS, ui.Normal, max(derecha-x, 0))
	ui.ColocarTexto(r.texto, tema.TextoXS, x, y)
}

func (r *filaAccesibleRenderer) Refresh() {
	v := varianteDeAhora()
	fondo := color.NRGBA{}
	switch {
	case r.f.elegida:
		fondo = tema.Color("selected", v)
	case r.f.Encima():
		fondo = tema.Color("bg-subtle", v)
	}
	r.fondo.Pintar(fondo, color.NRGBA{})
	r.apagado.Color, r.texto.Color, r.detalle.Color = tema.Color("text-muted", v), tema.Color("text", v), tema.Color("text-subtle", v)
	if r.f.detalle == "" {
		r.detalle.Text = ""
	}
	r.Layout(r.f.Size())
	r.aro.Pintar(v)
	r.aro.Ver(r.f.Enfocado())
	for _, x := range []*canvas.Text{r.apagado, r.texto, r.detalle} {
		x.Refresh()
	}
}

// filaDeLista es la de un elemento.
type filaDeLista struct {
	filaAccesible
	l *listaAccesible
	i int
}

var (
	_ fyne.Shortcutable = (*filaDeLista)(nil)
	_ fyne.Disableable  = (*filaDeLista)(nil)
)

func nuevaFilaDeLista(l *listaAccesible, i int) *filaDeLista {
	f := &filaDeLista{l: l, i: i}
	f.AlPulsar = func() {
		l.a.elegir(f.i, true)
		l.enfocar(f.i)
	}
	f.ExtendBaseWidget(f)
	f.leer()
	return f
}

// leer pone lo del elemento de su puesto.
func (f *filaDeLista) leer() {
	a := f.l.a
	e := a.como(f.i)
	f.ancho = anchoUtil()
	f.sangria = float32(min(e.Prof, 8))*tema.Espacio(2.5) + tema.Espacio(1.5)
	f.apagado, f.texto = nombreDeEtiqueta(e.Tipo, a.l.t), queDice(a.informe.Elementos, f.i)
	if e.Alt != "" {
		f.texto = e.Alt
	}
	f.elegida = f.i == a.elegido
	f.nombrar()
}

// Disabled: el tabulador para una sola vez en toda la lista.
func (f *filaDeLista) Disabled() bool { return f.i != f.l.parada() }

// Enable y Disable no hacen nada: la parada la dice la lista.
func (f *filaDeLista) Enable()  {}
func (f *filaDeLista) Disable() {}

func (f *filaDeLista) TypedKey(e *fyne.KeyEvent) {
	if !f.l.tecla(f.i, e.Name) {
		f.filaAccesible.TypedKey(e)
	}
}

// TypedShortcut es Alt con las flechas: lo sube o lo baja en el orden de lectura. Lo demás es
// de la ventana.
func (f *filaDeLista) TypedShortcut(s fyne.Shortcut) {
	c, es := s.(*desktop.CustomShortcut)
	if es && c.Modifier == fyne.KeyModifierAlt && (c.KeyName == fyne.KeyUp || c.KeyName == fyne.KeyDown) {
		if f.i == f.l.a.elegido {
			f.l.a.mover(map[fyne.KeyName]int{fyne.KeyUp: -1, fyne.KeyDown: 1}[c.KeyName])
		}
		return
	}
	if v, es := f.Lienzo().(fyne.Shortcutable); es {
		v.TypedShortcut(s)
	}
}
