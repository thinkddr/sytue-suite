// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"math"
	"strings"
)

// --- Anotaciones de marcado sin apariencia -----------------------------------
//
// La norma pide que cada anotación traiga su flujo de apariencia (/AP), pero no
// lo exige para las de marcado (§12.5.5: «optional»), y muchas herramientas no
// lo escriben: Okular, pdfAnnotate, las bibliotecas de JavaScript que generan
// PDF y bastantes exportadores de revisión dejan solo el tipo, la geometría y el
// color. Acrobat, Foxit, Poppler y pdf.js las dibujan igualmente a partir de esos
// datos; aquí se quedaban en blanco, y un documento revisado llegaba sin sus
// rectángulos, flechas, trazos a mano ni subrayados.
//
// Lo que se dibuja sale solo del diccionario de la anotación, con las reglas del
// §12.5.6: borde de /BS o /Border, color de /C, relleno de /IC, opacidad de /CA
// y la geometría propia de cada tipo. La apariencia se construye en el espacio
// de la página y con su caja envolvente como /BBox y /Rect a la vez, de modo que
// colocarla no la deforma aunque el /Rect del fichero esté mal (es frecuente que
// no cubra la línea, o que traiga las esquinas al revés).

// ladoIconoNota es el tamaño del globo de una nota (/Text) sin apariencia. Los
// lectores lo dibujan de un tamaño fijo en la esquina de arriba a la izquierda
// de /Rect, que muchas veces es un punto (rc_annotation.pdf trae [50 50 50 50]).
const ladoIconoNota = 20

// marcado acumula el dibujo de una anotación y la caja que ocupa.
type marcado struct {
	l    *lienzo
	ad   pdfDict
	b    strings.Builder
	caja [4]float64
	hay  bool
	gs   pdfDict
	// letra es con la que se rotula, y giro el /Rotate de la página: lo que se lee va
	// derecho como se ve.
	letra  func(string) *letraAnot
	rotulo *letraAnot
	giro   int
}

// aparienciaDeMarcado construye la apariencia de una anotación de marcado que no
// trae /AP. Devuelve también dónde colocarla: su propia caja.
func (l *lienzo) aparienciaDeMarcado(ad pdfDict) (*pdfStream, [4]float64, bool) {
	dib, ok := l.dibujoDeMarcado(ad, l.letraParaRedibujar, 0)
	return l.aparienciaDeDibujo(dib, ok), dib.caja, ok
}

func (l *lienzo) dibujoDeMarcado(ad pdfDict, letra func(string) *letraAnot, giro int) (dibujoAnot, bool) {
	sub, _ := l.d.resolver(ad["Subtype"]).(pdfName)
	var dib dibujoAnot
	if giro != 0 && (sub == "Text" || sub == "FileAttachment" || sub == "Sound" || sub == "Caret") {
		// Un icono tiene arriba y abajo; un subrayado o una línea van donde van.
		if rect, ok := l.rectangulo(ad["Rect"]); ok {
			if rect[2]-rect[0] < 1 || rect[3]-rect[1] < 1 {
				rect = [4]float64{rect[0], rect[3] - ladoIconoNota, rect[0] + ladoIconoNota, rect[3]}
			}
			dib.caja, dib.matriz = cajaDerecha(rect, giro)
			ad = copiaLlana(ad)
			ad["Rect"] = rectPDF(dib.caja)
		}
	}
	m := &marcado{l: l, ad: ad, letra: letra, giro: giro}
	if !m.dibujar(sub) || !m.hay || m.caja[2]-m.caja[0] <= 0 || m.caja[3]-m.caja[1] <= 0 {
		return dibujoAnot{}, false
	}
	if dib.matriz == nil {
		dib.caja = m.caja
	}
	dib.datos, dib.letra = []byte(m.b.String()), m.rotulo
	if m.gs != nil || m.rotulo != nil {
		dib.recursos = pdfDict{}
	}
	if m.gs != nil {
		dib.recursos["ExtGState"] = pdfDict{"GS0": m.gs}
	}
	if m.rotulo != nil {
		dib.recursos["Font"] = pdfDict{"SytueAnotF": m.rotulo.fuente()}
	}
	return dib, true
}

func (m *marcado) dibujar(sub pdfName) bool {
	switch sub {
	case "Square", "Circle":
		return m.figura(sub == "Circle")
	case "Line":
		return m.linea()
	case "Polygon", "PolyLine":
		return m.poligono(sub == "Polygon")
	case "Ink":
		return m.tinta()
	case "Highlight", "Underline", "StrikeOut", "Squiggly":
		return m.sobreTexto(sub)
	case "Text":
		return m.nota()
	case "FileAttachment", "Sound":
		return m.icono(sub)
	case "Caret":
		return m.circunflejo()
	}
	return false
}

// incluir ensancha la caja con un punto y un margen alrededor (el medio grosor
// del trazo, o el tamaño de una punta de flecha).
func (m *marcado) incluir(x, y, margen float64) {
	if math.IsNaN(x) || math.IsNaN(y) || math.IsInf(x, 0) || math.IsInf(y, 0) {
		return
	}
	c := [4]float64{x - margen, y - margen, x + margen, y + margen}
	if !m.hay {
		m.caja, m.hay = c, true
		return
	}
	m.caja = [4]float64{
		math.Min(m.caja[0], c[0]), math.Min(m.caja[1], c[1]),
		math.Max(m.caja[2], c[2]), math.Max(m.caja[3], c[3]),
	}
}

