// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import (
	"bytes"
	"encoding/xml"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// Los FORMATOS DE NÚMERO de ODF (`number:number-style`, `percentage-style`,
// `currency-style`, `date-style`, `time-style` y `text-style`) como máscaras de Excel, que es
// lo que ya sabe leer el importador de .xlsx (codeToNumFmtSpec): el formato del menú que dice
// lo mismo o, si no lo hay, la máscara. Es la vuelta de `odfDataStyle` (export_sheet.go) y de
// formula.EstiloODF.

// datoODS es una `number:*-style` leída.
type datoODS struct {
	mascara string // la máscara de Excel equivalente, sin sus otras secciones
	mapas   []mapaODS
	fecha   bool // es de fecha o de hora
	pct     bool // es de porcentaje
	total   bool // `truncate-on-overflow="false"`: la primera unidad de tiempo no da la vuelta
}

// mapaODS es un `style:map`: cuándo toca otro estilo de datos.
type mapaODS struct{ condicion, estilo string }

// parseODSFormatos lee los estilos de datos de los documentos dados y devuelve, por nombre,
// el formato de número del editor (nil si es General).
func parseODSFormatos(docs ...[]byte) map[string]*numFmtSpec {
	datos := map[string]*datoODS{}
	for _, doc := range docs {
		leerDatosODS(doc, datos)
	}
	out := make(map[string]*numFmtSpec, len(datos))
	for nombre, d := range datos {
		out[nombre] = codeToNumFmtSpec(d.completa(datos))
	}
	return out
}

// completa es la máscara con sus secciones: la de cada `style:map` y, al final, la propia. La
// condición se escribe si no es la que Excel da por supuesta en ese sitio.
func (d *datoODS) completa(datos map[string]*datoODS) string {
	var secs []string
	supuestas := []string{">0", "<0", "=0"}
	if len(d.mapas) == 1 {
		supuestas[0] = ">=0"
	}
	for i, m := range d.mapas {
		otro := datos[m.estilo]
		if otro == nil || i >= len(supuestas) {
			continue
		}
		sec := otro.mascara
		if m.condicion != supuestas[i] {
			sec = "[" + strings.Replace(m.condicion, "!=", "<>", 1) + "]" + sec
		}
		secs = append(secs, sec)
	}
	return strings.Join(append(secs, d.mascara), ";")
}

var esEstiloDeDatos = map[string]bool{
	"number-style": true, "percentage-style": true, "currency-style": true, "date-style": true, "time-style": true, "text-style": true,
}

//nolint:gocognit // recorrido de un solo paso sobre el XML de ODF: un caso por elemento, y trocearlo reparte el estado
func leerDatosODS(doc []byte, out map[string]*datoODS) {
	dec := xml.NewDecoder(bytes.NewReader(doc))
	var actual *datoODS
	var mascara, literal strings.Builder
	soltarLiteral := func() {
		if literal.Len() == 0 {
			return
		}
		for i, trozo := range strings.Split(literal.String(), "%") {
			if i > 0 { // en un estilo de porcentaje es el signo que multiplica por cien
				mascara.WriteString(map[bool]string{true: "%", false: `\%`}[actual.pct])
			}
			if trozo != "" {
				mascara.WriteString(literalMascara(trozo, actual.fecha))
			}
		}
		literal.Reset()
	}
	for {
		tok, err := dec.Token()
		if err != nil {
			return
		}
		switch t := tok.(type) {
		case xml.StartElement:
			l := t.Name.Local
			switch {
			case l == "body":
				return // los estilos automáticos van siempre antes de <office:body>
			case esEstiloDeDatos[l]:
				if len(out) >= maxEstilosHoja {
					return
				}
				actual = &datoODS{fecha: l == "date-style" || l == "time-style", pct: l == "percentage-style", total: attrLocal(t, "truncate-on-overflow") == "false"}
				out[attrLocal(t, "name")] = actual
				mascara.Reset()
				literal.Reset()
			case actual == nil:
			case l == "text", l == "currency-symbol":
				literal.WriteString(textoDeElemento(dec))
			case l == "map":
				if c, ok := strings.CutPrefix(strings.TrimSpace(attrLocal(t, "condition")), "value()"); ok {
					actual.mapas = append(actual.mapas, mapaODS{c, attrLocal(t, "apply-style-name")})
				}
			default:
				if tok := actual.token(dec, t); tok != "" {
					soltarLiteral()
					mascara.WriteString(tok)
				}
			}
		case xml.EndElement:
			if esEstiloDeDatos[t.Name.Local] && actual != nil {
				soltarLiteral()
				actual.mascara = mascara.String()
				actual = nil
			}
		}
	}
}

