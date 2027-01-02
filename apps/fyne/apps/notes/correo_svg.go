// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"
	"strconv"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"golang.org/x/net/html"

	"git.sytue.eu/sytue/one/apps/fyne/iconos"
	"git.sytue.eu/sytue/one/apps/nucleo/tokens"
)

// LOS SVG DE UN CORREO, en línea o en una `data:`.
//
// `oksvg` deja a medias el fichero al primer valor que no entiende, sigue un `<use>` hasta
// quedarse sin pila y no pone límite a lo que tarda, y esto lo escribe cualquiera. Aquí se lee
// con el analizador de HTML, se queda solo en trazados —ya en su sitio, con su relleno y su
// trazo— y es eso lo que se le da a pintar, con lo que cuesta contado antes.
//
// ponytail: no hay texto, imágenes dentro, recortes, máscaras, filtros ni animaciones: lo que
// lleven se pinta sin ellos, y un guion nunca se lee. La `opacity` de un grupo es la de cada una
// de sus formas, así que donde se tapan se nota.

const (
	maxBytesSVG  = 512 << 10
	maxFormasSVG = 2000
	maxTramosSVG = 200000
	maxHondoSVG  = 40
	// capasSVG son las veces que se pinta de media cada punto del dibujo, y minPuntosSVG y
	// maxPuntosSVG, los que se pintan entre todas las formas. Con más, sale más pequeño y se
	// estira: así lo que cuestan todos los que se ven va con lo que ocupan en la pantalla.
	capasSVG     = 40
	minPuntosSVG = 1 << 20
	maxPuntosSVG = 32 << 20
	// maxLargoSVG es lo que miden entre todos los trazos, en puntos: es lo que se recorre.
	maxLargoSVG = 20e6
	// lejosSVG es lo más lejos que queda un punto del dibujo.
	lejosSVG = 1e5
)

// SVG es un dibujo que llega de fuera, ya leído. Como imagen mide lo suyo; pintado, A da el que
// haga falta para lo que ocupe.
type SVG struct {
	an, al float64 // lo que mide
	suelto bool    // no dice lo que mide: solo su proporción
	caja   [4]float64
	encaje string // `preserveAspectRatio`
	formas []formaSVG
	largo  float64

	enLinea bool // hereda el color del texto

	mu     sync.Mutex
	hecho  image.Image
	hechoA [2]int
	tinta  color.NRGBA
}

// formaSVG es un trazado con sus puntos en el sistema del dibujo.
type formaSVG struct {
	tramos         []tramoSVG
	relleno, trazo pinturaSVG
	impar          bool // `fill-rule: evenodd`
	grosor         float64
	punta, codo    string
	inglete        float64
	rayas          []float64
	corrida        float64
	largo          float64
}

// tramoSVG es `M`, `L`, `C` o `Z`, con sus puntos.
type tramoSVG struct {
	op byte
	p  [6]float64
}

// pinturaSVG es un relleno o un trazo: nada, un color, el del texto de alrededor o un degradado.
type pinturaSVG struct {
	hay, delTexto bool
	c             color.NRGBA
	alfa          float64
	nodo          *html.Node // el degradado, sin leer
	grad          *gradienteSVG
}

// gradienteSVG es un degradado ya en el sitio de una forma.
type gradienteSVG struct {
	colores   [1024]color.NRGBA
	radial    bool
	inversa   matrizSVG // del dibujo a donde va de 0 a 1 por la x, o por el radio
	extension string    // `spreadMethod`
}

// matrizSVG es `matrix(a, b, c, d, e, f)`.
type matrizSVG [6]float64

var sinMover = matrizSVG{1, 0, 0, 1, 0, 0}

// por es lo que resulta de aplicar `o` y después `m`.
func (m matrizSVG) por(o matrizSVG) matrizSVG {
	return matrizSVG{
		m[0]*o[0] + m[2]*o[1], m[1]*o[0] + m[3]*o[1],
		m[0]*o[2] + m[2]*o[3], m[1]*o[2] + m[3]*o[3],
		m[0]*o[4] + m[2]*o[5] + m[4], m[1]*o[4] + m[3]*o[5] + m[5],
	}
}

func (m matrizSVG) punto(x, y float64) (float64, float64) {
	return m[0]*x + m[2]*y + m[4], m[1]*x + m[3]*y + m[5]
}

func (m matrizSVG) escala() float64 { return math.Sqrt(math.Abs(m[0]*m[3] - m[1]*m[2])) }

func (m matrizSVG) inversa() (matrizSVG, bool) {
	d := m[0]*m[3] - m[1]*m[2]
	if math.Abs(d) < 1e-12 || math.IsNaN(d) || math.IsInf(d, 0) {
		return sinMover, false
	}
	return matrizSVG{
		m[3] / d, -m[1] / d, -m[2] / d, m[0] / d,
		(m[2]*m[5] - m[3]*m[4]) / d, (m[1]*m[4] - m[0]*m[5]) / d,
	}, true
}

// ---- Leer ----

// LeerSVG lee un SVG de un correo; enLinea, si iba en el propio HTML, y entonces `currentColor` es
// el de su texto. El que no se entiende no es ninguno.
func LeerSVG(datos []byte, enLinea bool) (*SVG, bool) {
	if len(datos) > maxBytesSVG {
		return nil, false
	}
	doc, err := html.Parse(bytes.NewReader(datos))
	if err != nil {
		return nil, false // demasiado hondo
	}
	raiz := buscarSVG(doc)
	if raiz == nil {
		return nil, false
	}
	l := &lectorSVG{ids: map[string]*html.Node{}, s: &SVG{encaje: atributo(raiz, "preserveAspectRatio"), enLinea: enLinea}}
	l.apuntar(raiz)
	s := l.s
	an, conAn := medidaSVG(atributo(raiz, "width"))
	al, conAl := medidaSVG(atributo(raiz, "height"))
	caja := numerosSVG(atributo(raiz, "viewBox"))
	conCaja := len(caja) == 4 && caja[2] > 0 && caja[3] > 0
	switch {
	case conCaja:
		s.caja = [4]float64(caja)
		s.suelto = !conAn && !conAl
		switch r := caja[2] / caja[3]; {
		case s.suelto:
			an, al = 300, 300/r
		case !conAn:
			an = al * r
		case !conAl:
			al = an / r
		}
	default:
		if !conAn {
			an = 300 // lo que mide en CSS lo que no lo dice
		}
		if !conAl {
			al = 150
		}
		s.caja = [4]float64{0, 0, an, al}
	}
	s.an, s.al = min(max(an, 0), 1e4), min(max(al, 0), 1e4)
	negro := estadoSVG{
		m: sinMover, color: pinturaSVG{hay: true, delTexto: true, alfa: 1}, relleno: pinturaSVG{hay: true, c: color.NRGBA{A: 0xff}, alfa: 1},
		opaco: 1, opRelleno: 1, opTrazo: 1, grosor: 1, inglete: 4, ve: true,
	}
	e := l.estado(raiz, negro)
	e.m = sinMover
	l.dentro(raiz, e, 0)
	return s, true
}

