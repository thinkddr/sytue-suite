// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Cómo se COLOCA el texto dentro de un campo de formulario. Rellenar bien el dato
// no basta: un NIF escrito de corrido encima de nueve casillas, un importe pegado
// a la izquierda de una columna de importes o un nombre largo cortado por el borde
// son un formulario mal rellenado para quien lo recibe, aunque /V esté perfecto.
//
// Se sigue lo que el campo declara (ISO 32000 §12.7.4.3) y lo que hace cualquier
// lector al redibujarlo:
//
//   - /Q alinea a la izquierda, al centro o a la derecha.
//   - Comb reparte las letras en /MaxLen casillas iguales, cada una centrada.
//   - Tamaño 0 en /DA es «ajústalo»: el mayor de una lista de pasos con el que
//     el texto cabe.
//   - Una lista enseña sus opciones con la elegida resaltada.
//   - Al pintar, un desplegable lleva su botón con la flecha, como en PDFium;
//     en lo que se rellena no, como en Acrobat, que no lo imprime.
//
// La colocación es la de PDFium (y Foxit), medida con campos de prueba: el aire
// hasta el borde es su grosor, el texto se centra en vertical con el ascendente
// y el descendente de la letra, y el tamaño automático sale de los mismos pasos.
//
// Las medidas son las de la letra con la que se escribe: la del formulario que nombra el
// /DA (letraDelDA) o, si no vale, la Liberation incrustada que más se le parece al rellenar
// y la Helvetica del lector al pintar.
package pdf

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"
)

const (
	// tamMinimoCampo es lo más que se encoge un texto para que quepa: por debajo
	// no se lee, y es mejor que se corte. Es el primero de pasosDeTamano.
	tamMinimoCampo = 4.0
	// tamMaximoParrafo es el tope del tamaño automático de un campo de varias
	// líneas: con una sola palabra en un campo alto, PDFium escribe a 12. Es
	// también el tamaño automático de una lista.
	tamMaximoParrafo = 12.0
	// anchoBotonDesplegable es lo que ocupa el botón de un desplegable que
	// redibuja el visor, dentro del borde: 13 puntos en PDFium, y el texto
	// tiene ese ancho menos.
	anchoBotonDesplegable = 13.0
)

// pasosDeTamano son los tamaños entre los que se elige el automático, los
// mismos que PDFium: en campos de 12, 16, 20, 30, 50 y 100 puntos de alto, una
// «H» en Helvetica le sale a 8, 10, 14, 20, 40 y 80, y en Courier a 9, 12, 14,
// 25, 45 y 90; el mayor paso cuya línea, (ascendente − descendente)·tamaño,
// cabe en el alto sin el borde. Sin tope: un campo de 100 puntos lleva letra
// de 80, no la de 14 que se ponía antes.
var pasosDeTamano = [...]float64{4, 6, 8, 9, 10, 12, 14, 18, 20, 25, 30, 35, 40, 45, 50, 55, 60, 70, 80, 90, 100, 110, 120, 130, 144}

// tamanoPorPasos es el mayor paso hasta `tope` con el que el texto cabe, o el
// primero si no cabe con ninguno.
func tamanoPorPasos(tope float64, cabe func(tam float64) bool) float64 {
	elegido := pasosDeTamano[0]
	for _, p := range pasosDeTamano {
		if p > tope {
			break
		}
		if cabe(p) {
			elegido = p
		}
	}
	return elegido
}

// dibujoDeCampo lleva lo que hace falta para colocar el texto de un campo.
type dibujoDeCampo struct {
	campo       CampoFormulario
	ancho, alto float64
	tam         float64
	auto        bool // /DA con tamaño 0: se elige aquí
	letra       *letraAnot
	// margen es el aire entre el borde y el texto (margenDeTexto).
	margen float64
}