// token es lo que un elemento de un estilo de datos dice en una máscara.
func (d *datoODS) token(dec *xml.Decoder, t xml.StartElement) string {
	switch t.Name.Local {
	case "text-properties":
		if c := formula.ColorDeODF(attrLocal(t, "color")); c != "" {
			return "[" + c + "]"
		}
		return ""
	case "text-content":
		return "@"
	case "number":
		return mascaraNumero(t, incrustadosODS(dec))
	case "scientific-number":
		signo := "+"
		if attrLocal(t, "forced-exponent-sign") == "false" {
			signo = "-"
		}
		m := mascaraNumero(t, nil)
		if n := atoiDefault(attrLocal(t, "exponent-interval"), 1); n > 1 && n < 9 {
			ent, frac, _ := strings.Cut(m, ".")
			ent = strings.Repeat("#", max(n-len(ent), 0)) + ent
			if m = ent; frac != "" {
				m += "." + frac
			}
		}
		return m + "E" + signo + strings.Repeat("0", cifrasODS(t, "min-exponent-digits", 1))
	case "fraction":
		m := ""
		if e := attrLocal(t, "min-integer-digits"); e != "" {
			m = "# "
			if n := cifrasODS(t, "min-integer-digits", 0); n > 0 {
				m = strings.Repeat("0", n) + " "
			}
		}
		den := strings.Repeat("?", cifrasODS(t, "min-denominator-digits", 1))
		if v := atoiDefault(attrLocal(t, "denominator-value"), 0); v > 0 {
			den = strconv.Itoa(v)
		}
		return m + strings.Repeat("?", cifrasODS(t, "min-numerator-digits", 1)) + "/" + den
	}
	return d.tokenFecha(t)
}

// cifrasODS lee cuántas cifras pide un atributo, sin pasar de las que caben en una máscara.
func cifrasODS(t xml.StartElement, atributo string, serie int) int {
	return min(max(atoiDefault(attrLocal(t, atributo), serie), serie), 30)
}

// incrustadosODS son los `number:embedded-text` de un `number:number`, por su posición.
func incrustadosODS(dec *xml.Decoder) map[int]string {
	out := map[int]string{}
	for {
		tok, err := dec.Token()
		if err != nil {
			return out
		}
		switch t := tok.(type) {
		case xml.StartElement:
			pos := atoiDefault(attrLocal(t, "position"), 0)
			out[pos] = textoDeElemento(dec)
		case xml.EndElement:
			return out
		}
	}
}

// textoDeElemento lee el texto de un elemento ya abierto hasta su cierre.
func textoDeElemento(dec *xml.Decoder) string {
	var b strings.Builder
	for {
		tok, err := dec.Token()
		if err != nil {
			return b.String()
		}
		switch t := tok.(type) {
		case xml.CharData:
			b.Write(t)
		case xml.EndElement:
			return b.String()
		}
	}
}

// tokenFecha es el token de máscara de un componente de fecha u hora de ODF.
func (d *datoODS) tokenFecha(se xml.StartElement) string {
	corto, largo, ok := "", "", true
	switch se.Name.Local {
	case "day":
		corto, largo = "d", "dd"
	case "month":
		if corto, largo = "m", "mm"; attrLocal(se, "textual") == "true" {
			corto, largo = "mmm", "mmmm"
		}
	case "year":
		corto, largo = "yy", "yyyy"
	case "day-of-week":
		corto, largo = "ddd", "dddd"
	case "hours":
		corto, largo = "h", "hh"
	case "minutes":
		corto, largo = "m", "mm"
	case "seconds":
		corto, largo = "s", "ss"
	case "am-pm":
		return "AM/PM"
	default:
		ok = false
	}
	if !ok {
		return ""
	}
	m := corto
	if attrLocal(se, "style") == "long" {
		m = largo
	}
	if d.total && slices.Contains([]string{"hours", "minutes", "seconds"}, se.Name.Local) {
		d.total, m = false, "["+m+"]"
	}
	if n := atoiDefault(attrLocal(se, "decimal-places"), 0); n > 0 && se.Name.Local == "seconds" {
		m += "." + strings.Repeat("0", min(n, 3))
	}
	return m
}

