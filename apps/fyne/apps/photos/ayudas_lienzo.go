// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"image"
	"image/color"
	"math"
	"reflect"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"

	"git.sytue.eu/sytue/one/apps/fyne/tema"
	"git.sytue.eu/sytue/one/apps/fyne/ui"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/ayudas"
	"git.sytue.eu/sytue/one/apps/nucleo/trazo"
)

// # Las ayudas, dibujadas encima de la foto
//
// La cuadrícula, los márgenes, las columnas y las guías van por debajo de las asas; por encima de ellas,
// a qué se está pegando lo que se mueve y lo que se mide (`AyudasALaVista.tsx`). Se ven también
// recortando.

// ayudasPuestas es lo de debajo de las asas. sueltas es que sus guías se pueden coger.
type ayudasPuestas struct {
	fijas   ayudasFijas
	guias   []guiaPuesta
	sueltas bool
}

// ayudasFijas son las que no cambian mientras se arrastra algo: lo que se ve de ellas, y con qué medidas.
type ayudasFijas struct {
	mide                           enQueMide
	cuadricula, columnas, margenes bool
}

// medidasPuestas es lo de encima.
type medidasPuestas struct {
	// candidatas son los contornos de las capas a las que se podría pegar; lineas, lo que se mide.
	candidatas, lineas [][]punto
	senyales           []senyalPuesta
	separa             [][2]punto
	rotulos            []rotuloPuesto
}

type senyalPuesta struct {
	clase string
	tramo [2]punto
}

// rotuloPuesto es un número al lado de lo que mide.
type rotuloPuesto struct {
	en   punto
	dice string
}

// ---- De qué color ----

func opaco(rgb uint32) color.NRGBA {
	return color.NRGBA{R: uint8(rgb >> 16), G: uint8(rgb >> 8 & 0xff), B: uint8(rgb & 0xff), A: 255} //nolint:gosec // G115: son sus tres bytes.
}

// deTinta es el color de una de las ayudas: el que lleve la foto, o el de siempre.
func deTinta(q map[string]float64, cual string) color.NRGBA {
	v, hay := q[cual]
	if !hay {
		v = catalogo().Ayudas.Tintas[cual]
	}
	return opaco(uint32(v))
}

func conVelo(c color.NRGBA, velo float64) color.NRGBA {
	c.A = uint8(math.Round(255 * velo))
	return c
}

func veloDe(q map[string]float64, cual string) float64 {
	if v, hay := q[cual]; hay {
		return v
	}
	return catalogo().Ayudas.Velos[cual]
}

// Lo que se queda quieto a lo ancho, de verde; a lo alto, de rojo; los puntos, de amarillo, y las
// distancias iguales, de naranja.
var (
	coloresDeSenyal = map[string]color.NRGBA{
		"x": opaco(0x22c55e), "y": opaco(0xef4444), "punto": opaco(0xfacc15), "flecha": opaco(0xf97316),
	}
	colorDeCandidata = conVelo(opaco(0xa855f7), 0.7)
)

// ---- Con la pluma ----

// fina es una línea de un punto de la pantalla. La que va a nivel o a plomo no se difumina entre dos
// píxeles, ni se queda fuera la que va justo por el borde.
func (p *pluma) fina(a, b trazo.Punto, grosor float32) {
	ancho := max(1, redondo(grosor*p.escala))
	tope := [2]int{p.Img.Rect.Dx(), p.Img.Rect.Dy()}
	a, b, seVe := loQueCae(a, b, float32(tope[0]), float32(tope[1]), 2*ancho)
	if !seVe {
		return
	}
	for eje := range 2 {
		if a[eje] == b[eje] {
			v := redondo(a[eje] - ancho/2)
			if d := float32(tope[eje]) - v; d >= 0 && d < ancho {
				v = float32(tope[eje]) - ancho
			}
			a[eje], b[eje] = v+ancho/2, v+ancho/2
		}
	}
	p.Tramo(a, b, ancho/2)
}