// margenDeTexto es el aire que deja PDFium entre el borde de un campo y su
// texto: el grosor del borde (/BS /W, 1 si no lo dice, haya o no color de
// borde), y el doble si es biselado o hundido, que dibujan un segundo marco
// por dentro. Con /W 0 el texto empieza en el borde; con /W 3, a 3 puntos.
func margenDeTexto(dst pdfDict) float64 {
	grosor, relieve := bordeDeWidget(dst)
	if relieve {
		return 2 * grosor
	}
	return grosor
}

// bordeDeWidget es el grosor de su borde, y si es biselado o hundido.
func bordeDeWidget(dst pdfDict) (grosor float64, relieve bool) {
	estilo := pdfName("S")
	grosor = 1
	if bs, ok := dst["BS"].(pdfDict); ok {
		if w, hay := bs["W"]; hay {
			grosor = math.Max(0, comoReal(w))
		}
		if s, ok := bs["S"].(pdfName); ok {
			estilo = s
		}
	}
	return grosor, estilo == "B" || estilo == "I"
}

// baseCentrada es la línea base que centra una línea de `tam` en el alto del
// campo: la mitad del alto menos la mitad de ascendente + descendente. Con la
// Helvetica, alto/2 − 0,36·tam.
func (d dibujoDeCampo) baseCentrada(tam float64) float64 {
	asc, desc := d.letra.verticales()
	return d.alto/2 - tam*(asc+desc)/2000
}

// altoDeLinea es lo que ocupa una línea de `tam` y lo que baja la siguiente.
func (d dibujoDeCampo) altoDeLinea(tam float64) float64 {
	asc, desc := d.letra.verticales()
	return tam * (asc - desc) / 1000
}

// nuevoDibujoDeCampo es el de un campo en su widget, y la matriz que lo lleva al /Rect: uno
// girado (/MK /R) se dibuja en SU sistema, con el ancho y el alto cambiados. Sin esto, el
// texto de un campo de una página apaisada salía tumbado respecto a su casilla.
func nuevoDibujoDeCampo(w pdfDict, campo CampoFormulario, da string, letra *letraAnot) (dibujoDeCampo, pdfArray) {
	matriz, ancho, alto := matrizDeGiro(giroDeWidget(w), campo.Rect[2]-campo.Rect[0], campo.Rect[3]-campo.Rect[1])
	tam, _ := interpretarDA(da)
	return dibujoDeCampo{
		campo: campo, ancho: ancho, alto: alto, tam: tam, auto: tam <= 0, letra: letra, margen: margenDeTexto(w),
	}, matriz
}

// anchoDe mide una cadena al tamaño dado.
func (d dibujoDeCampo) anchoDe(s string, tam float64) float64 {
	return d.letra.ancho(s, tam)
}

// equis es dónde empieza una línea de `w` de ancho según /Q.
func (d dibujoDeCampo) equis(w float64) float64 {
	switch d.campo.Alineacion {
	case 1:
		return math.Max(d.margen, (d.ancho-w)/2)
	case 2:
		return math.Max(d.margen, d.ancho-d.margen-w)
	}
	return d.margen
}

func (d dibujoDeCampo) escribir(b *strings.Builder, texto string, color [3]float64) {
	fmt.Fprintf(b, "BT %s %s %s rg\n", numPDF(color[0]), numPDF(color[1]), numPDF(color[2]))
	switch {
	case d.campo.Tipo == CampoLista:
		d.lista(b, texto, color)
	case d.campo.Tipo == CampoDesplegable && d.campo.visor:
		d.desplegable(b, texto)
	case d.campo.Peine:
		d.peine(b, texto)
	case d.campo.VariasLineas:
		d.parrafo(b, texto)
	case d.campo.Tipo == CampoBoton:
		d.rotulo(b, texto)
	default:
		d.linea(b, texto)
	}
	b.WriteString("ET\n")
}

