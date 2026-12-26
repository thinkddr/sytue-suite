// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"math"
	"strconv"
)

/*
Las mediciones de Foxit: longitud, perímetro, área, ángulo, diámetro, radio desde el centro o por
tres puntos del arco, área de un círculo y volumen. Lo medido lo escribe el motor, a la escala del
plano, y al estirar la marca se vuelve a calcular (loMedido).
*/

const (
	// AnotAngulo son tres puntos: un lado, el vértice y el otro lado.
	AnotAngulo TipoAnotacion = "angulo"
	// AnotDiametro va de borde a borde.
	AnotDiametro TipoAnotacion = "diametro"
	// AnotRadio y AnotCirculo son el centro y un punto del borde.
	AnotRadio   TipoAnotacion = "radio"
	AnotCirculo TipoAnotacion = "circulo"
	// AnotArco es un radio del que no se ve el centro: tres puntos de su arco.
	AnotArco TipoAnotacion = "arco"
	// AnotVolumen es una base, como la de un área, y su altura.
	AnotVolumen TipoAnotacion = "volumen"
)

// Los /IT de las que la norma no nombra.
const (
	intencionAngulo  = "PolyLineAngle"
	intencionArco    = "PolyLineRadius"
	intencionVolumen = "PolygonVolume"
	intencionCirculo = "CircleDimension"
)

// mide dice si es una medición.
func (t TipoAnotacion) mide() bool {
	switch t {
	case AnotMedida, AnotPerimetro, AnotArea, AnotAngulo, AnotDiametro, AnotRadio, AnotCirculo, AnotArco, AnotVolumen:
		return true
	default:
		return false
	}
}

// Lo que mide un punto, que es 1/72 de pulgada, en milímetros.
const mmPorPunto = 25.4 / 72

// loQueMide es lo que se escribe sobre una medición, con la escala del plano: a 1:100, un
// centímetro del papel es un metro.
func (a Anotacion) loQueMide() string {
	mm := mmPorPunto * a.Escala
	switch a.Tipo {
	case AnotAngulo:
		return strconv.FormatFloat(anguloDe(a.Puntos), 'f', 1, 64) + "°"
	case AnotDiametro:
		// El signo de diámetro (⌀) no está en la letra con que se escribe.
		return "Ø " + enLongitud(largoDe(a.Puntos)*mm)
	case AnotRadio:
		return "R " + enLongitud(largoDe(a.Puntos)*mm)
	case AnotArco:
		_, r, _ := circuloPor(a.Puntos)
		return "R " + enLongitud(r*mm)
	case AnotCirculo:
		r := largoDe(a.Puntos) * mm
		return enArea(math.Pi * r * r)
	case AnotArea:
		return enArea(areaDe(a.Puntos) * mm * mm)
	case AnotVolumen:
		return enVolumen(areaDe(a.Puntos) * mm * mm * a.Altura * 1000)
	default:
		return enLongitud(largoDe(a.Puntos) * mm)
	}
}

// enLongitud la dice en milímetros o, si pasa del metro, en metros.
func enLongitud(mm float64) string {
	if mm < 1000 {
		return strconv.FormatFloat(mm, 'f', 1, 64) + " mm"
	}
	return strconv.FormatFloat(mm/1000, 'f', 2, 64) + " m"
}

func enArea(mm2 float64) string {
	if mm2 < 1e6 {
		return strconv.FormatFloat(mm2/100, 'f', 1, 64) + " cm²"
	}
	return strconv.FormatFloat(mm2/1e6, 'f', 2, 64) + " m²"
}

// enVolumen lo dice en centímetros cúbicos hasta el litro, y desde él en metros.
func enVolumen(mm3 float64) string {
	if mm3 < 1e6 {
		return strconv.FormatFloat(mm3/1000, 'f', 1, 64) + " cm³"
	}
	return strconv.FormatFloat(mm3/1e9, 'f', 3, 64) + " m³"
}

// largoDe es lo que mide el camino que pasa por esos puntos.
func largoDe(p [][2]float64) float64 {
	largo := 0.0
	for i := 1; i < len(p); i++ {
		largo += math.Hypot(p[i][0]-p[i-1][0], p[i][1]-p[i-1][1])
	}
	return largo
}

// areaDe es la del polígono de esos vértices.
func areaDe(p [][2]float64) float64 {
	doble := 0.0
	for i := range p {
		q := p[(i+1)%len(p)]
		doble += p[i][0]*q[1] - q[0]*p[i][1]
	}
	return math.Abs(doble) / 2
}