// loQueCae es el trozo de un segmento que cae en una caja, con ese margen: con la foto muy ampliada casi
// todo lo de encima queda fuera, y muy lejos.
func loQueCae(a, b trazo.Punto, ancho, alto, margen float32) (de, al trazo.Punto, algo bool) {
	d := [2]float64{float64(b[0]) - float64(a[0]), float64(b[1]) - float64(a[1])}
	desde, hasta := 0.0, 1.0
	for eje, tope := range [...]float32{ancho, alto} {
		lo, hi := float64(-margen-a[eje]), float64(tope+margen-a[eje])
		if d[eje] == 0 {
			if lo > 0 || hi < 0 {
				return a, b, false
			}
			continue
		}
		u, v := lo/d[eje], hi/d[eje]
		desde, hasta = max(desde, min(u, v)), min(hasta, max(u, v))
	}
	if desde > hasta {
		return a, b, false
	}
	en := func(t float64) trazo.Punto {
		return trazo.Punto{a[0] + float32(t*d[0]), a[1] + float32(t*d[1])}
	}
	if desde > 0 {
		de = en(desde)
	} else {
		de = a
	}
	if hasta < 1 {
		return de, en(hasta), true
	}
	return de, b, true
}

// vacias es que no hay nada que dibujar.
func (f ayudasFijas) vacias() bool {
	hoja := f.mide.enHoja()
	_, margenes := ayudas.Margenes(f.mide.q, hoja)
	hay := f.cuadricula || f.columnas && len(ayudas.Casillas(f.mide.q, hoja)) > 0 || f.margenes && margenes
	return !hay
}

// dibujar las pone en una imagen con la foto en ese sitio; `escala`, los píxeles por punto.
func (f ayudasFijas) dibujar(w, h int, escala float32, foto recuadroDeFoto) *image.RGBA {
	p := &pluma{Pluma: trazo.Nueva(w, h), escala: escala}
	hoja, q := f.mide.enHoja(), f.mide.q
	en := func(a ayudas.Punto) trazo.Punto { return foto.en(punto{a[0] / hoja.W, a[1] / hoja.H}) }
	lineas := func(tinta color.NRGBA, tramos ...ayudas.Tramo) {
		p.Empezar()
		for _, t := range tramos {
			p.fina(en(t[0]), en(t[1]), 1)
		}
		p.Rellenar(tinta)
	}
	if f.cuadricula {
		var gruesas, finas []ayudas.Tramo
		for _, x := range f.mide.familias(float64(foto.ancho/escala) / hoja.W) {
			g, y := x.Lineas(hoja)
			gruesas, finas = append(gruesas, g...), append(finas, y...)
		}
		lineas(conVelo(deTinta(q, "tintapartes"), veloDe(q, "velopartes")), finas...)
		lineas(conVelo(deTinta(q, "tintalineas"), veloDe(q, "velolineas")), gruesas...)
	}
	if f.columnas {
		casillas, tinta := ayudas.Casillas(q, hoja), deTinta(q, "tintacolumnas")
		if q["relleno"] > 0 {
			p.Empezar()
			for _, c := range casillas {
				for i, e := range esquinasDe(c) {
					if a := en(e); i == 0 {
						p.Ras.MoveTo(a[0], a[1])
					} else {
						p.Ras.LineTo(a[0], a[1])
					}
				}
				p.Ras.ClosePath()
			}
			p.Rellenar(conVelo(tinta, 0.2))
		}
		lineas(tinta, bordesDe(casillas...)...)
	}
	if c, hay := ayudas.Margenes(q, hoja); hay && f.margenes {
		lineas(deTinta(q, "tintamargenes"), bordesDe(c)...)
	}
	return p.Img
}

func esquinasDe(c ayudas.Caja) [4]ayudas.Punto {
	return [...]ayudas.Punto{{c[0], c[1]}, {c[2], c[1]}, {c[2], c[3]}, {c[0], c[3]}}
}

func bordesDe(cajas ...ayudas.Caja) (tramos []ayudas.Tramo) {
	for _, c := range cajas {
		e := esquinasDe(c)
		for i := range e {
			tramos = append(tramos, ayudas.Tramo{e[i], e[(i+1)%len(e)]})
		}
	}
	return tramos
}

