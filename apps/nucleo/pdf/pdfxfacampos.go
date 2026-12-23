// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Lo que va DENTRO de las cajas de una página XFA: los campos (rótulo, borde y
// valor) y los dibujos (texto, rectángulos, líneas, arcos e imágenes). El valor
// que se enseña sale de la misma lectura que usa el panel de campos
// (`campoXFA` en `pdfxfa.go`): una lista enseña el texto de la opción, no lo que
// guarda, y una casilla está marcada si guarda su valor de «sí».
package pdf

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	_ "image/gif" // las imágenes de una plantilla pueden ser GIF
	"math"
	"strconv"
	"strings"
)

const (
	maxLadoImagenXFA = 8192
	maxPeineXFA      = 1000
)

// rectXFA es un rectángulo en coordenadas de XFA.
type rectXFA struct{ x, y, w, h float64 }

func (r rectXFA) menos(mg margenXFA) rectXFA {
	return rectXFA{r.x + mg.izq, r.y + mg.arr, math.Max(0, r.w-mg.izq-mg.der), math.Max(0, r.h-mg.arr-mg.abj)}
}

func (r rectXFA) menosPara(p paraXFA) rectXFA {
	return r.menos(margenXFA{arr: p.arr, der: p.der, abj: p.abj, izq: p.izq})
}

// parrafosDeValor lee un <value>: texto llano, números, fechas o XHTML.
func (m *maquetadorXFA) parrafosDeValor(v *nodoXML, le letraXFA, alinea byte) []parrafoXFA {
	if v == nil {
		return nil
	}
	for _, h := range v.elementos("") {
		switch h.local() {
		case "exData":
			return parrafosDeExData(h, le, alinea)
		case "text", "integer", "decimal", "float", "date", "time", "dateTime", "boolean":
			return parrafosPlanos(h.contenido(), le, alinea)
		}
	}
	return nil
}

// parrafosDeExData distingue el XHTML del texto llano que también cabe ahí.
func parrafosDeExData(h *nodoXML, le letraXFA, alinea byte) []parrafoXFA {
	if len(h.elementos("")) == 0 && !strings.Contains(h.attr("contentType"), "html") {
		return parrafosPlanos(h.contenido(), le, alinea)
	}
	return parrafosRicos(h, le, alinea)
}

// --- Campos ------------------------------------------------------------------

// rotuloXFA es el <caption> de un campo.
type rotuloXFA struct {
	parrafos   []parrafoXFA
	para       paraXFA
	mg         margenXFA
	lugar      string // left, right, top, bottom, inline; «todo» en un botón
	reserva    float64
	hayReserva bool
	ocupa      bool // tiene sitio, se vea o no
	visible    bool
}

func (m *maquetadorXFA) rotuloDe(t *nodoXML, letra letraXFA) rotuloXFA {
	rot := m.prop(t, "caption")
	if rot == nil {
		return rotuloXFA{}
	}
	switch rot.attr("presence") {
	case "hidden", "inactive":
		return rotuloXFA{}
	}
	r := rotuloXFA{
		ocupa: true, visible: rot.attr("presence") != "invisible", lugar: rot.attr("placement"),
		mg: margenDe(rot), para: paraDe(m.prop(rot, "para")),
	}
	if r.lugar == "" {
		r.lugar = "left"
	}
	if v, ok := rot.medida("reserve"); ok && v >= 0 {
		r.reserva, r.hayReserva = v, true
	}
	r.parrafos = m.parrafosDeValor(m.prop(rot, "value"), letraDe(m.prop(rot, "font"), letra), r.para.hAlign)
	if strings.TrimSpace(textoLlano(r.parrafos)) == "" {
		r.parrafos = nil
		r.ocupa = r.hayReserva
	}
	return r
}

// campoMaqXFA es un campo mientras se maqueta.
type campoMaqXFA struct {
	m       *maquetadorXFA
	n       *nodoFormaXFA
	tipo    string // el control: textEdit, checkButton, choiceList…
	ui      *nodoXML
	letra   letraXFA
	para    paraXFA
	mg      margenXFA // del campo
	mgUI    margenXFA // del control
	rot     rotuloXFA
	valor   []parrafoXFA
	varias  bool    // texto de varias líneas
	lado    float64 // casilla: lado del cuadro
	peine   int     // texto en casillas: cuántas
	elegida int     // lista abierta: la opción elegida, o -1
	abierta bool
}