func buscarSVG(n *html.Node) *html.Node {
	for h := range n.Descendants() {
		if h.Type == html.ElementNode && h.Data == "svg" {
			return h
		}
	}
	return nil
}

type lectorSVG struct {
	s      *SVG
	ids    map[string]*html.Node
	reglas []reglaSVG
	vistos int // los elementos leídos: un `<use>` los repite
	tramos int
}

// reglaSVG es una de su `<style>`, con un selector de una sola parte: `path`, `.a` o `#b`.
type reglaSVG struct{ sel, estilo string }

func (l *lectorSVG) apuntar(raiz *html.Node) {
	for n := range raiz.Descendants() {
		if n.Type != html.ElementNode {
			continue
		}
		if id := atributo(n, "id"); id != "" && l.ids[id] == nil {
			l.ids[id] = n
		}
		if n.Data != "style" || n.FirstChild == nil {
			continue
		}
		for _, r := range strings.Split(n.FirstChild.Data, "}") {
			sels, estilo, ok := strings.Cut(r, "{")
			for _, sel := range strings.Split(sels, ",") {
				if sel = strings.TrimSpace(sel); ok && sel != "" && len(l.reglas) < 500 {
					l.reglas = append(l.reglas, reglaSVG{sel, estilo})
				}
			}
		}
	}
}

// estadoSVG es lo que hereda un elemento.
type estadoSVG struct {
	m                         matrizSVG
	color, relleno, trazo     pinturaSVG
	opaco, opRelleno, opTrazo float64
	grosor, inglete, corrida  float64
	punta, codo               string
	rayas                     []float64
	impar, fuera, ve          bool
}

// estado es el de `n` dentro de `e`: lo que dicen sus atributos, encima las reglas y encima su
// `style`.
func (l *lectorSVG) estado(n *html.Node, e estadoSVG) estadoSVG {
	e.fuera = false
	var decs [][2]string
	for _, a := range n.Attr {
		if a.Namespace == "" && a.Key != "style" {
			decs = append(decs, [2]string{a.Key, a.Val})
		}
	}
	clases := strings.Fields(atributo(n, "class"))
	for _, r := range l.reglas {
		if r.sel == n.Data || r.sel == "*" || r.sel == "#"+atributo(n, "id") || r.sel[0] == '.' && slices.Contains(clases, r.sel[1:]) {
			decs = append(decs, declaracionesSVG(r.estilo)...)
		}
	}
	decs = append(decs, declaracionesSVG(atributo(n, "style"))...)
	for _, d := range decs { // antes que nadie: los demás lo citan
		if c, ok := tokens.ParseColor(d[1]); ok && d[0] == "color" {
			e.color = pinturaSVG{hay: true, c: c, alfa: 1}
		}
	}
	for _, d := range decs {
		l.declarar(&e, d[0], strings.TrimSpace(d[1]))
	}
	return e
}

func declaracionesSVG(estilo string) [][2]string {
	var out [][2]string
	for _, d := range PartirCSS(estilo, ';') {
		if prop, v, ok := strings.Cut(d, ":"); ok {
			out = append(out, [2]string{strings.ToLower(strings.TrimSpace(prop)), strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(v), "!important"))})
		}
	}
	return out
}

func (l *lectorSVG) declarar(e *estadoSVG, prop, v string) {
	numero := func(donde *float64) {
		if n, ok := medidaSVG(v); ok {
			*donde = n
		}
	}
	parte := func(donde *float64, por float64) {
		s, ciento := strings.CutSuffix(v, "%")
		if n, ok := medidaSVG(s); ok {
			if ciento {
				n /= 100
			}
			*donde = por * min(max(n, 0), 1)
		}
	}
	switch prop {
	case "fill":
		l.pintura(&e.relleno, e, v)
	case "stroke":
		l.pintura(&e.trazo, e, v)
	case "opacity":
		parte(&e.opaco, e.opaco)
	case "fill-opacity":
		parte(&e.opRelleno, 1)
	case "stroke-opacity":
		parte(&e.opTrazo, 1)
	case "stroke-width":
		numero(&e.grosor)
	case "stroke-miterlimit":
		numero(&e.inglete)
	case "stroke-dashoffset":
		numero(&e.corrida)
	case "stroke-dasharray":
		e.rayas = numerosSVG(v)
	case "stroke-linecap":
		e.punta = v
	case "stroke-linejoin":
		e.codo = v
	case "fill-rule":
		e.impar = v == "evenodd"
	case "display":
		e.fuera = v == "none"
	case "visibility":
		e.ve = v == "visible"
	case "transform":
		e.m = e.m.por(leerTransformacion(v))
	}
}

func (l *lectorSVG) pintura(donde *pinturaSVG, e *estadoSVG, v string) {
	low := strings.ToLower(v)
	if strings.HasPrefix(low, "url(") {
		fin := strings.IndexByte(v, ')')
		if fin < 0 {
			return
		}
		id := strings.Trim(v[4:fin], ` "'`)
		if g := l.ids[strings.TrimPrefix(id, "#")]; g != nil && strings.HasSuffix(g.Data, "Gradient") {
			*donde = pinturaSVG{hay: true, alfa: 1, nodo: g}
			return
		}
		*donde = pinturaSVG{} // no está, o no es un degradado: lo que diga detrás
		if v = strings.TrimSpace(v[fin+1:]); v == "" {
			return
		}
		low = strings.ToLower(v)
	}
	switch low {
	case "inherit":
	case "none", "transparent":
		*donde = pinturaSVG{}
	case "currentcolor":
		*donde = e.color
	default:
		if c, ok := tokens.ParseColor(v); ok {
			*donde = pinturaSVG{hay: true, c: c, alfa: 1}
		}
	}
}