// en coloca una cadena en (x, y), en coordenadas del campo.
func (d dibujoDeCampo) en(b *strings.Builder, x, y float64, s string) {
	fmt.Fprintf(b, "1 0 0 1 %s %s Tm %s Tj\n", numPDF(x), numPDF(y), d.letra.tj(s))
}

// linea es el campo de una línea: centrado en vertical y, con tamaño automático,
// el mayor paso con el que cabe a lo alto y a lo ancho.
func (d dibujoDeCampo) linea(b *strings.Builder, texto string) {
	tam := d.tamanoDeLinea(texto)
	fmt.Fprintf(b, "/SytueCampoF %s Tf\n", numPDF(tam))
	d.en(b, d.equis(d.anchoDe(texto, tam)), d.baseCentrada(tam), texto)
}

// rotulo es el /CA de un botón: centrado, como en Acrobat y PDFium, y también
// cuando no cabe, que sale cortado por los dos lados («Reset all but a» en un
// botón de 70 puntos de resetform_parent.pdf de pdf.js). Iba a la izquierda.
func (d dibujoDeCampo) rotulo(b *strings.Builder, texto string) {
	tam := d.tamanoDeLinea(texto)
	fmt.Fprintf(b, "/SytueCampoF %s Tf\n", numPDF(tam))
	d.en(b, (d.ancho-d.anchoDe(texto, tam))/2, d.baseCentrada(tam), texto)
}

// desplegable es el valor de un desplegable que redibuja el visor: como una
// línea, pero a la izquierda aunque /Q diga otra cosa y en el ancho que deja
// el botón, también al buscar el tamaño automático. Así lo pinta PDFium.
func (d dibujoDeCampo) desplegable(b *strings.Builder, texto string) {
	d.ancho -= anchoBotonDesplegable
	d.campo.Alineacion = 0
	d.linea(b, texto)
}

// botonDesplegable pinta, en un desplegable que redibuja el visor, su botón
// como PDFium: pegado al borde de la derecha, de arriba abajo y de 13 puntos de
// ancho, con un marco negro de un punto —negro aunque /BC sea de otro color—,
// un bisel blanco arriba y a la izquierda y gris abajo y a la derecha, el fondo
// gris claro y un triángulo negro de 6 × 3 puntos en el centro. Va encima del
// texto y aunque no haya nada elegido. En cualquier otro campo no hace nada.
func (d dibujoDeCampo) botonDesplegable(b *strings.Builder) {
	if !d.campo.visor || d.campo.Tipo != CampoDesplegable {
		return
	}
	x0, x1 := math.Max(d.margen, d.ancho-d.margen-anchoBotonDesplegable), d.ancho-d.margen
	y0, y1 := d.margen, d.alto-d.margen
	if x1-x0 < 4 || y1-y0 < 4 {
		return
	}
	// El bisel son dos polígonos que se reparten las esquinas en diagonal.
	poligono := func(gris float64, puntos ...float64) {
		fmt.Fprintf(b, "%s g", numPDF(gris))
		for i := 0; i+1 < len(puntos); i += 2 {
			op := " l"
			if i == 0 {
				op = " m"
			}
			fmt.Fprintf(b, " %s %s%s", numPDF(puntos[i]), numPDF(puntos[i+1]), op)
		}
		b.WriteString(" f\n")
	}
	b.WriteString("q\n")
	fmt.Fprintf(b, "0 g %s %s %s %s re f\n", numPDF(x0), numPDF(y0), numPDF(x1-x0), numPDF(y1-y0))
	poligono(1, x0+1, y0+1, x0+1, y1-1, x1-1, y1-1, x1-2, y1-2, x0+2, y1-2, x0+2, y0+2)
	poligono(0.502, x1-1, y1-1, x1-1, y0+1, x0+1, y0+1, x0+2, y0+2, x1-2, y0+2, x1-2, y1-2)
	fmt.Fprintf(b, "0.8627 g %s %s %s %s re f\n", numPDF(x0+2), numPDF(y0+2), numPDF(x1-x0-4), numPDF(y1-y0-4))
	cx, cy := (x0+x1)/2, (y0+y1)/2
	fmt.Fprintf(b, "0 g %s %s m %s %s l %s %s l f\nQ\n",
		numPDF(cx-3), numPDF(cy+1.5), numPDF(cx+3), numPDF(cy+1.5), numPDF(cx), numPDF(cy-1.5))
}

