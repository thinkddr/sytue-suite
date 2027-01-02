// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Las piezas con las que se PINTA un formulario XFA dinámico: medidas, colores,
// bordes, letras y párrafos. El maquetador (`pdfxfamaqueta.go`) decide dónde va
// cada cosa; aquí se escribe en un flujo de contenido de PDF corriente, con las
// fuentes estándar, para que lo pinte el mismo intérprete que pinta el resto.
//
// Todo se escribe en coordenadas de XFA: origen arriba a la izquierda y la y
// hacia abajo, en puntos. Quien coloca una caja en la página le pone delante la
// matriz que da la vuelta al eje (`1 0 0 -1 x y cm`), y por eso el texto lleva
// su propia matriz invertida (`1 0 0 -1 x y Tm`): dos inversiones, letra derecha.
package pdf

import (
	"bytes"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"git.sytue.eu/sytue/one/apps/nucleo/pdffuente"
)

const (
	// maxMedidaXFA acota cualquier medida que venga del fichero: 200 pulgadas, más
	// que el pliego más grande, y un número que no desborda nada al sumarse.
	maxMedidaXFA = 14_400.0
	// maxRunasXFA es el texto más largo que se maqueta de un solo objeto.
	maxRunasXFA = 20_000
	// maxLetraXFA es el cuerpo de letra más grande que se admite, en puntos.
	maxLetraXFA = 300.0
)

// --- Medidas y colores -------------------------------------------------------

// unidadesXFA son las unidades de una medida de XFA (§2.4), en puntos.
var unidadesXFA = []struct {
	sufijo string
	puntos float64
}{{"in", 72}, {"cm", 72 / 2.54}, {"mm", 72 / 25.4}, {"pt", 1}, {"mp", 0.001}}

