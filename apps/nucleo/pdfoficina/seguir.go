// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package pdfoficina

import (
	"math"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Lo que la hoja parte y en un documento que se vuelve a repartir va junto: el párrafo que sigue en
// la columna o en la página siguiente, la tabla que ocupa varias, y lo que hay en un mismo renglón a
// los dos lados.

// tabulador es un sitio al que salta el texto: donde empieza, o donde acaba si va a la Derecha.
type tabulador struct {
	en      float64
	alinear Alineacion
}

// puesta es una pieza con lo que hace falta para escribirla seguida.
type puesta struct {
	Pieza
	hoja int // la suya, desde cero
	tabs []tabulador
	// ultima es la altura del renglón base del último, y fin, hasta dónde llega.
	ultima, fin float64
}

// letra es la del párrafo: la que más texto lleva.
func (p *Pieza) letra() Letra {
	var out Letra
	mas := -1
	for _, t := range p.Tramos {
		if n := utf8.RuneCountInString(t.Texto); n > mas && t.Letra.Sube == 0 {
			out, mas = t.Letra, n
		}
	}
	if mas < 0 && len(p.Tramos) > 0 {
		out = p.Tramos[0].Letra
	}
	return out
}

func (p *Pieza) esTexto() bool {
	return p.Clase == Parrafo || p.Clase == Titulo || p.Clase == Elemento || p.Clase == Entrada
}

// seguidas son las piezas del texto de todas las hojas, con lo partido ya junto. Las giradas no
// siguen a nada: van aparte.
func seguidas(d Documento) (out, giradas []*puesta) {
	for i := range d.Hojas {
		var suyas []*puesta
		for _, p := range d.Hojas[i].Piezas {
			switch {
			case p.Papel != "":
			case p.Giro != 0:
				giradas = append(giradas, colocada(p, i))
			default:
				suyas = append(suyas, colocada(p, i))
			}
		}
		out = append(out, enSuRenglon(suyas)...)
	}
	return juntarTablas(juntarParrafos(out)), giradas
}

func colocada(p Pieza, hoja int) *puesta {
	return &puesta{Pieza: p, hoja: hoja, ultima: p.Base + float64(max(0, p.Renglones-1))*p.Interlineado, fin: p.Caja[3]}
}

// enSuRenglon junta las que van una detrás de otra en el mismo renglón: el título de un apartado
// que empieza en la línea de su texto, un concepto a la izquierda y su importe a la derecha.
func enSuRenglon(ps []*puesta) []*puesta {
	out := make([]*puesta, 0, len(ps))
	for _, b := range ps {
		if n := len(out); n > 0 && out[n-1].mismoRenglon(b) {
			out[n-1].alLado(b)
			continue
		}
		out = append(out, b)
	}
	return out
}

func (p *puesta) mismoRenglon(b *puesta) bool {
	return p.esTexto() && b.esTexto() && b.Clase != Elemento && p.Clase != Entrada && b.Clase != Entrada &&
		p.Giro == 0 && b.Giro == 0 && p.Renglones == 1 && b.Renglones == 1 && len(p.Tramos) > 0 && len(b.Tramos) > 0 &&
		math.Abs(p.Base-b.Base) <= 0.2*max(p.letra().Tam, b.letra().Tam) && b.Caja[0] >= p.Caja[2]-1 && p.Relleno == b.Relleno
}

func (p *puesta) alLado(b *puesta) {
	hueco, tam := b.Caja[0]-p.Caja[2], p.letra().Tam
	sep := " "
	columna := [2]float64{min(p.Columna[0], b.Columna[0]), max(p.Columna[1], b.Columna[1])}
	if hueco > 1.5*tam {
		sep = "\t"
		p.tabs = append(p.tabs, tabulador{en: b.Caja[0]})
	}
	// Lo que llega al borde se escribe hacia atrás desde él.
	if n := len(p.tabs); n > 0 && p.tabs[n-1].alinear == Derecha {
		p.tabs[n-1].en = b.Caja[2]
	} else if n > 0 && columna[1]-b.Caja[2] < tam && p.tabs[n-1].en-p.Caja[0] > 0.3*(columna[1]-columna[0]) {
		p.tabs[n-1] = tabulador{en: b.Caja[2], alinear: Derecha}
	}
	if p.Clase == Titulo && b.Clase != Titulo {
		p.Clase, p.Nivel = Parrafo, 0
	}
	p.Tramos = unidos(p.Tramos, sep, b.Tramos)
	p.Columna, p.Alinear, p.Primera = columna, Izquierda, min(0, p.Primera)
	p.Caja = Caja{p.Caja[0], min(p.Caja[1], b.Caja[1]), b.Caja[2], max(p.Caja[3], b.Caja[3])}
	p.fin = p.Caja[3]
}

// unidos pone unos detrás de otros, sin tocar los que recibe.
func unidos(a []Tramo, sep string, b []Tramo) []Tramo {
	out := slices.Clone(a)
	out[len(out)-1].Texto += sep
	return append(out, b...)
}

// cuantasDelante es cuántas piezas pueden quedar entre las dos mitades de un párrafo: una figura con
// su pie, una nota.
const cuantasDelante = 6

func juntarParrafos(ps []*puesta) []*puesta {
	for i := 0; i < len(ps); i++ {
		for ps[i].quedaAMedias() {
			j := i + 1
			for j < len(ps) && j <= i+cuantasDelante && !ps[j].comoEl(ps[i]) {
				j++
			}
			if j >= len(ps) || j > i+cuantasDelante || !ps[j].sigueA(ps[i]) {
				break
			}
			ps[i].seguirCon(ps[j])
			ps = slices.Delete(ps, j, j+1)
		}
	}
	return ps
}

// quedaAMedias dice si un párrafo no acaba donde acaba: no hay ni punto ni nada que lo cierre.
func (p *puesta) quedaAMedias() bool {
	if p.Clase != Parrafo && p.Clase != Elemento || p.Giro != 0 || len(p.Tramos) == 0 {
		return false
	}
	r, _ := utf8.DecodeLastRuneInString(strings.TrimRight(p.Tramos[len(p.Tramos)-1].Texto, " "))
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == ',' || r == '\u00AD' || r == '\u2010'
}

func (p *puesta) comoEl(a *puesta) bool {
	x, y := p.letra(), a.letra()
	return p.Clase == Parrafo && x.Familia == y.Familia && math.Abs(x.Tam-y.Tam) < 0.3
}

// sigueA dice si es la otra mitad de un párrafo: empieza en minúscula, en otra columna, en otra
// página o en el renglón de debajo.
func (p *puesta) sigueA(a *puesta) bool {
	if len(p.Tramos) == 0 || p.Giro != 0 || a.Renglones+p.Renglones < 3 && !a.alaMano(p) || p.Relleno != a.Relleno {
		return false
	}
	r, _ := utf8.DecodeRuneInString(p.Tramos[0].Texto)
	if !unicode.IsLower(r) || p.Alinear == Centro || a.Alinear == Centro {
		return false
	}
	return p.hoja != a.hoja || p.Caja[0] >= a.Caja[2] || p.Caja[1] < a.Caja[1] || a.alaMano(p)
}

// alaMano dice si b empieza en el renglón que sigue a p.
func (p *puesta) alaMano(b *puesta) bool {
	return p.hoja == b.hoja && b.Base > p.ultima && b.Base-p.ultima <= 1.6*p.letra().Tam && b.Caja[0] <= p.Caja[0]+p.letra().Tam
}

func (p *puesta) seguirCon(b *puesta) {
	sep := " "
	ultimo := &p.Tramos[len(p.Tramos)-1]
	texto := strings.TrimRight(ultimo.Texto, " ")
	if sin, _ := strings.CutSuffix(strings.TrimRight(texto, "\u00AD\u2010-"), " "); sin != texto && sin != "" {
		p.Tramos = slices.Clone(p.Tramos)
		p.Tramos[len(p.Tramos)-1].Texto, sep = sin, ""
	}
	p.Tramos = unidos(p.Tramos, sep, b.Tramos)
	if p.Interlineado == 0 {
		if p.Interlineado = b.Interlineado; p.alaMano(b) {
			p.Interlineado = b.Base - p.ultima
		}
	}
	if p.Alinear == Izquierda || p.Alinear == Derecha {
		p.Alinear = b.Alinear
	}
	p.Renglones += b.Renglones
	if p.hoja == b.hoja && b.Base > p.ultima {
		p.ultima, p.fin = b.ultima, b.fin
	}
}

// --- Tablas -------------------------------------------------------------------------

func juntarTablas(ps []*puesta) []*puesta {
	var out []*puesta
	for _, b := range ps {
		if n := len(out); n > 0 && out[n-1].laMismaTabla(b) {
			out[n-1].seguirTabla(b)
			continue
		}
		out = append(out, b)
	}
	return out
}

// laMismaTabla dice si b es la tabla p, que sigue en la página siguiente: con las mismas columnas.
func (p *puesta) laMismaTabla(b *puesta) bool {
	if p.Clase != Tabla || b.Clase != Tabla || b.hoja == p.hoja || len(p.Anchos) != len(b.Anchos) {
		return false
	}
	for i, x := range p.Anchos {
		if math.Abs(x-b.Anchos[i]) > max(3, 0.05*x) {
			return false
		}
	}
	return true
}

func (p *puesta) seguirTabla(b *puesta) {
	filas := b.Filas
	for i := 0; len(filas) > 1 && i < len(p.Filas) && p.Filas[i].dice() == filas[0].dice() && (p.Filas[i].Titulo || filas[0].Titulo); i++ {
		filas = filas[1:] // la cabecera, repetida
	}
	p.Filas = append(slices.Clip(p.Filas), filas...)
	p.hoja, p.ultima, p.fin = b.hoja, b.ultima, b.fin
}

func (f *Fila) dice() string {
	var b strings.Builder
	for _, c := range f.Celdas {
		for _, p := range c.Piezas {
			b.WriteString(p.Texto())
		}
		b.WriteByte('\t')
	}
	return b.String()
}