// color lee /C o /IC. Sin la entrada vale el de omisión; con un array vacío (o
// algo que no es un color) no hay color, y lo que iba a pintarse no se pinta.
func (m *marcado) color(clave pdfName, defecto string) string {
	c, hay := m.ad[clave]
	if !hay {
		return defecto
	}
	return colorDeMK(m.l.d.resolver(c))
}

// opacidad pone /CA en un estado gráfico. El resaltado, además, multiplica: es
// lo que deja leer el texto por debajo del color en vez de taparlo.
func (m *marcado) opacidad(multiplicar bool) {
	ca := m.l.opacidadDeAnotacion(m.ad)
	if ca >= 1 && !multiplicar {
		return
	}
	m.gs = pdfDict{"Type": pdfName("ExtGState"), "CA": ca, "ca": ca}
	if multiplicar {
		m.gs["BM"] = pdfName("Multiply")
	}
	m.b.WriteString("/GS0 gs\n")
}

// opacidadDeAnotacion es el /CA de una anotación, entre 0 y 1; sin él, 1.
func (l *lienzo) opacidadDeAnotacion(ad pdfDict) float64 {
	v, ok := ad["CA"]
	if !ok {
		return 1
	}
	return math.Max(0, math.Min(1, comoReal(l.d.resolver(v))))
}

// trazo escribe color, grosor y guiones del borde. Devuelve el grosor que se
// usará: cero si no hay color de trazo o el borde es nulo.
func (m *marcado) trazo(trazo, relleno string) float64 {
	grosor, _, guiones := m.l.bordeDeAnotacion(m.ad)
	if trazo == "" || grosor < 0 {
		grosor = 0
	}
	if trazo != "" {
		m.b.WriteString(trazo + " RG ")
	}
	if relleno != "" {
		m.b.WriteString(relleno + " rg ")
	}
	m.b.WriteString(numPDF(grosor) + " w")
	if len(guiones) > 0 {
		m.b.WriteString(" [")
		for i, g := range guiones {
			if i > 0 {
				m.b.WriteByte(' ')
			}
			m.b.WriteString(numPDF(g))
		}
		m.b.WriteString("] 0 d")
	}
	m.b.WriteString("\n")
	return grosor
}

// pintar cierra un camino según haya borde, relleno o los dos.
func (m *marcado) pintar(grosor float64, relleno string) {
	switch {
	case relleno != "" && grosor > 0:
		m.b.WriteString("B\n")
	case relleno != "":
		m.b.WriteString("f\n")
	default:
		m.b.WriteString("S\n")
	}
}

// figura es /Square o /Circle (§12.5.6.8): el borde va por dentro de /Rect,
// menos lo que aparte /RD, y /IC rellena.
func (m *marcado) figura(circulo bool) bool {
	r, ok := m.l.rectangulo(m.ad["Rect"])
	if !ok {
		return false
	}
	rd := m.l.reales(m.ad["RD"])
	if len(rd) == 4 {
		r = [4]float64{r[0] + rd[0], r[1] + rd[1], r[2] - rd[2], r[3] - rd[3]}
	}
	trazo, relleno := m.color("C", "0 0 0"), m.color("IC", "")
	m.opacidad(false)
	grosor := m.trazo(trazo, relleno)
	if grosor <= 0 && relleno == "" {
		return false
	}
	if i := m.intensidadNube(); i > 0 && m.figuraNube(r, len(rd) == 4, circulo, radioNube(i, grosor), grosor, relleno) {
		m.rotularFigura(r)
		return true
	}
	ancho, alto := r[2]-r[0], r[3]-r[1]
	if ancho <= 0 || alto <= 0 {
		return false
	}
	if grosor >= min(ancho, alto) {
		// El borde la llena entera, y así la pinta PDFium.
		m.b.WriteString(trazo + " rg\n")
		grosor, relleno = 0, trazo
	}
	d := grosor / 2
	if circulo {
		dibujarElipse(&m.b, r, d)
		m.b.WriteString("h ")
	} else {
		m.b.WriteString(numPDF(r[0]+d) + " " + numPDF(r[1]+d) + " " +
			numPDF(ancho-grosor) + " " + numPDF(alto-grosor) + " re ")
	}
	m.pintar(grosor, relleno)
	m.incluir(r[0], r[1], 0)
	m.incluir(r[2], r[3], 0)
	m.rotularFigura(r)
	return true
}

// rotularFigura escribe en su centro lo medido, si lo lleva: el área de un círculo.
func (m *marcado) rotularFigura(r [4]float64) {
	if rot, ok := m.loRotulado(); ok {
		d, _ := ejesVistos(m.giro)
		m.escribirRotulo(rot, [2]float64{(r[0] + r[2]) / 2, (r[1] + r[3]) / 2}, d[0], d[1], -0.35*rot.tam)
	}
}