// medidaXFA lee «8.5in», «215.9mm» o «10pt». Sin unidad vale `porDefecto` puntos
// por unidad: pulgadas en las medidas, puntos en los cuerpos de letra. Lo que no
// se entiende es «no está», y lo enorme se acota.
func medidaXFA(s string, porDefecto float64) (float64, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	factor := porDefecto
	for _, u := range unidadesXFA {
		if before, ok := strings.CutSuffix(s, u.sufijo); ok {
			factor, s = u.puntos, strings.TrimSpace(before)
			break
		}
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return math.Max(-maxMedidaXFA, math.Min(maxMedidaXFA, v*factor)), true
}

// medida lee el atributo `nombre` como medida en pulgadas por defecto.
func (n *nodoXML) medida(nombre string) (float64, bool) {
	if n == nil {
		return 0, false
	}
	return medidaXFA(n.attr(nombre), 72)
}

// medidaO es la medida o `def` si no está.
func (n *nodoXML) medidaO(nombre string, def float64) float64 {
	if v, ok := n.medida(nombre); ok {
		return v
	}
	return def
}

// colorXFA lee el <color value="r,g,b"> de `n` (0-255 por componente).
func colorXFA(n *nodoXML, def [3]float64) [3]float64 {
	if n == nil {
		return def
	}
	c := n.primero("color")
	if c == nil {
		return def
	}
	partes := strings.Split(c.attr("value"), ",")
	if len(partes) != 3 {
		return def
	}
	var out [3]float64
	for i, p := range partes {
		v, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil {
			return def
		}
		out[i] = float64(min(max(v, 0), 255)) / 255
	}
	return out
}

// margenXFA son los cuatro márgenes interiores de un <margin>.
type margenXFA struct{ arr, der, abj, izq float64 }

func margenDe(n *nodoXML) margenXFA {
	if n == nil {
		return margenXFA{}
	}
	mg := n.primero("margin")
	if mg == nil {
		return margenXFA{}
	}
	return margenXFA{
		arr: math.Max(0, mg.medidaO("topInset", 0)), der: math.Max(0, mg.medidaO("rightInset", 0)),
		abj: math.Max(0, mg.medidaO("bottomInset", 0)), izq: math.Max(0, mg.medidaO("leftInset", 0)),
	}
}

// --- El lápiz ----------------------------------------------------------------

// lapizXFA escribe un flujo de contenido en coordenadas de XFA.
type lapizXFA struct{ b bytes.Buffer }

func (l *lapizXFA) nums(vs ...float64) {
	for _, v := range vs {
		l.b.WriteString(num(v))
		l.b.WriteByte(' ')
	}
}

func (l *lapizXFA) op(s string) {
	l.b.WriteString(s)
	l.b.WriteByte('\n')
}

func (l *lapizXFA) relleno(c [3]float64) {
	l.nums(c[0], c[1], c[2])
	l.op("rg")
}

func (l *lapizXFA) trazo(c [3]float64, grosor float64) {
	l.nums(c[0], c[1], c[2])
	l.op("RG")
	l.nums(grosor)
	l.op("w")
}

func (l *lapizXFA) rect(x, y, w, h float64) {
	l.nums(x, y, w, h)
	l.op("re")
}

func (l *lapizXFA) mover(x, y float64) {
	l.nums(x, y)
	l.op("m")
}

func (l *lapizXFA) linea(x, y float64) {
	l.nums(x, y)
	l.op("l")
}

func (l *lapizXFA) curva(x1, y1, x2, y2, x3, y3 float64) {
	l.nums(x1, y1, x2, y2, x3, y3)
	l.op("c")
}

// rectRedondo es un rectángulo con las esquinas de radio r.
func (l *lapizXFA) rectRedondo(x, y, w, h, r float64) {
	r = math.Min(r, math.Min(w, h)/2)
	if r <= 0 {
		l.rect(x, y, w, h)
		return
	}
	const k = 0.5523 // aproximación de un cuarto de círculo con una Bézier
	l.mover(x+r, y)
	l.linea(x+w-r, y)
	l.curva(x+w-r+k*r, y, x+w, y+r-k*r, x+w, y+r)
	l.linea(x+w, y+h-r)
	l.curva(x+w, y+h-r+k*r, x+w-r+k*r, y+h, x+w-r, y+h)
	l.linea(x+r, y+h)
	l.curva(x+r-k*r, y+h, x, y+h-r+k*r, x, y+h-r)
	l.linea(x, y+r)
	l.curva(x, y+r-k*r, x+r-k*r, y, x+r, y)
	l.op("h")
}

// incrustar pone el contenido de otra caja con su esquina en (x, y).
func (l *lapizXFA) incrustar(c []byte, x, y float64) {
	if len(c) == 0 {
		return
	}
	l.op("q")
	if x != 0 || y != 0 {
		l.nums(1, 0, 0, 1, x, y)
		l.op("cm")
	}
	l.b.Write(c)
	l.op("Q")
}

// recortar abre un `q` con el recorte al rectángulo; lo cierra quien lo pide.
func (l *lapizXFA) recortar(x, y, w, h float64) {
	l.op("q")
	l.rect(x, y, math.Max(0, w), math.Max(0, h))
	l.op("W n")
}

// --- Bordes ------------------------------------------------------------------

// ladoXFA es un <edge>: un lado de un borde.
type ladoXFA struct {
	visible bool
	grosor  float64
	color   [3]float64
	trazo   string
}

// bordeXFA es un <border> (o la figura de un <rectangle>) ya leído.
type bordeXFA struct {
	lados    [4]ladoXFA // arriba, derecha, abajo, izquierda
	radio    float64
	fondo    rellenoXFA
	hayFondo bool
	// mano es el `hand`: dónde va el trazo respecto del borde de la caja.
	// "even" (el de omisión) lo centra, "right" lo mete dentro y "left" lo
	// saca fuera, como quien lo recorre en el sentido de las agujas del reloj.
	mano string
}

// fuera es lo que un lado de grosor g sale de la caja según la mano.
func (b bordeXFA) fuera(g float64) float64 {
	switch b.mano {
	case "right":
		return 0
	case "left":
		return g
	}
	return g / 2
}

func ladoDe(e *nodoXML) ladoXFA {
	if e == nil {
		return ladoXFA{visible: true, grosor: 0.5}
	}
	return ladoXFA{
		visible: e.attr("presence") == "" || e.attr("presence") == "visible",
		grosor:  math.Min(20, math.Max(0, e.medidaO("thickness", 0.5))),
		color:   colorXFA(e, [3]float64{}),
		trazo:   e.attr("stroke"),
	}
}

// bordeDe lee un <border> o un <rectangle>. Sin <edge>, los cuatro lados son el
// de por defecto (medio punto, negro); con menos de cuatro, el último se repite.
func (m *maquetadorXFA) bordeDe(b *nodoXML) (bordeXFA, bool) {
	if b == nil || b.attr("presence") == "hidden" || b.attr("presence") == "invisible" {
		return bordeXFA{}, false
	}
	var out bordeXFA
	lados := b.elementos("edge")
	for i := range out.lados {
		var e *nodoXML
		if len(lados) > 0 {
			e = lados[min(i, len(lados)-1)]
		}
		out.lados[i] = ladoDe(e)
	}
	if c := b.primero("corner"); c != nil {
		out.radio = math.Min(maxMedidaXFA, math.Max(0, c.medidaO("radius", 0)))
	}
	out.fondo, out.hayFondo = m.rellenoDe(b.primero("fill"))
	out.mano = b.attr("hand")
	return out, true
}

// --- Rellenos ----------------------------------------------------------------

// rellenoXFA es un <fill>: un color liso, o un degradado, una trama o un
// punteado que va del color del propio <fill> —blanco si no lo trae— al de su
// hijo <linear>, <radial>, <pattern> o <stipple> —negro si no lo trae—. Así lo
// pinta PDFium: `<fill><linear><color value="0,128,0"/></linear></fill>` va de
// blanco a verde hacia la derecha, y una trama son líneas del color del hijo
// sobre el del <fill>.
type rellenoXFA struct {
	tipo, sub string // "linear", "radial" o "pattern", y su `type`; "" es liso
	c0, c1    [3]float64
	m         *maquetadorXFA
}

func (m *maquetadorXFA) rellenoDe(f *nodoXML) (rellenoXFA, bool) {
	if f == nil || f.attr("presence") == "hidden" || f.attr("presence") == "invisible" {
		return rellenoXFA{}, false
	}
	r := rellenoXFA{c0: colorXFA(f, [3]float64{1, 1, 1}), m: m}
	for _, tipo := range [...]string{"linear", "radial", "pattern", "stipple"} {
		h := f.primero(tipo)
		if h == nil {
			continue
		}
		c1 := colorXFA(h, [3]float64{})
		if tipo == "stipple" {
			// Un punteado es la mezcla de los dos colores en la proporción de
			// `rate`, que es la parte del segundo: 50 si no lo dice.
			t := 0.5
			if v, err := strconv.Atoi(strings.TrimSpace(h.attr("rate"))); err == nil {
				t = float64(min(max(v, 0), 100)) / 100
			}
			for i := range r.c0 {
				r.c0[i] += (c1[i] - r.c0[i]) * t
			}
			break
		}
		r.tipo, r.sub, r.c1 = tipo, h.attr("type"), c1
		break
	}
	return r, true
}

// separacionTramaXFA es la distancia entre las líneas de una trama, en
// horizontal también para las diagonales: la de PDFium a escala 1.
const separacionTramaXFA = 8

// pintar rellena lo que traza `camino`, que cabe en la caja (x, y, w, h): un
// degradado se estira a la caja y una trama se recorta a la figura.
func (r rellenoXFA) pintar(l *lapizXFA, camino func(), x, y, w, h float64) {
	if w > 0 && h > 0 {
		switch r.tipo {
		case "linear", "radial":
			if nombre := r.m.sombra(r); nombre != "" {
				l.op("q")
				camino()
				l.op("W n")
				if r.tipo == "linear" {
					l.nums(w, 0, 0, h, x, y)
				} else {
					l.nums(w/2, 0, 0, h/2, x+w/2, y+h/2)
				}
				l.op("cm")
				l.op("/" + nombre + " sh")
				l.op("Q")
				return
			}
		case "pattern":
			l.op("q")
			camino()
			l.op("W n")
			l.relleno(r.c0)
			l.rect(x, y, w, h)
			l.op("f")
			r.trama(l, x, y, w, h)
			l.op("Q")
			return
		}
	}
	l.relleno(r.c0)
	camino()
	l.op("f")
}

// trama traza las líneas de un <pattern> sobre la caja: `crossHatch` (la de
// omisión) son horizontales y verticales, y `crossDiagonal`, las dos
// diagonales. Un `\` es `diagonalLeft` y un `/`, `diagonalRight`.
func (r rellenoXFA) trama(l *lapizXFA, x, y, w, h float64) {
	const paso = separacionTramaXFA
	rectas := r.sub == "horizontal" || r.sub == "vertical" || r.sub == "crossHatch" || r.sub == ""
	grosor := 1.0
	if !rectas {
		grosor = math.Sqrt2 / 2 // la misma tinta por línea que una recta de un punto
	}
	l.trazo(r.c1, grosor)
	l.op("[] 0 d")
	// Una caja enorme no lleva miles de líneas: a partir de ahí, se espacian.
	n := (w + h) / paso
	sep := paso * math.Max(1, n/maxLineasTramaXFA)
	if r.sub == "horizontal" || r.sub == "crossHatch" || r.sub == "" {
		for v := 0.0; v <= h; v += sep {
			l.mover(x, y+v)
			l.linea(x+w, y+v)
		}
	}
	if r.sub == "vertical" || r.sub == "crossHatch" || r.sub == "" {
		for v := 0.0; v <= w; v += sep {
			l.mover(x+v, y)
			l.linea(x+v, y+h)
		}
	}
	if r.sub == "diagonalLeft" || r.sub == "crossDiagonal" {
		for v := -h; v <= w; v += sep {
			l.mover(x+v, y)
			l.linea(x+v+h, y+h)
		}
	}
	if r.sub == "diagonalRight" || r.sub == "crossDiagonal" {
		for v := -h; v <= w; v += sep {
			l.mover(x+v, y+h)
			l.linea(x+v+h, y)
		}
	}
	l.op("S")
}

// maxLineasTramaXFA acota las líneas de una trama.
const maxLineasTramaXFA = 400

// sombra registra el degradado de un relleno y devuelve su nombre de recurso.
// Va en una caja de lado 1 —la recta de 0 a 1, o el círculo de radio 1— y el
// contenido lo estira a la de la figura, así que dos rellenos con los mismos
// colores comparten uno. Vacío si ya hay demasiados.
func (m *maquetadorXFA) sombra(r rellenoXFA) string {
	if m == nil {
		return ""
	}
	clave := fmt.Sprint(r.tipo, r.sub, r.c0, r.c1)
	if n, ok := m.sombraDe[clave]; ok {
		return n
	}
	if len(m.sombras) >= maxSombrasXFA {
		return ""
	}
	c0, c1 := r.c0, r.c1
	d := pdfDict{"ColorSpace": pdfName("DeviceRGB"), "Extend": pdfArray{true, true}}
	if r.tipo == "linear" {
		d["ShadingType"] = int64(2)
		// El eje Y de la caja va hacia abajo, como el de XFA.
		coords := map[string]pdfArray{
			"toLeft": {1.0, 0.0, 0.0, 0.0}, "toBottom": {0.0, 0.0, 0.0, 1.0}, "toTop": {0.0, 1.0, 0.0, 0.0},
		}[r.sub]
		if coords == nil {
			coords = pdfArray{0.0, 0.0, 1.0, 0.0} // toRight, el de omisión
		}
		d["Coords"] = coords
	} else {
		// `toEdge`, el de omisión, va del centro al borde; `toCenter`, al revés.
		d["ShadingType"] = int64(3)
		d["Coords"] = pdfArray{0.0, 0.0, 0.0, 0.0, 0.0, 1.0}
		if r.sub == "toCenter" {
			c0, c1 = c1, c0
		}
	}
	d["Function"] = pdfDict{
		"FunctionType": int64(2), "Domain": pdfArray{0.0, 1.0}, "N": 1.0,
		"C0": pdfArray{c0[0], c0[1], c0[2]}, "C1": pdfArray{c1[0], c1[1], c1[2]},
	}
	if m.sombraDe == nil {
		m.sombraDe = map[string]string{}
	}
	nombre := "XS" + strconv.Itoa(len(m.sombras))
	m.sombras = append(m.sombras, d)
	m.sombraDe[clave] = nombre
	return nombre
}

// maxSombrasXFA acota los degradados distintos de un formulario.
const maxSombrasXFA = 256

// guiones es el patrón de discontinuidad de un trazo de XFA.
func guiones(trazo string, grosor float64) string {
	g := math.Max(grosor, 1)
	switch trazo {
	case "dashed":
		return "[" + num(3*g) + " " + num(3*g) + "] 0 d"
	case "dotted":
		return "[" + num(g) + " " + num(g) + "] 0 d"
	case "dashDot":
		return "[" + num(4*g) + " " + num(g) + " " + num(2*g) + " " + num(g) + "] 0 d"
	case "dashDotDot":
		// Lo que pinta PDFium en resolve_nodes_0: raya de cuatro grosores, y
		// puntos de dos, separados por uno.
		return "[" + num(4*g) + " " + num(g) + " " + num(2*g) + " " + num(g) + " " + num(2*g) + " " + num(g) + "] 0 d"
	}
	return "[] 0 d"
}

// dibujar pinta el fondo y los lados dentro del rectángulo: el trazo va hacia
// dentro, para que un borde grueso no se salga de la caja que lo declara.
func (b bordeXFA) dibujar(l *lapizXFA, x, y, w, h float64) {
	if w <= 0 && h <= 0 {
		return
	}
	if b.hayFondo {
		w, h := math.Max(0, w), math.Max(0, h)
		b.fondo.pintar(l, func() { l.rectRedondo(x, y, w, h, b.radio) }, x, y, w, h)
	}
	iguales := b.lados[0] == b.lados[1] && b.lados[1] == b.lados[2] && b.lados[2] == b.lados[3]
	if iguales {
		lado := b.lados[0]
		if !lado.visible || lado.grosor <= 0 {
			return
		}
		// Lo que sale fuera según la mano agranda la caja, y el trazo va por
		// dentro de esa.
		if (lado.trazo == "lowered" || lado.trazo == "raised") && b.radio == 0 && w > 2*lado.grosor && h > 2*lado.grosor {
			b.relieve(l, lado, x, y, w, h)
			return
		}
		e := b.fuera(lado.grosor)
		x, y, w, h = x-e, y-e, w+2*e, h+2*e
		m := lado.grosor / 2
		l.trazo(lado.color, lado.grosor)
		l.op(guiones(lado.trazo, lado.grosor))
		l.rectRedondo(x+m, y+m, math.Max(0, w-2*m), math.Max(0, h-2*m), b.radio)
		l.op("S")
		return
	}
	b.ladosDistintos(l, x, y, w, h)
}

// ladosDistintos pinta cada lado con su raya. Los extremos van al borde de la
// caja, agrandada por cada lado lo que ese lado sale.
func (b bordeXFA) ladosDistintos(l *lapizXFA, x, y, w, h float64) {
	var e [4]float64
	for i, lado := range b.lados {
		if lado.visible && lado.grosor > 0 {
			e[i] = b.fuera(lado.grosor)
		}
	}
	x, y, w, h = x-e[3], y-e[0], w+e[1]+e[3], h+e[0]+e[2]
	for i, lado := range b.lados {
		if !lado.visible || lado.grosor <= 0 {
			continue
		}
		m := lado.grosor / 2
		l.trazo(lado.color, lado.grosor)
		l.op(guiones(lado.trazo, lado.grosor))
		switch i {
		case 0:
			l.mover(x, y+m)
			l.linea(x+w, y+m)
		case 1:
			l.mover(x+w-m, y)
			l.linea(x+w-m, y+h)
		case 2:
			l.mover(x, y+h-m)
			l.linea(x+w, y+h-m)
		default:
			l.mover(x+m, y)
			l.linea(x+m, y+h)
		}
		l.op("S")
	}
}

// relieve pinta un borde hundido (`lowered`, el «cuadro hundido» de los campos
// de Designer) o en relieve (`raised`, el de sus botones) como los widgets
// hundidos y biselados de AcroForm: la mitad de fuera del grosor es un marco del
// color del lado, y la de dentro, un bisel en dos L. Hundido es gris al 50 %
// arriba a la izquierda y al 75 % abajo a la derecha; en relieve, blanco y el
// fondo a la mitad.
func (b bordeXFA) relieve(l *lapizXFA, lado ladoXFA, x, y, w, h float64) {
	// Todo va relleno y no trazado: un trazo de menos de un píxel se pinta de
	// uno, y con 0,5 pt —el grosor de Designer— el marco saldría negro entero.
	t := lado.grosor / 2
	l.relleno(lado.color)
	l.rect(x, y, w, h)
	l.rect(x+t, y+t, w-2*t, h-2*t)
	l.op("f*")
	claro, oscuro := [3]float64{0.5, 0.5, 0.5}, [3]float64{0.75, 0.75, 0.75}
	if lado.trazo == "raised" {
		claro, oscuro = [3]float64{1, 1, 1}, [3]float64{0.5, 0.5, 0.5}
		if b.hayFondo && b.fondo.tipo == "" {
			oscuro = [3]float64{b.fondo.c0[0] / 2, b.fondo.c0[1] / 2, b.fondo.c0[2] / 2}
		}
	}
	// La Y de XFA va hacia abajo: y0 es el lado de arriba.
	x0, y0, x1, y1 := x+t, y+t, x+w-t, y+h-t
	l.relleno(claro)
	l.mover(x0, y1)
	l.linea(x0, y0)
	l.linea(x1, y0)
	l.linea(x1-t, y0+t)
	l.linea(x0+t, y0+t)
	l.linea(x0+t, y1-t)
	l.op("h f")
	l.relleno(oscuro)
	l.mover(x1, y0)
	l.linea(x1, y1)
	l.linea(x0, y1)
	l.linea(x0+t, y1-t)
	l.linea(x1-t, y1-t)
	l.linea(x1-t, y0+t)
	l.op("h f")
}

// --- Letras ------------------------------------------------------------------

// letraXFA es un <font> reducido a lo que se pinta con las fuentes estándar.
type letraXFA struct {
	fam              byte // 'H' Helvetica, 'T' Times, 'C' Courier
	negrita, cursiva bool
	tam              float64
	color            [3]float64
	subraya          bool
	// tipo es la `typeface` sin espacios ni mayúsculas («myriadpro») y doc,
	// las fuentes que declara el documento: si trae esa, se mide con sus anchos.
	tipo string
	doc  *fuentesDocXFA
}

// fuentesDocXFA son los anchos de las fuentes que el documento declara en el
// /DR de su /AcroForm, por familia y variante. Designer pone ahí la Myriad Pro
// con sus /Widths aunque no la incruste, y con ellos maqueta: medida con los de
// Helvetica, que es un 8 % más ancha, una caja ajustada al texto lo parte en
// dos líneas («Tes t»). pdf.js maqueta con las mismas.
type fuentesDocXFA struct {
	anchos map[string]*[256]float64 // en milésimas, por código WinAnsi; 0 es que no lo dice
}

func (f *fuentesDocXFA) de(tipo string, variante int) *[256]float64 {
	if f == nil || tipo == "" {
		return nil
	}
	return f.anchos[tipo+"|"+strconv.Itoa(variante)]
}

// anchosDoc son los anchos de esta letra que trae el documento, o nil.
func (le letraXFA) anchosDoc() *[256]float64 { return le.doc.de(le.tipo, le.variante()) }

// claveFamiliaXFA es el nombre de una familia sin espacios, guiones ni
// mayúsculas: la `typeface` «Myriad Pro» y la /BaseFont MyriadPro dan lo mismo.
func claveFamiliaXFA(nombre string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case ' ', '-', '_':
			return -1
		}
		return unicode.ToLower(r)
	}, nombre)
}

