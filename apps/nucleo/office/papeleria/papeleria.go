// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package papeleria son las hojas de etiquetas y los sobres de Docus: las medidas de la pieza, la
// tabla que la dibuja en el folio y lo que hace con ella la combinación de correspondencia. Su gemelo
// de la web es `editor/papeleria.ts`; los atan los vectores `docus-papeleria.json`.
//
// La pieza es una tabla que dice sus medidas, en milímetros, en un atributo:
//
//	<table data-sytue-pieza="etiquetas 210 297 70 37 3 8 0 0 0 0.5" style="width:793.7px">…
//	<table data-sytue-pieza="sobre 220 110 110 55" style="width:755.91px">…
//
// Una hoja de etiquetas lleva el papel (ancho y alto), la etiqueta (ancho y alto), las columnas, las
// filas, la separación (horizontal y vertical) y el margen (izquierdo y superior). Un sobre, su ancho,
// su alto y dónde empieza el destinatario, desde la izquierda y desde arriba.
//
// Cada etiqueta es una celda, y la separación con la siguiente va en su relleno: así las celdas son
// las etiquetas, una a una, para quien escribe y para la combinación. Las filas de la tabla son las de
// una hoja, repetidas: con más registros que etiquetas caben en una, la tabla sigue en la siguiente.
package papeleria