// dentro lee lo que lleva `n`.
func (l *lectorSVG) dentro(n *html.Node, e estadoSVG, hondo int) {
	for h := n.FirstChild; h != nil; h = h.NextSibling {
		if h.Type == html.ElementNode {
			l.elemento(h, e, hondo+1)
		}
	}
}

func (l *lectorSVG) elemento(n *html.Node, padre estadoSVG, hondo int) {
	l.vistos++
	if hondo > maxHondoSVG || l.vistos > 5*maxFormasSVG || len(l.s.formas) >= maxFormasSVG || l.tramos > maxTramosSVG {
		return
	}
	switch n.Data {
	case "g", "a", "switch", "svg", "use":
		if e := l.estado(n, padre); !e.fuera {
			l.grupo(n, e, hondo)
		}
	default: // lo que no se conoce no tiene tramos, y se queda con lo suyo dentro
		if tramos := l.tramosDe(n); len(tramos) > 1 {
			l.forma(tramos, l.estado(n, padre))
		}
	}
}

// grupo lee lo que lleva `n`, o lo que cita si es un `<use>`.
func (l *lectorSVG) grupo(n *html.Node, e estadoSVG, hondo int) {
	if n.Data == "svg" || n.Data == "use" {
		e.m = e.m.por(matrizSVG{1, 0, 0, 1, l.medida(n, "x", 0), l.medida(n, "y", 1)})
	}
	if n.Data != "use" {
		e.m = e.m.por(l.ventana(n, n))
		l.dentro(n, e, hondo)
		return
	}
	switch quien := l.citado(n); {
	case quien == nil:
	case quien.Data == "symbol":
		e.m = e.m.por(l.ventana(n, quien))
		l.dentro(quien, l.estado(quien, e), hondo)
	default:
		l.elemento(quien, e, hondo)
	}
}

// tramosDe es el trazado de una forma, en su propio sistema.
func (l *lectorSVG) tramosDe(n *html.Node) []tramoSVG {
	switch n.Data {
	case "path":
		return leerTrazado(atributo(n, "d"))
	case "rect":
		return l.rectangulo(n)
	case "circle", "ellipse":
		rx, ry := l.medida(n, "rx", 0), l.medida(n, "ry", 1)
		if n.Data == "circle" {
			rx = l.medida(n, "r", 2)
			ry = rx
		}
		if rx > 0 && ry > 0 {
			return elipse(l.medida(n, "cx", 0), l.medida(n, "cy", 1), rx, ry)
		}
	case "line":
		return []tramoSVG{
			{'M', [6]float64{l.medida(n, "x1", 0), l.medida(n, "y1", 1)}},
			{'L', [6]float64{l.medida(n, "x2", 0), l.medida(n, "y2", 1)}},
		}
	case "polyline", "polygon":
		v := numerosSVG(atributo(n, "points"))
		if len(v) < 4 {
			return nil
		}
		tramos := make([]tramoSVG, 0, len(v)/2+1)
		for i := 0; i+1 < len(v); i += 2 {
			tramos = append(tramos, tramoSVG{'L', [6]float64{v[i], v[i+1]}})
		}
		tramos[0].op = 'M'
		if n.Data == "polygon" {
			tramos = append(tramos, tramoSVG{op: 'Z'})
		}
		return tramos
	}
	return nil
}

// citado es a quien apunta el `href` de `n`, que tiene que ser del mismo dibujo.
func (l *lectorSVG) citado(n *html.Node) *html.Node {
	id, ok := strings.CutPrefix(strings.TrimSpace(atributo(n, "href")), "#")
	if !ok {
		return nil
	}
	return l.ids[id]
}

// ventana encaja la `viewBox` de `n`, si la tiene, en lo que mide `uso`, o en el dibujo entero.
func (l *lectorSVG) ventana(uso, n *html.Node) matrizSVG {
	caja := numerosSVG(atributo(n, "viewBox"))
	if len(caja) != 4 || caja[2] <= 0 || caja[3] <= 0 {
		return sinMover
	}
	an, al := l.s.caja[2], l.s.caja[3]
	if atributo(uso, "width") != "" {
		an = l.medida(uso, "width", 0)
	}
	if atributo(uso, "height") != "" {
		al = l.medida(uso, "height", 1)
	}
	return encajar([4]float64(caja), an, al, atributo(n, "preserveAspectRatio"))
}

// medida lee una medida de `n`; en tanto por ciento, del ancho del dibujo (eje 0), del alto (1) o
// de los dos (2).
func (l *lectorSVG) medida(n *html.Node, nombre string, eje int) float64 {
	v := strings.TrimSpace(atributo(n, nombre))
	s, ciento := strings.CutSuffix(v, "%")
	m, ok := medidaSVG(s)
	switch {
	case !ok:
		return 0
	case !ciento:
		return m
	case eje == 2:
		return m / 100 * math.Hypot(l.s.caja[2], l.s.caja[3]) / math.Sqrt2
	}
	return m / 100 * l.s.caja[2+eje]
}

func (l *lectorSVG) rectangulo(n *html.Node) []tramoSVG {
	x, y, w, h := l.medida(n, "x", 0), l.medida(n, "y", 1), l.medida(n, "width", 0), l.medida(n, "height", 1)
	if w <= 0 || h <= 0 {
		return nil
	}
	rx, ry := l.medida(n, "rx", 0), l.medida(n, "ry", 1)
	if atributo(n, "rx") == "" {
		rx = ry
	}
	if atributo(n, "ry") == "" {
		ry = rx
	}
	rx, ry = min(rx, w/2), min(ry, h/2)
	if rx <= 0 || ry <= 0 {
		return []tramoSVG{
			{'M', [6]float64{x, y}}, {'L', [6]float64{x + w, y}}, {'L', [6]float64{x + w, y + h}}, {'L', [6]float64{x, y + h}}, {op: 'Z'},
		}
	}
	const k = 1 - curvaCirculo
	cx, cy := rx*k, ry*k
	return []tramoSVG{
		{'M', [6]float64{x + rx, y}},
		{'L', [6]float64{x + w - rx, y}},
		{'C', [6]float64{x + w - cx, y, x + w, y + cy, x + w, y + ry}},
		{'L', [6]float64{x + w, y + h - ry}},
		{'C', [6]float64{x + w, y + h - cy, x + w - cx, y + h, x + w - rx, y + h}},
		{'L', [6]float64{x + rx, y + h}},
		{'C', [6]float64{x + cx, y + h, x, y + h - cy, x, y + h - ry}},
		{'L', [6]float64{x, y + ry}},
		{'C', [6]float64{x, y + cy, x + cx, y, x + rx, y}},
		{op: 'Z'},
	}
}

