// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
)

// TiraDeslizable es una fila de botones cuadrados en `overflow-x-auto` SIN barra
// (`[scrollbar-width:none]`): lo que no cabe se RECORTA y se alcanza desplazando la
// tira —la rueda o el gesto horizontal, el arrastre en una pantalla táctil— o con el
// tabulador, que la desplaza hasta el botón enfocado como hace el navegador. Antes, en
// Mail, el botón que no cabía se escondía y no había forma de llegar a él.
//
// Recorta porque implementa `fyne.Scrollable`: el pintor de Fyne recorta los hijos de
// todo lo que se desplaza (`internal/driver/util.go`). Sin barra porque no es un
// `container.Scroll`, que la enseña al pasar por encima.
//
// La rueda VERTICAL no es suya: sobre una tira de una fila de lista, el navegador sigue
// desplazando la lista. Con AlDesplazarV se la pasa a quien la tenga; sin él, la usa
// para ir de lado, que es lo que hacen las tiras que no están dentro de nada. El
// arrastre vertical con el dedo, en cambio, es SIEMPRE de la página: sin AlDesplazarV,
// del desplazamiento que haya bajo él.
//
// Los hijos son cuadrados de `Lado`; con AnchoPropio, cada uno mide el ancho que pide
// (la barra de formato de Mail, con desplegables entre los botones) y `Lado` es el alto
// mínimo. El alto real también respeta el de los hijos, incluidos los botones táctiles.
type TiraDeslizable struct {
	widget.BaseWidget

	Objetos     []fyne.CanvasObject
	Lado, Hueco float32
	// HuecoEntre sustituye a Hueco entre dos hijos visibles: los grupos de
	// formato tienen un hueco interior distinto del que separa las acciones.
	HuecoEntre   func(anterior, actual fyne.CanvasObject) float32
	AnchoPropio  bool
	AlDesplazarV func(*fyne.ScrollEvent)
	// Difuminar es el token del fondo sobre el que va la tira. Con él, el lado por el
	// que queda contenido escondido se funde en ese fondo (`AnchoDifuminado`): sin
	// barra, un botón cortado a tijera parecía roto y no uno que sigue más allá. Con
	// puntero, ese lado lleva además la flecha que la corre (flechastira.go). Vacío, sin
	// difuminado ni flechas.
	Difuminar string
	// Elegido es lo que la tira trae a la vista la primera vez que tiene ancho: la
	// pestaña de la sección en que se está, el año o el filtro elegidos. Las pantallas
	// se rehacen con una tira NUEVA, que empieza en el principio, y lo elegido al final
	// de la fila se quedaba detrás del difuminado justo después de elegirlo. Lo centra si
	// no se ve entero, como `Tabs` en la web (`revelarEnTira` de lib/scrollX.ts), y solo
	// esa vez: lo que la persona corra después es suyo.
	Elegido fyne.CanvasObject
	// Relleno es el `px`/`py` de la caja que se desplaza, por DENTRO de lo que recorta.
	// En la web el `overflow-x-auto` va en la propia barra, y el navegador recorta en la
	// caja de relleno: el aro de foco de un control (3 por fuera) cabe en ese relleno.
	// Una tira metida dentro del relleno, del alto justo de los controles, se comía el
	// aro por arriba, por abajo y por los lados. Con Relleno la tira ocupa la barra
	// entera y aparta a los hijos como el `padding` de la web; vacío, nada cambia.
	Relleno fyne.Size

	desX         float32
	soloCorre    bool // el Refresh en curso solo la desplaza
	paginaDebajo      // lo que desplaza el arrastre vertical en curso
}

// AnchoDifuminado es lo que mide el difuminado de cada lado de una tira que no cabe.
var AnchoDifuminado = tema.Espacio(6)

var (
	_ fyne.Widget     = (*TiraDeslizable)(nil)
	_ fyne.Scrollable = (*TiraDeslizable)(nil)
	_ fyne.Draggable  = (*TiraDeslizable)(nil)
)

// NuevaTiraDeslizable crea la tira. Engancha el foco de los botones (de la suite o que
// lleven uno dentro) para enseñar el que lo gana.
func NuevaTiraDeslizable(lado, hueco float32, objs ...fyne.CanvasObject) *TiraDeslizable {
	t := &TiraDeslizable{Objetos: objs, Lado: lado, Hueco: hueco}
	t.ExtendBaseWidget(t)
	for _, o := range objs {
		encadenar := func(antes func()) func() {
			return func() {
				if antes != nil {
					antes()
				}
				t.Mostrar(o)
			}
		}
		switch b := o.(type) {
		case interface{ boton() *Boton }:
			b.boton().AlEnfocar = encadenar(b.boton().AlEnfocar)
		case *BotonIcono:
			b.AlEnfocar = encadenar(b.AlEnfocar)
		}
	}
	return t
}