// linea es /Line (§12.5.6.7): /L con sus terminaciones /LE y, si las hay, las
// líneas de referencia de una cota (/LL, /LLE, /LLO).
func (m *marcado) linea() bool {
	l := m.l.reales(m.ad["L"])
	if len(l) < 4 {
		return false
	}
	p0, p1 := [2]float64{l[0], l[1]}, [2]float64{l[2], l[3]}
	trazo, relleno := m.color("C", "0 0 0"), m.color("IC", "")
	if trazo == "" {
		return false
	}
	m.opacidad(false)
	grosor := m.trazo(trazo, relleno)
	if grosor <= 0 {
		return false
	}
	dx, dy := p1[0]-p0[0], p1[1]-p0[1]
	largo := math.Hypot(dx, dy)
	if ll := comoReal(m.l.d.resolver(m.ad["LL"])); ll != 0 && largo > 0 {
		// Positivo es «en el sentido de las agujas del reloj» al ir de p0 a p1.
		px, py := dy/largo, -dx/largo
		signo := math.Copysign(1, ll)
		lle := math.Abs(comoReal(m.l.d.resolver(m.ad["LLE"])))
		llo := math.Abs(comoReal(m.l.d.resolver(m.ad["LLO"])))
		for _, p := range [2][2]float64{p0, p1} {
			a := [2]float64{p[0] + px*signo*llo, p[1] + py*signo*llo}
			b := [2]float64{p[0] + px*(ll+signo*lle), p[1] + py*(ll+signo*lle)}
			m.segmento(a, b, grosor)
		}
		p0 = [2]float64{p0[0] + px*ll, p0[1] + py*ll}
		p1 = [2]float64{p1[0] + px*ll, p1[1] + py*ll}
	}
	if !m.conRotulo(p0, p1, grosor) {
		m.segmento(p0, p1, grosor)
	}
	finales := m.terminaciones()
	m.terminacion(finales[0], p0, p1, grosor, relleno)
	m.terminacion(finales[1], p1, p0, grosor, relleno)
	return true
}

// conRotulo traza la línea con lo que dice escrito encima, si lo lleva (/Cap): lo medido
// en una cota. Va en el sentido de la línea y en un hueco de ella, o por encima si no cabe
// o lo pide /CP. Falso si no hay nada que escribir.
func (m *marcado) conRotulo(p0, p1 [2]float64, grosor float64) bool {
	largo := math.Hypot(p1[0]-p0[0], p1[1]-p0[1])
	r, ok := m.loRotulado()
	if !ok || largo <= 0 {
		return false
	}
	ux, uy := (p1[0]-p0[0])/largo, (p1[1]-p0[1])/largo
	cx, cy := (p0[0]+p1[0])/2, (p0[1]+p1[1])/2
	base := -0.35 * r.tam // a media altura de la línea
	hueco := r.ancho/2 + 0.3*r.tam
	puntas := 4 * grosor
	for _, e := range m.terminaciones() {
		if strings.HasSuffix(string(e), "Arrow") {
			puntas = 6*grosor + 10 // y un poco de línea detrás de cada una
		}
	}
	if cp, _ := m.l.d.resolver(m.ad["CP"]).(pdfName); cp != "Top" && largo > 2*hueco+puntas {
		m.segmento(p0, [2]float64{cx - ux*hueco, cy - uy*hueco}, grosor)
		m.segmento([2]float64{cx + ux*hueco, cy + uy*hueco}, p1, grosor)
	} else {
		m.segmento(p0, p1, grosor)
		base = grosor/2 + 0.3*r.tam
	}
	m.escribirRotulo(r, [2]float64{cx, cy}, ux, uy, base)
	return true
}

// rotuloDeLinea es lo que lleva escrito una medición y con qué letra.
type rotuloDeLinea struct {
	texto      string
	tam, ancho float64
	color      [3]float64
}

func (m *marcado) loRotulado() (rotuloDeLinea, bool) {
	d := m.l.d
	texto := strings.TrimSpace(d.loQueDice(m.ad))
	if lleva, _ := d.resolver(m.ad["Cap"]).(bool); !lleva || texto == "" || strings.ContainsAny(texto, "\r\n") {
		return rotuloDeLinea{}, false
	}
	letra := m.letra(texto)
	if letra == nil || letra.f != nil && !letra.escribe(texto) {
		return rotuloDeLinea{}, false
	}
	da, _ := d.resolver(m.ad["DA"]).(pdfString)
	tam, color := interpretarDA(string(da))
	if tam <= 0 {
		tam = 11
	}
	tam, color = m.l.estiloDelTextoRico(m.ad, tam, color)
	m.rotulo = letra
	return rotuloDeLinea{texto: texto, tam: tam, ancho: letra.ancho(texto, tam), color: color}, true
}

// escribirRotulo lo escribe centrado en ese punto, en esa dirección y a esa altura sobre
// ella. Cabeza abajo no se lee: visto con la página girada, va de izquierda a derecha o de
// abajo arriba.
func (m *marcado) escribirRotulo(r rotuloDeLinea, en [2]float64, ux, uy, base float64) {
	sen, cos := math.Sincos(float64(m.giro) * math.Pi / 180)
	if x, y := ux*cos+uy*sen, uy*cos-ux*sen; x < -1e-6 || x < 1e-6 && y < 0 {
		ux, uy = -ux, -uy
	}
	sitio := func(x, y float64) [2]float64 { return [2]float64{en[0] + ux*x - uy*y, en[1] + uy*x + ux*y} }
	o := sitio(-r.ancho/2, base)
	m.b.WriteString("q " + numPDF(r.color[0]) + " " + numPDF(r.color[1]) + " " + numPDF(r.color[2]) + " rg BT /SytueAnotF " + numPDF(r.tam) + " Tf " +
		numPDFDecimales(ux, 5) + " " + numPDFDecimales(uy, 5) + " " + numPDFDecimales(-uy, 5) + " " + numPDFDecimales(ux, 5) + " " +
		numPDF(o[0]) + " " + numPDF(o[1]) + " Tm " + m.rotulo.tj(r.texto) + " Tj ET Q\n")
	for _, p := range [4][2]float64{{-r.ancho / 2, base - 0.25*r.tam}, {r.ancho / 2, base - 0.25*r.tam}, {-r.ancho / 2, base + r.tam}, {r.ancho / 2, base + r.tam}} {
		q := sitio(p[0], p[1])
		m.incluir(q[0], q[1], 0)
	}
}