// controlDe es el control de un campo: el primer hijo de su <ui>.
func (m *maquetadorXFA) controlDe(t *nodoXML) (string, *nodoXML) {
	if ui := m.prop(t, "ui"); ui != nil {
		for _, h := range ui.elementos("") {
			switch h.local() {
			case "picture", "extras":
				continue
			case "defaultUi":
				return "textEdit", m.res(h)
			}
			return h.local(), m.res(h)
		}
	}
	return "textEdit", nil
}

func (m *maquetadorXFA) nuevoCampo(n *nodoFormaXFA) *campoMaqXFA {
	t := n.t
	c := &campoMaqXFA{m: m, n: n, elegida: -1}
	c.letra = letraDe(m.prop(t, "font"), m.letraBase())
	c.para = paraDe(m.prop(t, "para"))
	c.mg = margenDe(t)
	c.tipo, c.ui = m.controlDe(t)
	c.mgUI = margenDe(c.ui)
	c.rot = m.rotuloDe(t, c.letra)
	switch c.tipo {
	case "button":
		c.rot.lugar = "todo"
	case "checkButton":
		c.lado = 10
		if v, ok := c.ui.medida("size"); ok && v > 0 {
			c.lado = v
		}
	case "choiceList":
		c.valorDeLista()
	case "passwordEdit":
		c.valor = parrafosPlanos(strings.Repeat("*", len([]rune(n.valor))), c.letra, c.para.hAlign)
	case "signature", "barcode", "imageEdit":
	default:
		c.valorDeTexto()
	}
	return c
}

func (c *campoMaqXFA) valorDeTexto() {
	n := c.n
	if c.ui != nil {
		c.varias = c.ui.attr("multiLine") == "1"
		if peine := c.ui.primero("comb"); peine != nil {
			c.peine, _ = strconv.Atoi(peine.attr("numberOfCells"))
			if c.peine <= 0 {
				if v := c.m.prop(n.t, "value"); v != nil {
					if t := v.primero("text"); t != nil {
						c.peine, _ = strconv.Atoi(t.attr("maxChars"))
					}
				}
			}
			c.peine = min(max(c.peine, 0), maxPeineXFA)
		}
	}
	if n.rico != nil {
		c.valor = parrafosDeExData(n.rico, c.letra, c.para.hAlign)
		c.varias = true
		return
	}
	c.valor = parrafosPlanos(n.valor, c.letra, c.para.hAlign)
}

// valorDeLista enseña la opción por su texto. Una lista abierta enseña todas,
// con la elegida resaltada.
func (c *campoMaqXFA) valorDeLista() {
	lista := campoXFA{Tipo: CampoTexto}
	lista.segunSuControl(c.m.prop(c.n.t, "ui"))
	lista.segunSusListas(c.n.t)
	visible := lista.visible(c.n.valor)
	if lista.Tipo != CampoLista {
		c.valor = parrafosPlanos(visible, c.letra, c.para.hAlign)
		return
	}
	c.abierta = true
	for i, o := range lista.Opciones {
		c.valor = append(c.valor, parrafosPlanos(o, c.letra, c.para.hAlign)[0])
		if o == visible && c.elegida < 0 {
			c.elegida = i
		}
	}
}

// marcado dice si una casilla o un botón de opción está marcado.
func (c *campoMaqXFA) marcado() bool {
	n := c.n
	if n.grupo != nil {
		return n.grupo.valor != "" && n.grupo.valor == valorDeRadioXFA(n.t, n.indice)
	}
	casilla := campoXFA{Tipo: CampoCasilla, si: "1", no: "0"}
	casilla.segunSusListas(n.t)
	return casilla.visible(n.valor) != ""
}