// centroDe es el centro de gravedad del polígono, o la media de sus puntos si no encierra
// nada.
func centroDe(p [][2]float64) [2]float64 {
	var cx, cy, doble, mx, my float64
	for i := range p {
		q := p[(i+1)%len(p)]
		c := p[i][0]*q[1] - q[0]*p[i][1]
		cx, cy, doble = cx+(p[i][0]+q[0])*c, cy+(p[i][1]+q[1])*c, doble+c
		mx, my = mx+p[i][0]/float64(len(p)), my+p[i][1]/float64(len(p))
	}
	if math.Abs(doble) < 1e-9 {
		return [2]float64{mx, my}
	}
	return [2]float64{cx / (3 * doble), cy / (3 * doble)}
}

// anguloDe es el que forman los dos lados en el punto del medio, de 0 a 180 grados.
func anguloDe(p [][2]float64) float64 {
	if len(p) != 3 {
		return 0
	}
	ax, ay, bx, by := p[0][0]-p[1][0], p[0][1]-p[1][1], p[2][0]-p[1][0], p[2][1]-p[1][1]
	return math.Atan2(math.Abs(ax*by-ay*bx), ax*bx+ay*by) * 180 / math.Pi
}

// circuloPor es la circunferencia que pasa por tres puntos. En línea no hay ninguna.
func circuloPor(p [][2]float64) (centro [2]float64, radio float64, ok bool) {
	if len(p) != 3 {
		return centro, 0, false
	}
	bx, by, cx, cy := p[1][0]-p[0][0], p[1][1]-p[0][1], p[2][0]-p[0][0], p[2][1]-p[0][1]
	cruz := bx*cy - by*cx
	b2, c2 := bx*bx+by*by, cx*cx+cy*cy
	if math.Abs(cruz) <= 1e-4*max(b2, c2) {
		return centro, 0, false
	}
	x, y := (cy*b2-by*c2)/(2*cruz), (bx*c2-cx*b2)/(2*cruz)
	return [2]float64{p[0][0] + x, p[0][1] + y}, math.Hypot(x, y), true
}

// medidaPDF es el /Measure (§12.9): con él, otro lector que cambia la medición la vuelve a
// calcular en las mismas unidades y con la misma escala.
func medidaPDF(escala float64) pdfDict {
	formato := func(unidad string, factor float64, precision int64) pdfArray {
		return pdfArray{pdfDict{"Type": pdfName("NumberFormat"), "U": cadenaDeTexto(unidad), "C": factor, "D": precision, "RT": pdfString("")}}
	}
	m := pdfDict{"Type": pdfName("Measure"), "Subtype": pdfName("RL"), "R": cadenaDeTexto("1:" + strconv.FormatFloat(escala, 'f', -1, 64)), "T": formato("°", 1, 10)}
	if escala == 1 {
		m["X"], m["D"], m["A"] = formato("mm", mmPorPunto, 10), formato("mm", 1, 10), formato("cm²", 0.01, 10)
		return m
	}
	m["X"], m["D"], m["A"] = formato("m", mmPorPunto*escala/1000, 100), formato("m", 1, 100), formato("m²", 1, 100)
	return m
}

// comprobarMedida dice si con esos puntos hay algo que medir.
func (a Anotacion) comprobarMedida() error {
	mal := false
	switch a.Tipo {
	case AnotAngulo:
		mal = len(a.Puntos) != 3 || a.Puntos[0] == a.Puntos[1] || a.Puntos[1] == a.Puntos[2]
	case AnotDiametro, AnotRadio, AnotCirculo:
		mal = len(a.Puntos) != 2 || a.Puntos[0] == a.Puntos[1]
	case AnotArco:
		_, _, ok := circuloPor(a.Puntos)
		mal = !ok
	case AnotVolumen:
		mal = !(a.Altura > 0) || math.IsInf(a.Altura, 1)
	default:
	}
	if mal {
		return inputError("There is nothing to measure there.")
	}
	return nil
}

// loMedido es lo que mide una medición ya puesta, en las unidades de la página. Cero si no mide
// nada.
func (l *lienzo) loMedido(dict pdfDict) float64 {
	puntos := func(k pdfName) [][2]float64 { return enPares(l.reales(dict[k])) }
	switch it, _ := l.d.resolver(dict["IT"]).(pdfName); it {
	case "LineDimension":
		return largoDe(puntos("L"))
	case "PolyLineDimension":
		return largoDe(puntos("Vertices"))
	case "PolygonDimension", intencionVolumen:
		return areaDe(puntos("Vertices"))
	case intencionAngulo:
		return anguloDe(puntos("Vertices"))
	case intencionArco:
		_, r, _ := circuloPor(puntos("Vertices"))
		return r
	case intencionCirculo:
		// El borde va por dentro de la caja, y lo medido llega a su mitad.
		r, _ := l.rectangulo(dict["Rect"])
		g, _, _ := l.bordeDeAnotacion(dict)
		return math.Pi / 4 * max(r[2]-r[0]-g, 0) * max(r[3]-r[1]-g, 0)
	}
	return 0
}