// curvaCirculo es a qué parte del radio van los puntos de control de un cuarto de círculo.
const curvaCirculo = 0.5522847498

func elipse(cx, cy, rx, ry float64) []tramoSVG {
	kx, ky := rx*curvaCirculo, ry*curvaCirculo
	return []tramoSVG{
		{'M', [6]float64{cx + rx, cy}},
		{'C', [6]float64{cx + rx, cy + ky, cx + kx, cy + ry, cx, cy + ry}},
		{'C', [6]float64{cx - kx, cy + ry, cx - rx, cy + ky, cx - rx, cy}},
		{'C', [6]float64{cx - rx, cy - ky, cx - kx, cy - ry, cx, cy - ry}},
		{'C', [6]float64{cx + kx, cy - ry, cx + rx, cy - ky, cx + rx, cy}},
		{op: 'Z'},
	}
}

// forma apunta un trazado con el estado `e`, ya en el sistema del dibujo.
func (l *lectorSVG) forma(tramos []tramoSVG, e estadoSVG) {
	if e.fuera || !e.ve || !e.relleno.hay && !e.trazo.hay {
		return
	}
	l.tramos += len(tramos)
	f := formaSVG{
		tramos: make([]tramoSVG, len(tramos)), relleno: e.relleno, trazo: e.trazo, impar: e.impar,
		punta: e.punta, codo: e.codo, inglete: e.inglete, grosor: e.grosor * e.m.escala(), corrida: e.corrida * e.m.escala(),
	}
	f.relleno.alfa *= e.opaco * e.opRelleno
	f.trazo.alfa *= e.opaco * e.opTrazo
	f.trazo.hay = f.trazo.hay && f.grosor > 0
	caja := ocupaSVG(tramos)
	for _, p := range [2]*pinturaSVG{&f.relleno, &f.trazo} {
		if p.nodo != nil {
			p.grad = l.gradiente(p.nodo, caja, e.m)
			p.hay = p.hay && p.grad != nil
		}
		p.hay = p.hay && p.alfa > 0
	}
	var x, y float64
	for i, t := range tramos {
		f.tramos[i].op = t.op
		for k := 0; k < 6; k += 2 {
			f.tramos[i].p[k], f.tramos[i].p[k+1] = e.m.punto(t.p[k], t.p[k+1])
		}
		for k := range parejasSVG(t.op) {
			nx, ny := f.tramos[i].p[2*k], f.tramos[i].p[2*k+1]
			if t.op != 'M' {
				f.largo += math.Abs(nx-x) + math.Abs(ny-y)
			}
			x, y = nx, ny
		}
	}
	if math.IsNaN(f.largo) || math.IsInf(f.largo, 0) {
		return
	}
	f.rayar(e.rayas, e.m.escala())
	l.s.largo += f.largo
	l.s.formas = append(l.s.formas, f)
}

// rayar le pone sus rayas, `esc` veces lo que dicen.
func (f *formaSVG) rayar(rayas []float64, esc float64) {
	var raya float64
	for _, r := range rayas {
		raya += max(r, 0) * esc
	}
	if raya <= 0 || f.largo/raya > 1e5 || len(rayas) > 64 {
		return // miles de rayas no se distinguen de una línea
	}
	for _, r := range rayas {
		f.rayas = append(f.rayas, max(r, 0)*esc)
	}
	if len(f.rayas)%2 == 1 {
		f.rayas = append(f.rayas, f.rayas...)
		raya *= 2
	}
	f.corrida = math.Mod(math.Mod(f.corrida, raya)+raya, raya)
}

func parejasSVG(op byte) int {
	switch op {
	case 'C':
		return 3
	case 'Z':
		return 0
	}
	return 1
}

// ocupaSVG es lo que ocupa un trazado, para los degradados que van con él.
func ocupaSVG(tramos []tramoSVG) [4]float64 {
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	poner := func(x, y float64) { x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y) }
	var x, y float64
	for _, t := range tramos {
		switch t.op {
		case 'M', 'L':
			x, y = t.p[0], t.p[1]
			poner(x, y)
		case 'C':
			for i := 1; i <= 8; i++ {
				a := float64(i) / 8
				b := 1 - a
				en := func(o, c1, c2, f float64) float64 { return b*b*b*o + 3*b*b*a*c1 + 3*b*a*a*c2 + a*a*a*f }
				poner(en(x, t.p[0], t.p[2], t.p[4]), en(y, t.p[1], t.p[3], t.p[5]))
			}
			x, y = t.p[4], t.p[5]
		}
	}
	return [4]float64{x0, y0, x1 - x0, y1 - y0}
}

// gradiente lee un `<linearGradient>` o un `<radialGradient>` para una forma que ocupa `caja`.
//
// ponytail: el foco de uno radial (`fx`, `fy`) no se mira: va desde su centro.
func (l *lectorSVG) gradiente(n *html.Node, caja [4]float64, m matrizSVG) *gradienteSVG {
	cadena := []*html.Node{n}
	for h := l.citado(n); h != nil && len(cadena) < 8; h = l.citado(h) {
		cadena = append(cadena, h)
	}
	dice := func(nombre, si string) string {
		for _, h := range cadena {
			if v := strings.TrimSpace(atributo(h, nombre)); v != "" {
				return v
			}
		}
		return si
	}
	paradas := l.paradasDe(cadena)
	if len(paradas) == 0 {
		return nil
	}
	enCaja := dice("gradientUnits", "") != "userSpaceOnUse"
	if enCaja && (caja[2] <= 0 || caja[3] <= 0) {
		return nil
	}
	medida := func(nombre, si string, eje int) float64 {
		v, ciento := strings.CutSuffix(dice(nombre, si), "%")
		x, _ := medidaSVG(v)
		switch {
		case !ciento:
			return x
		case enCaja:
			return x / 100
		case eje == 2:
			return x / 100 * math.Hypot(l.s.caja[2], l.s.caja[3]) / math.Sqrt2
		}
		return x / 100 * l.s.caja[2+eje]
	}
	if enCaja {
		m = m.por(matrizSVG{caja[2], 0, 0, caja[3], caja[0], caja[1]})
	}
	m = m.por(leerTransformacion(dice("gradientTransform", "")))
	g := &gradienteSVG{radial: n.Data == "radialGradient", extension: dice("spreadMethod", "pad"), colores: coloresSVG(paradas)}
	if g.radial {
		r := medida("r", "50%", 2)
		m = m.por(matrizSVG{r, 0, 0, r, medida("cx", "50%", 0), medida("cy", "50%", 1)})
	} else {
		x, y := medida("x1", "0%", 0), medida("y1", "0%", 1)
		dx, dy := medida("x2", "100%", 0)-x, medida("y2", "0%", 1)-y
		m = m.por(matrizSVG{dx, dy, -dy, dx, x, y})
	}
	var ok bool
	if g.inversa, ok = m.inversa(); !ok {
		// Sin largo, todo es su último color.
		ultimo := g.colores[len(g.colores)-1]
		for i := range g.colores {
			g.colores[i] = ultimo
		}
	}
	return g
}