// dibujar pone lo que se mide en una imagen de w×h píxeles, con la foto en ese sitio.
func (m medidasPuestas) dibujar(w, h int, escala float32, foto recuadroDeFoto) *image.RGBA {
	p := &pluma{Pluma: trazo.Nueva(w, h), escala: escala}
	en := foto.en
	enSitio := func(lineas [][]punto) [][][2]float32 {
		sale := make([][][2]float32, len(lineas))
		for i, l := range lineas {
			for _, q := range l {
				sale[i] = append(sale[i], en(q))
			}
		}
		return sale
	}
	if len(m.candidatas) > 0 {
		p.Empezar()
		for _, l := range enSitio(m.candidatas) {
			for i, b := range l[1:] {
				p.fina(l[i], b, 1)
			}
		}
		p.Rellenar(colorDeCandidata)
	}
	for _, s := range m.senyales {
		p.Empezar()
		if s.clase != "punto" {
			p.fina(en(s.tramo[0]), en(s.tramo[1]), 1)
			p.Rellenar(coloresDeSenyal[s.clase])
			continue
		}
		p.Circulo(en(s.tramo[0]), 4.5*escala)
		p.Rellenar(color.NRGBA{A: 255})
		p.Empezar()
		p.Circulo(en(s.tramo[0]), 3.5*escala)
		p.Rellenar(coloresDeSenyal[s.clase])
	}
	if len(m.separa) > 0 {
		p.Empezar()
		for _, t := range m.separa {
			p.fina(en(t[0]), en(t[1]), 1.5)
		}
		p.Rellenar(coloresDeSenyal["y"])
	}
	if len(m.lineas) > 0 {
		p.dobles(enSitio(m.lineas))
	}
	return p.Img
}

// ---- En el lienzo ----

// ayudasPintadas son sus objetos.
type ayudasPintadas struct {
	fijas   *canvas.Raster
	medidas *canvas.Raster
	guias   []*canvas.Rectangle
	giradas []*canvas.Line // las mismas, con la foto girada
	rotulos []*rotuloPintado

	// Lo que se está dibujando, que lo lee quien pinta, y la última que salió: mover una guía no vuelve a
	// trazar la cuadrícula.
	mu     sync.Mutex
	son    ayudasFijas
	dibujo *image.RGBA
	hechas ayudasFijas
	enEse  recuadroDeFoto
}

// rotuloPintado es un número en su caja.
type rotuloPintado struct {
	caja  *canvas.Rectangle
	texto *canvas.Text
}

func nuevasAyudasPintadas(l *LienzoEditor) *ayudasPintadas {
	r := &ayudasPintadas{}
	nada := func() image.Image { return image.NewNRGBA(image.Rect(0, 0, 1, 1)) }
	r.fijas = canvas.NewRaster(func(w, h int) image.Image {
		foto, k, hay := l.dondeCae(w, h)
		if !hay || w <= 1 || h <= 1 {
			return nada()
		}
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.dibujo == nil || r.dibujo.Rect.Dx() != w || r.dibujo.Rect.Dy() != h || r.enEse != foto || !reflect.DeepEqual(r.son, r.hechas) {
			r.dibujo, r.hechas, r.enEse = r.son.dibujar(w, h, k, foto), r.son, foto
		}
		return r.dibujo
	})
	r.medidas = canvas.NewRaster(func(w, h int) image.Image {
		l.mu.Lock()
		defer l.mu.Unlock()
		if l.sobre.Medidas == nil || l.tamPx.Width <= 0 || l.todo.Width <= 0 {
			return nada()
		}
		k := float32(w) / l.todo.Width
		return l.sobre.Medidas.dibujar(w, h, k, l.recuadro(k))
	})
	r.fijas.Hide()
	r.medidas.Hide()
	return r
}

// debajo y encima son sus objetos, a cada lado de las asas.
func (r *ayudasPintadas) debajo() []fyne.CanvasObject {
	objs := append(make([]fyne.CanvasObject, 0, 1+len(r.guias)), r.fijas)
	for i, g := range r.guias {
		objs = append(objs, g, r.giradas[i])
	}
	return objs
}

func (r *ayudasPintadas) encima() []fyne.CanvasObject {
	objs := append(make([]fyne.CanvasObject, 0, 1+2*len(r.rotulos)), r.medidas)
	for _, x := range r.rotulos {
		objs = append(objs, x.caja, x.texto)
	}
	return objs
}

// colocar pone todo en su sitio, con la foto en esa caja, y repinta lo que ha cambiado.
func (r *ayudasPintadas) colocar(l *LienzoEditor, pos fyne.Position, tam fyne.Size) {
	a, m := l.sobre.Ayudas, l.sobre.Medidas
	hay := tam.Width > 0 && a != nil
	r.fijas.Hidden = !hay || a.fijas.vacias()
	if !l.encajada() { // por toda la mesa
		pos, tam = fyne.Position{}, l.todo
	}
	r.fijas.Move(pos)
	if !r.fijas.Hidden {
		r.mu.Lock()
		otras := !reflect.DeepEqual(r.son, a.fijas)
		r.son = a.fijas
		r.mu.Unlock()
		if r.fijas.Size() != tam {
			r.fijas.Resize(tam) // que ya la repinta
		} else if otras || !l.encajada() {
			r.fijas.Refresh()
		}
	}
	var guias []guiaPuesta
	var rotulos []rotuloPuesto
	if hay {
		guias = a.guias
	}
	r.colocarGuias(guias, l)
	for _, g := range guias {
		if g.llevada {
			en := punto{0.5, 0.5}
			en[g.eje] = g.en
			rotulos = append(rotulos, rotuloPuesto{en, g.mide})
		}
	}
	if r.medidas.Hidden = m == nil || tam.Width <= 0; !r.medidas.Hidden {
		rotulos = append(rotulos, m.rotulos...)
		if r.medidas.Size() != l.todo {
			r.medidas.Resize(l.todo)
		} else {
			r.medidas.Refresh()
		}
	}
	r.colocarRotulos(rotulos, l)
}

