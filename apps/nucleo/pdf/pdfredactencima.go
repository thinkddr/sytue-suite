// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdf

import (
	"bytes"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"
)

// Lo que se ve encima de lo censurado: el color del recuadro y un texto, que suele ser el
// artículo que obliga a tapar aquello. Un expediente con recuadros negros y nada más no dice
// por qué falta cada cosa, y quien lo entrega tiene que decirlo.
//
// Se escribe en un formulario de la página con sus propios recursos, detrás de los recuadros
// negros: ni toca los nombres del documento ni le afecta un contenido roto. El texto se ve
// derecho en una página girada y no sale de su zona.

// EncimaRedaccion es lo que se pinta en una zona ya censurada. Sin él, un recuadro negro.
type EncimaRedaccion struct {
	// Relleno es «#rrggbb», vacío negro, o «no» para dejar el hueco. Lo que una imagen
	// tenía en la zona sigue en negro también sin relleno: son sus píxeles.
	Relleno string `json:"relleno,omitempty"`
	Texto   string `json:"texto,omitempty"`
	// Color, el de la letra: «#rrggbb», o vacío para blanco o negro según el relleno.
	Color string `json:"color,omitempty"`
	// Tamano de la letra en puntos; 0, el mayor que quepa.
	Tamano float64 `json:"tamano,omitempty"`
	// Alineacion es izquierda, centro o derecha; vacía, centro.
	Alineacion string `json:"alineacion,omitempty"`
	// Repetir llena la zona con el texto en vez de ponerlo una vez.
	Repetir bool `json:"repetir,omitempty"`
	// Remates y Negrita eligen la letra: la de Liberation Sans, o la de Liberation Serif.
	Remates bool `json:"remates,omitempty"`
	Negrita bool `json:"negrita,omitempty"`
}

const (
	sinRelleno = "no"
	// maxTextoEncima es lo que cabe pedir en una zona, y maxLetrasEncima lo que se escribe en
	// todo el documento: repetido, un código corto llena una hoja de letras.
	maxTextoEncima, maxLetrasEncima = 500, 2_000_000
	maxTamanoEncima                 = 200.0
	// maxTamanoAjustado es el tope de la letra que se ajusta sola: en una zona de media hoja,
	// un código de seis letras salía como un cartel.
	maxTamanoAjustado = 14.0
	// minTamanoEntero es hasta dónde se encoge para no partir una palabra, y minTamanoAjustado
	// hasta dónde se encoge del todo.
	minTamanoEntero, minTamanoAjustado = 4.0, 1.0
	// tamanoRepetido es el de lo que llena la zona sin que se diga otro.
	tamanoRepetido = 8.0
	// aireEncima separa el texto de los lados de la zona.
	aireEncima = 1.0
	// ascEncima y descEncima son los de la letra, en em; juntos, lo que ocupa una línea.
	ascEncima, descEncima = 0.905, 0.212
)

// nombreEncima es el recurso de la página con lo que va encima de sus zonas.
const nombreEncima = "SyRedEncima"

func (x EncimaRedaccion) comprobar() error {
	if x.Relleno != "" && x.Relleno != sinRelleno {
		if _, ok := colorDeHex(x.Relleno); !ok {
			return inputError(`The fill of a redaction is a colour, "#rrggbb", or "no".`)
		}
	}
	if x.Color != "" {
		if _, ok := colorDeHex(x.Color); !ok {
			return inputError(`Colours are written "#rrggbb".`)
		}
	}
	if utf8.RuneCountInString(x.Texto) > maxTextoEncima {
		return inputError(fmt.Sprintf("The text over a redaction has %d characters at most.", maxTextoEncima))
	}
	if !finitos(x.Tamano) || x.Tamano < 0 || x.Tamano > 0 && x.Tamano < 1 || x.Tamano > maxTamanoEncima {
		return inputError("The size of the text over a redaction goes from 1 to 200 points; 0 fits it.")
	}
	switch x.Alineacion {
	case "", "izquierda", "centro", "derecha":
	default:
		return inputError(`The alignment of the text over a redaction is izquierda, centro or derecha.`)
	}
	return nil
}

// fondo es el color del recuadro; ok falso, sin él.
func (x EncimaRedaccion) fondo() (c [3]float64, ok bool) {
	if x.Relleno == sinRelleno {
		return c, false
	}
	c, _ = colorDeHex(x.Relleno)
	return c, true
}