// letraPorDefecto es la de la especificación: Courier de 10 puntos, en negro.
var letraPorDefecto = letraXFA{fam: 'C', tam: 10}

// letraBase es letraPorDefecto con las fuentes del documento a mano.
func (m *maquetadorXFA) letraBase() letraXFA {
	l := letraPorDefecto
	l.doc = m.fuentesDoc
	return l
}

// familiaXFA lleva un nombre de letra a la estándar que más se le parece.
func familiaXFA(nombre string) byte {
	n := strings.ToLower(nombre)
	switch {
	case n == "":
		return 'C'
	case strings.Contains(n, "courier"), strings.Contains(n, "mono"), strings.Contains(n, "consol"),
		strings.Contains(n, "ocr"), strings.Contains(n, "letter gothic"):
		return 'C'
	case strings.Contains(n, "sans"), strings.Contains(n, "gothic"), strings.Contains(n, "grotesk"):
		return 'H'
	case strings.Contains(n, "times"), strings.Contains(n, "serif"), strings.Contains(n, "roman"),
		strings.Contains(n, "georgia"), strings.Contains(n, "garamond"), strings.Contains(n, "minion"),
		strings.Contains(n, "palatino"), strings.Contains(n, "cambria"), strings.Contains(n, "book"),
		strings.Contains(n, "century"), strings.Contains(n, "bodoni"), strings.Contains(n, "baskerville"):
		return 'T'
	}
	return 'H'
}