func (t *TiraDeslizable) hueco(anterior, actual fyne.CanvasObject) float32 {
	if anterior == nil {
		return 0
	}
	if t.HuecoEntre != nil {
		return t.HuecoEntre(anterior, actual)
	}
	return t.Hueco
}

// Desplazamiento es cuánto se ha corrido la tira hacia la izquierda.
func (t *TiraDeslizable) Desplazamiento() float32 { return t.desX }

// ancho es lo que ocupa un hijo en la fila.
func (t *TiraDeslizable) ancho(o fyne.CanvasObject) float32 {
	if t.AnchoPropio {
		return medidaPropiaEnTira(o).Width
	}
	return SueloTactil(t.Lado)
}

// Los controles conservan su ancho propio y el suelo táctil de la tira. Los
// separadores y otras piezas decorativas mantienen sus medidas naturales.
func medidaPropiaEnTira(o fyne.CanvasObject) fyne.Size {
	m := o.MinSize()
	switch o.(type) {
	case interface{ boton() *Boton }, *BotonIcono:
		m.Width, m.Height = SueloTactil(m.Width), SueloTactil(m.Height)
	}
	return m
}

// alto es lo que mide la tira con su Relleno; altoFila, lo de los hijos.
func (t *TiraDeslizable) alto() float32 { return t.altoFila() + 2*t.Relleno.Height }

func (t *TiraDeslizable) altoFila() float32 {
	if !t.AnchoPropio {
		return SueloTactil(t.Lado)
	}
	alto := t.Lado
	for _, o := range t.Objetos {
		if o.Visible() {
			alto = max(alto, medidaPropiaEnTira(o).Height)
		}
	}
	return alto
}

// AnchoContenido es lo que miden los botones visibles puestos en fila, con el
// Relleno de los dos lados (el `scrollWidth` de la web).
func (t *TiraDeslizable) AnchoContenido() float32 {
	x := 2 * t.Relleno.Width
	var anterior fyne.CanvasObject
	for _, o := range t.Objetos {
		if o.Visible() {
			x += t.hueco(anterior, o) + t.ancho(o)
			anterior = o
		}
	}
	return x
}

func (t *TiraDeslizable) mover(x float32) {
	x = min(max(x, 0), max(t.AnchoContenido()-t.Size().Width, 0))
	if x != t.desX {
		t.desX = x
		// Correrla no cambia lo que dice cada botón: se recolocan sin repintarlos uno a uno.
		t.soloCorre = true
		t.Refresh()
		t.soloCorre = false
	}
}

// Scrolled corre la tira con el gesto horizontal; el vertical se lo pasa a quien lo
// quiera (AlDesplazarV) o, si no hay nadie, también la corre.
func (t *TiraDeslizable) Scrolled(e *fyne.ScrollEvent) {
	d := e.Scrolled.DX
	if d == 0 {
		if t.AlDesplazarV != nil {
			t.AlDesplazarV(e)
			return
		}
		d = e.Scrolled.DY
	}
	t.mover(t.desX - d)
}

// Dragged es el gesto táctil: arrastrar de lado corre la tira; arrastrar en vertical
// es desplazar la lista que la contiene, igual que la rueda.
func (t *TiraDeslizable) Dragged(e *fyne.DragEvent) {
	dx, dy := e.Dragged.DX, e.Dragged.DY
	if dy*dy > dx*dx {
		if t.AlDesplazarV != nil {
			t.AlDesplazarV(&fyne.ScrollEvent{PointEvent: e.PointEvent, Scrolled: e.Dragged})
			return
		}
		if t.ceder(lienzoDe(t), e) {
			return
		}
	}
	t.mover(t.desX - dx)
}

// DragEnd olvida la página: la tira se queda donde se soltó.
func (t *TiraDeslizable) DragEnd() { t.soltar() }

// paginaDebajo es la página que hay bajo una tira, para cederle el arrastre vertical. El
// driver móvil le da el arrastre entero al objeto más interior que se arrastra: sin
// pasárselo, la página no se movía si el dedo empezaba en una tira de filtros.
type paginaDebajo struct {
	pagina  *container.Scroll
	buscada bool // una vez por gesto: el dedo sale de la tira y la página es la misma
}