// tinta es el color de la letra: el pedido, o el que se lea sobre el relleno.
func (x EncimaRedaccion) tinta() [3]float64 {
	if c, ok := colorDeHex(x.Color); ok {
		return c
	}
	if f, hay := x.fondo(); hay && 0.299*f[0]+0.587*f[1]+0.114*f[2] < 0.5 {
		return [3]float64{1, 1, 1}
	}
	return [3]float64{}
}

// caraEncima distingue las letras con las que se escribe encima.
type caraEncima struct{ remates, negrita bool }

func (x EncimaRedaccion) cara() caraEncima { return caraEncima{x.Remates, x.Negrita} }

func (c caraEncima) estilo() int {
	n := 0
	if c.negrita {
		n |= 1
	}
	if c.remates {
		n |= 4
	}
	return n
}

func (c caraEncima) recurso() pdfName { return pdfName(fmt.Sprintf("F%d", c.estilo())) }

// escritorEncima escribe lo que va encima de las zonas de un documento.
type escritorEncima struct {
	e      *PDFEnsamblador
	letras map[caraEncima]*letraAnot
	// fuentes son sus objetos: se escriben antes de la primera página, así que las letras de
	// todos los textos se apuntan antes.
	fuentes  pdfDict
	escritas int
}

// nuevoEscritorEncima comprueba lo que se pide encima de cada zona y escribe sus letras.
func (e *PDFEnsamblador) nuevoEscritorEncima(areas []AreaRedaccion) (*escritorEncima, error) {
	w := &escritorEncima{e: e, letras: map[caraEncima]*letraAnot{}, fuentes: pdfDict{}}
	for _, a := range areas {
		if a.Encima == nil {
			continue
		}
		if err := a.Encima.comprobar(); err != nil {
			return nil, err
		}
		if strings.TrimSpace(a.Encima.Texto) == "" {
			continue
		}
		cara := a.Encima.cara()
		letra := w.letras[cara]
		if letra == nil {
			f := pdffuenteDeReserva(cara.estilo())
			letra = &letraAnot{f: f, sub: f.NuevoSubconjunto()}
			w.letras[cara] = letra
		}
		if !letra.escribe(a.Encima.Texto) {
			return nil, ErrLetraSinSustituto
		}
		letra.tj(a.Encima.Texto + " ")
	}
	for cara, letra := range w.letras {
		num, err := letra.sub.Escribir(escritorDeFuente{e})
		if err != nil {
			return nil, err
		}
		w.fuentes[cara.recurso()] = pdfRef{Num: num}
	}
	return w, nil
}

// ponerEnUltima pinta en la página recién añadida lo que va encima de sus zonas.
func (w *escritorEncima) ponerEnUltima(p PDFPagina, zonas []AreaRedaccion) error {
	dibujo, err := w.dibujo(zonas, p.Rotacion)
	if err != nil || len(dibujo) == 0 {
		return err
	}
	pp := w.e.ultimaPendiente()
	pp.envuelta = true // redactar ya cierra lo que había
	num := w.e.reservar()
	w.e.cuerpos[num-1] = objetoSalida{
		valor: pdfDict{
			"Type": pdfName("XObject"), "Subtype": pdfName("Form"),
			"BBox":      pdfArray{p.media[0], p.media[1], p.media[2], p.media[3]},
			"Resources": w.recursos(), "Filter": pdfName("FlateDecode"),
		},
		flujo: comprimirFlate(dibujo), esFlujo: true,
	}
	nombre := w.e.recursoLibre(pp, nombreEncima)
	flujo := w.e.reservar()
	w.e.cuerpos[flujo-1] = objetoSalida{valor: pdfDict{}, flujo: []byte("q /" + string(nombre) + " Do Q\n"), esFlujo: true}
	w.e.anadirAlContenido(pp, pdfRef{Num: flujo}, false)
	pp.dict["Resources"] = w.e.recursosCon(pp, map[pdfName]pdfDict{"XObject": {nombre: pdfRef{Num: num}}})
	w.e.reserializarPendiente(pp)
	return nil
}