// letraDe lee un <font>. Lo que no trae lo toma de `base`.
func letraDe(font *nodoXML, base letraXFA) letraXFA {
	if font == nil {
		return base
	}
	l := base
	if t := font.attr("typeface"); t != "" {
		l.fam = familiaXFA(t)
		l.tipo = claveFamiliaXFA(t)
	}
	if v, ok := medidaXFA(font.attr("size"), 1); ok && v >= 1 {
		l.tam = math.Min(v, maxLetraXFA)
	}
	if w := font.attr("weight"); w != "" {
		l.negrita = w == "bold"
	}
	if p := font.attr("posture"); p != "" {
		l.cursiva = p == "italic"
	}
	if u := font.attr("underline"); u != "" {
		l.subraya = u != "0"
	}
	l.color = colorXFA(font.primero("fill"), l.color)
	return l
}

func (le letraXFA) variante() int {
	v := 0
	if le.negrita {
		v |= 1
	}
	if le.cursiva {
		v |= 2
	}
	return v
}

// nombresEstandarXFA son las doce fuentes estándar, por familia y variante.
var nombresEstandarXFA = map[byte][4]string{
	'H': {"Helvetica", "Helvetica-Bold", "Helvetica-Oblique", "Helvetica-BoldOblique"},
	'T': {"Times-Roman", "Times-Bold", "Times-Italic", "Times-BoldItalic"},
	'C': {"Courier", "Courier-Bold", "Courier-Oblique", "Courier-BoldOblique"},
}