func (r *ayudasPintadas) colocarGuias(guias []guiaPuesta, l *LienzoEditor) {
	for len(r.guias) < len(guias) {
		r.guias, r.giradas = append(r.guias, canvas.NewRectangle(color.Transparent)), append(r.giradas, canvas.NewLine(color.Transparent))
	}
	giro := l.mirada().Giro
	for i, x := range r.guias {
		x.Hidden, r.giradas[i].Hidden = i >= len(guias) || giro != 0, i >= len(guias) || giro == 0
		if i >= len(guias) {
			continue
		}
		g, tam := guias[i], l.tamPx
		tinta := deTinta(l.sobre.Ayudas.fijas.mide.q, "tintaguias")
		if giro != 0 {
			colocarGirada(r.giradas[i], g, l, tinta)
			continue
		}
		pos, mide := fyne.NewPos(l.caja.X, redondo(l.caja.Y+float32(g.en)*tam.Height-0.5)), fyne.NewSize(tam.Width, 1)
		if g.eje == guiaVertical {
			pos, mide = fyne.NewPos(redondo(l.caja.X+float32(g.en)*tam.Width-0.5), l.caja.Y), fyne.NewSize(1, tam.Height)
		}
		if !l.encajada() {
			pos, mide = l.aLaVista(pos, mide)
			x.Hidden = mide.Width < 1 || mide.Height < 1
		}
		x.FillColor = tinta
		x.Move(pos)
		x.Resize(mide)
		x.Refresh()
	}
}

func colocarGirada(x *canvas.Line, g guiaPuesta, l *LienzoEditor, tinta color.Color) {
	de, al := g.deLadoALado()
	a, b, seVe := loQueCae(l.recuadro(1).en(de), l.recuadro(1).en(al), l.todo.Width, l.todo.Height, 0)
	if x.Hidden = !seVe; x.Hidden {
		return
	}
	x.StrokeColor, x.StrokeWidth = tinta, 1
	x.Position1, x.Position2 = fyne.NewPos(a[0], a[1]), fyne.NewPos(b[0], b[1])
	x.Refresh()
}

// deLadoALado son sus dos puntas.
func (g guiaPuesta) deLadoALado() (de, al punto) {
	al = punto{1, 1}
	de[g.eje], al[g.eje] = g.en, g.en
	return de, al
}

func (r *ayudasPintadas) colocarRotulos(rotulos []rotuloPuesto, l *LienzoEditor) {
	v := tema.De(fyne.CurrentApp().Settings().ThemeVariant())
	for len(r.rotulos) < len(rotulos) {
		x := &rotuloPintado{canvas.NewRectangle(color.Transparent), ParrafoEn("", tema.TextoXS, ui.Normal, "text", v)}
		x.caja.CornerRadius, x.caja.StrokeWidth = tema.RadioSM, tema.Borde
		r.rotulos = append(r.rotulos, x)
	}
	for i, x := range r.rotulos {
		oculto := i >= len(rotulos)
		if x.caja.Hidden, x.texto.Hidden = oculto, oculto; oculto {
			continue
		}
		dice := rotulos[i].dice
		mide := ui.Medir(dice, tema.TextoXS, ui.Normal)
		tam := fyne.NewSize(mide.Width+2*tema.Espacio(1), tema.TextoXS.Linea)
		en := l.desdeMarco(rotulos[i].en).SubtractXY(tam.Width/2, tam.Height/2)
		en = fyne.NewPos(redondo(en.X), redondo(en.Y))
		x.caja.FillColor, x.caja.StrokeColor = tema.Color("surface", v), tema.Color("border-subtle", v)
		x.caja.Move(en)
		x.caja.Resize(tam)
		x.texto.Text, x.texto.Color = dice, tema.Color("text", v)
		ui.ColocarTexto(x.texto, tema.TextoXS, en.X+tema.Espacio(1), en.Y)
		x.texto.Resize(mide)
		x.caja.Refresh()
		x.texto.Refresh()
	}
}