// tamanoDeLinea es el tamaño de una sola línea: el del /DA o, si es
// automático, el mayor paso con el que cabe a lo alto y a lo ancho.
func (d dibujoDeCampo) tamanoDeLinea(texto string) float64 {
	if !d.auto {
		return d.tam
	}
	return tamanoPorPasos(math.Inf(1), func(t float64) bool {
		return d.altoDeLinea(t) <= d.alto-2*d.margen && d.anchoDe(texto, t) <= d.ancho-2*d.margen
	})
}

// maxCasillasSeparadas acota cuántas divisiones se trazan: /MaxLen lo pone el documento.
const maxCasillasSeparadas = 1000

// separarCasillas traza la división entre las casillas de un campo «peine»: con el
// color, el grosor y los guiones del borde, y de arriba abajo, como PDFium. Solo si el
// borde tiene color y es liso o de guiones: con relieve o subrayado no las pone.
func (d dibujoDeCampo) separarCasillas(b *strings.Builder, marco *marcoCampo) {
	if !d.campo.Peine || marco == nil || marco.borde == "" || d.campo.MaxLongitud > maxCasillasSeparadas {
		return
	}
	switch marco.estilo {
	case "B", "I", "U":
		return
	}
	fmt.Fprintf(b, "q\n%s RG %s w %s", marco.borde, numPDF(marco.grosor), marco.trazos())
	for i := 1; i < d.campo.MaxLongitud; i++ {
		x := d.margen + d.casilla()*float64(i)
		fmt.Fprintf(b, "%s 0 m %s %s l ", numPDF(x), numPDF(x), numPDF(d.alto))
	}
	b.WriteString("S\nQ\n")
}

// casilla es lo que mide de ancho cada una: se reparten el campo sin el borde.
func (d dibujoDeCampo) casilla() float64 {
	return (d.ancho - 2*d.margen) / float64(d.campo.MaxLongitud)
}

// peine reparte las letras en MaxLongitud casillas iguales.
func (d dibujoDeCampo) peine(b *strings.Builder, texto string) {
	letras := []rune(texto)
	n := d.campo.MaxLongitud
	if len(letras) > n {
		letras = letras[:n]
	}
	letras = []rune(ordenLogico(string(letras))) // van una a una, de izquierda a derecha
	// El tamaño automático solo mira el alto: en PDFium una letra más ancha que su
	// casilla se sale de ella.
	casilla := d.casilla()
	tam := d.tam
	if d.auto {
		tam = tamanoPorPasos(math.Inf(1), func(t float64) bool { return d.altoDeLinea(t) <= d.alto-2*d.margen })
	}
	fmt.Fprintf(b, "/SytueCampoF %s Tf\n", numPDF(tam))
	// /Q también vale aquí: con menos letras que casillas, las vacías quedan a la
	// derecha (izquierda), repartidas (centro) o a la izquierda (derecha).
	primera := 0
	switch d.campo.Alineacion {
	case 1:
		primera = (n - len(letras)) / 2
	case 2:
		primera = n - len(letras)
	}
	y := d.baseCentrada(tam)
	for i, r := range letras {
		s := string(r)
		d.en(b, d.margen+casilla*float64(primera+i)+(casilla-d.anchoDe(s, tam))/2, y, s)
	}
}