// rotularPoligono escribe lo medido: un área, en su centro; un perímetro, sobre su tramo
// más largo.
func (m *marcado) rotularPoligono(pts [][2]float64, cerrado bool, grosor float64) {
	r, ok := m.loRotulado()
	if !ok {
		return
	}
	if cerrado {
		d, _ := ejesVistos(m.giro)
		m.escribirRotulo(r, centroDe(pts), d[0], d[1], -0.35*r.tam)
		return
	}
	mejor, largo := 1, 0.0
	for i := 1; i < len(pts); i++ {
		if l := math.Hypot(pts[i][0]-pts[i-1][0], pts[i][1]-pts[i-1][1]); l > largo {
			mejor, largo = i, l
		}
	}
	a, b := pts[mejor-1], pts[mejor]
	if largo > 0 {
		m.escribirRotulo(r, [2]float64{(a[0] + b[0]) / 2, (a[1] + b[1]) / 2}, (b[0]-a[0])/largo, (b[1]-a[1])/largo, grosor/2+0.3*r.tam)
	}
}

// segmento traza una recta suelta.
func (m *marcado) segmento(a, b [2]float64, grosor float64) {
	m.b.WriteString(numPDF(a[0]) + " " + numPDF(a[1]) + " m " + numPDF(b[0]) + " " + numPDF(b[1]) + " l S\n")
	m.incluir(a[0], a[1], grosor)
	m.incluir(b[0], b[1], grosor)
}

// terminaciones lee /LE: dos nombres, el del principio y el del final.
func (m *marcado) terminaciones() [2]pdfName {
	var out [2]pdfName
	if arr, ok := m.l.d.resolver(m.ad["LE"]).(pdfArray); ok {
		for i := 0; i < len(arr) && i < 2; i++ {
			out[i], _ = m.l.d.resolver(arr[i]).(pdfName)
		}
	}
	return out
}

// terminacion dibuja la punta de una línea (tabla 179): `en` es el extremo y
// `desde` el punto del que viene la línea. Las cerradas se rellenan con /IC.
func (m *marcado) terminacion(estilo pdfName, en, desde [2]float64, grosor float64, relleno string) {
	dx, dy := en[0]-desde[0], en[1]-desde[1]
	largo := math.Hypot(dx, dy)
	if largo < 1e-9 || estilo == "" || estilo == "None" {
		return
	}
	ux, uy := dx/largo, dy/largo
	px, py := -uy, ux
	t := 3*grosor + 3 // lado de la punta: crece con la línea, como en los lectores
	punto := func(a, b float64) [2]float64 { return [2]float64{en[0] + ux*a + px*b, en[1] + uy*a + py*b} }
	cerrada := func(pts ...[2]float64) {
		dibujarPolilinea(&m.b, pts, true)
		m.pintarPunta(relleno)
		for _, p := range pts {
			m.incluir(p[0], p[1], grosor)
		}
	}
	abierta := func(pts ...[2]float64) {
		dibujarPolilinea(&m.b, pts, false)
		m.b.WriteString("S\n")
		for _, p := range pts {
			m.incluir(p[0], p[1], grosor)
		}
	}
	switch estilo {
	case "Square":
		cerrada(punto(-t/2, -t/2), punto(t/2, -t/2), punto(t/2, t/2), punto(-t/2, t/2))
	case "Circle":
		dibujarElipse(&m.b, [4]float64{en[0] - t/2, en[1] - t/2, en[0] + t/2, en[1] + t/2}, 0)
		m.b.WriteString("h ")
		m.pintarPunta(relleno)
		m.incluir(en[0], en[1], t/2+grosor)
	case "Diamond":
		cerrada(punto(-t/2, 0), punto(0, -t/2), punto(t/2, 0), punto(0, t/2))
	case "OpenArrow":
		abierta(punto(-t, t/2), en, punto(-t, -t/2))
	case "ClosedArrow":
		cerrada(punto(-t, t/2), en, punto(-t, -t/2))
	case "ROpenArrow":
		abierta(punto(t, t/2), en, punto(t, -t/2))
	case "RClosedArrow":
		cerrada(punto(t, t/2), en, punto(t, -t/2))
	case "Butt":
		abierta(punto(0, t/2), punto(0, -t/2))
	case "Slash":
		// Unos 30° en el sentido de las agujas del reloj desde la perpendicular.
		s, c := math.Sincos(math.Pi / 6)
		abierta(punto(s*t/2, c*t/2), punto(-s*t/2, -c*t/2))
	}
}

// pintarPunta rellena una punta cerrada con /IC; sin /IC queda hueca.
func (m *marcado) pintarPunta(relleno string) {
	if relleno != "" {
		m.b.WriteString("B\n")
		return
	}
	m.b.WriteString("S\n")
}

// poligono es /Polygon y /PolyLine (§12.5.6.9): /Vertices, cerrado y relleno
// con /IC el primero, abierto y con /LE en los extremos el segundo.
func (m *marcado) poligono(cerrado bool) bool {
	v := m.l.reales(m.ad["Vertices"])
	if len(v) < 4 {
		return false
	}
	pts := make([][2]float64, 0, len(v)/2)
	for i := 0; i+1 < len(v); i += 2 {
		pts = append(pts, [2]float64{v[i], v[i+1]})
	}
	trazo, relleno := m.color("C", "0 0 0"), ""
	if cerrado {
		relleno = m.color("IC", "")
	}
	m.opacidad(false)
	grosor := m.trazo(trazo, relleno)
	if grosor <= 0 && relleno == "" {
		return false
	}
	// /BE solo vale para el polígono (§12.5.6.9).
	if i := m.intensidadNube(); i > 0 && cerrado {
		radio := radioNube(i, grosor)
		if !m.nube(centrosPorLados(sentidoAntihorario(pts), 1.4*radio), radio, grosor, relleno) {
			return false
		}
		m.rotularPoligono(pts, true, grosor)
		return true
	}
	if !cerrado && m.medidaPropia(pts, grosor) {
		return true
	}
	dibujarPolilinea(&m.b, pts, cerrado)
	m.pintar(grosor, relleno)
	for _, p := range pts {
		m.incluir(p[0], p[1], grosor)
	}
	if !cerrado && grosor > 0 {
		finales := m.terminaciones()
		relleno := m.color("IC", "")
		if relleno != "" {
			m.b.WriteString(relleno + " rg\n")
		}
		m.terminacion(finales[0], pts[0], pts[1], grosor, relleno)
		m.terminacion(finales[1], pts[len(pts)-1], pts[len(pts)-2], grosor, relleno)
	}
	m.rotularPoligono(pts, cerrado, grosor)
	return true
}

