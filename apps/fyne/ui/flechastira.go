// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

// paridad-web: apps/frontend/packages/ui/src/components/FlechasTira.tsx

import (
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// El aviso de una tira que se desliza y no cabe tiene dos piezas, las de `FlechasTira`
// y `mascaraScrollX` en la web:
//
//   - el DIFUMINADO de cada lado que esconde algo, para todos: es lo que dice, con el
//     dedo, que la fila sigue. Mide AnchoDifuminado, más que cualquier hueco entre dos
//     piezas de una tira, así que cae siempre sobre una que asoma cortada y nunca en el
//     hueco entre dos («Organizar» acababa en el canto y nada decía que seguía «Firmar»);
//   - con PUNTERO, la FLECHA de ese lado, encima del difuminado. Con ratón no hay gesto de
//     lado —la rueda baja la página— y una pestaña cortada en «F…» no decía cómo llegar a
//     lo de detrás. Corre la tira casi un ancho (pasoTira) y se va al llegar al final.
//     Con el dedo no la hay: se desliza, y un botón en el borde taparía lo que asoma.
//
// La flecha no entra en el tabulador ni tiene nombre accesible, como en la web
// (`aria-hidden`): con el teclado la tira ya se corre hasta lo enfocado.

// pasoTira es lo que corre la tira cada flecha: el ancho menos los dos difuminados, para
// que lo que estaba cortado bajo uno quede entero, y nunca menos de medio ancho.
func pasoTira(ancho float32) float32 {
	return max(ancho-2*AnchoDifuminado, ancho/2)
}

// anchoFundidoFin es el ancho del difuminado de la derecha de una tira de `fin` de ancho
// cuyas piezas ocupan, en lo que se ve, los tramos `piezas` ([inicio, fin], en orden).
// Lo normal es AnchoDifuminado. Pero si la tira acaba en el canto de una pieza —o en el
// hueco de después—, esa pieza se lee entera bajo el difuminado y la fila parece acabar
// ahí: a 390, la cinta de CertiPDF acababa a 1,5 px del canto de «Organizar» y nada
// decía que seguían «Firmar» y «Vista». Entonces el difuminado se alarga hasta la mitad
// de esa pieza (sin pasar de dos veces el normal), que se lee cortada: «Organi…». Es la
// regla de `anchoFundidoFin` en lib/scrollX.ts.
func anchoFundidoFin(piezas [][2]float32, fin float32) float32 {
	for i := len(piezas) - 1; i >= 0; i-- {
		a, b := piezas[i][0], piezas[i][1]
		if a >= fin {
			continue
		}
		if b-fin >= AnchoDifuminado {
			return AnchoDifuminado // ya asoma cortada
		}
		return min(max(AnchoDifuminado, fin-(a+b)/2), 2*AnchoDifuminado)
	}
	return AnchoDifuminado
}

// conFlechas dice si las tiras llevan flechas: con puntero, no con el dedo.
func conFlechas() bool { return !EsTactil() }

// flechaTira es la flecha de un lado de una tira que no cabe: una placa del fondo de la
// tira con el chevrón, que se aviva al pasar el puntero.
type flechaTira struct {
	widget.BaseWidget
	derecha  bool
	fondo    string
	alPulsar func()
	encima   bool
}

var (
	_ fyne.Tappable      = (*flechaTira)(nil)
	_ desktop.Hoverable  = (*flechaTira)(nil)
	_ desktop.Cursorable = (*flechaTira)(nil)
)

func nuevaFlechaTira(derecha bool, fondo string, alPulsar func()) *flechaTira {
	f := &flechaTira{derecha: derecha, fondo: fondo, alPulsar: alPulsar}
	f.ExtendBaseWidget(f)
	return f
}

// Tapped corre la tira.
func (f *flechaTira) Tapped(*fyne.PointEvent) {
	if f.alPulsar != nil {
		f.alPulsar()
	}
}

// MouseIn aviva la flecha.
func (f *flechaTira) MouseIn(*desktop.MouseEvent) { f.encima = true; f.Refresh() }

// MouseMoved no cambia nada.
func (f *flechaTira) MouseMoved(*desktop.MouseEvent) {}

// MouseOut la devuelve al reposo.
func (f *flechaTira) MouseOut() { f.encima = false; f.Refresh() }

// Cursor es la mano de lo que se pulsa.
func (f *flechaTira) Cursor() desktop.Cursor { return desktop.PointerCursor }

// MinSize es la placa: un cuadrado del ancho del difuminado.
func (f *flechaTira) MinSize() fyne.Size {
	f.ExtendBaseWidget(f)
	return fyne.NewSquareSize(AnchoDifuminado)
}

func (f *flechaTira) CreateRenderer() fyne.WidgetRenderer {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	icono := iconos.ChevronIzquierda
	if f.derecha {
		icono = iconos.ChevronDerecha
	}
	r := &flechaTiraRenderer{f: f, placa: canvas.NewRectangle(color.NRGBA{}), glifo: iconos.Trazo(icono, iconos.TallaSM, "text-muted", v)}
	r.Refresh()
	return r
}

type flechaTiraRenderer struct {
	f     *flechaTira
	placa *canvas.Rectangle
	glifo *iconos.Dibujo
}

func (r *flechaTiraRenderer) MinSize() fyne.Size { return r.f.MinSize() }
func (r *flechaTiraRenderer) Destroy()           {}
func (r *flechaTiraRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.placa, r.glifo.Objeto()}
}

