// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"fmt"
	"math"
	"strconv"
)

/*
Las marcas que se dibujan por puntos y las que se ponen en el texto: polilínea, nube,
perímetro y área con la escala del plano, texto con línea de llamada, y las dos correcciones
de texto de Acrobat y Foxit, insertar y reemplazar.
*/

const (
	AnotPolilinea   TipoAnotacion = "polilinea"
	AnotNube        TipoAnotacion = "nube"
	AnotPerimetro   TipoAnotacion = "perimetro"
	AnotArea        TipoAnotacion = "area"
	AnotLlamada     TipoAnotacion = "llamada"
	AnotInsercion   TipoAnotacion = "insercion"
	AnotSustitucion TipoAnotacion = "sustitucion"
)

// mide dice si es una medición.
func (t TipoAnotacion) mide() bool { return t == AnotMedida || t == AnotPerimetro || t == AnotArea }

// Lo que mide un punto, que es 1/72 de pulgada, en milímetros.
const mmPorPunto = 25.4 / 72

// rotuloDeMedida es lo que se escribe sobre una medición: la longitud en milímetros o, si
// pasa del metro, en metros; y el área, en centímetros o metros cuadrados. Con la escala del
// plano, lo que mide de verdad: a 1:100, un centímetro del papel es un metro.
func rotuloDeMedida(t TipoAnotacion, puntos [][2]float64, escala float64) string {
	mm := mmPorPunto * escala
	if t == AnotArea {
		mm2 := areaDe(puntos) * mm * mm
		if mm2 < 1e6 {
			return strconv.FormatFloat(mm2/100, 'f', 1, 64) + " cm²"
		}
		return strconv.FormatFloat(mm2/1e6, 'f', 2, 64) + " m²"
	}
	largo := largoDe(puntos) * mm
	if largo < 1000 {
		return strconv.FormatFloat(largo, 'f', 1, 64) + " mm"
	}
	return strconv.FormatFloat(largo/1000, 'f', 2, 64) + " m"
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

// medidaPDF es el /Measure (§12.9): con él, otro lector que cambia la medición la vuelve a
// calcular en las mismas unidades y con la misma escala.
func medidaPDF(escala float64) pdfDict {
	formato := func(unidad string, factor float64, precision int64) pdfArray {
		return pdfArray{pdfDict{"Type": pdfName("NumberFormat"), "U": cadenaDeTexto(unidad), "C": factor, "D": precision, "RT": pdfString("")}}
	}
	m := pdfDict{"Type": pdfName("Measure"), "Subtype": pdfName("RL"), "R": cadenaDeTexto("1:" + strconv.FormatFloat(escala, 'f', -1, 64))}
	if escala == 1 {
		m["X"], m["D"], m["A"] = formato("mm", mmPorPunto, 10), formato("mm", 1, 10), formato("cm²", 0.01, 10)
		return m
	}
	m["X"], m["D"], m["A"] = formato("m", mmPorPunto*escala/1000, 100), formato("m", 1, 100), formato("m²", 1, 100)
	return m
}

// conVertices añade lo propio de un polígono o una polilínea.
func (a Anotacion) conVertices(dict pdfDict) {
	pts := make(pdfArray, 0, 2*len(a.Puntos))
	for _, p := range a.Puntos {
		pts = append(pts, p[0], p[1])
	}
	dict["Vertices"] = pts
	dict["BS"] = pdfDict{"W": a.Grosor, "S": pdfName("S")}
	if a.Tipo == AnotNube {
		dict["BE"] = pdfDict{"S": pdfName("C"), "I": int64(1)}
	}
	if it := map[TipoAnotacion]pdfName{AnotNube: "PolygonCloud", AnotArea: "PolygonDimension", AnotPerimetro: "PolyLineDimension"}[a.Tipo]; it != "" {
		dict["IT"] = it
	}
}

// ejesVistos son la derecha y el arriba de la página como se ve, en sus coordenadas.
func ejesVistos(giro int) (derecha, arriba [2]float64) {
	switch giro {
	case 90:
		return [2]float64{0, 1}, [2]float64{-1, 0}
	case 180:
		return [2]float64{-1, 0}, [2]float64{0, -1}
	case 270:
		return [2]float64{0, -1}, [2]float64{1, 0}
	}
	return [2]float64{1, 0}, [2]float64{0, 1}
}

// desdeVisto es el punto que está, visto, x a la derecha e y arriba de otro.
func desdeVisto(giro int, p [2]float64, x, y float64) [2]float64 {
	d, a := ejesVistos(giro)
	return [2]float64{p[0] + d[0]*x + a[0]*y, p[1] + d[1]*x + a[1]*y}
}

func cajaEntre(a, b [2]float64) [4]float64 {
	return [4]float64{min(a[0], b[0]), min(a[1], b[1]), max(a[0], b[0]), max(a[1], b[1])}
}

// Lo que mide el circunflejo de una corrección, en puntos.
const (
	anchoCircunflejo = 9.0
	altoCircunflejo  = 8.0
)

// cajaDeInsercion es la del circunflejo que apunta, desde debajo del renglón, a ese punto.
func cajaDeInsercion(giro int, en [2]float64) [4]float64 {
	return cajaEntre(desdeVisto(giro, en, -anchoCircunflejo/2, 2-altoCircunflejo), desdeVisto(giro, en, anchoCircunflejo/2, 2))
}

// finalDeTexto es el final del último cuadro marcado: abajo a la derecha como se ve.
func finalDeTexto(giro int, cuadros [][4]float64) [2]float64 {
	c := cuadros[len(cuadros)-1]
	d, a := ejesVistos(giro)
	mejor, en := math.Inf(-1), [2]float64{}
	for _, p := range [4][2]float64{{c[0], c[1]}, {c[2], c[1]}, {c[0], c[3]}, {c[2], c[3]}} {
		if v := (d[0]-a[0])*p[0] + (d[1]-a[1])*p[1]; v > mejor {
			mejor, en = v, p
		}
	}
	return en
}

// anchoDeLlamada es lo más ancho que se hace el cuadro de una llamada antes de partir su
// texto en renglones.
const anchoDeLlamada = 180.0

// conLlamada coloca el cuadro del texto donde acaba el arrastre, al lado contrario de lo
// que señala, y su línea quebrada: /Rect los abarca a los dos y /RD dice dónde está el
// cuadro.
func (a Anotacion) conLlamada(dict pdfDict) {
	letra := nuevaLetraAnot()
	mide := func(s string) float64 { return letra.ancho(s, a.Tamano) }
	ancho := 0.0
	renglones := partirEnLineas(a.Texto, anchoDeLlamada-8, mide)
	for _, r := range renglones {
		ancho = max(ancho, mide(r))
	}
	ancho, alto := ancho+9, float64(len(renglones))*1.25*a.Tamano+8
	punta, fin := a.Puntos[0], a.Puntos[len(a.Puntos)-1]
	d, _ := ejesVistos(a.giro)
	lado := 1.0
	if (fin[0]-punta[0])*d[0]+(fin[1]-punta[1])*d[1] < 0 {
		lado = -1
	}
	cuadro := cajaEntre(desdeVisto(a.giro, fin, 0, -alto/2), desdeVisto(a.giro, fin, lado*ancho, alto/2))
	codo := desdeVisto(a.giro, fin, -lado*min(15, math.Abs((fin[0]-punta[0])*d[0]+(fin[1]-punta[1])*d[1])/2), 0)
	caja := unirCajas(cuadro, cajaEntre(punta, codo))
	m := 3*a.Grosor + 4 // la punta y su grosor
	caja = [4]float64{caja[0] - m, caja[1] - m, caja[2] + m, caja[3] + m}
	dict["CL"] = pdfArray{punta[0], punta[1], codo[0], codo[1], fin[0], fin[1]}
	dict["IT"], dict["LE"] = pdfName("FreeTextCallout"), pdfName("OpenArrow")
	dict["Rect"] = rectPDF(caja)
	dict["RD"] = pdfArray{cuadro[0] - caja[0], cuadro[1] - caja[1], caja[2] - cuadro[2], caja[3] - cuadro[3]}
	dict["BS"] = pdfDict{"W": a.Grosor, "S": pdfName("S")}
	if dict["C"] == nil {
		dict["C"] = colorPDF([3]float64{1, 1, 1}) // sobre un plano, el texto no se leería
	}
}

// comprobarPuntos dice si una marca que se dibuja por puntos los trae.
func (a Anotacion) comprobarPuntos() error {
	hacen := map[TipoAnotacion]int{AnotPolilinea: 2, AnotNube: 3, AnotPerimetro: 2, AnotArea: 3, AnotLlamada: 2, AnotInsercion: 1}[a.Tipo]
	if len(a.Puntos) < hacen || a.Tipo == AnotSustitucion && len(a.Cuadros) == 0 {
		return inputError(fmt.Sprintf("A %q mark needs its points.", a.Tipo))
	}
	for _, p := range a.Puntos {
		if !finitos(p[:]...) {
			return inputError("Those are not points of the page.")
		}
	}
	return nil
}

// escribirAnotaciones escribe los objetos de una marca y devuelve los que van en la página.
// Reemplazar un texto son dos que van juntos (§12.5.6.2): el circunflejo, que dice lo
// nuevo, y el tachado de lo viejo.
func (e *PDFEnsamblador) escribirAnotaciones(a Anotacion) pdfArray {
	if a.Tipo != AnotSustitucion {
		return pdfArray{pdfRef{Num: e.escribirAnotacion(a)}}
	}
	nueva := a
	nueva.Tipo, nueva.Cuadros, nueva.Rect = AnotInsercion, nil, [4]float64{}
	nueva.Puntos = [][2]float64{finalDeTexto(a.giro, a.Cuadros)}
	num := e.escribirAnotacion(nueva)
	a.Tipo, a.Texto, a.Rect = AnotTachado, "", [4]float64{}
	tachado := e.escribirAnotacion(a)
	principal, _ := e.cuerpos[num-1].valor.(pdfDict)
	principal["IT"] = pdfName("Replace")
	va, _ := e.cuerpos[tachado-1].valor.(pdfDict)
	va["IT"], va["IRT"], va["RT"] = pdfName("StrikeOutTextEdit"), pdfRef{Num: num}, pdfName("Group")
	return pdfArray{pdfRef{Num: tachado}, pdfRef{Num: num}}
}