// ---- Coger una guía ----

// anchoDeCoger es lo que se acierta de una guía, a lo ancho.
func anchoDeCoger() float32 {
	if ui.EsTactil() {
		return tema.Espacio(6)
	}
	return tema.Espacio(2)
}

// guiaEn es la que se coge en ese punto, la última que se ve encima, o sinAsa.
func (l *LienzoEditor) guiaEn(p fyne.Position) int {
	a := l.sobre.Ayudas
	if a == nil || !a.sueltas {
		return sinAsa
	}
	en, mide := l.enMarco(p), [2]float32{l.tamPx.Width, l.tamPx.Height}
	for i := len(a.guias) - 1; i >= 0; i-- {
		g := a.guias[i]
		if otro := en[1-g.eje]; otro >= 0 && otro <= 1 && float32(math.Abs(en[g.eje]-g.en))*mide[g.eje] <= anchoDeCoger()/2 {
			return primeraGuia + i
		}
	}
	return sinAsa
}

// franjaDe es dónde se enseña que tiene el foco: por donde se coge, sin pasar de la mesa.
func (l *LienzoEditor) franjaDe(g guiaPuesta) (fyne.Position, fyne.Size) {
	de, al := g.deLadoALado()
	a, b, medio := l.desdeMarco(de), l.desdeMarco(al), anchoDeCoger()/2
	pos, tam := fyne.NewPos(min(a.X, b.X), min(a.Y, b.Y)), fyne.NewSize(max(a.X-b.X, b.X-a.X), max(a.Y-b.Y, b.Y-a.Y))
	if l.mirada().Giro == 0 { // a lo ancho; de punta a punta, lo que mide la foto
		if g.eje == guiaVertical {
			pos, tam = pos.SubtractXY(medio, 0), tam.AddWidthHeight(2*medio, 0)
		} else {
			pos, tam = pos.SubtractXY(0, medio), tam.AddWidthHeight(0, 2*medio)
		}
	}
	if l.encajada() {
		return pos, tam
	}
	return l.aLaVista(pos, tam)
}

// cursorDeGuia dice hacia dónde se mueve la de esa asa. Girada, hacia donde caiga más cerca.
func (l *LienzoEditor) cursorDeGuia(asa int) desktop.Cursor {
	tumbada := math.Abs(math.Cos(l.mirada().Giro*math.Pi/180)) < math.Sqrt2/2
	if (l.sobre.Ayudas.guias[asa-primeraGuia].eje == guiaVertical) != tumbada {
		return desktop.HResizeCursor
	}
	return desktop.VResizeCursor
}

// guiasConFoco reparte lo que recibe el foco de cada una. El puntero es del lienzo.
type guiasConFoco struct {
	l      *LienzoEditor
	puntos []*puntoConFoco
}

func (d *guiasConFoco) colocar() {
	var guias []guiaPuesta
	if a := d.l.sobre.Ayudas; a != nil && a.sueltas && d.l.tamPx.Width > 0 {
		guias = a.guias
	}
	d.puntos = conPuntos(d.puntos, max(len(d.puntos), len(guias)), d)
	for i, p := range d.puntos {
		oculto := i >= len(guias) || guias[i].i == guiaNueva
		if !oculto {
			pos, tam := d.l.franjaDe(guias[i])
			p.Move(pos)
			p.Resize(tam)
		}
		if p.Hidden != oculto {
			p.Hidden = oculto
			p.Refresh()
		}
	}
}

func (d *guiasConFoco) nombreDelPunto(i int) string {
	if a := d.l.sobre.Ayudas; a != nil && i < len(a.guias) {
		return a.guias[i].rotulo
	}
	return ""
}

func (*guiasConFoco) tintaDelPunto(int, tema.Variante) (relleno, borde color.NRGBA) {
	return color.NRGBA{}, color.NRGBA{}
}

func (d *guiasConFoco) teclaEnPunto(i int, k fyne.KeyName, paso float64) {
	if d.l.Obra != nil {
		d.l.Obra.teclaEnGuia(i, k, paso > pasoCapa)
	}
}

func (*guiasConFoco) puntoEnfocado(int) {}

func (d *guiasConFoco) puntoTocado(en fyne.Position) { d.l.tocar(en) }