// ceder mueve la página con ese arrastre; dice si había alguna.
func (p *paginaDebajo) ceder(c fyne.Canvas, e *fyne.DragEvent) bool {
	if !p.buscada {
		p.pagina, p.buscada = desplazadorBajo(c, e.AbsolutePosition), true
	}
	if p.pagina == nil {
		return false
	}
	p.pagina.Scrolled(&fyne.ScrollEvent{PointEvent: e.PointEvent, Scrolled: fyne.Delta{DY: e.Dragged.DY}})
	return true
}

func (p *paginaDebajo) soltar() { p.pagina, p.buscada = nil, false }

// desplazadorBajo es el desplazamiento vertical más interior que hay en `pos`, o nil. Baja
// por donde baja el filtro de gestos (hijosDirectosGestos): no ve dentro de un widget.
func desplazadorBajo(c fyne.Canvas, pos fyne.Position) *container.Scroll {
	if c == nil {
		return nil
	}
	raiz := c.Content()
	if encima := c.Overlays().Top(); encima != nil {
		raiz = encima
	}
	d, fin := fyne.CurrentApp().Driver(), fyne.NewPos(c.Size().Width, c.Size().Height)
	var bajar func(fyne.CanvasObject) *container.Scroll
	bajar = func(o fyne.CanvasObject) *container.Scroll {
		if !puntoEnObjeto(d, o, pos, fyne.Position{}, fin) {
			return nil
		}
		s, _ := o.(*container.Scroll)
		if s != nil && s.Direction != container.ScrollBoth && s.Direction != container.ScrollVerticalOnly {
			s = nil
		}
		hijos, _ := hijosDirectosGestos(o)
		for _, h := range hijos {
			if x := bajar(h); x != nil {
				s = x
			}
		}
		return s
	}
	return bajar(raiz)
}

// Mostrar desplaza lo justo para que o se vea entero, que es lo que hace el navegador
// al enfocar un botón recortado. Con Relleno trae también el de su lado, que es donde
// cae su aro de foco.
func (t *TiraDeslizable) Mostrar(o fyne.CanvasObject) {
	if !t.Visible() {
		return
	}
	x, w, ok := t.posicion(o)
	x, w = x-t.Relleno.Width, w+2*t.Relleno.Width
	switch {
	case !ok:
	case x < t.desX:
		t.mover(x)
	case x+w > t.desX+t.Size().Width:
		t.mover(x + w - t.Size().Width)
	}
}

// posicion es dónde empieza o en la fila sin desplazar y cuánto mide; ok es falso si no
// es uno de los hijos visibles.
func (t *TiraDeslizable) posicion(o fyne.CanvasObject) (x, w float32, ok bool) {
	x = t.Relleno.Width
	var anterior fyne.CanvasObject
	for _, h := range t.Objetos {
		if !h.Visible() {
			continue
		}
		x += t.hueco(anterior, h)
		w = t.ancho(h)
		if h == o {
			return x, w, true
		}
		x += w
		anterior = h
	}
	return 0, 0, false
}

// MinSize no declara ancho: la tira se lleva el que le den (`max-w-full`).
func (t *TiraDeslizable) MinSize() fyne.Size {
	t.ExtendBaseWidget(t)
	return fyne.NewSize(0, t.alto())
}

// CreateRenderer coloca los botones en fila, corridos lo desplazado.
func (t *TiraDeslizable) CreateRenderer() fyne.WidgetRenderer {
	r := &tiraDeslizableRenderer{t: t}
	if t.Difuminar != "" {
		// Izquierda: del fondo a transparente; derecha: de transparente al fondo.
		r.fundidos = [2]*canvas.LinearGradient{
			canvas.NewHorizontalGradient(color.NRGBA{}, color.NRGBA{}),
			canvas.NewHorizontalGradient(color.NRGBA{}, color.NRGBA{}),
		}
		// Y, con puntero, la flecha de cada lado (ver flechastira.go).
		r.flechas = [2]*flechaTira{
			nuevaFlechaTira(false, t.Difuminar, func() { t.mover(t.desX - pasoTira(t.Size().Width)) }),
			nuevaFlechaTira(true, t.Difuminar, func() { t.mover(t.desX + pasoTira(t.Size().Width)) }),
		}
	}
	return r
}

type tiraDeslizableRenderer struct {
	t *TiraDeslizable
	// fundidos son los difuminados de la izquierda y de la derecha (ver Difuminar), y
	// flechas, las que la corren con puntero por esos mismos lados.
	fundidos [2]*canvas.LinearGradient
	flechas  [2]*flechaTira
	objetos  []fyne.CanvasObject
}

func (r *tiraDeslizableRenderer) MinSize() fyne.Size { return r.t.MinSize() }