// valorNatural es lo que ocupa el valor (con los márgenes del control) si se
// parte a `ancho` puntos (sin partir si no es positivo).
func (c *campoMaqXFA) valorNatural(ancho float64) (float64, float64) {
	switch c.tipo {
	case "checkButton":
		return c.lado + c.mgUI.izq + c.mgUI.der, c.lado + c.mgUI.arr + c.mgUI.abj
	case "button", "signature", "barcode", "imageEdit":
		return 0, 0
	}
	limite := 0.0
	if c.varias && ancho > 0 {
		limite = ancho - c.mgUI.izq - c.mgUI.der - c.para.izq - c.para.der
	}
	b := partirXFA(c.valor, limite, c.para.interlineado)
	return b.ancho + c.mgUI.izq + c.mgUI.der + c.para.izq + c.para.der,
		b.alto + c.mgUI.arr + c.mgUI.abj + c.para.arr + c.para.abj
}

func (c *campoMaqXFA) rotuloNatural() (float64, float64) {
	if !c.rot.ocupa || len(c.rot.parrafos) == 0 {
		return 0, 0
	}
	b := partirXFA(c.rot.parrafos, 0, c.rot.para.interlineado)
	return b.ancho + c.rot.mg.izq + c.rot.mg.der + c.rot.para.izq + c.rot.para.der,
		b.alto + c.rot.mg.arr + c.rot.mg.abj + c.rot.para.arr + c.rot.para.abj
}

func (c *campoMaqXFA) aLoAncho() bool {
	switch c.rot.lugar {
	case "top", "bottom", "todo":
		return false
	}
	return true
}

func (c *campoMaqXFA) reserva(rw, rh float64) float64 {
	switch {
	case !c.rot.ocupa || c.rot.lugar == "todo":
		return 0
	case c.rot.hayReserva:
		return c.rot.reserva
	case c.aLoAncho():
		return rw
	}
	return rh
}

// regiones parte el campo en el sitio del rótulo y el del control.
func (c *campoMaqXFA) regiones(w, h, res float64) (rectXFA, rectXFA) {
	in := rectXFA{0, 0, w, h}.menos(c.mg)
	if c.aLoAncho() {
		res = math.Min(res, in.w)
	} else {
		res = math.Min(res, in.h)
	}
	switch c.rot.lugar {
	case "todo":
		return in, in
	case "right":
		return rectXFA{in.x + in.w - res, in.y, res, in.h}, rectXFA{in.x, in.y, in.w - res, in.h}
	case "top":
		return rectXFA{in.x, in.y, in.w, res}, rectXFA{in.x, in.y + res, in.w, in.h - res}
	case "bottom":
		return rectXFA{in.x, in.y + in.h - res, in.w, res}, rectXFA{in.x, in.y, in.w, in.h - res}
	}
	return rectXFA{in.x, in.y, res, in.h}, rectXFA{in.x + res, in.y, in.w - res, in.h}
}

// cajaCampo maqueta un <field>: el ancho primero (el declarado o el natural),
// luego el alto, que puede depender de cuántas líneas salgan a ese ancho.
func (m *maquetadorXFA) cajaCampo(n *nodoFormaXFA, fw, fh float64) cajaXFA {
	c := m.nuevoCampo(n)
	d := dimDe(n.t, fw, fh)
	rw, rh := c.rotuloNatural()
	res := c.reserva(rw, rh)
	vw, _ := c.valorNatural(0)
	natW := math.Max(rw, vw)
	if c.aLoAncho() {
		natW = res + vw
	}
	w := d.ancho(natW + c.mg.izq + c.mg.der)
	anchoControl := w - c.mg.izq - c.mg.der
	if c.aLoAncho() {
		anchoControl -= res
	}
	_, vh := c.valorNatural(anchoControl)
	natH := res + vh
	if c.aLoAncho() {
		natH = math.Max(rh, vh)
	}
	h := d.alto(natH + c.mg.arr + c.mg.abj)

	var l lapizXFA
	if b, ok := m.bordeDe(m.prop(n.t, "border")); ok {
		b.dibujar(&l, 0, 0, w, h)
	}
	rot, ctl := c.regiones(w, h, res)
	if c.tipo != "checkButton" {
		if b, ok := m.bordeDe(m.prop(c.ui, "border")); ok {
			b.dibujar(&l, ctl.x, ctl.y, ctl.w, ctl.h)
		}
	}
	c.dibujarRotulo(&l, rot)
	c.dibujarValor(&l, ctl)
	return cajaXFA{w: w, h: h, c: l.b.Bytes()}
}