// paradasDe son las del primero de `cadena` que las lleve.
func (l *lectorSVG) paradasDe(cadena []*html.Node) []paradaSVG {
	var out []paradaSVG
	for _, n := range cadena {
		for h := n.FirstChild; h != nil && len(out) < maxParadas; h = h.NextSibling {
			if h.Type == html.ElementNode && h.Data == "stop" {
				out = append(out, l.parada(h))
			}
		}
		if len(out) > 0 {
			break
		}
	}
	return out
}

type paradaSVG struct {
	c  color.NRGBA
	en float64
}

// coloresSVG son los de unas paradas, de cero a uno. Al revés que en CSS, cada canal va por su
// lado: la transparencia no los multiplica.
func coloresSVG(paradas []paradaSVG) (out [1024]color.NRGBA) {
	j := 0
	for i := range out {
		t := float64(i) / float64(len(out)-1)
		for j < len(paradas) && paradas[j].en < t {
			j++
		}
		a, b := paradas[max(j-1, 0)], paradas[min(j, len(paradas)-1)]
		f := 0.0
		if b.en > a.en {
			f = min(max((t-a.en)/(b.en-a.en), 0), 1)
		}
		canal := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*f)) }
		out[i] = color.NRGBA{canal(a.c.R, b.c.R), canal(a.c.G, b.c.G), canal(a.c.B, b.c.B), canal(a.c.A, b.c.A)}
	}
	return out
}

func (l *lectorSVG) parada(n *html.Node) paradaSVG {
	c, opaca := color.NRGBA{A: 0xff}, 1.0
	decs := [][2]string{{"stop-color", atributo(n, "stop-color")}, {"stop-opacity", atributo(n, "stop-opacity")}}
	for _, r := range l.reglas {
		if r.sel[0] == '.' && slices.Contains(strings.Fields(atributo(n, "class")), r.sel[1:]) {
			decs = append(decs, declaracionesSVG(r.estilo)...)
		}
	}
	for _, d := range append(decs, declaracionesSVG(atributo(n, "style"))...) {
		switch d[0] {
		case "stop-color":
			if x, ok := tokens.ParseColor(d[1]); ok {
				c = x
			}
		case "stop-opacity":
			if x, ok := medidaSVG(d[1]); ok {
				opaca = min(max(x, 0), 1)
			}
		}
	}
	c.A = uint8(math.Round(float64(c.A) * opaca))
	v, ciento := strings.CutSuffix(strings.TrimSpace(atributo(n, "offset")), "%")
	en, _ := medidaSVG(v)
	if ciento {
		en /= 100
	}
	return paradaSVG{c, min(max(en, 0), 1)}
}

// ---- Los números ----

// medidaSVG es una medida en px: sin unidad, o con una de las que no dependen de nadie.
func medidaSVG(s string) (float64, bool) {
	s = strings.ToLower(strings.TrimSpace(s))
	por := 1.0
	for _, u := range []struct {
		sufijo string
		por    float64
	}{{"px", 1}, {"pt", 96.0 / 72}, {"pc", 16}, {"mm", 96 / 25.4}, {"cm", 96 / 2.54}, {"in", 96}, {"rem", 16}, {"em", 16}, {"ex", 8}} {
		if n, ok := strings.CutSuffix(s, u.sufijo); ok {
			s, por = strings.TrimSpace(n), u.por
			break
		}
	}
	n, ok := numeroCSS(s)
	return float64(n) * por, ok
}

// numerosSVG son los de una lista, separados por lo que sea.
func numerosSVG(s string) []float64 {
	var out []float64
	for s != "" && len(out) < 2*maxTramosSVG {
		n, resto, ok := numeroSVG(s, false)
		if !ok {
			s = s[1:]
			continue
		}
		out, s = append(out, n), resto
	}
	return out
}

// numeroSVG lee el número con el que empieza `s`. bandera: el de un arco, un cero o un uno que
// puede ir pegado al siguiente.
func numeroSVG(s string, bandera bool) (n float64, resto string, ok bool) {
	if bandera && s != "" && (s[0] == '0' || s[0] == '1') {
		return float64(s[0] - '0'), s[1:], true
	}
	signo := func(i int) int {
		if i < len(s) && (s[i] == '-' || s[i] == '+') {
			return i + 1
		}
		return i
	}
	cifras := func(i int) int {
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		return i
	}
	desde := signo(0)
	i := cifras(desde)
	hay := i - desde
	if i < len(s) && s[i] == '.' {
		fin := cifras(i + 1)
		hay += fin - i - 1
		i = fin
	}
	if hay == 0 {
		return 0, s, false
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		if j := signo(i + 1); cifras(j) > j {
			i = cifras(j)
		}
	}
	f, ok := numeroCSS(s[:i])
	return float64(f), s[i:], ok
}