// Objects son los hijos y, encima, los dos difuminados y las dos flechas.
func (r *tiraDeslizableRenderer) Objects() []fyne.CanvasObject {
	if r.fundidos[0] == nil {
		return r.t.Objetos
	}
	if len(r.objetos) != len(r.t.Objetos)+4 {
		r.objetos = make([]fyne.CanvasObject, 0, len(r.t.Objetos)+4)
	}
	r.objetos = append(append(r.objetos[:0], r.t.Objetos...), r.fundidos[0], r.fundidos[1], r.flechas[0], r.flechas[1])
	return r.objetos
}

func (r *tiraDeslizableRenderer) Destroy() {}

// Refresh repinta también a los hijos, como `fyne.Container`: quien cambia el estado de un
// botón y refresca la pantalla cuenta con que se vea. Solo los colocaba, y los filtros
// rápidos de Mail filtraban la lista sin encenderse ni enseñar su recuento.
func (r *tiraDeslizableRenderer) Refresh() {
	if !r.t.soloCorre {
		refrescarHijos(r.t.Objetos)
	}
	r.Layout(r.t.Size())
}

// difuminar pone los dos fundidos: cada uno solo si por su lado queda algo escondido.
func (r *tiraDeslizableRenderer) difuminar(tam fyne.Size) {
	if r.fundidos[0] == nil {
		return
	}
	t := r.t
	fondo := tema.Color(t.Difuminar, tema.De(fyne.CurrentApp().Settings().ThemeVariant()))
	nada := color.NRGBA{R: fondo.R, G: fondo.G, B: fondo.B}
	sobra := max(t.AnchoContenido()-tam.Width, 0)
	ancho := min(AnchoDifuminado, tam.Width/2)
	izq, der := r.fundidos[0], r.fundidos[1]
	izq.StartColor, izq.EndColor = fondo, nada
	der.StartColor, der.EndColor = nada, fondo
	// El de la derecha se alarga si la tira acaba en el canto de un botón (ver
	// anchoFundidoFin), para que ese botón se lea cortado y no entero.
	piezas := make([][2]float32, 0, len(t.Objetos))
	for _, o := range t.Objetos {
		if o.Visible() {
			piezas = append(piezas, [2]float32{o.Position().X, o.Position().X + o.Size().Width})
		}
	}
	anchoDer := min(anchoFundidoFin(piezas, tam.Width), tam.Width/2)
	izq.Move(fyne.NewPos(0, 0))
	izq.Resize(fyne.NewSize(ancho, tam.Height))
	der.Move(fyne.NewPos(tam.Width-anchoDer, 0))
	der.Resize(fyne.NewSize(anchoDer, tam.Height))
	izq.Hidden = t.desX <= 0.5
	der.Hidden = sobra-t.desX <= 0.5
	izq.Refresh()
	der.Refresh()
	lado := min(AnchoDifuminado, tam.Height)
	y := (tam.Height - lado) / 2
	fi, fd := r.flechas[0], r.flechas[1]
	fi.Move(fyne.NewPos(0, y))
	fi.Resize(fyne.NewSquareSize(lado))
	fd.Move(fyne.NewPos(max(tam.Width-lado, 0), y))
	fd.Resize(fyne.NewSquareSize(lado))
	verSi(fi, !izq.Hidden && conFlechas())
	verSi(fd, !der.Hidden && conFlechas())
	fi.Refresh()
	fd.Refresh()
}

func (r *tiraDeslizableRenderer) Layout(tam fyne.Size) {
	t := r.t
	if t.Elegido != nil && tam.Width > 0 {
		if x, w, ok := t.posicion(t.Elegido); ok && (x < t.desX || x+w > t.desX+tam.Width) {
			t.desX = max(x-(tam.Width-w)/2, 0)
		}
		t.Elegido = nil
	}
	// Si la tira ha crecido o le han quitado botones, lo desplazado puede sobrar.
	t.desX = min(t.desX, max(t.AnchoContenido()-tam.Width, 0))
	x := t.Relleno.Width - t.desX
	alto := t.altoFila()
	var anterior fyne.CanvasObject
	for _, o := range t.Objetos {
		if !o.Visible() {
			continue
		}
		w, h := t.ancho(o), alto
		if t.AnchoPropio {
			m := medidaPropiaEnTira(o)
			w, h = m.Width, m.Height
		}
		x += t.hueco(anterior, o)
		o.Move(fyne.NewPos(x, (tam.Height-h)/2))
		o.Resize(fyne.NewSize(w, h))
		x += w
		anterior = o
	}
	r.difuminar(tam)
}