func (le letraXFA) nombreBase() string {
	nombres, ok := nombresEstandarXFA[le.fam]
	if !ok {
		nombres = nombresEstandarXFA['H']
	}
	return nombres[le.variante()]
}

// recurso es el nombre con que el contenido llama a la fuente: «XH1» es la
// Helvetica negrita y «XL0», la Liberation de reserva para lo que no es WinAnsi.
func (le letraXFA) recurso() string {
	return "X" + string(le.fam) + strconv.Itoa(le.variante())
}

// reservaXFA es la letra para lo que la codificación WinAnsi no tiene: la
// Liberation Sans incrustada, que cubre las 24 lenguas de la UE.
func (le letraXFA) reservaXFA() *pdffuente.Fuente {
	return pdffuente.Pila(le.negrita, le.cursiva)[1]
}

// ancho mide `s` con esta letra, en puntos.
func (le letraXFA) ancho(s string) float64 {
	tabla, def := tablaEstandar(le.nombreBase())
	doc := le.anchosDoc()
	var mil float64
	for _, r := range s {
		mil += le.milesimas(r, tabla, def, doc)
	}
	return mil * le.tam / 1000
}

// milesimas es el ancho de r: el que dice el documento (`doc`) si lo dice, y
// si no el de la fuente estándar o el de la Liberation para lo que no es WinAnsi.
func (le letraXFA) milesimas(r rune, tabla *[95]uint16, def float64, doc *[256]float64) float64 {
	if noSeEscribe(r) {
		return 0
	}
	c, ok := winAnsiDe(r)
	if !ok {
		f := le.reservaXFA()
		if g := f.Glifo(r); g != 0 {
			return float64(f.Avance(g))
		}
		return anchoSinGlifo(r)
	}
	if doc != nil && doc[c] > 0 {
		return doc[c]
	}
	switch {
	case tabla == nil:
		return def
	case r >= 32 && r <= 126:
		return float64(tabla[r-32])
	}
	if w, ok := anchoEstandar(tabla, string(r)); ok {
		return w
	}
	return def
}

// inversaWinAnsi va de los caracteres que WinAnsi pone en 0x80-0x9F a su código.
var inversaWinAnsi = func() map[rune]byte {
	m := make(map[rune]byte, len(winAnsiEspecial))
	for b, r := range winAnsiEspecial {
		m[r] = b
	}
	return m
}()

// winAnsiDe es el código WinAnsi de r, o falso si no lo tiene.
func winAnsiDe(r rune) (byte, bool) {
	if (r >= 0x20 && r < 0x7F) || (r >= 0xA0 && r <= 0xFF) {
		return byte(r & 0xFF), true
	}
	b, ok := inversaWinAnsi[r]
	return b, ok
}

// --- Párrafos ----------------------------------------------------------------

// trozoXFA es un texto con una sola letra.
type trozoXFA struct {
	texto string
	letra letraXFA
}

// parrafoXFA es una línea lógica: lo que hay entre dos saltos.
type parrafoXFA struct {
	trozos []trozoXFA
	letra  letraXFA // la del párrafo, para medir la línea vacía
	alinea byte     // 'l', 'c', 'r'
}

// paraXFA es un <para> ya leído.
type paraXFA struct {
	hAlign, vAlign       byte // 'l' 'c' 'r'; 't' 'm' 'b'
	izq, der, arr, abj   float64
	interlineado         float64
	hayHAlign, hayVAlign bool
}

func paraDe(p *nodoXML) paraXFA {
	out := paraXFA{hAlign: 'l', vAlign: 't'}
	if p == nil {
		return out
	}
	switch p.attr("hAlign") {
	case "center":
		out.hAlign, out.hayHAlign = 'c', true
	case "right", "radix":
		out.hAlign, out.hayHAlign = 'r', true
	case "left", "justify", "justifyAll":
		out.hayHAlign = true
	}
	switch p.attr("vAlign") {
	case "middle":
		out.vAlign, out.hayVAlign = 'm', true
	case "bottom":
		out.vAlign, out.hayVAlign = 'b', true
	case "top":
		out.hayVAlign = true
	}
	out.izq = math.Max(0, p.medidaO("marginLeft", 0))
	out.der = math.Max(0, p.medidaO("marginRight", 0))
	out.arr = math.Max(0, p.medidaO("spaceAbove", 0))
	out.abj = math.Max(0, p.medidaO("spaceBelow", 0))
	out.interlineado = math.Max(0, p.medidaO("lineHeight", 0))
	return out
}

// recortarRunas deja `s` en sus `n` primeras runas.
func recortarRunas(s string, n int) string {
	if len(s) <= n {
		return s
	}
	cuenta := 0
	for i := range s {
		if cuenta == n {
			return s[:i]
		}
		cuenta++
	}
	return s
}

// parrafosPlanos parte un texto llano por sus saltos de línea.
func parrafosPlanos(texto string, le letraXFA, alinea byte) []parrafoXFA {
	texto = recortarRunas(texto, maxRunasXFA)
	texto = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\t", " ").Replace(texto)
	lineas := strings.Split(texto, "\n")
	out := make([]parrafoXFA, 0, len(lineas))
	for _, s := range lineas {
		p := parrafoXFA{letra: le, alinea: alinea}
		if s != "" {
			p.trozos = []trozoXFA{{texto: s, letra: le}}
		}
		out = append(out, p)
	}
	return out
}

// lectorRico convierte el XHTML de un <exData> en párrafos con su letra.
type lectorRico struct {
	parrafos []parrafoXFA
	actual   parrafoXFA
	runas    int
}

func (r *lectorRico) cerrar() {
	r.parrafos = append(r.parrafos, r.actual)
	r.actual = parrafoXFA{letra: r.actual.letra, alinea: r.actual.alinea}
}

