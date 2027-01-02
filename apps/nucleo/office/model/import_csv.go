// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// Un CSV no dice con qué se ha escrito: ni el juego de caracteres, ni el separador, ni si
// «1,5» es uno y medio o «03/04/2024» es de abril. Aquí se deduce de lo que trae. Lo que se
// puede leer de dos formas y no hay con qué decidir se deja como texto: es lo único que no
// cambia un dato.

// libroCSV es un CSV o un TSV ya partido en celdas.
type libroCSV struct {
	filas    [][]string
	columnas []columnaCSV
}

// abrirCSV lee el fichero. `idioma` es el de quien lo abre: decide cuando el fichero no dice
// nada.
func abrirCSV(data []byte, idioma string) (*libroCSV, error) {
	texto, err := textoDeCSV(data)
	if err != nil {
		return nil, err
	}
	sep, texto := separadorCSV(texto)
	filas := filasCSV(texto, sep, 0)
	return &libroCSV{filas, columnasCSV(filas, sep, idioma)}, nil
}

func (l *libroCSV) modelo(p *presupuesto) *sheetModel {
	hoja := sheetData{Name: "Hoja1", Cells: map[string]string{}, Formats: map[string]numFmtSpec{}}
	for f, fila := range l.filas {
		if f == maxFilasHoja || p.recorta(f+1) || p.agotado() {
			hoja.recortada = true
			break
		}
		for c, v := range fila {
			if c == maxColumnasHoja {
				break
			}
			if v == "" {
				continue
			}
			e, ref := l.columnas[c].leer(v), A1Ref(f+1, c+1)
			hoja.Cells[ref] = escaparCelda(e.Raw)
			p.gastar(len(ref) + len(v) + 6)
			if e.Formato != nil {
				hoja.Formats[ref] = numFmtSpec{ID: e.Formato.ID, Decimals: e.Formato.Decimales, Mask: e.Formato.Mascara}
			}
		}
	}
	return &sheetModel{Sheets: []sheetData{hoja}}
}

// textoDeCSV es el texto del fichero. Excel escribe «CSV» en el juego de caracteres de Windows
// y «Texto Unicode» en UTF-16.
func textoDeCSV(data []byte) (string, error) {
	var orden binary.ByteOrder
	switch {
	case bytes.HasPrefix(data, []byte{0xff, 0xfe}):
		orden = binary.LittleEndian
	case bytes.HasPrefix(data, []byte{0xfe, 0xff}):
		orden = binary.BigEndian
	}
	var texto string
	switch {
	case orden != nil:
		u := make([]uint16, 0, len(data)/2)
		for i := 2; i+1 < len(data); i += 2 {
			u = append(u, orden.Uint16(data[i:]))
		}
		texto = string(utf16.Decode(u))
	case utf8.Valid(data):
		texto = strings.TrimPrefix(string(data), "\uFEFF")
	default:
		b, err := charmap.Windows1252.NewDecoder().Bytes(data)
		if err != nil {
			return "", fmt.Errorf("%w: %w", ErrInvalidFormat, err)
		}
		texto = string(b)
	}
	if strings.ContainsRune(texto, 0) {
		return "", fmt.Errorf("%w: no es texto", ErrInvalidFormat)
	}
	return strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(texto), nil
}

var reTextoExcel = expresion.Perezosa(`^="([^"]*)"$`)

var reSepExcel = expresion.Perezosa(`^"?sep=([^\n])"?(?:\n|$)`)

// separadorCSV es el que parte el fichero en columnas, y el texto sin la línea «sep=;» con la
// que Excel lo dice. Si no lo dice, el que da el mismo número de columnas en más filas.
func separadorCSV(texto string) (sep byte, resto string) {
	if m := reSepExcel.FindStringSubmatch(texto); len(m) > 1 && m[1][0] < utf8.RuneSelf {
		return m[1][0], texto[len(m[0]):]
	}
	sep, mejor := byte(','), 0.0
	// En un empate manda el primero: la coma también es decimal («1,5;2,5»).
	for _, s := range []byte("\t;|,") {
		cuantas, total := map[int]int{}, 0
		for _, f := range filasCSV(texto, s, 200) {
			if len(f) > 1 || f[0] != "" {
				cuantas[len(f)]++
				total++
			}
		}
		for columnas, n := range cuantas {
			if parte := float64(n) / float64(total); columnas > 1 && parte > mejor {
				sep, mejor = s, parte
			}
		}
	}
	return sep, texto
}