func (c *campoMaqXFA) dibujarRotulo(l *lapizXFA, r rectXFA) {
	if !c.rot.visible || len(c.rot.parrafos) == 0 {
		return
	}
	in := r.menos(c.rot.mg).menosPara(c.rot.para)
	b := partirXFA(c.rot.parrafos, in.w, c.rot.para.interlineado)
	b.dibujar(c.m, l, in.x, in.y, in.w, in.h, c.rot.para.vAlign)
}

func (c *campoMaqXFA) dibujarValor(l *lapizXFA, ctl rectXFA) {
	switch c.tipo {
	case "checkButton":
		c.dibujarCasilla(l, ctl)
		return
	case "button", "signature", "barcode":
		return
	case "imageEdit":
		c.m.imagenEn(l, c.n.valor, "fit", ctl.menos(c.mgUI))
		return
	}
	in := ctl.menos(c.mgUI)
	l.recortar(in.x, in.y, in.w, in.h)
	if c.peine > 0 {
		c.dibujarPeine(l, in)
	} else {
		in = in.menosPara(c.para)
		limite := 0.0
		if c.varias {
			limite = in.w
		}
		b := partirXFA(c.valor, limite, c.para.interlineado)
		if c.abierta && c.elegida >= 0 && c.elegida < len(b.lineas) {
			y := in.y
			for _, ln := range b.lineas[:c.elegida] {
				y += ln.alto
			}
			l.relleno([3]float64{0.78, 0.85, 0.96})
			l.rect(in.x, y, in.w, b.lineas[c.elegida].alto)
			l.op("f")
		}
		b.dibujar(c.m, l, in.x, in.y, in.w, in.h, c.para.vAlign)
	}
	l.op("Q")
}

// dibujarPeine reparte las letras en `peine` casillas iguales, cada una centrada.
func (c *campoMaqXFA) dibujarPeine(l *lapizXFA, in rectXFA) {
	letras := []rune(textoLlano(c.valor))
	celda := in.w / float64(c.peine)
	muestra := partirXFA(parrafosPlanos("X", c.letra, 'l'), 0, c.para.interlineado)
	y := in.y
	switch c.para.vAlign {
	case 'm':
		y += (in.h - muestra.alto) / 2
	case 'b':
		y += in.h - muestra.alto
	}
	base := y + muestra.lineas[0].subida
	for i, r := range letras {
		if i >= c.peine {
			break
		}
		s := string(r)
		c.m.escribirTexto(l, c.letra, in.x+celda*float64(i)+(celda-c.letra.ancho(s))/2, base, s)
	}
}

// dibujarCasilla pinta el cuadro (o el círculo) y, si está marcada, su marca.
func (c *campoMaqXFA) dibujarCasilla(l *lapizXFA, ctl rectXFA) {
	in := ctl.menos(c.mgUI)
	s := math.Min(c.lado, math.Min(in.w, in.h))
	if s <= 0 {
		return
	}
	x, y := in.x, in.y
	switch c.para.hAlign {
	case 'c':
		x += (in.w - s) / 2
	case 'r':
		x += in.w - s
	}
	v := c.para.vAlign
	if !c.para.hayVAlign {
		v = 'm'
	}
	switch v {
	case 'm':
		y += (in.h - s) / 2
	case 'b':
		y += in.h - s
	}
	redonda := c.ui.attr("shape") == "round"
	b, ok := c.m.bordeDe(c.m.prop(c.ui, "border"))
	if c.m.prop(c.ui, "border") == nil {
		b, ok = c.m.bordeDe(&nodoXML{nombre: "border"})
	}
	if ok {
		if redonda {
			b.circulo(l, x+s/2, y+s/2, s/2)
		} else {
			b.dibujar(l, x, y, s, s)
		}
	}
	if !c.marcado() {
		return
	}
	marca := c.ui.attr("mark")
	if marca == "" || marca == "default" {
		marca = "check"
		if redonda {
			marca = "circle"
		}
	}
	marcaXFA(l, marca, x, y, s, c.letra.color)
}