// tinta es /Ink (§12.5.6.13): cada trazo de /InkList, con puntas y uniones
// redondas, que es como se ve un trazo a mano.
func (m *marcado) tinta() bool {
	lista, ok := m.l.d.resolver(m.ad["InkList"]).(pdfArray)
	if !ok {
		return false
	}
	trazo := m.color("C", "0 0 0")
	if trazo == "" {
		return false
	}
	m.opacidad(false)
	grosor := m.trazo(trazo, "")
	if grosor <= 0 {
		return false
	}
	m.b.WriteString("1 J 1 j\n")
	for _, t := range lista {
		v := m.l.reales(t)
		if len(v) < 2 {
			continue
		}
		pts := make([][2]float64, 0, len(v)/2)
		for i := 0; i+1 < len(v); i += 2 {
			pts = append(pts, [2]float64{v[i], v[i+1]})
			m.incluir(v[i], v[i+1], grosor)
		}
		if len(pts) == 1 {
			// Un toque sin arrastrar: con la punta redonda queda un punto.
			pts = append(pts, pts[0])
		}
		dibujarPolilinea(&m.b, pts, false)
		m.b.WriteString("S\n")
	}
	return true
}

// cuadroDeTexto es una de las /QuadPoints ya ordenada: la base y el techo de la
// línea marcada, los dos de izquierda a derecha.
type cuadroDeTexto struct{ base, techo [2][2]float64 }

// cuadrosDeTexto lee /QuadPoints. Un cuadro recto, con los lados paralelos a
// los ejes, se toma como PDFium: su rectángulo, con la base abajo y de
// izquierda a derecha, en el orden que vengan las esquinas (la zeta de Acrobat,
// la de la norma, de abajo arriba o por columnas, como las de un carácter en
// issue13447.pdf). Un cuadro girado sigue el texto: la norma dibuja las cuatro
// esquinas en sentido antihorario, pero Acrobat —y con él casi todo el mundo—
// las escribe arriba-izquierda, arriba-derecha, abajo-izquierda, abajo-derecha;
// se distingue por el lado en que cae el tercer punto respecto de los dos
// primeros. Sin /QuadPoints no hay nada que marcar: la norma las exige y
// PDFium, sin ellas, no pinta nada, aunque haya /Rect.
func (m *marcado) cuadrosDeTexto() []cuadroDeTexto {
	q := m.l.reales(m.ad["QuadPoints"])
	var out []cuadroDeTexto
	for i := 0; i+8 <= len(q); i += 8 {
		p := [4][2]float64{{q[i], q[i+1]}, {q[i+2], q[i+3]}, {q[i+4], q[i+5]}, {q[i+6], q[i+7]}}
		// Con la página girada manda el orden de las esquinas: el texto que se ve derecho
		// va de abajo arriba en ella.
		if c, ok := cuadroRecto(p); ok && m.giro == 0 {
			out = append(out, c)
		} else {
			out = append(out, cuadroGirado(p))
		}
	}
	return out
}

// cuadroRecto es el rectángulo de cuatro esquinas que caen, cada una, en una
// esquina de su caja: falso si el cuadro está girado.
func cuadroRecto(p [4][2]float64) (cuadroDeTexto, bool) {
	x0, y0, x1, y1 := p[0][0], p[0][1], p[0][0], p[0][1]
	for _, e := range p[1:] {
		x0, y0 = math.Min(x0, e[0]), math.Min(y0, e[1])
		x1, y1 = math.Max(x1, e[0]), math.Max(y1, e[1])
	}
	const tol = 1e-3
	cerca := func(a, b float64) bool { return math.Abs(a-b) <= tol }
	for _, e := range p {
		if !(cerca(e[0], x0) || cerca(e[0], x1)) || !(cerca(e[1], y0) || cerca(e[1], y1)) {
			return cuadroDeTexto{}, false
		}
	}
	return cuadroDeTexto{
		base:  [2][2]float64{{x0, y0}, {x1, y0}},
		techo: [2][2]float64{{x0, y1}, {x1, y1}},
	}, true
}

// cuadroGirado ordena un cuadro girado por el sentido del texto, que es el de
// las dos primeras esquinas.
func cuadroGirado(p [4][2]float64) cuadroDeTexto {
	p1, p2, p3, p4 := p[0], p[1], p[2], p[3]
	ux, uy := p2[0]-p1[0], p2[1]-p1[1]
	vx, vy := p3[0]-p1[0], p3[1]-p1[1]
	// El otro par se pone en el sentido de los dos primeros: la norma lo da al
	// revés (arriba-derecha, arriba-izquierda).
	enSentido := func(a, b [2]float64) [2][2]float64 {
		if (b[0]-a[0])*ux+(b[1]-a[1])*uy < 0 {
			return [2][2]float64{b, a}
		}
		return [2][2]float64{a, b}
	}
	if ux*vy-uy*vx <= 0 {
		return cuadroDeTexto{base: enSentido(p3, p4), techo: [2][2]float64{p1, p2}}
	}
	return cuadroDeTexto{base: [2][2]float64{p1, p2}, techo: enSentido(p3, p4)}
}