func (r *flechaTiraRenderer) Layout(t fyne.Size) {
	r.placa.Move(fyne.Position{})
	r.placa.Resize(t)
	r.glifo.Colocar((t.Width-iconos.TallaSM)/2, (t.Height-iconos.TallaSM)/2, iconos.TallaSM)
}

// Refresh resuelve los colores al pintarse, como ui.Liso: al cambiar de tema en caliente
// la placa no se queda en el del anterior.
func (r *flechaTiraRenderer) Refresh() {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	fondo, tinta := r.f.fondo, "text-muted"
	if r.f.encima {
		fondo, tinta = "selected", "text"
	}
	r.placa.FillColor = tema.Color(fondo, v)
	r.placa.CornerRadius = tema.Forma("radius-control")
	r.placa.Refresh()
	r.glifo.Tenir(tinta, v)
	r.Layout(r.f.Size())
}

// fundidoLado es el difuminado de un lado: de transparente al color de `token` hacia el
// borde. El color se resuelve AL PINTARSE, como el de ui.Liso.
type fundidoLado struct {
	widget.BaseWidget
	token   string
	derecha bool
}

func nuevoFundidoLado(token string, derecha bool) *fundidoLado {
	f := &fundidoLado{token: token, derecha: derecha}
	f.ExtendBaseWidget(f)
	return f
}

func (f *fundidoLado) CreateRenderer() fyne.WidgetRenderer {
	r := &fundidoLadoRenderer{f: f, g: canvas.NewHorizontalGradient(color.Transparent, color.Transparent)}
	r.Refresh()
	return r
}

type fundidoLadoRenderer struct {
	f *fundidoLado
	g *canvas.LinearGradient
}

func (r *fundidoLadoRenderer) MinSize() fyne.Size           { return fyne.Size{} }
func (r *fundidoLadoRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.g} }
func (r *fundidoLadoRenderer) Destroy()                     {}
func (r *fundidoLadoRenderer) Layout(t fyne.Size)           { r.g.Resize(t) }