func leerTransformacion(v string) matrizSVG {
	m := sinMover
	for range 32 {
		nombre, resto, ok := strings.Cut(v, "(")
		if !ok {
			break
		}
		dentro, sigue, ok := strings.Cut(resto, ")")
		if !ok {
			break
		}
		v = sigue
		a := numerosSVG(dentro)
		if len(a) == 0 {
			continue
		}
		uno := func(i int, si float64) float64 {
			if i < len(a) {
				return a[i]
			}
			return si
		}
		switch strings.ToLower(strings.Trim(nombre, " ,\t\r\n")) {
		case "matrix":
			if len(a) == 6 {
				m = m.por(matrizSVG(a))
			}
		case "translate":
			m = m.por(matrizSVG{1, 0, 0, 1, a[0], uno(1, 0)})
		case "translatex":
			m = m.por(matrizSVG{1, 0, 0, 1, a[0], 0})
		case "translatey":
			m = m.por(matrizSVG{1, 0, 0, 1, 0, a[0]})
		case "scale":
			m = m.por(matrizSVG{a[0], 0, 0, uno(1, a[0]), 0, 0})
		case "rotate":
			sen, cos := math.Sincos(a[0] * math.Pi / 180)
			x, y := uno(1, 0), uno(2, 0)
			m = m.por(matrizSVG{1, 0, 0, 1, x, y}).por(matrizSVG{cos, sen, -sen, cos, 0, 0}).por(matrizSVG{1, 0, 0, 1, -x, -y})
		case "skewx":
			m = m.por(matrizSVG{1, 0, math.Tan(a[0] * math.Pi / 180), 1, 0, 0})
		case "skewy":
			m = m.por(matrizSVG{1, math.Tan(a[0] * math.Pi / 180), 0, 1, 0, 0})
		}
	}
	return m
}

// ---- El trazado ----

// trazadoSVG va leyendo un `d`.
type trazadoSVG struct {
	out    []tramoSVG
	x, y   float64 // dónde está el lápiz
	x0, y0 float64 // dónde empezó
	cx, cy float64 // el último punto de control, para reflejarlo
	antes  byte
	abrir  bool // tras un `Z`, lo que siga empieza donde aquel
}

var cuantosSVG = map[byte]int{'M': 2, 'L': 2, 'H': 1, 'V': 1, 'C': 6, 'S': 4, 'Q': 4, 'T': 2, 'A': 7, 'Z': 0}

// leerTrazado lee un `d` hasta donde se entienda, como el navegador.
func leerTrazado(d string) []tramoSVG {
	var t trazadoSVG
	var orden byte
	for len(t.out) < maxTramosSVG {
		d = strings.TrimLeft(d, " ,\t\r\n\f")
		if d == "" {
			break
		}
		if c := d[0] &^ 0x20; c >= 'A' && c <= 'Z' {
			if _, ok := cuantosSVG[c]; !ok {
				break
			}
			orden, d = d[0], d[1:]
		} else if orden == 0 || orden&^0x20 == 'Z' {
			break
		}
		if t.out == nil && orden&^0x20 != 'M' {
			break
		}
		var a [7]float64
		for i := range cuantosSVG[orden&^0x20] {
			d = strings.TrimLeft(d, " ,\t\r\n\f")
			n, resto, ok := numeroSVG(d, orden&^0x20 == 'A' && (i == 3 || i == 4))
			if !ok {
				return t.out
			}
			a[i], d = n, resto
		}
		t.poner(orden, a)
		switch orden { // los puntos que sigan a un `M` son líneas
		case 'M':
			orden = 'L'
		case 'm':
			orden = 'l'
		}
	}
	return t.out
}

func (t *trazadoSVG) poner(orden byte, a [7]float64) {
	que := orden &^ 0x20
	if orden != que {
		a = t.absoluta(que, a)
	}
	if t.abrir && que != 'M' && que != 'Z' {
		t.out = append(t.out, tramoSVG{'M', [6]float64{t.x, t.y}})
	}
	t.abrir = t.abrir && que == 'Z'
	reflejo := func(como string) (float64, float64) {
		if strings.IndexByte(como, t.antes) >= 0 {
			return 2*t.x - t.cx, 2*t.y - t.cy
		}
		return t.x, t.y
	}
	switch que {
	case 'M':
		t.x0, t.y0 = a[0], a[1]
		t.lapiz('M', a[0], a[1])
	case 'L':
		t.lapiz('L', a[0], a[1])
	case 'H':
		t.lapiz('L', a[0], t.y)
	case 'V':
		t.lapiz('L', t.x, a[0])
	case 'C':
		t.curva(a[0], a[1], a[2], a[3], a[4], a[5])
	case 'S':
		x, y := reflejo("CS")
		t.curva(x, y, a[0], a[1], a[2], a[3])
	case 'Q':
		t.cuadratica(a[0], a[1], a[2], a[3])
	case 'T':
		x, y := reflejo("QT")
		t.cuadratica(x, y, a[0], a[1])
	case 'A':
		t.arco(a)
	case 'Z':
		if !t.abrir {
			t.out = append(t.out, tramoSVG{op: 'Z'})
		}
		t.x, t.y, t.abrir = t.x0, t.y0, true
	}
	t.antes = que
}

// absoluta pasa a absolutos los números de una orden relativa.
func (t *trazadoSVG) absoluta(que byte, a [7]float64) [7]float64 {
	switch que {
	case 'H':
		a[0] += t.x
	case 'V':
		a[0] += t.y
	case 'A':
		a[5], a[6] = a[5]+t.x, a[6]+t.y
	default:
		for i := 0; i < 6; i += 2 {
			a[i], a[i+1] = a[i]+t.x, a[i+1]+t.y
		}
	}
	return a
}

func (t *trazadoSVG) lapiz(op byte, x, y float64) {
	t.out = append(t.out, tramoSVG{op, [6]float64{x, y}})
	t.x, t.y = x, y
}

func (t *trazadoSVG) curva(x1, y1, x2, y2, x, y float64) {
	t.out = append(t.out, tramoSVG{'C', [6]float64{x1, y1, x2, y2, x, y}})
	t.cx, t.cy, t.x, t.y = x2, y2, x, y
}

func (t *trazadoSVG) cuadratica(cx, cy, x, y float64) {
	t.curva(t.x+(cx-t.x)*2/3, t.y+(cy-t.y)*2/3, x+(cx-x)*2/3, y+(cy-y)*2/3, x, y)
	t.cx, t.cy = cx, cy
}