// mascaraNumero son las cifras de un `number:number`, con lo incrustado entre ellas.
func mascaraNumero(t xml.StartElement, dentro map[int]string) string {
	decimales := min(atoiDefault(attrLocal(t, "decimal-places"), -1), 30)
	if decimales < 0 && attrLocal(t, "min-decimal-places") == "" && attrLocal(t, "grouping") != "true" && len(dentro) == 0 &&
		cifrasODS(t, "min-integer-digits", 0) <= 1 && t.Name.Local == "number" {
		return "General"
	}
	decimales = max(decimales, 0)
	enteros := cifrasODS(t, "min-integer-digits", 0)
	largo := max(enteros, 1)
	for pos := range dentro {
		largo = min(max(largo, pos+1), 30)
	}
	agrupa := attrLocal(t, "grouping") == "true"
	if agrupa {
		largo = max(largo, 4)
	}
	var b strings.Builder
	for i := largo; i > 0; i-- {
		if i <= enteros {
			b.WriteByte('0')
		} else {
			b.WriteByte('#')
		}
		if s := dentro[i-1]; s != "" {
			b.WriteString(literalMascara(s, false))
		}
		if agrupa && i > 1 && (i-1)%3 == 0 {
			b.WriteByte(',')
		}
	}
	if decimales > 0 {
		fijos := decimales
		if v := attrLocal(t, "min-decimal-places"); v != "" {
			fijos = min(max(atoiDefault(v, decimales), 0), decimales)
		}
		b.WriteString("." + strings.Repeat("0", fijos) + strings.Repeat("#", decimales-fijos))
	}
	for f := atoiDefault(attrLocal(t, "display-factor"), 1); f >= 1000 && f <= 1e15; f /= 1000 {
		b.WriteByte(',')
	}
	return b.String()
}

// literalMascara es un literal dentro de una máscara: el espacio, el guion y, en una fecha, los
// separadores habituales van tal cual y el resto, entre comillas. En un número el punto, la coma
// y la barra dicen otra cosa.
func literalMascara(s string, fecha bool) string {
	sueltos := "- "
	if fecha {
		sueltos = "/-:., "
	}
	if strings.Trim(s, sueltos) == "" {
		return s
	}
	return `"` + strings.ReplaceAll(s, `"`, "") + `"`
}

// --- Valores de fecha y hora ---

// serialDeODS es el número de serie de un `office:date-value` («2026-03-15» o
// «2026-03-15T10:30:00») o de un `office:time-value` («PT12H30M»); false si no se entiende.
func serialDeODS(tipo, valor string) (float64, bool) {
	valor = strings.TrimSpace(valor)
	switch tipo {
	case "date":
		for _, layout := range []string{"2006-01-02T15:04:05.999999999", "2006-01-02T15:04:05", "2006-01-02"} {
			if t, err := time.Parse(layout, valor); err == nil {
				n := serialDeFecha(t.Year(), int(t.Month()), t.Day())
				if n == 0 {
					return 0, false
				}
				seg := float64(t.Hour()*3600 + t.Minute()*60 + t.Second())
				return math.Round((n+seg/86400)*1e9) / 1e9, true
			}
		}
	case "time":
		return duracionODS(valor)
	}
	return 0, false
}

// duracionODS lee una duración ISO 8601 («PT12H30M15S») como fracción de día.
func duracionODS(v string) (float64, bool) {
	v = strings.TrimPrefix(strings.ToUpper(v), "P")
	dias := 0.0
	if d, resto, ok := strings.Cut(v, "D"); ok && !strings.Contains(d, "T") {
		n, err := strconv.ParseFloat(d, 64)
		if err != nil {
			return 0, false
		}
		dias, v = n, resto
	}
	v = strings.TrimPrefix(v, "T")
	seg := 0.0
	num := ""
	for _, r := range v {
		switch r {
		case 'H', 'M', 'S':
			n, err := strconv.ParseFloat(num, 64)
			if err != nil {
				return 0, false
			}
			seg += n * map[rune]float64{'H': 3600, 'M': 60, 'S': 1}[r]
			num = ""
		default:
			num += string(r)
		}
	}
	if num != "" {
		return 0, false
	}
	return math.Round((dias+seg/86400)*1e9) / 1e9, true
}

// fechaODS es el `office:date-value` de un número de serie; si lleva hora, con ella.
func fechaODS(n float64) (string, bool) {
	t, ok := fechaDeSerial(n)
	if !ok {
		return "", false
	}
	frac := n - math.Floor(n)
	if frac < 1e-9 {
		return t.Format("2006-01-02"), true
	}
	seg := int(math.Round(frac * 86400))
	return t.Add(time.Duration(seg) * time.Second).Format("2006-01-02T15:04:05"), true
}