func enPares(v []float64) [][2]float64 {
	out := make([][2]float64, len(v)/2)
	for i := range out {
		out[i] = [2]float64{v[2*i], v[2*i+1]}
	}
	return out
}

func (m *marcado) trazarArco(c [2]float64, r, de, a float64) {
	s, co := math.Sincos(de)
	m.b.WriteString(numPDF(c[0]+r*co) + " " + numPDF(c[1]+r*s) + " m\n")
	arcoBezier(&m.b, c, r, de, a)
	m.b.WriteString("S\n")
}

// arcoDeAngulo es lo más lejos del vértice que se dibuja el arco de un ángulo.
const arcoDeAngulo = 24.0

// angulo son los dos lados con el arco entre ellos y, dentro si cabe, lo que mide.
func (m *marcado) angulo(p [][2]float64, grosor float64) {
	m.b.WriteString("1 j\n") // en pico, un ángulo estrecho pincharía lo escrito detrás
	dibujarPolilinea(&m.b, p, false)
	m.b.WriteString("S\n")
	for _, q := range p {
		m.incluir(q[0], q[1], grosor)
	}
	v := p[1]
	corto := min(largoDe(p[:2]), largoDe(p[1:]))
	desde := math.Atan2(p[0][1]-v[1], p[0][0]-v[0])
	abre := math.Remainder(math.Atan2(p[2][1]-v[1], p[2][0]-v[0])-desde, 2*math.Pi)
	radio := min(arcoDeAngulo, 0.4*corto)
	if corto <= 0 || radio <= 0 {
		return
	}
	m.trazarArco(v, radio, desde, desde+abre)

	r, ok := m.loRotulado()
	if !ok {
		return
	}
	// Lo que ocupa el rótulo, derecho como se ve la página, en una dirección.
	d, a := ejesVistos(m.giro)
	ocupa := func(ang float64) float64 {
		s, c := math.Sincos(ang)
		return math.Abs(c*d[0]+s*d[1])*r.ancho/2 + math.Abs(c*a[0]+s*a[1])*r.tam/2
	}
	medio, media := desde+abre/2, math.Abs(abre)/2
	lejos := radio + ocupa(medio) + 0.3*r.tam
	for _, lado := range [2]float64{desde, desde + abre} {
		if s := math.Sin(media); s > 0 {
			lejos = max(lejos, (ocupa(lado+math.Pi/2)+0.2*r.tam)/s)
		}
	}
	if media == 0 || lejos > corto {
		// Entre los lados no cabe: por detrás del vértice.
		medio += math.Pi
		lejos = ocupa(medio) + 0.5*r.tam
	}
	s, c := math.Sincos(medio)
	m.escribirRotulo(r, [2]float64{v[0] + c*lejos, v[1] + s*lejos}, d[0], d[1], -0.35*r.tam)
}

// arco es el que pasa por tres puntos, con lo que mide su radio por fuera, donde la curva no lo
// pisa. Falso si están en línea.
func (m *marcado) arco(p [][2]float64, grosor float64) bool {
	c, radio, ok := circuloPor(p)
	if !ok {
		return false
	}
	hacia := func(q [2]float64) float64 { return math.Atan2(q[1]-c[1], q[0]-c[0]) }
	desde := hacia(p[0])
	alMedio, alFinal := math.Mod(hacia(p[1])-desde+4*math.Pi, 2*math.Pi), math.Mod(hacia(p[2])-desde+4*math.Pi, 2*math.Pi)
	if alMedio > alFinal {
		alFinal -= 2 * math.Pi // pasa por el del medio yendo al revés
	}
	m.trazarArco(c, radio, desde, desde+alFinal)
	for _, q := range p {
		m.incluir(q[0], q[1], grosor)
	}
	for k := math.Ceil(min(desde, desde+alFinal) / (math.Pi / 2)); k*math.Pi/2 <= max(desde, desde+alFinal); k++ {
		sen, cos := math.Sincos(k * math.Pi / 2)
		m.incluir(c[0]+cos*radio, c[1]+sen*radio, grosor)
	}
	if r, ok := m.loRotulado(); ok {
		sen, cos := math.Sincos(desde + alFinal/2)
		fuera := radio + grosor/2 + 0.65*r.tam
		m.escribirRotulo(r, [2]float64{c[0] + cos*fuera, c[1] + sen*fuera}, -sen, cos, -0.35*r.tam)
	}
	return true
}

// medidaPropia dibuja las que no son una línea quebrada: un ángulo o un arco.
func (m *marcado) medidaPropia(pts [][2]float64, grosor float64) bool {
	if len(pts) != 3 || grosor <= 0 {
		return false
	}
	switch it, _ := m.l.d.resolver(m.ad["IT"]).(pdfName); it {
	case intencionAngulo:
		m.angulo(pts, grosor)
		return true
	case intencionArco:
		return m.arco(pts, grosor)
	default:
		return false
	}
}