// recursos son los de lo que va encima. Los colores calibrados valen en un PDF/A con cualquier
// intención de salida.
func (w *escritorEncima) recursos() pdfDict {
	out := pdfDict{"ColorSpace": pdfDict{"DefaultRGB": calRGBDefecto(), "DefaultGray": calGrayDefecto()}}
	if len(w.fuentes) > 0 {
		out["Font"] = w.fuentes
	}
	return out
}

// dibujo son los recuadros de las zonas que piden algo encima y, detrás de todos, sus textos:
// una zona que pisa a otra no le tapa el suyo.
func (w *escritorEncima) dibujo(zonas []AreaRedaccion, giro int) ([]byte, error) {
	var b bytes.Buffer
	for _, z := range zonas {
		if z.Encima == nil {
			continue
		}
		if c, ok := z.Encima.fondo(); ok {
			b.WriteString(colorDeRelleno(c) + " " + ftoa(z.X1) + " " + ftoa(z.Y1) + " " +
				ftoa(z.X2-z.X1) + " " + ftoa(z.Y2-z.Y1) + " re f\n")
		}
	}
	for _, z := range zonas {
		if z.Encima == nil || strings.TrimSpace(z.Encima.Texto) == "" {
			continue
		}
		if err := w.escribirEn(&b, z, giro); err != nil {
			return nil, err
		}
	}
	return b.Bytes(), nil
}

// colorDeRelleno escribe un color; un gris, en gris: el negro de una impresión es una tinta y no cuatro.
func colorDeRelleno(c [3]float64) string {
	if c[0] == c[1] && c[1] == c[2] {
		return numPDF(c[0]) + " g"
	}
	return numPDF(c[0]) + " " + numPDF(c[1]) + " " + numPDF(c[2]) + " rg"
}

// escribirEn escribe el texto de una zona, derecho en la hoja como se ve y sin salir de ella.
func (w *escritorEncima) escribirEn(b *bytes.Buffer, z AreaRedaccion, giro int) error {
	x := *z.Encima
	m, ancho, alto := matrizDeGiro(giro, z.X2-z.X1, z.Y2-z.Y1)
	cm := matriz{1, 0, 0, 1, 0, 0}
	for i := range m {
		cm[i], _ = m[i].(float64)
	}
	cm[4], cm[5] = cm[4]+z.X1, cm[5]+z.Y1
	cara := x.cara()
	t := textoEncima{letra: w.letras[cara], ancho: ancho - 2*aireEncima, alto: alto}
	tam, lineas := t.componer(x)
	for _, l := range lineas {
		if w.escritas += utf8.RuneCountInString(l); w.escritas > maxLetrasEncima {
			return inputError("There is too much text over the redactions.")
		}
	}
	fmt.Fprintf(b, "q %s 0 0 %s %s re W n BT /%s %s Tf %s\n",
		matrizCM(cm), ftoa(ancho), ftoa(alto), cara.recurso(), numPDF(tam), colorDeRelleno(x.tinta()))
	y := (alto+interlineaEncima(tam)*float64(len(lineas)))/2 - ascEncima*tam
	for _, l := range lineas {
		fmt.Fprintf(b, "1 0 0 1 %s %s Tm %s Tj\n", ftoa(t.empieza(x, l, tam)), ftoa(y), t.letra.tj(l))
		y -= interlineaEncima(tam)
	}
	b.WriteString("ET Q\n")
	return nil
}

// textoEncima compone un texto en una zona de ancho por alto.
type textoEncima struct {
	letra       *letraAnot
	ancho, alto float64
}

func interlineaEncima(tam float64) float64 { return (ascEncima + descEncima) * tam }

// empieza es dónde empieza una línea, desde el lado izquierdo de la zona.
func (t textoEncima) empieza(x EncimaRedaccion, linea string, tam float64) float64 {
	sobra := max(t.ancho-t.letra.ancho(linea, tam), 0)
	switch x.Alineacion {
	case "izquierda":
		sobra = 0
	case "derecha":
	default:
		sobra /= 2
	}
	return aireEncima + sobra
}