// circulo es el borde de un botón de opción: fondo y primer lado.
func (b bordeXFA) circulo(l *lapizXFA, cx, cy, r float64) {
	if b.hayFondo {
		b.fondo.pintar(l, func() {
			l.arco(cx, cy, r, r, 0, 360, false)
			l.op("h")
		}, cx-r, cy-r, 2*r, 2*r)
	}
	lado := b.lados[0]
	if lado.visible && lado.grosor > 0 {
		l.trazo(lado.color, lado.grosor)
		l.op(guiones(lado.trazo, lado.grosor))
		r = math.Max(0, r-lado.grosor/2)
		l.arco(cx, cy, r, r, 0, 360, false)
		l.op("h S")
	}
}

// marcaXFA pinta la marca de una casilla de lado s con la esquina en (x, y).
func marcaXFA(l *lapizXFA, marca string, x, y, s float64, c [3]float64) {
	cx, cy := x+s/2, y+s/2
	switch marca {
	case "cross":
		l.trazo(c, s*0.1)
		l.op("[] 0 d")
		l.mover(x+s*0.25, y+s*0.25)
		l.linea(x+s*0.75, y+s*0.75)
		l.mover(x+s*0.75, y+s*0.25)
		l.linea(x+s*0.25, y+s*0.75)
		l.op("S")
	case "circle":
		l.relleno(c)
		l.arco(cx, cy, s*0.25, s*0.25, 0, 360, false)
		l.op("h f")
	case "square":
		l.relleno(c)
		l.rect(x+s*0.25, y+s*0.25, s*0.5, s*0.5)
		l.op("f")
	case "diamond", "star":
		l.relleno(c)
		l.mover(cx, y+s*0.2)
		l.linea(x+s*0.8, cy)
		l.linea(cx, y+s*0.8)
		l.linea(x+s*0.2, cy)
		l.op("h f")
	default: // check
		l.trazo(c, s*0.12)
		l.op("[] 0 d 1 J 1 j")
		l.mover(x+s*0.22, y+s*0.52)
		l.linea(x+s*0.42, y+s*0.74)
		l.linea(x+s*0.8, y+s*0.26)
		l.op("S 0 J 0 j")
	}
}

// arco es un trozo de elipse en (cx, cy) desde `inicio` y `barrido` grados, en
// sentido contrario a las agujas del reloj, en Béziers de un cuarto como mucho.
// `porCentro` lo cierra como un quesito.
func (l *lapizXFA) arco(cx, cy, rx, ry, inicio, barrido float64, porCentro bool) {
	barrido = math.Max(-360, math.Min(360, barrido))
	tramos := int(math.Ceil(math.Abs(barrido) / 90))
	if tramos == 0 {
		return
	}
	paso := barrido / float64(tramos) * math.Pi / 180
	a := inicio * math.Pi / 180
	k := 4.0 / 3 * math.Tan(paso/4)
	punto := func(a float64) (float64, float64) { return cx + rx*math.Cos(a), cy - ry*math.Sin(a) }
	x0, y0 := punto(a)
	if porCentro {
		l.mover(cx, cy)
		l.linea(x0, y0)
	} else {
		l.mover(x0, y0)
	}
	for range tramos {
		a1 := a + paso
		x3, y3 := punto(a1)
		l.curva(cx+rx*(math.Cos(a)-k*math.Sin(a)), cy-ry*(math.Sin(a)+k*math.Cos(a)),
			cx+rx*(math.Cos(a1)+k*math.Sin(a1)), cy-ry*(math.Sin(a1)-k*math.Cos(a1)), x3, y3)
		a = a1
	}
	if porCentro {
		l.op("h")
	}
}

// --- Dibujos -----------------------------------------------------------------