// filasCSV parte el texto en filas y celdas, o solo las primeras `tope`. Entre comillas caben el
// separador y los saltos; una comilla que no se cierra es una comilla.
func filasCSV(t string, sep byte, tope int) [][]string {
	var out [][]string
	var fila []string
	sinCierre := false
	for t != "" {
		if tope > 0 && len(out) == tope {
			return out
		}
		celda, n := "", -1
		if t[0] == '"' && !sinCierre {
			celda, n = entrecomillada(t, sep)
			sinCierre = n < 0
		}
		if n < 0 {
			if n = strings.IndexAny(t, string([]byte{sep, '\n'})); n < 0 {
				n = len(t)
			}
			celda = t[:n]
		}
		fila = append(fila, celda)
		if n == len(t) || t[n] == '\n' {
			out, fila = append(out, fila), nil
		}
		t = t[min(n+1, len(t)):]
	}
	if fila != nil { // el fichero acaba en un separador
		out = append(out, append(fila, ""))
	}
	return out
}

// entrecomillada es la celda entre comillas con la que empieza t y dónde acaba; -1 si no se
// cierra delante de un separador, de un salto o del final.
func entrecomillada(t string, sep byte) (celda string, fin int) {
	for i := 1; i < len(t); i++ {
		switch {
		case t[i] != '"':
		case i+1 < len(t) && t[i+1] == '"':
			i++
		case i+1 == len(t) || t[i+1] == sep || t[i+1] == '\n':
			return strings.ReplaceAll(t[1:i], `""`, `"`), i + 1
		}
	}
	return "", -1
}

// columnaCSV es cómo se leen los datos de una columna.
type columnaCSV struct {
	region *formula.RegionHoja
	// decimal: ha salido un número que solo se lee con coma (+) o con punto (−).
	decimal int
	// diaDelante y mesDelante: fechas que solo pueden ser día/mes o mes/día.
	diaDelante, mesDelante int
	// puntos: hay cifras con varios puntos que no son miles, como en una versión o en una IP.
	puntos bool
}

var (
	reCifrasCSV = expresion.Perezosa(`^[-+(]?[€$£¥]? ?[-+]?(\d+(?:[.,]\d+)*) ?[)%€$£¥]?$`)
	reFechaCSV  = expresion.Perezosa(`^(\d{1,2})([/.-])(\d{1,2})([/.-])(\d{4}|\d{2})((?:T|,? )\d{1,2}:.*)?$`)
	// Con los miles entre espacios; duros, o con decimales detrás: «600 111 222» es un teléfono.
	reEspaciados = expresion.Perezosa(`^[-+]?\d{1,3}(?:(?:[\x{a0}\x{202f}]\d{3})+(?:[.,]\d+)?|(?: \d{3})+[.,]\d+)(?:[ \x{a0}\x{202f}]?[%€$£¥])?$`)
	reMilesCSV   = expresion.Perezosa(`[ \x{a0}\x{202f}](\d{3})`)
	// Lo que al teclearlo sería un número o una fecha y en un fichero suele ser un código, una
	// fracción o un resultado: «1E5», «3/4», «mar-24», «15 mar».
	reCodigoCSV = expresion.Perezosa(`^(?:\d+[eE]\d+|[-+]?(?:\d+ )?\d+/\d+|\p{L}+\.?-\d+|\d+\.?[-/ ](?:de )?\p{L}+\.?)$`)
)