// arco pasa un `A` a curvas, con las cuentas del apéndice B.2.4 de SVG.
func (t *trazadoSVG) arco(a [7]float64) {
	rx, ry, x, y := math.Abs(a[0]), math.Abs(a[1]), a[5], a[6]
	if rx == 0 || ry == 0 || x == t.x && y == t.y {
		t.lapiz('L', x, y)
		return
	}
	sen, cos := math.Sincos(a[2] * math.Pi / 180)
	dx, dy := (t.x-x)/2, (t.y-y)/2
	px, py := cos*dx+sen*dy, -sen*dx+cos*dy
	if f := px*px/(rx*rx) + py*py/(ry*ry); f > 1 {
		rx, ry = rx*math.Sqrt(f), ry*math.Sqrt(f)
	}
	den := rx*rx*py*py + ry*ry*px*px
	f := math.Sqrt(max(rx*rx*ry*ry-den, 0) / den)
	if a[3] == a[4] {
		f = -f
	}
	qx, qy := f*rx*py/ry, -f*ry*px/rx
	desde := math.Atan2((py-qy)/ry, (px-qx)/rx)
	giro := math.Atan2((-py-qy)/ry, (-px-qx)/rx) - desde
	if a[4] == 0 && giro > 0 {
		giro -= 2 * math.Pi
	} else if a[4] != 0 && giro < 0 {
		giro += 2 * math.Pi
	}
	m := matrizSVG{rx * cos, rx * sen, -ry * sen, ry * cos, cos*qx - sen*qy + (t.x+x)/2, sen*qx + cos*qy + (t.y+y)/2}
	n := int(math.Ceil(math.Abs(giro)/(math.Pi/2) - 1e-9))
	if n < 1 || n > 4 || math.IsNaN(m[4]) || math.IsNaN(m[5]) {
		t.lapiz('L', x, y)
		return
	}
	paso := giro / float64(n)
	k := 4.0 / 3 * math.Tan(paso/4)
	for i := range n {
		s0, c0 := math.Sincos(desde + paso*float64(i))
		s1, c1 := math.Sincos(desde + paso*float64(i+1))
		x1, y1 := m.punto(c0-k*s0, s0+k*c0)
		x2, y2 := m.punto(c1+k*s1, s1-k*c1)
		fx, fy := m.punto(c1, s1)
		if i == n-1 {
			fx, fy = x, y
		}
		t.curva(x1, y1, x2, y2, fx, fy)
	}
}

// ---- Pintar ----

// encajar lleva una `viewBox` a un sitio de w × h con su `preserveAspectRatio`.
func encajar(caja [4]float64, w, h float64, como string) matrizSVG {
	fx, fy := w/caja[2], h/caja[3]
	alinear, modo, _ := strings.Cut(strings.TrimSpace(como), " ")
	if alinear != "none" {
		f := min(fx, fy)
		if strings.TrimSpace(modo) == "slice" {
			f = max(fx, fy)
		}
		fx, fy = f, f
	}
	parte := func(menos, mas string) float64 {
		switch {
		case strings.Contains(alinear, menos):
			return 0
		case strings.Contains(alinear, mas):
			return 1
		}
		return 0.5
	}
	return matrizSVG{
		fx, 0, 0, fy,
		(w-caja[2]*fx)*parte("xMin", "xMax") - caja[0]*fx,
		(h-caja[3]*fy)*parte("YMin", "YMax") - caja[1]*fy,
	}
}

// Suelto dice que no trae lo que mide, solo su proporción: ocupa lo que le den.
func (s *SVG) Suelto() bool { return s.suelto }

// ColorModel, Bounds y At lo hacen una imagen del tamaño que dice, para quien no sepa más.
func (s *SVG) ColorModel() color.Model { return color.RGBAModel }

func (s *SVG) Bounds() image.Rectangle {
	return image.Rect(0, 0, max(int(math.Round(s.an)), 1), max(int(math.Round(s.al)), 1))
}

func (s *SVG) At(x, y int) color.Color {
	b := s.Bounds()
	return s.A(b.Dx(), b.Dy(), color.NRGBA{A: 0xff}).At(x, y)
}