// cajaDibujo maqueta un <draw>: una figura o un texto.
func (m *maquetadorXFA) cajaDibujo(n *nodoFormaXFA, fw, fh float64) cajaXFA {
	t := n.t
	d := dimDe(t, fw, fh)
	mg := margenDe(t)
	v := m.prop(t, "value")
	var l lapizXFA
	if v != nil {
		if hs := v.elementos(""); len(hs) > 0 {
			switch fig := m.res(hs[0]); fig.local() {
			case "rectangle", "line", "arc", "image":
				w, h := d.ancho(mg.izq+mg.der), d.alto(mg.arr+mg.abj)
				if b, ok := m.bordeDe(m.prop(t, "border")); ok {
					b.dibujar(&l, 0, 0, w, h)
				}
				m.figura(&l, fig, rectXFA{0, 0, w, h}.menos(mg))
				return cajaXFA{w: w, h: h, c: l.b.Bytes()}
			}
		}
	}
	letra := letraDe(m.prop(t, "font"), m.letraBase())
	para := paraDe(m.prop(t, "para"))
	extraW := mg.izq + mg.der + para.izq + para.der
	extraH := mg.arr + mg.abj + para.arr + para.abj
	limite := d.maxW
	if d.hayW {
		limite = d.w
	}
	b := partirXFA(m.parrafosDeValor(v, letra, para.hAlign), limite-extraW, para.interlineado)
	w, h := d.ancho(b.ancho+extraW), d.alto(b.alto+extraH)
	if bd, ok := m.bordeDe(m.prop(t, "border")); ok {
		bd.dibujar(&l, 0, 0, w, h)
	}
	b.dibujar(m, &l, mg.izq+para.izq, mg.arr+para.arr, w-extraW, h-extraH, para.vAlign)
	return cajaXFA{w: w, h: h, c: l.b.Bytes()}
}

// figura pinta un <rectangle>, <line>, <arc> o <image> en `in`.
func (m *maquetadorXFA) figura(l *lapizXFA, fig *nodoXML, in rectXFA) {
	switch fig.local() {
	case "rectangle":
		if b, ok := m.bordeDe(fig); ok {
			b.dibujar(l, in.x, in.y, in.w, in.h)
		}
	case "line":
		lado := ladoDe(fig.primero("edge"))
		if !lado.visible || lado.grosor <= 0 {
			return
		}
		y0, y1 := in.y, in.y+in.h
		if fig.attr("slope") == "/" {
			y0, y1 = y1, y0
		}
		l.trazo(lado.color, lado.grosor)
		l.op(guiones(lado.trazo, lado.grosor))
		l.mover(in.x, y0)
		l.linea(in.x+in.w, y1)
		l.op("S")
	case "arc":
		m.arcoXFA(l, fig, in)
	case "image":
		aspecto := fig.attr("aspect")
		if aspecto == "" {
			aspecto = "fit"
		}
		if strings.TrimSpace(fig.contenido()) == "" && fig.attr("href") != "" {
			m.imagenCrudaEn(l, m.porHrefSeguro(fig.attr("href")), aspecto, in)
			return
		}
		m.imagenEn(l, fig.contenido(), aspecto, in)
	}
}

// porHrefSeguro es el fichero de una imagen que la plantilla pide por `href`, o
// nada si el documento no la guarda.
func (m *maquetadorXFA) porHrefSeguro(href string) []byte {
	if m.porHref == nil {
		return nil
	}
	return m.porHref(href)
}

func (m *maquetadorXFA) arcoXFA(l *lapizXFA, fig *nodoXML, in rectXFA) {
	angulo := func(nombre string, def float64) float64 {
		v, err := strconv.ParseFloat(strings.TrimSpace(fig.attr(nombre)), 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return def
		}
		return math.Mod(v, 720)
	}
	inicio, barrido := angulo("startAngle", 0), angulo("sweepAngle", 360)
	rx, ry := in.w/2, in.h/2
	cx, cy := in.x+rx, in.y+ry
	if fig.attr("circular") == "1" {
		rx = math.Min(rx, ry)
		ry = rx
	}
	completo := math.Abs(barrido) >= 360
	if f, ok := m.rellenoDe(fig.primero("fill")); ok {
		f.pintar(l, func() {
			l.arco(cx, cy, rx, ry, inicio, barrido, !completo)
			l.op("h")
		}, cx-rx, cy-ry, 2*rx, 2*ry)
	}
	lado := ladoDe(fig.primero("edge"))
	if lado.visible && lado.grosor > 0 {
		l.trazo(lado.color, lado.grosor)
		l.op(guiones(lado.trazo, lado.grosor))
		l.arco(cx, cy, rx, ry, inicio, barrido, false)
		if completo {
			l.op("h")
		}
		l.op("S")
	}
}