import (
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Atributo es el de la tabla que lleva la pieza.
const Atributo = "data-sytue-pieza"

const (
	etiquetas = "etiquetas"
	sobre     = "sobre"

	// MargenSobre es lo que se separa el remite de los bordes del sobre, en milímetros.
	MargenSobre = 10
	// holgura es lo que tiene que sobrar al final de cada página, en milímetros: Word y Writer ponen
	// un párrafo detrás de la tabla, y sin sitio abriría una página en blanco. Si no sobra, sale de la
	// última fila, que no mueve ninguna.
	holgura = 0.5
	// tolera es lo que puede pasarse del papel, en milímetros: el redondeo de unas medidas en décimas.
	tolera = 0.05

	papelMin, papelMax = 50, 600
	etiquetaMin        = 10
	columnasMax        = 20
	filasMax           = 60
	// restoSobre es lo que tiene que quedarle al destinatario a lo ancho y a lo alto.
	restoSobre = 20
)

// Pieza es una hoja de etiquetas o, con Sobre, un sobre. Todo en milímetros.
type Pieza struct {
	Sobre bool `json:"sobre,omitempty"`
	// PapelAncho y PapelAlto son los del papel o los del sobre.
	PapelAncho float64 `json:"papelAncho"`
	PapelAlto  float64 `json:"papelAlto"`

	Ancho     float64 `json:"ancho,omitempty"`
	Alto      float64 `json:"alto,omitempty"`
	Columnas  int     `json:"columnas,omitempty"`
	Filas     int     `json:"filas,omitempty"`
	HuecoX    float64 `json:"huecoX,omitempty"`
	HuecoY    float64 `json:"huecoY,omitempty"`
	Izquierda float64 `json:"izquierda,omitempty"`
	Arriba    float64 `json:"arriba,omitempty"`

	// X e Y son dónde empieza el destinatario de un sobre.
	X float64 `json:"x,omitempty"`
	Y float64 `json:"y,omitempty"`
}

// Medidas son las de las hojas de etiquetas que se ofrecen, en A4 y centradas en el papel.
var Medidas = []Pieza{
	enA4(210, 148.5, 1, 2, 0),
	enA4(105, 148.5, 2, 2, 0),
	enA4(105, 74, 2, 4, 0),
	enA4(99.1, 67.7, 2, 4, 2.5),
	enA4(105, 57, 2, 5, 0),
	enA4(85, 55, 2, 5, 10),
	enA4(105, 48, 2, 6, 0),
	enA4(105, 42.4, 2, 7, 0),
	enA4(99.1, 38.1, 2, 7, 2.5),
	enA4(105, 37, 2, 8, 0),
	enA4(70, 42.4, 3, 7, 0),
	enA4(63.5, 38.1, 3, 7, 2.5),
	enA4(70, 37, 3, 8, 0),
	enA4(63.5, 33.9, 3, 8, 2.5),
	enA4(70, 25.4, 3, 11, 0),
	enA4(52.5, 29.7, 4, 10, 0),
	enA4(48.5, 25.4, 4, 11, 0),
	enA4(52.5, 21.2, 4, 14, 0),
	enA4(38.1, 21.2, 5, 13, 2.5),
}

// Sobres son los que se ofrecen: el nombre de la norma, si lo tienen, y su medida.
var Sobres = []struct {
	Nombre      string
	Ancho, Alto float64
}{
	{"DL", 220, 110},
	{"C6", 162, 114},
	{"C6/C5", 229, 114},
	{"C5", 229, 162},
	{"C4", 324, 229},
	{"B6", 176, 125},
	{"B5", 250, 176},
	{"", 241.3, 104.8},
}

func enA4(ancho, alto float64, columnas, filas int, huecoX float64) Pieza {
	return Pieza{PapelAncho: 210, PapelAlto: 297, Ancho: ancho, Alto: alto, Columnas: columnas, Filas: filas, HuecoX: huecoX}.Centrada()
}

// Centrada es la hoja con los márgenes que la centran en su papel.
func (p Pieza) Centrada() Pieza {
	p.Izquierda = redondo(max(0, (p.PapelAncho-sigue(p.Ancho, p.HuecoX, p.Columnas))/2))
	p.Arriba = redondo(max(0, (p.PapelAlto-sigue(p.Alto, p.HuecoY, p.Filas))/2))
	return p
}

// SobreDe es un sobre de esa medida con el destinatario en el centro, que es donde empieza en una
// carta: la mitad de abajo a la derecha.
func SobreDe(ancho, alto float64) Pieza {
	return Pieza{Sobre: true, PapelAncho: ancho, PapelAlto: alto, X: redondo(ancho / 2), Y: redondo(alto / 2)}
}

// sigue es lo que ocupan n piezas de esa medida separadas por ese hueco.
func sigue(medida, hueco float64, n int) float64 {
	return float64(medida*float64(n)) + float64(hueco*float64(n-1)) // sin fundir: la web no lo hace
}

// redondo deja dos decimales, los que se escriben.
func redondo(v float64) float64 { return math.Round(v*100) / 100 }

func numero(v float64) string { return strconv.FormatFloat(redondo(v), 'f', -1, 64) }

// String es el valor del atributo.
func (p Pieza) String() string {
	if p.Sobre {
		return strings.Join([]string{sobre, numero(p.PapelAncho), numero(p.PapelAlto), numero(p.X), numero(p.Y)}, " ")
	}
	return strings.Join([]string{
		etiquetas, numero(p.PapelAncho), numero(p.PapelAlto), numero(p.Ancho), numero(p.Alto),
		strconv.Itoa(p.Columnas), strconv.Itoa(p.Filas), numero(p.HuecoX), numero(p.HuecoY), numero(p.Izquierda), numero(p.Arriba),
	}, " ")
}

// reNumero es un número como los que se escriben: ni signo, ni exponente, ni NaN.
var reNumero = regexp.MustCompile(`^\d{1,4}(?:\.\d{1,2})?$`)

// Leer lee el atributo; false si no se entiende o la pieza no cabe en su papel.
func Leer(valor string) (Pieza, bool) {
	campos := strings.Fields(valor)
	if len(campos) == 0 || len(campos) > 11 {
		return Pieza{}, false
	}
	var n [10]float64
	for i, c := range campos[1:] {
		if !reNumero.MatchString(c) {
			return Pieza{}, false
		}
		n[i], _ = strconv.ParseFloat(c, 64) // lo que casa se lee
	}
	var p Pieza
	switch {
	case campos[0] == sobre && len(campos) == 5:
		p = Pieza{Sobre: true, PapelAncho: n[0], PapelAlto: n[1], X: n[2], Y: n[3]}
	case campos[0] == etiquetas && len(campos) == 11 && entero(n[4]) && entero(n[5]):
		p = Pieza{
			PapelAncho: n[0], PapelAlto: n[1], Ancho: n[2], Alto: n[3], Columnas: int(n[4]), Filas: int(n[5]),
			HuecoX: n[6], HuecoY: n[7], Izquierda: n[8], Arriba: n[9],
		}
	default:
		return Pieza{}, false
	}
	return p, p.Vale()
}

func entero(v float64) bool { return v == math.Trunc(v) }

// Vale dice si la pieza cabe en su papel.
func (p Pieza) Vale() bool {
	papel := func(v float64) bool { return v >= papelMin && v <= papelMax }
	if !papel(p.PapelAncho) || !papel(p.PapelAlto) {
		return false
	}
	if p.Sobre {
		dentro := func(v, papel float64) bool { return v >= MargenSobre+etiquetaMin && v <= papel-MargenSobre-restoSobre }
		return dentro(p.X, p.PapelAncho) && dentro(p.Y, p.PapelAlto)
	}
	return p.Ancho >= etiquetaMin && p.Alto >= etiquetaMin &&
		p.Columnas >= 1 && p.Columnas <= columnasMax && p.Filas >= 1 && p.Filas <= filasMax &&
		p.HuecoX >= 0 && p.HuecoY >= 0 && p.Izquierda >= 0 && p.Arriba >= 0 &&
		p.Izquierda+sigue(p.Ancho, p.HuecoX, p.Columnas) <= p.PapelAncho+tolera &&
		p.Arriba+sigue(p.Alto, p.HuecoY, p.Filas) <= p.PapelAlto+tolera
}

// PorHoja es cuántas etiquetas caben en una hoja; en un sobre, una.
func (p Pieza) PorHoja() int {
	if p.Sobre {
		return 1
	}
	return p.Columnas * p.Filas
}

// Anchos son los de las columnas de la tabla, en milímetros.
func (p Pieza) Anchos() []float64 {
	if p.Sobre {
		return []float64{redondo(p.X - MargenSobre), redondo(p.PapelAncho - p.X - MargenSobre)}
	}
	return pasos(p.Ancho, p.HuecoX, p.Columnas)
}

// Altos son los de las filas de UNA página, en milímetros.
func (p Pieza) Altos() []float64 {
	if p.Sobre {
		return []float64{redondo(p.Y - MargenSobre), redondo(p.PapelAlto - p.Y - MargenSobre)}
	}
	out := pasos(p.Alto, p.HuecoY, p.Filas)
	if len(out) == 0 {
		return nil
	}
	sobra := p.PapelAlto - p.Arriba - sigue(p.Alto, p.HuecoY, p.Filas)
	out[len(out)-1] = redondo(p.Alto - max(0, holgura-sobra))
	return out
}

// pasos son n medidas seguidas, cada una con el hueco que la separa de la siguiente.
func pasos(medida, hueco float64, n int) []float64 {
	if n <= 0 || n > filasMax {
		return nil
	}
	out := make([]float64, n)
	for i := range out {
		out[i] = redondo(medida + hueco)
	}
	out[n-1] = redondo(medida)
	return out
}

func suma(v []float64) float64 {
	s := 0.0
	for _, x := range v {
		s += x
	}
	return s
}

// Margenes son los de la página, en milímetros: arriba, derecha, abajo e izquierda. En cada página
// caben justo sus filas, y al final queda la holgura.
func (p Pieza) Margenes() [4]float64 {
	arriba, izquierda := p.Arriba, p.Izquierda
	if p.Sobre {
		arriba, izquierda = MargenSobre, MargenSobre
	}
	return [4]float64{
		redondo(arriba),
		redondo(max(0, p.PapelAncho-izquierda-suma(p.Anchos()))),
		redondo(max(0, p.PapelAlto-arriba-suma(p.Altos())-holgura)),
		redondo(izquierda),
	}
}

// Relleno es el de una celda, en milímetros: arriba, derecha, abajo e izquierda. En una etiqueta, el
// aire de dentro más la separación con la siguiente.
func (p Pieza) Relleno(fila, col int) [4]float64 {
	if p.Sobre {
		return [4]float64{}
	}
	x, y := min(5, redondo(p.Ancho/12)), min(3, redondo(p.Alto/14))
	r := [4]float64{y, x, y, x}
	if col < p.Columnas-1 {
		r[1] = redondo(x + p.HuecoX)
	}
	if fila%p.Filas < p.Filas-1 {
		r[2] = redondo(y + p.HuecoY)
	}
	return r
}

// FilasPorHoja son las filas de la tabla que ocupan una página.
func (p Pieza) FilasPorHoja() int {
	if p.Sobre {
		return 2
	}
	return p.Filas
}

// PX son los píxeles del folio (96 por pulgada) de una medida en milímetros.
func PX(mm float64) float64 { return redondo(mm * 96 / 25.4) }

func px(mm float64) string { return numero(PX(mm)) + "px" }

// Letra es el tamaño de la letra de la pieza, en puntos: en una etiqueta baja, más pequeña, para que
// quepan las cuatro líneas de una dirección.
func (p Pieza) Letra() float64 {
	switch {
	case p.Sobre:
		return 12
	case p.Alto < 24:
		return 10
	default:
		return 11
	}
}

// EstiloTabla, EstiloFila y EstiloCelda son los `style` de la tabla de la pieza.
func (p Pieza) EstiloTabla() string { return "width:" + px(suma(p.Anchos())) }

// EstiloFila es el de esa fila de la tabla, contando desde la primera página.
func (p Pieza) EstiloFila(fila int) string { return "height:" + px(p.Altos()[fila%p.FilasPorHoja()]) }

// EstiloCelda es el de una celda: su ancho, con el relleno dentro, y dónde va su texto.
func (p Pieza) EstiloCelda(fila, col int) string {
	ancho := "box-sizing:border-box;width:" + px(p.Anchos()[col])
	letra := ";font-size:" + numero(p.Letra()) + "pt"
	if p.Sobre {
		return ancho + ";padding:0;vertical-align:top" + letra
	}
	r := p.Relleno(fila, col)
	return ancho + ";padding:" + px(r[0]) + " " + px(r[1]) + " " + px(r[2]) + " " + px(r[3]) + ";vertical-align:middle" + letra
}

// vacia es una celda sin nada, como las que pone «Insertar tabla».
const vacia = "<br>"

// Tabla es el HTML de la pieza con el contenido de sus celdas (el HTML de cada una), por orden de
// lectura. Lleva las páginas que hagan falta, y al menos una; lo que falte va vacío. En un sobre, las
// celdas son el remite y el destinatario, y otra vez con el siguiente.
func (p Pieza) Tabla(celdas []string) string {
	cols, filas, porHoja := len(p.Anchos()), p.FilasPorHoja(), p.PorHoja()
	if p.Sobre {
		celdas, porHoja = enSobre(celdas), 4
	}
	hojas := max(1, (len(celdas)+porHoja-1)/porHoja)
	var b strings.Builder
	b.WriteString(`<table ` + Atributo + `="` + p.String() + `" style="` + p.EstiloTabla() + `"><tbody>`)
	for f := range filas * hojas {
		b.WriteString(`<tr style="` + p.EstiloFila(f) + `">`)
		for c := range cols {
			b.WriteString(`<td style="` + p.EstiloCelda(f, c) + `">`)
			if i := f*cols + c; i < len(celdas) && celdas[i] != "" {
				b.WriteString(celdas[i])
			} else {
				b.WriteString(vacia)
			}
			b.WriteString("</td>")
		}
		b.WriteString("</tr>")
	}
	b.WriteString("</tbody></table>")
	return b.String()
}

// enSobre pone el remite arriba a la izquierda y el destinatario abajo a la derecha.
func enSobre(celdas []string) []string {
	out := make([]string, 0, 2*len(celdas))
	for par := range slices.Chunk(celdas, 2) {
		out = append(out, par[0], "", "", strings.Join(par[1:], ""))
	}
	return out
}

// EstiloLinea es el de cada línea de una dirección: sin el aire de un párrafo, para que quepan.
const EstiloLinea = "margin-top:0;margin-bottom:0;line-height:1.2"

var reCampo = regexp.MustCompile(`«([^«»\n]+)»`)

// Lineas es el HTML de un texto escrito a mano: un párrafo por línea, y cada «Campo» de los del origen
// de datos, su ficha. Sin texto, nada.
func Lineas(texto string, campos []string) string {
	texto = strings.TrimRight(strings.ReplaceAll(strings.ReplaceAll(texto, "\r\n", "\n"), "\r", "\n"), " \t\n")
	if strings.TrimSpace(texto) == "" {
		return ""
	}
	hay := map[string]bool{}
	for _, c := range campos {
		hay[c] = true
	}
	var b strings.Builder
	for l := range strings.SplitSeq(texto, "\n") {
		b.WriteString(`<p style="` + EstiloLinea + `">`)
		if strings.TrimSpace(l) == "" {
			b.WriteString(vacia)
		}
		ini := 0
		for _, m := range reCampo.FindAllStringSubmatchIndex(l, -1) {
			campo := l[m[2]:m[3]]
			if !hay[campo] {
				continue
			}
			b.WriteString(escapar.Replace(l[ini:m[0]]) + Ficha(campo))
			ini = m[1]
		}
		if strings.TrimSpace(l) != "" {
			b.WriteString(escapar.Replace(l[ini:]))
		}
		b.WriteString("</p>")
	}
	return b.String()
}

// escapar es `escapeHtml` de la web.
var escapar = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")

// Ficha es el campo de combinación (`mergeFieldHtml` de la web).
func Ficha(campo string) string {
	c := escapar.Replace(campo)
	return `<span data-mergefield="` + c + `" contenteditable="false">«` + c + `»</span>`
}

// EstiloDeImpresion es la hoja de estilos con la que un navegador imprime la pieza a su tamaño, para
// el combinado que se exporta en HTML.
func (p Pieza) EstiloDeImpresion() string {
	m := p.Margenes()
	mm := func(v float64) string { return numero(v) + "mm" }
	return "@page{size:" + mm(p.PapelAncho) + " " + mm(p.PapelAlto) + ";margin:" + mm(m[0]) + " " + mm(m[1]) + " " + mm(m[2]) + " " + mm(m[3]) + "}" +
		"body{margin:0}table{border-collapse:collapse;table-layout:fixed}tr{break-inside:avoid}"
}

// CapaPagina es la capa de la página del documento (`data-sytue-page`) con el papel y los márgenes de
// la pieza.
func (p Pieza) CapaPagina() string {
	m := p.Margenes()
	n := func(mm float64) string { return numero(PX(mm)) }
	return `<div data-sytue-page="" data-width="` + n(p.PapelAncho) + `" data-height="` + n(p.PapelAlto) +
		`" data-margins="` + n(m[0]) + " " + n(m[1]) + " " + n(m[2]) + " " + n(m[3]) + `" contenteditable="false" aria-hidden="true"></div>`
}