// parrafo es el campo de varias líneas: se parte por palabras al ancho real y,
// con tamaño automático, se toma el mayor paso hasta 12 con el que caben todas
// las líneas. La primera base queda a un ascendente del borde de arriba y cada
// línea baja ascendente − descendente.
func (d dibujoDeCampo) parrafo(b *strings.Builder, texto string) {
	tam := d.tam
	if d.auto {
		tam = tamanoPorPasos(tamMaximoParrafo, func(t float64) bool {
			return float64(len(d.partir(texto, t)))*d.altoDeLinea(t) <= d.alto-2*d.margen
		})
	}
	lineas := d.partir(texto, tam)
	asc, _ := d.letra.verticales()
	fmt.Fprintf(b, "/SytueCampoF %s Tf\n", numPDF(tam))
	y := d.alto - d.margen - tam*asc/1000
	for _, l := range lineas {
		if y < -tam {
			break // lo que no cabe queda fuera del recorte: no hace falta escribirlo
		}
		d.en(b, d.equis(d.anchoDe(l, tam)), y, l)
		y -= d.altoDeLinea(tam)
	}
}

// partir ajusta el texto al ancho del campo. Un campo no es un documento: se
// corta a las 500 líneas.
func (d dibujoDeCampo) partir(texto string, tam float64) []string {
	return partirMidiendo(texto, d.ancho-2*d.margen, 500, func(s string) float64 { return d.anchoDe(s, tam) })
}

// saltosDeLinea lleva «\r\n» y «\r» a «\n».
var saltosDeLinea = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// partirMidiendo ajusta el texto a `disponible` midiendo cada palabra. Una
// palabra más ancha que el hueco se parte por letras: un IBAN sin espacios no
// puede salirse de su casilla. Pasadas `tope` líneas deja de partir. El salto
// de línea de un formulario PDF suele ser un retorno de carro solo, «\r», y
// también parte: «HHH\rHHH» son dos líneas en PDFium y aquí salía una.
func partirMidiendo(texto string, disponible float64, tope int, ancho func(string) float64) []string {
	var out []string
	for _, parrafo := range strings.Split(saltosDeLinea.Replace(texto), "\n") {
		linea := ""
		for _, palabra := range strings.Fields(parrafo) {
			letras := []rune(palabra)
			for corte := loQueCabe(letras, disponible, ancho); corte < len(letras); corte = loQueCabe(letras, disponible, ancho) {
				if linea != "" {
					out, linea = append(out, linea), ""
				}
				out, letras = append(out, string(letras[:corte])), letras[corte:]
			}
			palabra = string(letras)
			switch {
			case linea == "":
				linea = palabra
			case ancho(linea+" "+palabra) <= disponible:
				linea += " " + palabra
			default:
				out, linea = append(out, linea), palabra
			}
		}
		out = append(out, linea)
		if len(out) > tope {
			break
		}
	}
	return out
}

// loQueCabe son cuántas de esas letras entran en ese ancho: una, aunque no quepa. No mide muchas
// más de las que hacen falta: un megabyte sin un solo espacio se parte en miles de líneas, y en
// cada una se mediría todo lo que queda.
func loQueCabe(letras []rune, disponible float64, ancho func(string) float64) int {
	tope := min(32, len(letras))
	for ancho(string(letras[:tope])) <= disponible {
		if tope == len(letras) {
			return tope
		}
		tope = min(2*tope, len(letras))
	}
	return max(1, sort.Search(tope-1, func(n int) bool { return ancho(string(letras[:n+1])) > disponible }))
}

// opcionesDeLista son las opciones de una lista y cuáles están elegidas. Cada
// línea de `texto` es una elegida, dicha con la palabra que se ve o con su
// valor exportado; sin /Opt, las opciones son esas líneas.
func (d dibujoDeCampo) opcionesDeLista(texto string) (map[string]bool, []string) {
	elegida := map[string]bool{}
	deUna := d.campo
	deUna.Multiple = false
	for _, parte := range strings.Split(texto, "\n") {
		for _, v := range deUna.elegidas(parte) {
			elegida[v] = true
		}
	}
	opciones := d.campo.Opciones
	if len(opciones) == 0 {
		opciones = strings.Split(texto, "\n")
	}
	return elegida, opciones
}