// --- Imágenes ----------------------------------------------------------------

// imagenEn pinta una imagen en base64 dentro de `in` según su `aspect`.
func (m *maquetadorXFA) imagenEn(l *lapizXFA, datos, aspecto string, in rectXFA) {
	m.imagenCrudaEn(l, base64XFA(datos), aspecto, in)
}

// imagenCrudaEn pinta el fichero de una imagen dentro de `in` según su `aspect`.
func (m *maquetadorXFA) imagenCrudaEn(l *lapizXFA, crudo []byte, aspecto string, in rectXFA) {
	nombre, iw, ih, ok := m.imagen(crudo)
	if !ok {
		return
	}
	fw, fh := float64(iw), float64(ih)
	x, y, w, h := in.x, in.y, in.w, in.h
	switch aspecto {
	case "none":
	case "actual":
		w, h = fw, fh
	case "width":
		h = w * fh / fw
	case "height":
		w = h * fw / fh
	default:
		s := math.Min(in.w/fw, in.h/fh)
		w, h = fw*s, fh*s
		x, y = x+(in.w-w)/2, y+(in.h-h)/2
	}
	if w <= 0 || h <= 0 {
		return
	}
	l.op("q")
	l.nums(w, 0, 0, -h, x, y+h)
	l.op("cm")
	l.op("/" + nombre + " Do")
	l.op("Q")
}

// base64XFA decodifica una imagen en base64, con o sin relleno y con los saltos
// de línea que trae la plantilla. Nil si no es base64.
func base64XFA(datos string) []byte {
	limpio := strings.Map(func(r rune) rune {
		switch r {
		case ' ', '\n', '\r', '\t':
			return -1
		}
		return r
	}, datos)
	if limpio == "" {
		return nil
	}
	crudo, err := base64.StdEncoding.DecodeString(limpio)
	if err != nil {
		if crudo, err = base64.RawStdEncoding.DecodeString(strings.TrimRight(limpio, "=")); err != nil {
			return nil
		}
	}
	return crudo
}

// imagen decodifica el fichero de una imagen y la guarda para las páginas. Se
// mira su tamaño ANTES de decodificarla: una cabecera que promete cien mil por
// cien mil píxeles no llega a pedir la memoria.
func (m *maquetadorXFA) imagen(crudo []byte) (string, int, int, bool) {
	if len(crudo) == 0 {
		return "", 0, 0, false
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(crudo))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxLadoImagenXFA || cfg.Height > maxLadoImagenXFA ||
		m.pixeles+cfg.Width*cfg.Height > maxPixelesXFA {
		return "", 0, 0, false
	}
	img, _, err := image.Decode(bytes.NewReader(crudo))
	if err != nil {
		return "", 0, 0, false
	}
	m.pixeles += cfg.Width * cfg.Height
	m.imagenes = append(m.imagenes, flujoDeImagenXFA(img))
	return "XI" + strconv.Itoa(len(m.imagenes)-1), cfg.Width, cfg.Height, true
}

// flujoDeImagenXFA es la imagen como XObject: RGB de 8 bits y, si tiene
// transparencia, su máscara suave.
func flujoDeImagenXFA(img image.Image) *pdfStream {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	rgb := make([]byte, 0, w*h*3)
	alfa := make([]byte, 0, w*h)
	opaca := true
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c, _ := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			rgb = append(rgb, c.R, c.G, c.B)
			alfa = append(alfa, c.A)
			opaca = opaca && c.A == 0xFF
		}
	}
	dict := pdfDict{
		"Type": pdfName("XObject"), "Subtype": pdfName("Image"), "Width": int64(w), "Height": int64(h),
		"ColorSpace": pdfName("DeviceRGB"), "BitsPerComponent": int64(8),
	}
	if !opaca {
		dict["SMask"] = &pdfStream{Dict: pdfDict{
			"Type": pdfName("XObject"), "Subtype": pdfName("Image"), "Width": int64(w), "Height": int64(h),
			"ColorSpace": pdfName("DeviceGray"), "BitsPerComponent": int64(8),
		}, Raw: alfa, sinCifrar: true}
	}
	return &pdfStream{Dict: dict, Raw: rgb, sinCifrar: true}
}