// Medidas del marcado de texto sin apariencia, las de PDFium: una raya de un
// punto, un punto por encima de la base al subrayar y a media altura al tachar,
// y dientes de dos puntos de alto cada dos puntos al ondular, sea cual sea la
// altura de la línea.
const (
	grosorMarcado  = 1.0
	alturaSubrayar = 1.0
	dienteOndulado = 2.0
)

// sobreTexto es el marcado de texto (§12.5.6.10): resaltar rellena el cuadro,
// y subrayar, tachar y ondular trazan una raya fina con las medidas de PDFium.
// La caja es la de los cuadros, sin margen: lo que el trazo saca de ella queda
// recortado, como en PDFium, que pone esa misma caja como /BBox.
func (m *marcado) sobreTexto(sub pdfName) bool {
	cuadros := m.cuadrosDeTexto()
	if len(cuadros) == 0 {
		return false
	}
	resaltar := sub == "Highlight"
	color, ok := m.colorDeMarcado(resaltar)
	if !ok {
		return false
	}
	m.opacidad(resaltar)
	if resaltar {
		m.b.WriteString(color + " rg\n")
	} else {
		m.b.WriteString(color + " RG " + numPDF(grosorMarcado) + " w\n")
	}
	for _, c := range cuadros {
		b0, b1, t0, t1 := c.base[0], c.base[1], c.techo[0], c.techo[1]
		alto := math.Hypot(t0[0]-b0[0], t0[1]-b0[1])
		if alto <= 0 {
			continue
		}
		// Vector unitario hacia arriba de la línea, para desplazar la raya.
		ax, ay := (t0[0]-b0[0])/alto, (t0[1]-b0[1])/alto
		en := func(p [2]float64, h float64) [2]float64 { return [2]float64{p[0] + ax*h, p[1] + ay*h} }
		switch sub {
		case "Highlight":
			dibujarPolilinea(&m.b, [][2]float64{b0, b1, t1, t0}, true)
			m.b.WriteString("f\n")
		case "Underline":
			dibujarPolilinea(&m.b, [][2]float64{en(b0, alturaSubrayar), en(b1, alturaSubrayar)}, false)
			m.b.WriteString("S\n")
		case "StrikeOut":
			dibujarPolilinea(&m.b, [][2]float64{en(b0, alto/2), en(b1, alto/2)}, false)
			m.b.WriteString("S\n")
		case "Squiggly":
			m.ondas(b0, b1, ax, ay)
		}
		for _, p := range [4][2]float64{b0, b1, t0, t1} {
			m.incluir(p[0], p[1], 0)
		}
	}
	return true
}

// colorDeMarcado es el /C del marcado de texto. Sin él (o si no es un array),
// amarillo al resaltar y negro lo demás. Un array vacío es transparente, como
// dice la norma, y no se pinta nada; PDFium lo pinta negro. Con un número de
// componentes que no es un color, negro, como PDFium.
func (m *marcado) colorDeMarcado(resaltar bool) (string, bool) {
	arr, ok := m.l.d.resolver(m.ad["C"]).(pdfArray)
	switch {
	case !ok && resaltar:
		return "1 1 0", true
	case !ok:
		return "0 0 0", true
	case len(arr) == 0:
		return "", false
	}
	if c := colorDeMK(arr); c != "" {
		return c, true
	}
	return "0 0 0", true
}

// ondas dibuja el dentado del ondulado a lo largo de la base: una onda
// triangular que empieza arriba, baja a la base cada dos puntos y acaba donde
// acaba la línea, a la altura que le toque ahí.
func (m *marcado) ondas(b0, b1 [2]float64, ax, ay float64) {
	largo := math.Hypot(b1[0]-b0[0], b1[1]-b0[1])
	if largo <= 0 || math.IsInf(largo, 0) {
		return
	}
	dx, dy := (b1[0]-b0[0])/largo, (b1[1]-b0[1])/largo
	altura := func(d float64) float64 {
		f := math.Mod(d, 2*dienteOndulado)
		if f <= dienteOndulado {
			return dienteOndulado - f
		}
		return f - dienteOndulado
	}
	punto := func(d float64) [2]float64 {
		h := altura(d)
		return [2]float64{b0[0] + dx*d + ax*h, b0[1] + dy*d + ay*h}
	}
	n := int(math.Min(math.Floor(largo/dienteOndulado), 10000))
	pts := make([][2]float64, 0, n+2)
	for i := 0; i <= n; i++ {
		pts = append(pts, punto(float64(i)*dienteOndulado))
	}
	if float64(n)*dienteOndulado < largo {
		pts = append(pts, punto(largo))
	}
	dibujarPolilinea(&m.b, pts, false)
	m.b.WriteString("S\n")
}

