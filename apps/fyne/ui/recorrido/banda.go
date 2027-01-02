// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package recorrido

import (
	"fmt"
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

// PieDeTelefono es lo que ocupa la barra de inicio de un iPhone sin botón, en puntos.
const PieDeTelefono float32 = 34

// pintor es el fondo opaco que queda encima de los demás en un punto, y la pieza de la
// app que lo pinta.
type pintor struct {
	color color.NRGBA
	pieza string
	sigue bool // es contenido que se desplaza y continúa más abajo
}

// Banda busca la tira de otro color entre el borde de abajo de la app y el de la
// pantalla: los `pie` píxeles de la barra de inicio del iPhone, que el driver deja fuera
// del contenido. Quien llega hasta abajo prolonga su fondo (ui.FondoHastaElPie); si no, se
// ve el de la ventana. Devuelve un fallo por cada columna que no casa, con quien pinta
// justo encima.
//
// Con una capa abierta no mira nada: la hoja lleva su propio faldón.
func Banda(c fyne.Canvas, pie float32) (fallos []string) {
	if c.Overlays().Top() != nil {
		return nil
	}
	tam := c.Size()
	vistos := map[string]bool{}
	for _, x := range []float32{tam.Width * 0.03, tam.Width / 2, tam.Width * 0.97} {
		sobre := pintorEn(c.Content(), fyne.NewPos(x, tam.Height-1))
		bajo := pintorEn(c.Content(), fyne.NewPos(x, tam.Height+pie/2))
		if sobre.color == bajo.color {
			continue
		}
		f := fmt.Sprintf("%s pinta %02x%02x%02x abajo y sigue %02x%02x%02x", sobre.pieza,
			sobre.color.R, sobre.color.G, sobre.color.B, bajo.color.R, bajo.color.G, bajo.color.B)
		if !vistos[f] {
			vistos[f] = true
			fallos = append(fallos, f)
		}
	}
	return fallos
}

// margenCostura es cuánto hacia dentro se busca el color de la franja: más que una barra de
// desplazamiento, el foco de un botón o la marca de una fila, que se quedan en su sitio.
const margenCostura float32 = 16

// puntosCostura son los puntos, uno cada 8, que tienen que fallar igual en un lado: la
// sombra de un botón flotante cae sobre la franja, y ahí cada uno es de un color. Abajo hace
// falta un quinto del ancho: la pestaña de una hoja acaba donde acaba.
const puntosCostura = 5

// Costuras mira lo que el sistema se queda a los lados y abajo: la cámara de un iPhone
// tumbado o de un iPhone Duo y la barra de inicio. Lo que llega al borde de lo útil sigue
// hasta el de la pantalla (ui.sangrar y ui.FondoHastaElPie), así que el color de la franja
// tiene que estar también justo al lado, por dentro.
//
// Falla lo que no casa ni en lo pintado ni en el fondo de la pieza (pintorEn): lo primero
// descarta un botón o un tinte translúcido que cae justo en el punto; lo segundo, una foto
// o una tarjeta a medio desplazar.
func Costuras(c fyne.Canvas) (fallos []string) {
	pos, util := c.InteractiveArea()
	x0, x1, y1, tam := pos.X, pos.X+util.Width, pos.Y+util.Height, c.Size()
	if c.Overlays().Top() != nil || (x0 <= 0 && x1 >= tam.Width && y1 >= tam.Height) {
		return nil
	}
	v := recogerCosturas(c, pos, util, tam)
	fondoBase := fondoBaseLienzo()
	var img capturaLienzo
	if x0 > 0 {
		fallos = append(fallos, v.revisarVertical(c, &img, fondoBase, "la izquierda", pos.Y+2, y1, x0, x0/2, 1)...)
	}
	if x1 < tam.Width {
		fallos = append(fallos, v.revisarVertical(c, &img, fondoBase, "la derecha", pos.Y+2, y1, x1, (x1+tam.Width)/2, -1)...)
	}
	if y1 < tam.Height {
		fallos = append(fallos, v.revisarAbajo(c, &img, fondoBase, max(puntosCostura, int(util.Width/8/5)), x0+4, x1, y1, (y1+tam.Height)/2)...)
	}
	return fallos
}

type muestraCostura struct {
	borde, fuera, dentro, aqui fyne.Position
	fondo                      pintor
}

type capturaLienzo struct {
	lista  bool
	pix    func(fyne.Position) color.NRGBA
	escala float32
}

type capaPintada struct {
	caja   caja
	color  color.NRGBA
	exacta bool
}

type capaFondo struct {
	caja  caja
	color color.NRGBA
	pieza string
	sigue bool
}

// visorCosturas recoge en una sola pasada del árbol tanto las capas visibles en las bandas
// de muestreo (franjas exteriores + margen interior de 16 pt, con el EdgeBleed del pintor)
// como las capas de fondo equivalentes a pintorEn. Así evita tanto c.Capture() cuando las
// capas planas prueban que el punto pasa como repetir cientos de pintorEn() / runtime.Stack()
// incluso si algún punto concreto necesita Capture().
type visorCosturas struct {
	pos        fyne.Position
	x0, x1, y1 float32
	mitad      float32
	tam        fyne.Size
	bleed      bool
	capas      []capaPintada
	fondos     []capaFondo
}

func (v *visorCosturas) revisarVertical(c fyne.Canvas, img *capturaLienzo, fondoBase color.NRGBA, lado string, yDesde, yHasta, xBorde, xFuera, dirX float32) []string {
	var pendientes []muestraCostura
	dentro := fyne.NewPos(dirX, 0)
	for y := yDesde; y < yHasta; y += 8 {
		if m, ok := v.muestraPendiente(fondoBase, fyne.NewPos(xBorde, y), fyne.NewPos(xFuera, y), dentro); ok {
			pendientes = append(pendientes, m)
		}
	}
	return v.confirmarPendientes(c, img, lado, puntosCostura, pendientes)
}

func (v *visorCosturas) revisarAbajo(c fyne.Canvas, img *capturaLienzo, fondoBase color.NRGBA, minimo int, xDesde, xHasta, yBorde, yFuera float32) []string {
	var pendientes []muestraCostura
	dentro := fyne.NewPos(0, -1)
	for x := xDesde; x < xHasta; x += 8 {
		if m, ok := v.muestraPendiente(fondoBase, fyne.NewPos(x, yBorde), fyne.NewPos(x, yFuera), dentro); ok {
			pendientes = append(pendientes, m)
		}
	}
	return v.confirmarPendientes(c, img, "abajo", minimo, pendientes)
}

func (v *visorCosturas) muestraPendiente(fondoBase color.NRGBA, borde, fuera, dentro fyne.Position) (muestraCostura, bool) {
	aqui := borde.AddXY(dentro.X*margenCostura/2, dentro.Y*margenCostura/2)
	fondo := v.fondoEn(aqui)
	if fondo.sigue && dentro.Y != 0 {
		return muestraCostura{}, false
	}
	if franja, ok := colorEnCapas(v.capas, fondoBase, fuera); ok {
		if casi(fondo.color, franja) || v.pasaMargen(fondoBase, franja, borde, dentro) {
			return muestraCostura{}, false
		}
	}
	return muestraCostura{borde: borde, fuera: fuera, dentro: dentro, aqui: aqui, fondo: fondo}, true
}

func (v *visorCosturas) confirmarPendientes(c fyne.Canvas, img *capturaLienzo, lado string, minimo int, pendientes []muestraCostura) (fallos []string) {
	if len(pendientes) < minimo {
		return nil
	}
	if !img.lista {
		img.capturar(c, v.tam)
	}
	vistos := map[string]int{}
	for _, m := range pendientes {
		franja := img.en(m.fuera)
		if casi(m.fondo.color, franja) || img.pasaMargen(franja, m.borde, m.dentro) {
			continue
		}
		f := fmt.Sprintf("%s pinta %s y la franja de %s sigue %s", m.fondo.pieza, hex(m.fondo.color), lado, hex(franja))
		vistos[f]++
		if vistos[f] == minimo {
			fallos = append(fallos, fmt.Sprintf("%s (%.0f, %.0f)", f, m.aqui.X, m.aqui.Y))
		}
	}
	return fallos
}

func (k *capturaLienzo) capturar(c fyne.Canvas, tam fyne.Size) {
	img := c.Capture()
	escala := float32(img.Bounds().Dx()) / tam.Width
	k.lista = true
	k.escala = escala
	k.pix = func(p fyne.Position) color.NRGBA { return nrgba(img.At(int(p.X*escala), int(p.Y*escala))) }
}

func (k *capturaLienzo) en(p fyne.Position) color.NRGBA {
	return k.pix(p)
}

func (k *capturaLienzo) pasaMargen(franja color.NRGBA, borde, dentro fyne.Position) bool {
	for d := float32(1); d < margenCostura; d++ {
		if casi(k.en(borde.AddXY(dentro.X*d, dentro.Y*d)), franja) {
			return true
		}
	}
	return false
}

func sombraVisible(s canvas.Shadow) bool {
	return s.Color != color.Transparent && s.Color != nil && (!s.Offset.IsZero() || s.BlurRadius > 0 || s.Variant != canvas.DropShadow || s.Spread > 0)
}

func (v *visorCosturas) tocaBanda(b caja) bool {
	if b.x1 <= b.x0 || b.y1 <= b.y0 {
		return false
	}
	if v.x0 > 0 && b.x0 < v.x0+margenCostura && b.y0 < v.y1 && b.y1 > v.pos.Y {
		return true
	}
	if v.x1 < v.tam.Width && b.x1 > v.x1-margenCostura && b.y0 < v.y1 && b.y1 > v.pos.Y {
		return true
	}
	return v.y1 < v.tam.Height && b.y1 > v.y1-margenCostura && b.x0 < v.x1 && b.x1 > v.x0
}

func (v *visorCosturas) tocaInterior(b caja) bool {
	if b.x1 <= b.x0 || b.y1 <= b.y0 {
		return false
	}
	if v.x0 > 0 && contieneX(v.x0+v.mitad, b) && b.y0 < v.y1 && b.y1 > v.pos.Y {
		return true
	}
	if v.x1 < v.tam.Width && contieneX(v.x1-v.mitad, b) && b.y0 < v.y1 && b.y1 > v.pos.Y {
		return true
	}
	if v.y1 < v.tam.Height {
		ay := v.y1 - v.mitad
		return ay >= b.y0 && ay < b.y1 && b.x0 < v.x1 && b.x1 > v.x0
	}
	return false
}

func contieneX(x float32, b caja) bool {
	return x >= b.x0 && x < b.x1
}

func hijosDe(o fyne.CanvasObject) ([]fyne.CanvasObject, fyne.WidgetRenderer, bool) {
	switch co := o.(type) {
	case *fyne.Container:
		return co.Objects, nil, true
	case fyne.Widget:
		r := test.WidgetRenderer(co)
		return r.Objects(), r, true
	default:
		return nil, nil, false
	}
}

func (v *visorCosturas) recorrer(o fyne.CanvasObject, base fyne.Position, pieza string, cortePintura, corteFondo caja, minimo float32, sigue bool) {
	if o == nil || !o.Visible() {
		return
	}
	p, s := base.Add(o.Position()), o.Size()
	children, renderer, compuesto := hijosDe(o)
	cajaObj := caja{p.X, p.Y, p.X + s.Width, p.Y + s.Height}
	if _, scroll := o.(fyne.Scrollable); scroll {
		cortePintura = cortePintura.y(cajaObj)
	} else if _, clip := renderer.(interface{ IsClip() }); clip {
		cortePintura = cortePintura.y(cajaObj)
	}
	if compuesto {
		if _, es := o.(fyne.Widget); es {
			pieza = fmt.Sprintf("%T", o)
		}
		v.recorrerCompuesto(o, p, s, pieza, cajaObj, children, cortePintura, corteFondo, minimo, sigue)
		return
	}
	if co, ok := o.(*canvas.Rectangle); ok {
		v.rectangulo(co, s, pieza, cajaObj, cortePintura, corteFondo, minimo, sigue)
		return
	}
	ve := cajaObj.y(cortePintura)
	if v.tocaBanda(ve) {
		v.capas = append(v.capas, capaPintada{caja: ve})
	}
}

func (v *visorCosturas) recorrerCompuesto(o fyne.CanvasObject, p fyne.Position, s fyne.Size, pieza string, cajaObj caja, children []fyne.CanvasObject, cortePintura, corteFondo caja, minimo float32, sigue bool) {
	sc, desliza := o.(*container.Scroll)
	if desliza && sc.Content != nil && sc.Content.Size().Height > sc.Offset.Y+s.Height+1 {
		sigue = true
	}
	_, tira := o.(interface{ AnchoContenido() float32 })
	if desliza || tira {
		veFondo := cajaObj.y(corteFondo)
		corteFondo, minimo = veFondo, max(minimo, veFondo.x1-veFondo.x0-2)
	}
	for _, h := range children {
		v.recorrer(h, p, pieza, cortePintura, corteFondo, minimo, sigue)
	}
}

func (v *visorCosturas) rectangulo(co *canvas.Rectangle, s fyne.Size, pieza string, cajaObj, cortePintura, corteFondo caja, minimo float32, sigue bool) {
	tinta := nrgba(co.FillColor)
	veFondo := cajaObj.y(corteFondo)
	if tinta.A != 0 && veFondo.x1-veFondo.x0 >= minimo && v.tocaInterior(veFondo) {
		v.fondos = append(v.fondos, capaFondo{caja: veFondo, color: tinta, pieza: pieza, sigue: sigue})
	}
	ve := v.aplicarEdgeBleed(co, s, cajaObj.y(cortePintura))
	if !v.tocaBanda(ve) {
		return
	}
	if !rectanguloLiso(co) {
		v.capas = append(v.capas, capaPintada{caja: ve})
		return
	}
	if tinta.A != 0 {
		v.capas = append(v.capas, capaPintada{caja: ve, color: tinta, exacta: true})
	}
}

func (v *visorCosturas) aplicarEdgeBleed(co *canvas.Rectangle, s fyne.Size, ve caja) caja {
	const (
		edgeTolerance = 0.5
		edgeMinWidth  = 24
	)
	if !v.bleed || co.Aspect != 0 || co.Painter != nil || sombraVisible(co.Shadow) || s.Width < edgeMinWidth || ve.x1-ve.x0 < 1 {
		return ve
	}
	atLeft := v.x0 > 0 && ve.x0 <= v.x0+edgeTolerance && ve.x0 > 0
	atRight := v.x1 < v.tam.Width && ve.x1 >= v.x1-edgeTolerance && ve.x1 < v.tam.Width
	across := ve.x0 <= v.x0+edgeTolerance && ve.x1 >= v.x1-edgeTolerance
	if !across {
		atLeft = atLeft && max(co.CornerRadius, co.TopLeftCornerRadius, co.BottomLeftCornerRadius) == 0
		atRight = atRight && max(co.CornerRadius, co.TopRightCornerRadius, co.BottomRightCornerRadius) == 0
	}
	if atLeft {
		ve.x0 = 0
	}
	if atRight {
		ve.x1 = v.tam.Width
	}
	return ve
}

func rectanguloLiso(co *canvas.Rectangle) bool {
	return co.StrokeWidth <= 0 && co.Aspect == 0 && co.Painter == nil && !sombraVisible(co.Shadow) &&
		co.CornerRadius <= 0 && co.TopLeftCornerRadius <= 0 && co.TopRightCornerRadius <= 0 &&
		co.BottomLeftCornerRadius <= 0 && co.BottomRightCornerRadius <= 0
}

func fondoBaseLienzo() color.NRGBA {
	if app := fyne.CurrentApp(); app != nil {
		return nrgba(app.Settings().Theme().Color(theme.ColorNameBackground, app.Settings().ThemeVariant()))
	}
	return nrgba(theme.DefaultTheme().Color(theme.ColorNameBackground, theme.VariantLight))
}

func contienePunto(b caja, p fyne.Position) bool {
	return p.X >= b.x0 && p.X < b.x1 && p.Y >= b.y0 && p.Y < b.y1
}

func colorEnCapas(capas []capaPintada, base color.NRGBA, p fyne.Position) (color.NRGBA, bool) {
	col, ok := base, true
	for _, r := range capas {
		if !contienePunto(r.caja, p) {
			continue
		}
		if !r.exacta {
			ok = false
			continue
		}
		if r.color.A == 255 {
			col, ok = r.color, true
		} else if ok {
			col = sobre(r.color, col)
		}
	}
	return col, ok
}

func (v *visorCosturas) fondoEn(p fyne.Position) (ultimo pintor) {
	for _, r := range v.fondos {
		if !contienePunto(r.caja, p) {
			continue
		}
		if r.color.A == 255 {
			ultimo = pintor{r.color, r.pieza, r.sigue}
		} else {
			ultimo.color = sobre(r.color, ultimo.color)
		}
	}
	return ultimo
}

func (v *visorCosturas) pasaMargen(fondoBase, franja color.NRGBA, borde, dentro fyne.Position) bool {
	for d := float32(1); d < margenCostura; d++ {
		if col, ok := colorEnCapas(v.capas, fondoBase, borde.AddXY(dentro.X*d, dentro.Y*d)); ok && casi(col, franja) {
			return true
		}
	}
	return false
}

func recogerCosturas(c fyne.Canvas, pos fyne.Position, util, tam fyne.Size) *visorCosturas {
	x0, x1, y1 := pos.X, pos.X+util.Width, pos.Y+util.Height
	e, ok := c.(interface{ EdgeBleed() bool })
	v := &visorCosturas{
		pos:   pos,
		x0:    x0,
		x1:    x1,
		y1:    y1,
		mitad: margenCostura / 2,
		tam:   tam,
		bleed: ok && e.EdgeBleed() && (x0 > 0 || x1 < tam.Width),
	}
	pantalla := caja{0, 0, tam.Width, tam.Height}
	todo := float32(math.MaxFloat32)
	infinito := caja{-todo, -todo, todo, todo}
	v.recorrer(c.Content(), fyne.Position{}, "la ventana", pantalla, infinito, 0, false)
	return v
}

// casi es el mismo color a la vista: el borde de una sombra difuminada lo mueve unos
// niveles, y esa diferencia entre dos fondos no se nota.
func casi(a, b color.NRGBA) bool {
	cerca := func(x, y uint8) bool { return max(x, y)-min(x, y) <= 4 }
	return cerca(a.R, b.R) && cerca(a.G, b.G) && cerca(a.B, b.B)
}

// pintorEn es el último rectángulo opaco que se pinta en `p`, con los tintes que lleve
// encima. De lo que hay dentro de un desplazamiento solo cuenta lo que va de lado a lado de
// la página: es su fondo, y una tarjeta o una tabla que asoman abajo solo están de paso.
func pintorEn(raiz fyne.CanvasObject, p fyne.Position) (ultimo pintor) {
	sigue := false
	var ir func(o fyne.CanvasObject, base fyne.Position, pieza string, corte caja, minimo float32)
	ir = func(o fyne.CanvasObject, base fyne.Position, pieza string, corte caja, minimo float32) {
		if o == nil || !o.Visible() {
			return
		}
		pos, t := base.Add(o.Position()), o.Size()
		ve := caja{pos.X, pos.Y, pos.X + t.Width, pos.Y + t.Height}.y(corte)
		if r, es := o.(*canvas.Rectangle); es {
			tinta := nrgba(r.FillColor)
			if ve.x1-ve.x0 < minimo || p.X < ve.x0 || p.X >= ve.x1 || p.Y < ve.y0 || p.Y >= ve.y1 {
				return
			}
			switch tinta.A {
			case 0:
			case 255:
				ultimo = pintor{tinta, pieza, sigue}
			default: // un tinte: el fin de semana del calendario
				ultimo.color = sobre(tinta, ultimo.color)
			}
			return
		}
		s, desliza := o.(*container.Scroll)
		if desliza && s.Content != nil && s.Content.Size().Height > s.Offset.Y+t.Height+1 {
			defer func(antes bool) { sigue = antes }(sigue)
			sigue = true
		}
		_, tira := o.(interface{ AnchoContenido() float32 }) // ui.TiraDeslizable y ui.DesplazaLado
		if desliza || tira {
			corte, minimo = ve, max(minimo, ve.x1-ve.x0-2)
		}
		if _, es := o.(fyne.Widget); es {
			pieza = fmt.Sprintf("%T", o)
		}
		for _, h := range hijos(o) {
			ir(h, pos, pieza, corte, minimo)
		}
	}
	todo := float32(math.MaxFloat32)
	ir(raiz, fyne.Position{}, "la ventana", caja{-todo, -todo, todo, todo}, 0)
	return ultimo
}
