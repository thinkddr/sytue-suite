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
	"math"
	"strconv"
	"strings"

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
		if strings.HasSuffix(s, u.sufijo) {
			factor, s = u.puntos, strings.TrimSpace(strings.TrimSuffix(s, u.sufijo))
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
	relleno  [3]float64
	hayFondo bool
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
func bordeDe(b *nodoXML) (bordeXFA, bool) {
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
	if f := b.primero("fill"); f != nil && f.attr("presence") != "hidden" && f.attr("presence") != "invisible" {
		out.hayFondo = true
		out.relleno = colorXFA(f, [3]float64{1, 1, 1})
	}
	return out, true
}

// guiones es el patrón de discontinuidad de un trazo de XFA.
func guiones(trazo string, grosor float64) string {
	g := math.Max(grosor, 1)
	switch trazo {
	case "dashed":
		return "[" + num(3*g) + " " + num(3*g) + "] 0 d"
	case "dotted":
		return "[" + num(g) + " " + num(g) + "] 0 d"
	case "dashDot":
		return "[" + num(3*g) + " " + num(g) + " " + num(g) + " " + num(g) + "] 0 d"
	case "dashDotDot":
		return "[" + num(3*g) + " " + num(g) + " " + num(g) + " " + num(g) + " " + num(g) + " " + num(g) + "] 0 d"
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
		l.relleno(b.relleno)
		l.rectRedondo(x, y, math.Max(0, w), math.Max(0, h), b.radio)
		l.op("f")
	}
	iguales := b.lados[0] == b.lados[1] && b.lados[1] == b.lados[2] && b.lados[2] == b.lados[3]
	if iguales {
		lado := b.lados[0]
		if !lado.visible || lado.grosor <= 0 {
			return
		}
		m := lado.grosor / 2
		l.trazo(lado.color, lado.grosor)
		l.op(guiones(lado.trazo, lado.grosor))
		l.rectRedondo(x+m, y+m, math.Max(0, w-2*m), math.Max(0, h-2*m), b.radio)
		l.op("S")
		return
	}
	// Lados distintos: cada uno con su raya. Los extremos van al borde de la caja.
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

// --- Letras ------------------------------------------------------------------

// letraXFA es un <font> reducido a lo que se pinta con las fuentes estándar.
type letraXFA struct {
	fam              byte // 'H' Helvetica, 'T' Times, 'C' Courier
	negrita, cursiva bool
	tam              float64
	color            [3]float64
	subraya          bool
}

// letraPorDefecto es la de la especificación: Courier de 10 puntos, en negro.
var letraPorDefecto = letraXFA{fam: 'C', tam: 10}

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
	var mil float64
	for _, r := range s {
		mil += le.milesimas(r, tabla, def)
	}
	return mil * le.tam / 1000
}

func (le letraXFA) milesimas(r rune, tabla *[95]uint16, def float64) float64 {
	if _, ok := winAnsiDe(r); !ok {
		f := le.reservaXFA()
		if g := f.Glifo(r); g != 0 {
			return float64(f.Avance(g))
		}
		return 0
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
	for _, decl := range strings.Split(style, ";") {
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
			le.fam = familiaXFA(strings.Trim(strings.TrimSpace(primera), `'"`))
		case "color":
			le.color = colorCSS(valor, le.color)
		case "text-decoration":
			le.subraya = strings.Contains(valor, "underline")
		case "text-align":
			*alinea = alineaCSS(valor, *alinea)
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

// dibujar escribe el bloque en (x, y, w, h), alineado en vertical según `v`.
func (b bloqueXFA) dibujar(m *maquetadorXFA, l *lapizXFA, x, y, w, h float64, v byte) {
	switch v {
	case 'm':
		y += (h - b.alto) / 2
	case 'b':
		y += h - b.alto
	}
	for _, ln := range b.lineas {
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
// con la fuente estándar; lo demás, con la Liberation incrustada, glifo a glifo.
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
		l.op("BT")
		var w float64
		if estandar {
			m.usarLetra(le.recurso())
			l.b.WriteString("/" + le.recurso() + " ")
			l.nums(le.tam)
			l.op("Tf")
			l.nums(1, 0, 0, -1, x, base)
			l.op("Tm")
			l.b.WriteByte('(')
			for _, r := range tramo {
				c, _ := winAnsiDe(r)
				escribirByteLiteral(&l.b, c)
				w += le.milesimas(r, tabla, def)
			}
			l.op(") Tj")
		} else {
			f := le.reservaXFA()
			sub := m.subconjunto(le.variante())
			l.b.WriteString("/XL" + strconv.Itoa(le.variante()) + " ")
			l.nums(le.tam)
			l.op("Tf")
			l.nums(1, 0, 0, -1, x, base)
			l.op("Tm")
			l.b.WriteByte('<')
			for _, r := range tramo {
				g := f.Glifo(r)
				if g == 0 {
					continue
				}
				sub.Usar(g, r)
				l.b.WriteString(hex4(g))
				w += float64(f.Avance(g))
			}
			l.op("> Tj")
		}
		l.op("ET")
		x += w * le.tam / 1000
	}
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