// estiloCSS aplica lo que se entiende de un `style` de XHTML.
func estiloCSS(style string, le *letraXFA, alinea *byte) {
	var dir string
	vioAlinea := false
	for decl := range strings.SplitSeq(style, ";") {
		clave, valor, ok := strings.Cut(decl, ":")
		if !ok {
			continue
		}
		valor = strings.TrimSpace(valor)
		switch strings.TrimSpace(clave) {
		case "font-weight":
			le.negrita = valor == "bold" || valor == "bolder" || (len(valor) == 3 && valor >= "600")
		case "font-style":
			le.cursiva = valor == "italic" || valor == "oblique"
		case "font-size":
			if v, ok := medidaXFA(valor, 1); ok && v >= 1 {
				le.tam = math.Min(v, maxLetraXFA)
			}
		case "font-family":
			primera, _, _ := strings.Cut(valor, ",")
			primera = strings.Trim(strings.TrimSpace(primera), `'"`)
			le.fam = familiaXFA(primera)
			le.tipo = claveFamiliaXFA(primera)
		case "color":
			le.color = colorCSS(valor, le.color)
		case "text-decoration":
			le.subraya = strings.Contains(valor, "underline")
		case "text-align":
			*alinea = alineaCSS(valor, *alinea)
			vioAlinea = true
		case "direction":
			dir = strings.ToLower(valor)
		}
	}
	if !vioAlinea {
		switch dir {
		case "rtl":
			*alinea = 'r'
		case "ltr":
			*alinea = 'l'
		}
	}
}

func alineaCSS(v string, def byte) byte {
	switch v {
	case "center":
		return 'c'
	case "right":
		return 'r'
	case "left", "justify":
		return 'l'
	}
	return def
}

// colorCSS lee «#rrggbb».
func colorCSS(v string, def [3]float64) [3]float64 {
	if len(v) != 7 || v[0] != '#' {
		return def
	}
	n, err := strconv.ParseUint(v[1:], 16, 32)
	if err != nil {
		return def
	}
	return [3]float64{float64(n>>16&0xFF) / 255, float64(n>>8&0xFF) / 255, float64(n&0xFF) / 255}
}

// recorrer baja por el XHTML. Los bloques abren párrafo; los saltos lo cierran;
// el resto cambia la letra de lo que llevan dentro.
func (r *lectorRico) recorrer(n *nodoXML, le letraXFA, prof int) {
	if prof > maxFondoXFA {
		return
	}
	for _, h := range n.hijos {
		if r.runas >= maxRunasXFA {
			return
		}
		switch {
		case h.crudo:
		case h.nombre == "":
			texto := colapsarEspacios(h.texto)
			texto = recortarRunas(texto, maxRunasXFA-r.runas)
			r.runas += len(texto)
			if texto != "" {
				r.actual.trozos = append(r.actual.trozos, trozoXFA{texto: texto, letra: le})
			}
		default:
			r.elemento(h, le, prof)
		}
	}
}

// colapsarEspacios hace con el espacio lo que HTML: cada racha, uno solo. Los
// de los bordes se quedan, que son los que separan «Some <i>italic</i> text».
func colapsarEspacios(s string) string {
	palabras := strings.Fields(s)
	if len(palabras) == 0 {
		if s != "" {
			return " "
		}
		return ""
	}
	out := strings.Join(palabras, " ")
	if r := s[0]; r == ' ' || r == '\n' || r == '\t' || r == '\r' {
		out = " " + out
	}
	if r := s[len(s)-1]; r == ' ' || r == '\n' || r == '\t' || r == '\r' {
		out += " "
	}
	return out
}

func (r *lectorRico) elemento(h *nodoXML, le letraXFA, prof int) {
	hija := le
	alinea := r.actual.alinea
	switch strings.ToLower(strings.TrimSpace(h.attr("dir"))) {
	case "rtl":
		alinea = 'r'
	case "ltr":
		alinea = 'l'
	}
	estiloCSS(h.attr("style"), &hija, &alinea)
	switch h.local() {
	case "br":
		r.cerrar()
		return
	case "b", "strong":
		hija.negrita = true
	case "i", "em":
		hija.cursiva = true
	case "u":
		hija.subraya = true
	case "body":
		previa := r.actual.alinea
		r.actual.alinea = alinea
		r.recorrer(h, hija, prof+1)
		r.actual.alinea = previa
		return
	case "p", "div", "li", "h1", "h2", "h3", "h4", "h5", "h6":
		if len(r.actual.trozos) > 0 {
			r.cerrar()
		}
		previa := r.actual.alinea
		r.actual.alinea, r.actual.letra = alinea, hija
		r.recorrer(h, hija, prof+1)
		r.cerrar()
		r.actual.alinea = previa
		return
	}
	r.recorrer(h, hija, prof+1)
}

// parrafosRicos lee el XHTML de un <exData> (o un dato con <body>).
func parrafosRicos(n *nodoXML, le letraXFA, alinea byte) []parrafoXFA {
	r := &lectorRico{actual: parrafoXFA{letra: le, alinea: alinea}}
	r.recorrer(n, le, 0)
	if len(r.actual.trozos) > 0 || len(r.parrafos) == 0 {
		r.cerrar()
	}
	// Lo que sobra de los extremos de cada párrafo es sangría del XML, no texto.
	for i := range r.parrafos {
		t := r.parrafos[i].trozos
		if len(t) > 0 {
			t[0].texto = strings.TrimLeft(t[0].texto, " ")
			t[len(t)-1].texto = strings.TrimRight(t[len(t)-1].texto, " ")
		}
	}
	return r.parrafos
}

// textoLlano es el texto de los párrafos, uno por línea.
func textoLlano(ps []parrafoXFA) string {
	var b strings.Builder
	for i, p := range ps {
		if i > 0 {
			b.WriteByte('\n')
		}
		for _, t := range p.trozos {
			b.WriteString(t.texto)
		}
	}
	return b.String()
}

// --- Líneas ------------------------------------------------------------------

// piezaLineaXFA es un trozo de una línea ya partida.
type piezaLineaXFA struct {
	texto string
	letra letraXFA
	ancho float64
}

// lineaXFA es una línea ya partida y medida.
type lineaXFA struct {
	piezas []piezaLineaXFA
	ancho  float64
	alto   float64
	subida float64 // de lo alto de la línea a su línea base
	alinea byte
}

// bloqueXFA son las líneas de un texto con su tamaño natural.
type bloqueXFA struct {
	lineas      []lineaXFA
	ancho, alto float64
}

// partidor parte párrafos en líneas de `max` puntos como mucho (sin límite si
// no es positivo). Una palabra que no cabe sola se parte por letras.
type partidor struct {
	max          float64
	interlineado float64
	lineas       []lineaXFA
	actual       lineaXFA
	letra        letraXFA
	espacio      *letraXFA // un espacio pendiente, con su letra
}

func (p *partidor) cerrar() {
	l := p.actual
	maxTam := p.letra.tam
	if len(l.piezas) > 0 {
		maxTam = 0
		for _, pz := range l.piezas {
			maxTam = math.Max(maxTam, pz.letra.tam)
		}
	}
	l.alto = maxTam * 1.2
	if p.interlineado > 0 {
		l.alto = p.interlineado
	}
	l.subida = (l.alto-maxTam)/2 + maxTam*0.8
	p.lineas = append(p.lineas, l)
	p.actual = lineaXFA{alinea: l.alinea}
	p.espacio = nil
}