// nota es /Text (§12.5.6.4): un globo de comentario del color de /C (amarillo
// si no lo dice) en la esquina de arriba a la izquierda de /Rect.
func (m *marcado) nota() bool {
	r, ok := m.l.rectangulo(m.ad["Rect"])
	if !ok {
		return false
	}
	color := m.color("C", "1 1 0")
	if color == "" {
		color = "1 1 0"
	}
	m.opacidad(false)
	x0, y1 := r[0], r[3]
	const l = ladoIconoNota
	// Cuerpo del globo con su pico, bordeado en gris oscuro para que se vea
	// también sobre fondo claro, y tres renglones dentro.
	m.b.WriteString(color + " rg 0.25 G 0.8 w 1 j\n")
	cuerpo := [][2]float64{
		{x0 + 1, y1 - 1},
		{x0 + l - 1, y1 - 1},
		{x0 + l - 1, y1 - l*0.7},
		{x0 + l*0.45, y1 - l*0.7},
		{x0 + l*0.25, y1 - l + 1},
		{x0 + l*0.25, y1 - l*0.7},
		{x0 + 1, y1 - l*0.7},
	}
	dibujarPolilinea(&m.b, cuerpo, true)
	m.b.WriteString("B\n")
	if c, ok := rgbDeMK(m.l.d.resolver(m.ad["C"])); ok && 0.3*c[0]+0.59*c[1]+0.11*c[2] < 0.5 {
		m.b.WriteString("1 G\n") // grises no se verían
	}
	for i := 1; i <= 3; i++ {
		y := y1 - 1 - (l*0.7-1)*float64(i)/4
		dibujarPolilinea(&m.b, [][2]float64{{x0 + l*0.2, y}, {x0 + l*0.8, y}}, false)
		m.b.WriteString("S\n")
	}
	m.incluir(x0, y1-l, 0)
	m.incluir(x0+l, y1, 0)
	return true
}

// icono dibuja un /FileAttachment o un /Sound sin apariencia con el icono de su
// /Name (§12.5.6.15 y §12.5.6.16): PushPin, Paperclip, Graph o Tag, y Speaker o
// Mic; uno que no es de la norma toma el primero, el de omisión. Como en
// Poppler, el icono ocupa /Rect, sobre un cuadro del color de /C si lo hay; el
// icono va en blanco sobre el cuadro y en gris oscuro sin él. Un /Rect de un
// punto lo lleva de 20 en su esquina de arriba a la izquierda, como las notas.
func (m *marcado) icono(sub pdfName) bool {
	r, ok := m.l.rectangulo(m.ad["Rect"])
	if !ok {
		return false
	}
	if r[2]-r[0] < 1 || r[3]-r[1] < 1 {
		r = [4]float64{r[0], r[3] - ladoIconoNota, r[0] + ladoIconoNota, r[3]}
	}
	nombre, _ := m.l.d.resolver(m.ad["Name"]).(pdfName)
	fondo := m.color("C", "")
	if _, ok := m.ad["C"]; ok && fondo == "" {
		return false // /C []: sin color, no se pinta
	}
	m.opacidad(false)
	sx, sy := (r[2]-r[0])/ladoIconoNota, (r[3]-r[1])/ladoIconoNota
	m.b.WriteString("q " + numPDF(sx) + " 0 0 " + numPDF(sy) + " " + numPDF(r[0]) + " " + numPDF(r[1]) + " cm\n")
	color := "0.25 0.25 0.25"
	if fondo != "" {
		m.b.WriteString(fondo + " rg 1 1 18 18 re f\n")
		color = "1 1 1"
	}
	dibujarIcono(&m.b, sub, nombre, color)
	m.b.WriteString("Q\n")
	m.incluir(r[0], r[1], 0)
	m.incluir(r[2], r[3], 0)
	return true
}

// dibujarIcono traza, del color dado, el icono de un adjunto o un sonido en el
// cuadro de 20 puntos que empieza en el origen.
func dibujarIcono(b *strings.Builder, sub, nombre pdfName, color string) {
	if sub == "FileAttachment" && nombre == "Paperclip" {
		dibujarClip(b, 0, 0, color)
		return
	}
	b.WriteString(color + " RG 1.3 w 1 J 1 j\n")
	var trazos string
	switch {
	case sub == "Sound" && nombre == "Mic":
		// Cápsula, su horquilla, el pie y la base.
		trazos = "8 11 m 8 15 l 8 17.7 12 17.7 12 15 c 12 11 l 12 8.3 8 8.3 8 11 c h S\n" +
			"5.5 11 m 5.5 5.6 14.5 5.6 14.5 11 c S 10 7 m 10 3.5 l S 6.5 3.5 m 13.5 3.5 l S\n"
	case sub == "Sound":
		// Altavoz: la caja, el cono y dos ondas.
		trazos = "3 8 m 6 8 l 10 4 l 10 16 l 6 12 l 3 12 l h S\n" +
			"12.5 7.5 m 14 9 14 11 12.5 12.5 c S 14.5 5 m 17.3 8 17.3 12 14.5 15 c S\n"
	case nombre == "Graph":
		// Ejes, una línea que sube y su punta.
		trazos = "4 16 m 4 4 l 16 4 l S 6 7 m 9 11 l 12 9 l 15.5 13.5 l S 13 13.8 m 15.5 13.5 l 15.3 11 l S\n"
	case nombre == "Tag":
		// Etiqueta con su ojal y dos renglones.
		trazos = "3 10 m 10 17 l 17 17 l 17 10 l 10 3 l h S\n" +
			"14.6 14 m 14.6 14.9 13.1 14.9 13.1 14 c 13.1 13.1 14.6 13.1 14.6 14 c S\n" +
			"7 10 m 10.5 13.5 l S 9 8 m 12.5 11.5 l S\n"
	default: // PushPin, el de omisión
		// Chincheta inclinada: la aguja, el cuerpo y la cabeza.
		trazos = "4 4 m 8.5 8.5 l S 6.5 10.5 m 10.5 6.5 l S\n" +
			"8 10 m 10 8 l 13.5 11.5 l 11.5 13.5 l h S 10.5 16 m 16 10.5 l S\n"
	}
	b.WriteString(trazos)
}