// componer da el tamaño y las líneas de un texto.
func (t textoEncima) componer(x EncimaRedaccion) (float64, []string) {
	texto := strings.TrimSpace(saltosDeLinea.Replace(x.Texto))
	if x.Repetir {
		tam := x.Tamano
		if tam == 0 {
			tam = max(min(tamanoRepetido, t.alto/interlineaEncima(1)), minTamanoAjustado)
		}
		return tam, t.repetido(texto, tam)
	}
	if x.Tamano > 0 {
		return x.Tamano, t.partir(texto, x.Tamano)
	}
	// El mayor en que cabe sin partir ninguna palabra; si no lo hay, partiéndolas.
	palabra := 0.0
	for p := range strings.FieldsSeq(texto) {
		palabra = max(palabra, t.letra.ancho(p, 1))
	}
	if tope := min(maxTamanoAjustado, t.ancho*(1-1e-9)/max(palabra, 1e-6)); tope >= minTamanoAjustado {
		if tam, lineas, ok := t.ajustar(texto, minTamanoAjustado, tope); ok {
			return tam, lineas
		}
	}
	tam, lineas, _ := t.ajustar(texto, minTamanoAjustado, minTamanoEntero)
	return tam, lineas
}

// ajustar busca entre dos tamaños el mayor en que el texto cabe; si no cabe en ninguno, da el
// menor.
func (t textoEncima) ajustar(texto string, menor, mayor float64) (tam float64, lineas []string, cabe bool) {
	const paso = 0.25
	n := int(math.Floor((mayor - menor) / paso))
	for i := range n + 1 {
		tam = mayor - float64(i)*paso
		if lineas = t.partir(texto, tam); float64(len(lineas))*interlineaEncima(tam) <= t.alto+1e-6 {
			return tam, lineas, true
		}
	}
	lineas = t.partir(texto, menor)
	return menor, lineas, float64(len(lineas))*interlineaEncima(menor) <= t.alto+1e-6
}

func (t textoEncima) partir(texto string, tam float64) []string {
	return partirMidiendo(texto, max(t.ancho, 0), maxTextoEncima, func(s string) float64 { return t.letra.ancho(s, tam) })
}

// repetido llena la zona: el texto entero tantas veces como quepa en cada línea, para que se
// lea en cualquiera de ellas.
func (t textoEncima) repetido(texto string, tam float64) []string {
	filas := max(int((t.alto+1e-6)/interlineaEncima(tam)), 1)
	lineas := t.partir(texto, tam)
	if len(lineas) == 1 {
		hueco := t.letra.ancho(" ", tam)
		veces := max(int((t.ancho+hueco)/(t.letra.ancho(lineas[0], tam)+hueco)), 1)
		lineas[0] = strings.TrimSuffix(strings.Repeat(lineas[0]+" ", veces), " ")
	}
	if filas > len(lineas) {
		filas -= filas % len(lineas)
	}
	out := make([]string, filas)
	for i := range out {
		out[i] = lineas[i%len(lineas)]
	}
	return out
}

// MuestraEncima es cómo quedará una zona, para enseñarla antes de censurar.
type MuestraEncima struct {
	// Fondo es el color del recuadro, si lo hay, y Tinta, el de la letra; de 0 a 1.
	Fondo, Tinta [3]float64
	ConFondo     bool
	// Tamano es el de la letra e Interlinea, lo que ocupa cada línea: juntas van centradas
	// en el alto de la zona.
	Tamano, Interlinea float64
	Lineas             []LineaEncima
}

// LineaEncima es una línea y dónde empieza, desde el lado izquierdo de la zona.
type LineaEncima struct {
	Texto string
	X     float64
}

// Muestra compone lo que va encima de una zona de ancho por alto, como se ve.
func (x EncimaRedaccion) Muestra(ancho, alto float64) MuestraEncima {
	m := MuestraEncima{Tinta: x.tinta()}
	m.Fondo, m.ConFondo = x.fondo()
	if strings.TrimSpace(x.Texto) == "" {
		return m
	}
	t := textoEncima{letra: &letraAnot{f: pdffuenteDeReserva(x.cara().estilo())}, ancho: ancho - 2*aireEncima, alto: alto}
	var lineas []string
	m.Tamano, lineas = t.componer(x)
	m.Interlinea = interlineaEncima(m.Tamano)
	m.Lineas = make([]LineaEncima, len(lineas))
	for i, l := range lineas {
		m.Lineas[i] = LineaEncima{l, t.empieza(x, l, m.Tamano)}
	}
	return m
}