// columnasCSV mira cada columna entera. La que no tiene con qué decidir hace lo que las demás, y
// si ninguna tiene, lo que diga el separador: con «;» la coma es decimal, y con «,», el punto.
func columnasCSV(filas [][]string, sep byte, idioma string) []columnaCSV {
	ancho := 0
	for _, f := range filas {
		ancho = max(ancho, len(f))
	}
	cols, todas := make([]columnaCSV, ancho), columnaCSV{}
	for _, fila := range filas {
		for c, v := range fila {
			cols[c].mirar(strings.TrimSpace(v))
		}
	}
	for _, c := range cols {
		todas.decimal += c.decimal
		todas.diaDelante += c.diaDelante
		todas.mesDelante += c.mesDelante
	}
	if todas.decimal == 0 && (sep == ';' || sep != ',' && formula.RegionDe(idioma).Decimal == ",") {
		todas.decimal = 1
	}
	coma, punto := formula.RegionDe("es"), formula.RegionDe("en")
	for i := range cols {
		c := &cols[i]
		if c.decimal == 0 {
			c.decimal = todas.decimal
		}
		if c.diaDelante == 0 && c.mesDelante == 0 && todas.diaDelante == 0 {
			c.mesDelante = todas.mesDelante
		}
		if c.region = punto; c.decimal > 0 {
			c.region = coma
		}
	}
	return cols
}

// fechaDeCSV son los trozos de «15/03/2024 10:30», o nil: los dos separadores son el mismo.
func fechaDeCSV(v string) []string {
	m := reFechaCSV.FindStringSubmatch(v)
	if len(m) < 7 || m[2] != m[4] {
		return nil
	}
	return m
}

func (c *columnaCSV) mirar(v string) {
	if len(v) < 3 || len(v) > 40 {
		return
	}
	if m := fechaDeCSV(v); m != nil {
		dia, mes := len(m[1]) == 2 && m[1] > "12", len(m[3]) == 2 && m[3] > "12"
		if dia && !mes {
			c.diaDelante++
		} else if mes && !dia {
			c.mesDelante++
		}
		return
	}
	if _, err := netip.ParseAddr(v); err == nil {
		c.puntos = true
	}
	if m := reCifrasCSV.FindStringSubmatch(v); m != nil {
		c.mirarCifras(m[1])
	}
}

// mirarCifras saca de «1.234,5» cuál es el decimal de la columna.
func (c *columnaCSV) mirarCifras(v string) {
	i := strings.LastIndexAny(v, ".,")
	if i < 0 {
		return
	}
	coma := v[i] == ',' // el último signo es el decimal…
	antes, detras := v[:i], len(v)-i-1
	if strings.IndexByte(antes, v[i]) >= 0 { // …menos si se repite: son los miles
		if grupos := strings.Split(v, v[i:i+1]); slices.ContainsFunc(grupos[1:], func(g string) bool { return len(g) != 3 }) {
			c.puntos = c.puntos || !coma
			return
		}
		coma = !coma
	} else if !strings.ContainsAny(antes, ".,") && detras == 3 && len(antes) <= 3 && antes != "0" {
		return // «1.234» puede ser las dos cosas
	}
	if coma {
		c.decimal++
	} else {
		c.decimal--
	}
}

// leer es lo que queda en la celda. Una fórmula no se ejecuta: el fichero puede ser de
// cualquiera. `="007"` es como Excel escribe un código para que no se lo lea como número.
func (c *columnaCSV) leer(v string) formula.Entrada {
	texto := formula.Entrada{Raw: formula.TextoForzado(v)}
	s := strings.TrimSpace(v)
	if m := reTextoExcel.FindStringSubmatch(s); m != nil {
		return formula.Entrada{Raw: formula.TextoForzado(m[1])}
	}
	if s == "" || len(s) > 40 || s[0] == '=' || s[0] == '\'' || reCodigoCSV.MatchString(s) {
		return texto
	}
	if m := fechaDeCSV(s); m != nil {
		if c.diaDelante > 0 && c.mesDelante > 0 || len(m[5]) == 2 && m[2] != "/" {
			return texto
		}
		if c.mesDelante > 0 {
			m[1], m[3] = m[3], m[1]
		}
		s = m[1] + "/" + m[3] + "/" + m[5] + m[6]
	} else if reEspaciados.MatchString(s) {
		s = reMilesCSV.ReplaceAllString(s, c.region.Miles+"$1")
	} else if c.puntos && strings.Count(s, ".") > 1 {
		return texto
	}
	e := formula.InterpretarEntrada(s, c.region, formula.AnioDeHoy())
	if strings.HasPrefix(e.Raw, "=") || e.Raw == formula.TextoForzado(s) && e.Formato == nil {
		// Sin formato puede ser un número o un texto: el texto conserva sus espacios.
		if _, num := formula.ValorLiteral(e.Raw).(float64); !num {
			return texto
		}
	}
	return e
}