// A es el dibujo para un sitio de w × h puntos de pantalla, o uno más pequeño que estirar; tinta
// es la del texto de alrededor.
func (s *SVG) A(w, h int, tinta color.NRGBA) image.Image {
	if !s.enLinea {
		tinta = color.NRGBA{A: 0xff}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.hecho == nil || s.hechoA != [2]int{w, h} || s.tinta != tinta {
		s.hecho, s.hechoA, s.tinta = s.pintar(w, h, tinta), [2]int{w, h}, tinta
	}
	return s.hecho
}

func (s *SVG) pintar(w, h int, tinta color.NRGBA) image.Image {
	nada := image.NewRGBA(image.Rect(0, 0, 1, 1))
	if w <= 0 || h <= 0 || len(s.formas) == 0 {
		return nada
	}
	w, h = min(w, maxPuntosFondo), min(h, maxPuntosFondo/min(w, maxPuntosFondo))
	m := encajar(s.caja, float64(w), float64(h), s.encaje)
	var puntos float64
	for i := range s.formas {
		b := s.formas[i].sitio(m, w, h)
		puntos += float64(b.Dx()*b.Dy()) * s.formas[i].peso()
	}
	if f := math.Sqrt(puntos / min(max(float64(w*h)*capasSVG, minPuntosSVG), maxPuntosSVG)); f > 1 {
		w, h = max(int(float64(w)/f), 1), max(int(float64(h)/f), 1)
		m = encajar(s.caja, float64(w), float64(h), s.encaje)
	}
	if s.largo*max(math.Abs(m[0]), math.Abs(m[3])) > maxLargoSVG {
		return nada
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range s.formas {
		s.formas[i].pintar(dst, m, tinta)
	}
	return dst
}

// peso es lo que cuesta un punto de la forma, contado en rellenos lisos.
func (f *formaSVG) peso() float64 {
	var n float64
	for _, p := range [2]*pinturaSVG{&f.relleno, &f.trazo} {
		if p.hay {
			n++
		}
		if p.hay && p.grad != nil {
			n += 5
		}
	}
	return n
}

// sitio es lo que ocupa la forma en un dibujo de w × h donde la pone `m`: lo demás no se recorre.
func (f *formaSVG) sitio(m matrizSVG, w, h int) image.Rectangle {
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, t := range f.tramos {
		for k := range parejasSVG(t.op) {
			x, y := m.punto(t.p[2*k], t.p[2*k+1])
			x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
		}
	}
	mas := 1.0
	if f.trazo.hay {
		mas += f.grosor * m.escala() / 2 * max(f.inglete, 1.5) // lo que asoma un pico
	}
	entre := func(v float64, tope int) int { return int(min(max(v, 0), float64(tope))) }
	return image.Rect(entre(math.Floor(x0-mas), w), entre(math.Floor(y0-mas), h), entre(math.Ceil(x1+mas), w), entre(math.Ceil(y1+mas), h))
}

func (f *formaSVG) pintar(dst *image.RGBA, m matrizSVG, tinta color.NRGBA) {
	b := f.sitio(m, dst.Rect.Dx(), dst.Rect.Dy())
	if b.Empty() {
		return
	}
	m = matrizSVG{1, 0, 0, 1, float64(-b.Min.X), float64(-b.Min.Y)}.por(m)
	d := f.trazado(m)
	poner := func(relleno, trazo pinturaSVG, grad *gradienteSVG) {
		hecha := trazarSVG(f.elemento(d, m, relleno, trazo, tinta), b.Dx(), b.Dy())
		if grad != nil {
			grad.tenir(hecha, m)
		}
		draw.Draw(dst, b, hecha, image.Point{}, draw.Over)
	}
	if f.relleno.grad == nil && f.trazo.grad == nil {
		poner(f.relleno, f.trazo, nil)
		return
	}
	if f.relleno.hay {
		poner(f.relleno, pinturaSVG{}, f.relleno.grad)
	}
	if f.trazo.hay {
		poner(pinturaSVG{}, f.trazo, f.trazo.grad)
	}
}

// trazado es el `d` de la forma con sus puntos donde los pone `m`.
func (f *formaSVG) trazado(m matrizSVG) string {
	var b []byte
	for _, t := range f.tramos {
		b = append(b, t.op)
		for k := range parejasSVG(t.op) {
			x, y := m.punto(t.p[2*k], t.p[2*k+1])
			b = strconv.AppendFloat(append(b, ' '), min(max(x, -lejosSVG), lejosSVG), 'f', 2, 64)
			b = strconv.AppendFloat(append(b, ' '), min(max(y, -lejosSVG), lejosSVG), 'f', 2, 64)
		}
	}
	return string(b)
}

// elemento es la forma como la entiende `oksvg`.
func (f *formaSVG) elemento(d string, m matrizSVG, relleno, trazo pinturaSVG, tinta color.NRGBA) string {
	var b strings.Builder
	regla := "nonzero"
	if f.impar {
		regla = "evenodd"
	}
	fmt.Fprintf(&b, `<path d="%s" fill-rule="%s"`, d, regla)
	pintura := func(cual string, p pinturaSVG) {
		if !p.hay {
			fmt.Fprintf(&b, ` %s="none"`, cual)
			return
		}
		c := p.c
		if p.delTexto {
			c = tinta
		}
		fmt.Fprintf(&b, ` %s="#%02x%02x%02x" %s-opacity="%.3f"`, cual, c.R, c.G, c.B, cual, p.alfa*float64(max(c.A, p.minimo()))/255)
	}
	pintura("fill", relleno)
	pintura("stroke", trazo)
	if trazo.hay {
		esc := m.escala()
		codo, punta := "miter", "butt"
		if f.codo == "round" || f.codo == "bevel" {
			codo = f.codo
		}
		if f.punta == "round" || f.punta == "square" {
			punta = f.punta
		}
		fmt.Fprintf(&b, ` stroke-width="%.3f" stroke-linejoin="%s" stroke-linecap="%s" stroke-miterlimit="%.2f"`,
			min(f.grosor*esc, lejosSVG), codo, punta, min(max(f.inglete, 1), 100))
		if len(f.rayas) > 0 {
			rayas := make([]string, len(f.rayas))
			for i, r := range f.rayas {
				rayas[i] = strconv.FormatFloat(r*esc, 'f', 3, 64)
			}
			fmt.Fprintf(&b, ` stroke-dasharray="%s" stroke-dashoffset="%.3f"`, strings.Join(rayas, " "), f.corrida*esc)
		}
	}
	b.WriteString("/>")
	return b.String()
}

// minimo es lo opaca que es al menos: la de un degradado sale entera y luego se tiñe.
func (p pinturaSVG) minimo() uint8 {
	if p.grad != nil {
		return 0xff
	}
	return 0
}

// trazarSVG pinta unos elementos ya limpios. Un fallo de `oksvg` no se lleva la aplicación: no
// salen.
func trazarSVG(elementos string, w, h int) (out *image.NRGBA) {
	defer func() {
		if r := recover(); r != nil {
			out = image.NewNRGBA(image.Rect(0, 0, w, h))
			fyne.LogError("notes: un SVG de un correo no se deja pintar", fmt.Errorf("%v", r))
		}
	}()
	return iconos.RasterizarSVG(fmt.Appendf(nil, `<svg viewBox="0 0 %d %d">%s</svg>`, w, h, elementos), w, h)
}

// tenir cambia el color de lo pintado en `im`, que está donde lo pone `m`, por el del degradado.
func (g *gradienteSVG) tenir(im *image.NRGBA, m matrizSVG) {
	atras, ok := m.inversa()
	if !ok {
		return
	}
	atras = g.inversa.por(atras)
	b := im.Bounds()
	for y := range b.Dy() {
		for x := range b.Dx() {
			px := im.Pix[im.PixOffset(x, y):][:4]
			if px[3] == 0 {
				continue
			}
			t, v := atras.punto(float64(x)+0.5, float64(y)+0.5)
			if g.radial {
				t = math.Hypot(t, v)
			}
			c := g.colores[int(math.Round(g.extender(t)*float64(len(g.colores)-1)))]
			px[0], px[1], px[2], px[3] = c.R, c.G, c.B, uint8(uint32(px[3])*uint32(c.A)/0xff&0xff)
		}
	}
}

func (g *gradienteSVG) extender(t float64) float64 {
	switch {
	case math.IsNaN(t) || math.IsInf(t, 0):
		return 1
	case g.extension == "repeat":
		return t - math.Floor(t)
	case g.extension == "reflect":
		if t = math.Mod(math.Abs(t), 2); t > 1 {
			return 2 - t
		}
		return t
	}
	return min(max(t, 0), 1)
}