func (r *fundidoLadoRenderer) Refresh() {
	c := tema.Color(r.f.token, tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	nada := c
	nada.A = 0
	if r.f.derecha {
		r.g.StartColor, r.g.EndColor = nada, c
	} else {
		r.g.StartColor, r.g.EndColor = c, nada
	}
	r.g.Resize(r.f.Size())
	r.g.Refresh()
}

// ConFundidos pone el aviso de que la tira `d` sigue sobre `caja` —la pieza que la
// contiene, con su fondo `fondo` y lo que pinte, como el elemento que la web
// enmascara—: el difuminado de cada lado que esconde algo y, con puntero, su flecha. Es
// `mascaraScrollX` + `FlechasTira` para lo que se desliza con DesplazaLado (las tiras de
// CertiPDF, la cinta). Encadena el AlDesplazar que `d` ya tuviera.
//
// El contenedor es [caja, difuminado derecho, difuminado izquierdo, flecha izquierda,
// flecha derecha]: el derecho, el de siempre, sigue el segundo.
func ConFundidos(caja fyne.CanvasObject, d *DesplazaLado, fondo string) *fyne.Container {
	l := &fundidosLado{
		d:   d,
		der: nuevoFundidoLado(fondo, true), izq: nuevoFundidoLado(fondo, false),
	}
	l.fIzq = nuevaFlechaTira(false, fondo, func() { d.mover(pasoTira(d.Size().Width)) })
	l.fDer = nuevaFlechaTira(true, fondo, func() { d.mover(-pasoTira(d.Size().Width)) })
	antes := d.AlDesplazar
	d.AlDesplazar = func() {
		if antes != nil {
			antes()
		}
		l.poner()
	}
	return container.New(l, caja, l.der, l.izq, l.fIzq, l.fDer)
}

// TiraDe es la tira de `o`: él mismo si es un DesplazaLado, o la que avisa un
// ConFundidos.
func TiraDe(o fyne.CanvasObject) (*DesplazaLado, bool) {
	switch x := o.(type) {
	case *DesplazaLado:
		return x, true
	case *fyne.Container:
		if l, ok := x.Layout.(*fundidosLado); ok {
			return l.d, true
		}
	}
	return nil, false
}

type fundidosLado struct {
	d          *DesplazaLado
	der, izq   *fundidoLado
	fIzq, fDer *flechaTira
	tam        fyne.Size
}

// anchoDer es el ancho del difuminado de la derecha, con las piezas del contenido de la
// tira si es un contenedor (las pestañas de una fila).
func (l *fundidosLado) anchoDer() float32 {
	c, ok := l.d.Contenido.(*fyne.Container)
	if !ok {
		return AnchoDifuminado
	}
	piezas := make([][2]float32, 0, len(c.Objects))
	for _, o := range c.Objects {
		if o.Visible() {
			x := o.Position().X - l.d.X()
			piezas = append(piezas, [2]float32{x, x + o.Size().Width})
		}
	}
	return anchoFundidoFin(piezas, l.d.Size().Width)
}

// queda es `Math.ceil(scrollLeft + clientWidth) < scrollWidth`; antes, `scrollLeft > 0.5`.
func (l *fundidosLado) queda() bool {
	return float32(math.Ceil(float64(l.d.X()+l.d.Size().Width))) < l.d.AnchoContenido()
}

func (l *fundidosLado) antes() bool { return l.d.X() > 0.5 }

func (l *fundidosLado) poner() {
	queda, antes := l.queda(), l.antes()
	t := l.tam
	ancho := min(l.anchoDer(), t.Width/2)
	l.der.Move(fyne.NewPos(max(t.Width-ancho, 0), 0))
	l.der.Resize(fyne.NewSize(ancho, t.Height))
	verSi(l.der, queda)
	verSi(l.izq, antes)
	verSi(l.fDer, queda && conFlechas())
	verSi(l.fIzq, antes && conFlechas())
}

func (l *fundidosLado) MinSize(objs []fyne.CanvasObject) fyne.Size { return objs[0].MinSize() }

func (l *fundidosLado) Layout(objs []fyne.CanvasObject, t fyne.Size) {
	l.tam = t
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(t)
	l.izq.Move(fyne.NewPos(0, 0))
	l.izq.Resize(fyne.NewSize(min(AnchoDifuminado, t.Width), t.Height))
	lado := min(AnchoDifuminado, t.Height)
	y := (t.Height - lado) / 2
	l.fIzq.Move(fyne.NewPos(0, y))
	l.fIzq.Resize(fyne.NewSquareSize(lado))
	l.fDer.Move(fyne.NewPos(max(t.Width-lado, 0), y))
	l.fDer.Resize(fyne.NewSquareSize(lado))
	l.poner()
}

// verSi enseña o esconde, sin repintar si ya estaba así.
func verSi(o fyne.CanvasObject, si bool) {
	switch {
	case si && !o.Visible():
		o.Show()
	case !si && o.Visible():
		o.Hide()
	}
}