// circunflejo dibuja un /Caret sin apariencia (§12.5.6.11): el signo de
// inserción, relleno del color de /C, dentro de /Rect menos /RD. Poppler no lo
// pinta, así que sin /C no se inventa un color: el de veraPDF
// `6-3-3-t01-fail-n.pdf` ocupa la página entera y la taparía de negro.
func (m *marcado) circunflejo() bool {
	r, ok := m.l.rectangulo(m.ad["Rect"])
	if !ok {
		return false
	}
	if rd := m.l.reales(m.ad["RD"]); len(rd) == 4 {
		r = [4]float64{r[0] + rd[0], r[1] + rd[1], r[2] - rd[2], r[3] - rd[3]}
	}
	color := m.color("C", "")
	w, h := r[2]-r[0], r[3]-r[1]
	if color == "" || w <= 0 || h <= 0 {
		return false
	}
	m.opacidad(false)
	x0, y0, x1, y1, xm := r[0], r[1], r[2], r[3], (r[0]+r[2])/2
	p := func(x, y float64) string { return numPDF(x) + " " + numPDF(y) }
	// Dos brazos curvos que se juntan arriba y una base hundida hacia dentro.
	m.b.WriteString(color + " rg\n" + p(x0, y0) + " m\n" +
		p(x0+0.35*w, y0+0.3*h) + " " + p(xm-0.05*w, y1-0.25*h) + " " + p(xm, y1) + " c\n" +
		p(xm+0.05*w, y1-0.25*h) + " " + p(x1-0.35*w, y0+0.3*h) + " " + p(x1, y0) + " c\n" +
		p(x1-0.25*w, y0) + " " + p(xm+0.1*w, y0+0.35*h) + " " + p(xm, y0+0.35*h) + " c\n" +
		p(xm-0.1*w, y0+0.35*h) + " " + p(x0+0.25*w, y0) + " " + p(x0, y0) + " c\nf\n")
	m.incluir(x0, y0, 0)
	m.incluir(x1, y1, 0)
	return true
}

// textosDeSello son los catorce sellos con nombre de la tabla 181 (§12.5.6.12)
// y lo que llevan escrito.
var textosDeSello = map[pdfName]string{
	"Approved": "APPROVED", "AsIs": "AS IS", "Confidential": "CONFIDENTIAL",
	"Departmental": "DEPARTMENTAL", "Draft": "DRAFT", "Experimental": "EXPERIMENTAL",
	"Expired": "EXPIRED", "Final": "FINAL", "ForComment": "FOR COMMENT",
	"ForPublicRelease": "FOR PUBLIC RELEASE", "NotApproved": "NOT APPROVED",
	"NotForPublicRelease": "NOT FOR PUBLIC RELEASE", "Sold": "SOLD", "TopSecret": "TOP SECRET",
}

// aparienciaDeSello dibuja un /Stamp que no trae /AP con el sello de su /Name,
// que si falta es Draft: el recuadro y el texto, en el color de /C (gris
// oscuro si no hay) y con la opacidad de /CA. Acrobat y Poppler los pintan;
// aquí no se veían (`6-3-3-t01-fail-m.pdf` de veraPDF es un «Draft» que ocupa
// la página entera). Un nombre que no es de los catorce no se inventa. Uno
// que trae /AP pero sin /N —vacío, o con solo /D o /R— se queda sin sello: ni
// PDFium ni Poppler pintan nada, y aquí salía un Draft del tamaño de la página
// en xfdfStampWithAppearance.pdf de iText. Con un /N que no vale (un
// diccionario de estados vacío), Poppler sí lo pinta, y aquí también.
func (l *lienzo) aparienciaDeSello(ad pdfDict) *pdfStream {
	return l.aparienciaDeDibujo(l.dibujoDeSello(ad, func(string) *letraAnot { return nil }, 0))
}

func (l *lienzo) dibujoDeSello(ad pdfDict, letra func(string) *letraAnot, giro int) (dibujoAnot, bool) {
	if sub, _ := l.d.resolver(ad["Subtype"]).(pdfName); sub != "Stamp" {
		return dibujoAnot{}, false
	}
	if ap, ok := l.d.resolver(ad["AP"]).(pdfDict); ok && l.d.resolver(ap["N"]) == nil {
		return dibujoAnot{}, false
	}
	nombre := pdfName("Draft")
	if n, ok := l.d.resolver(ad["Name"]).(pdfName); ok {
		nombre = n
	}
	texto, ok := textosDeSello[nombre]
	if !ok {
		return dibujoAnot{}, false
	}
	rect, ok := l.rectangulo(ad["Rect"])
	if !ok || rect[2]-rect[0] <= 0 || rect[3]-rect[1] <= 0 {
		return dibujoAnot{}, false
	}
	color := [3]float64{0.2, 0.2, 0.2}
	if c, hay := ad["C"]; hay {
		if color, ok = rgbDeMK(l.d.resolver(c)); !ok {
			return dibujoAnot{}, false // /C [] es «sin color»: no hay con qué pintarlo
		}
	}
	dib := dibujoAnot{caja: rect, letra: letra(texto)}
	if giro != 0 {
		dib.caja, dib.matriz = cajaDerecha(rect, giro)
	}
	a := Anotacion{Tipo: AnotSello, Rect: dib.caja, Etiqueta: texto, Color: color, Opacidad: l.opacidadDeAnotacion(ad), Grosor: 2, letra: dib.letra}
	dib.datos, dib.recursos = a.apariencia()
	return dib, dib.datos != nil
}