func (p *partidor) anadir(texto string, le letraXFA, w float64) {
	if n := len(p.actual.piezas); n > 0 && p.actual.piezas[n-1].letra == le {
		p.actual.piezas[n-1].texto += texto
		p.actual.piezas[n-1].ancho += w
	} else {
		p.actual.piezas = append(p.actual.piezas, piezaLineaXFA{texto: texto, letra: le, ancho: w})
	}
	p.actual.ancho += w
}

func (p *partidor) palabra(s string, le letraXFA) {
	w := le.ancho(s)
	var esp float64
	if p.espacio != nil && len(p.actual.piezas) > 0 {
		esp = p.espacio.ancho(" ")
	}
	if p.max > 0 && len(p.actual.piezas) > 0 && p.actual.ancho+esp+w > p.max+0.01 {
		p.cerrar()
		esp = 0
	}
	if esp > 0 {
		p.anadir(" ", *p.espacio, esp)
	}
	p.espacio = nil
	if p.max <= 0 || w <= p.max || len(p.actual.piezas) > 0 && p.actual.ancho+w <= p.max {
		p.anadir(s, le, w)
		return
	}
	// No cabe ni sola: por letras.
	for _, r := range s {
		wr := le.ancho(string(r))
		if len(p.actual.piezas) > 0 && p.actual.ancho+wr > p.max+0.01 {
			p.cerrar()
		}
		p.anadir(string(r), le, wr)
	}
}

func (p *partidor) parrafo(par parrafoXFA) {
	p.actual = lineaXFA{alinea: par.alinea}
	p.letra = par.letra
	for _, t := range par.trozos {
		inicio := -1
		for i, r := range t.texto {
			if r == ' ' {
				if inicio >= 0 {
					p.palabra(t.texto[inicio:i], t.letra)
					inicio = -1
				}
				le := t.letra
				p.espacio = &le
				continue
			}
			if inicio < 0 {
				inicio = i
			}
		}
		if inicio >= 0 {
			p.palabra(t.texto[inicio:], t.letra)
		}
	}
	p.cerrar()
}

// partirXFA parte y mide los párrafos.
func partirXFA(ps []parrafoXFA, limite, interlineado float64) bloqueXFA {
	p := &partidor{max: limite, interlineado: interlineado}
	for _, par := range ps {
		p.parrafo(par)
	}
	b := bloqueXFA{lineas: p.lineas}
	for _, l := range b.lineas {
		b.ancho = math.Max(b.ancho, l.ancho)
		b.alto += l.alto
	}
	return b
}

// atomoXFA es una unidad mínima de reordenación bidi en una línea XFA: una letra
// (con sus marcas combinantes, o la ligadura lam-alef) y la letra con que se pinta.
type atomoXFA struct {
	texto     string
	clase     rune
	letra     letraXFA
	espejable bool
}

// ordenarLineaBidiXFA pasa a orden visual (de izquierda a derecha) una línea con
// escritura de derecha a izquierda, dando su forma contextual al árabe y
// conservando la letra de cada tramo.
func ordenarLineaBidiXFA(ln lineaXFA) lineaXFA {
	if !lineaTieneRTLXFA(ln.piezas) {
		return ln
	}
	atomos := atomosBidiXFA(ln.piezas)
	clases := make([]rune, len(atomos))
	for i, a := range atomos {
		clases[i] = a.clase
	}
	orden, espejada := ordenBidi(clases)
	if orden == nil {
		return ln
	}
	return rearmarLineaBidiXFA(ln, atomos, orden, espejada)
}

func lineaTieneRTLXFA(piezas []piezaLineaXFA) bool {
	for _, pz := range piezas {
		if strings.ContainsFunc(pz.texto, esRTL) {
			return true
		}
	}
	return false
}

func atomosBidiXFA(piezas []piezaLineaXFA) []atomoXFA {
	var completo strings.Builder
	var letras []letraXFA
	for _, pz := range piezas {
		s := norm.NFC.String(pz.texto)
		completo.WriteString(s)
		for range s {
			letras = append(letras, pz.letra)
		}
	}
	texto := completo.String()
	if necesitaModelado(texto) {
		if atomos, ok := atomosArabesXFA(texto, letras); ok {
			return atomos
		}
	}
	rs := []rune(texto)
	atomos := make([]atomoXFA, len(rs))
	for i, r := range rs {
		atomos[i] = atomoXFA{texto: string(r), clase: r, letra: letras[i], espejable: true}
	}
	return atomos
}

func atomosArabesXFA(texto string, letras []letraXFA) ([]atomoXFA, bool) {
	piezas, err := piezasArabes(texto, [2]bool{})
	if err != nil {
		return nil, false
	}
	pos := 0
	atomos := make([]atomoXFA, 0, len(piezas))
	for _, p := range piezas {
		le := letras[min(pos, len(letras)-1)]
		for range p.texto {
			pos++
		}
		pos += len(p.marcas)
		pres := rune(0)
		if p.forma >= 0 {
			pres = formaDePresentacion(p.texto, p.forma)
		}
		t := p.texto
		if pres != 0 {
			t = string(pres)
		}
		if len(p.marcas) > 0 {
			t += string(p.marcas)
		}
		atomos = append(atomos, atomoXFA{texto: t, clase: primeraRunaDe(p.texto), letra: le, espejable: pres == 0})
	}
	return atomos, true
}

func rearmarLineaBidiXFA(ln lineaXFA, atomos []atomoXFA, orden []int, espejada []bool) lineaXFA {
	var nuevas []piezaLineaXFA
	for _, idx := range orden {
		t := textoAtomoBidiXFA(atomos[idx], espejada[idx])
		if t == "" {
			continue
		}
		if n := len(nuevas); n > 0 && nuevas[n-1].letra == atomos[idx].letra {
			nuevas[n-1].texto += t
		} else {
			nuevas = append(nuevas, piezaLineaXFA{texto: t, letra: atomos[idx].letra})
		}
	}
	ln.piezas = nuevas
	ln.ancho = 0
	for i := range ln.piezas {
		ln.piezas[i].ancho = ln.piezas[i].letra.ancho(ln.piezas[i].texto)
		ln.ancho += ln.piezas[i].ancho
	}
	return ln
}

func textoAtomoBidiXFA(a atomoXFA, espejado bool) string {
	var b strings.Builder
	for _, r := range a.texto {
		if noSeEscribe(r) {
			continue
		}
		if a.espejable && espejado {
			if par, ok := espejo[r]; ok {
				r = par
			}
		}
		b.WriteRune(r)
	}
	return b.String()
}