// colorBandaLista es el fondo de una opción elegida en una lista: el azul de PDFium, (0, 51, 113) en 0–255, con la letra en blanco.
const colorBandaLista = "0 0.2 0.4431"

// tamanoDeLista es el tamaño de las opciones de una lista: con el automático, 12.
func (d dibujoDeCampo) tamanoDeLista() float64 {
	if d.auto {
		return tamMaximoParrafo
	}
	return d.tam
}

// asomarElegida corre la lista lo justo para que se vea la primera elegida, y devuelve la
// opción que queda arriba. Al rellenar hace falta: una lista larga se quedaba como estaba,
// sin que se viera lo que se acababa de elegir.
func (d dibujoDeCampo) asomarElegida(texto string) int {
	elegida, opciones := d.opcionesDeLista(texto)
	arriba := min(max(d.campo.primeraVisible, 0), max(len(opciones)-1, 0))
	i := slices.IndexFunc(opciones, func(o string) bool { return elegida[o] })
	if i < 0 {
		return arriba
	}
	enteras := max(int((d.alto-2*d.margen)/d.altoDeLinea(d.tamanoDeLista())), 1)
	return min(max(arriba, i-enteras+1), i)
}

// lista es una lista como la dibuja PDFium: desde la opción de /TI, cada una en
// una franja de ascendente − descendente a partir del borde de arriba, a la
// izquierda aunque /Q diga otra cosa, las elegidas en blanco sobre una banda
// azul de borde a borde y, con tamaño automático, a 12. Medido con listas de
// prueba en su binario.
func (d dibujoDeCampo) lista(b *strings.Builder, texto string, color [3]float64) {
	tam := d.tamanoDeLista()
	elegida, opciones := d.opcionesDeLista(texto)
	opciones = opciones[min(max(d.campo.primeraVisible, 0), len(opciones)):]
	paso := d.altoDeLinea(tam)
	// Se escriben las que asoman por encima del borde de abajo.
	caben := 0
	for caben < len(opciones) && d.alto-d.margen-float64(caben)*paso > d.margen {
		caben++
	}
	opciones = opciones[:caben]
	b.WriteString("ET\n")
	for i, o := range opciones {
		if !elegida[o] {
			continue
		}
		arriba := d.alto - d.margen - float64(i)*paso
		abajo := math.Max(d.margen, arriba-paso)
		fmt.Fprintf(b, "q %s rg %s %s %s %s re f Q\n", colorBandaLista,
			numPDF(d.margen), numPDF(abajo), numPDF(d.ancho-2*d.margen), numPDF(arriba-abajo))
	}
	fmt.Fprintf(b, "BT\n/SytueCampoF %s Tf\n", numPDF(tam))
	asc, _ := d.letra.verticales()
	enBlanco := false
	for i, o := range opciones {
		if elegida[o] != enBlanco {
			enBlanco = elegida[o]
			if enBlanco {
				b.WriteString("1 g\n")
			} else {
				fmt.Fprintf(b, "%s %s %s rg\n", numPDF(color[0]), numPDF(color[1]), numPDF(color[2]))
			}
		}
		d.en(b, d.margen, d.alto-d.margen-float64(i)*paso-tam*asc/1000, o)
	}
}

// giroDeWidget es el /R de /MK (§12.5.6.19): cuánto está girado el widget respecto
// a la página, en múltiplos de 90 grados.
func giroDeWidget(w pdfDict) int {
	mk, _ := w["MK"].(pdfDict)
	r, ok := comoInt(mk["R"])
	if !ok {
		return 0
	}
	return ((r % 360) + 360) % 360 / 90 * 90
}