// dibujar escribe el bloque en (x, y, w, h), alineado en vertical según `v`.
func (b bloqueXFA) dibujar(m *maquetadorXFA, l *lapizXFA, x, y, w, h float64, v byte) {
	switch v {
	case 'm':
		y += (h - b.alto) / 2
	case 'b':
		y += h - b.alto
	}
	for _, ln := range b.lineas {
		ln = ordenarLineaBidiXFA(ln)
		lx := x
		switch ln.alinea {
		case 'c':
			lx += (w - ln.ancho) / 2
		case 'r':
			lx += w - ln.ancho
		}
		base := y + ln.subida
		for _, pz := range ln.piezas {
			m.escribirTexto(l, pz.letra, lx, base, pz.texto)
			if pz.letra.subraya {
				l.trazo(pz.letra.color, math.Max(0.5, pz.letra.tam*0.05))
				l.op("[] 0 d")
				l.mover(lx, base+pz.letra.tam*0.12)
				l.linea(lx+pz.ancho, base+pz.letra.tam*0.12)
				l.op("S")
			}
			lx += pz.ancho
		}
		y += ln.alto
	}
}

// escribirTexto pone `s` con su línea base en (x, base). Lo que WinAnsi tiene va
// con la fuente estándar; lo que tiene glifo en Liberation, con la incrustada;
// el resto (árabe, CJK, emojis…), con la letra del visor (/XV).
func (m *maquetadorXFA) escribirTexto(l *lapizXFA, le letraXFA, x, base float64, s string) {
	if s == "" {
		return
	}
	l.relleno(le.color)
	tabla, def := tablaEstandar(le.nombreBase())
	for s != "" {
		estandar, n := tramoWinAnsi(s)
		tramo := s[:n]
		s = s[n:]
		if estandar {
			x += m.escribirTramoWinAnsi(l, le, x, base, tramo, tabla, def)
		} else {
			x += m.escribirTramoUnicode(l, le, x, base, tramo)
		}
	}
}

func (m *maquetadorXFA) escribirTramoWinAnsi(l *lapizXFA, le letraXFA, x, base float64, tramo string, tabla *[95]uint16, def float64) float64 {
	l.op("BT")
	m.usarLetra(le.recurso())
	l.b.WriteString("/" + le.recurso() + " ")
	l.nums(le.tam)
	l.op("Tf")
	l.nums(1, 0, 0, -1, x, base)
	l.op("Tm")
	// Con los anchos del documento, el tramo se estrecha (o se ensancha) hasta lo
	// que se midió: así ocupa lo maquetado, y las letras no se pisan ni se separan.
	doc := le.anchosDoc()
	var w, estandarW float64
	for _, r := range tramo {
		w += le.milesimas(r, tabla, def, doc)
		estandarW += le.milesimas(r, tabla, def, nil)
	}
	escala := 100.0
	if doc != nil && estandarW > 0 {
		escala = math.Min(200, math.Max(50, 100*w/estandarW))
	}
	if escala != 100 {
		l.nums(escala)
		l.op("Tz")
	}
	l.b.WriteByte('(')
	for _, r := range tramo {
		c, _ := winAnsiDe(r)
		escribirByteLiteral(&l.b, c)
	}
	l.op(") Tj")
	if escala != 100 {
		l.op("100 Tz")
	}
	l.op("ET")
	return w * le.tam / 1000
}

func (m *maquetadorXFA) escribirTramoUnicode(l *lapizXFA, le letraXFA, x, base float64, tramo string) float64 {
	f := le.reservaXFA()
	avanceTotal := 0.0
	for tramo != "" {
		enLib, n := tramoConGlifo(tramo, f)
		trozo := tramo[:n]
		tramo = tramo[n:]
		var hexes strings.Builder
		w := 0.0
		var recurso string
		if enLib {
			sub := m.subconjunto(le.variante())
			recurso = "/XL" + strconv.Itoa(le.variante())
			for _, r := range trozo {
				if noSeEscribe(r) {
					continue
				}
				g := f.Glifo(r)
				sub.Usar(g, r)
				hexes.WriteString(hex4(g))
				w += float64(f.Avance(g))
			}
		} else {
			vis := m.letraVisor(le.variante())
			recurso = "/XV" + strconv.Itoa(le.variante())
			for _, r := range trozo {
				c := vis.codigoDe(r)
				if c == 0 {
					continue
				}
				hexes.WriteString(hex4(c))
				w += vis.anchoDe(r)
			}
		}
		if hexes.Len() == 0 {
			continue
		}
		l.op("BT")
		l.b.WriteString(recurso + " ")
		l.nums(le.tam)
		l.op("Tf")
		l.nums(1, 0, 0, -1, x+avanceTotal, base)
		l.op("Tm")
		l.b.WriteByte('<')
		l.b.WriteString(hexes.String())
		l.op("> Tj")
		l.op("ET")
		avanceTotal += w * le.tam / 1000
	}
	return avanceTotal
}

// tramoConGlifo dice si `s` empieza por runas presentes en `f` y cuántos bytes
// ocupa el tramo que sigue igual.
func tramoConGlifo(s string, f *pdffuente.Fuente) (bool, int) {
	primero := true
	tiene := false
	for i, r := range s {
		ok := f.Glifo(r) != 0
		if primero {
			tiene, primero = ok, false
			continue
		}
		if ok != tiene {
			return tiene, i
		}
	}
	return tiene, len(s)
}

// tramoWinAnsi dice si `s` empieza por caracteres de WinAnsi y cuántos bytes
// ocupa el tramo que sigue igual.
func tramoWinAnsi(s string) (bool, int) {
	primero := true
	estandar := false
	for i, r := range s {
		_, ok := winAnsiDe(r)
		if primero {
			estandar, primero = ok, false
			continue
		}
		if ok != estandar {
			return estandar, i
		}
	}
	return estandar, len(s)
}

func escribirByteLiteral(b *bytes.Buffer, c byte) {
	switch {
	case c == '(' || c == ')' || c == '\\':
		b.WriteByte('\\')
		b.WriteByte(c)
	case c < 0x20 || c > 0x7E:
		// Siempre tres cifras: con menos, un dígito que viniera detrás se
		// leería como parte del código.
		o := strconv.FormatInt(int64(c), 8)
		b.WriteString(`\` + strings.Repeat("0", 3-len(o)) + o)
	default:
		b.WriteByte(c)
	}
}

func hex4(g uint16) string {
	const digitos = "0123456789ABCDEF"
	return string([]byte{digitos[g>>12&0xF], digitos[g>>8&0xF], digitos[g>>4&0xF], digitos[g&0xF]})
}
