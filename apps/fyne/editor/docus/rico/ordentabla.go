// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package rico

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/language"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
)

// El orden de «Ordenar tabla»: por texto, por número o por fecha, con la forma de escribir las
// cifras del idioma del documento. Es el gemelo de `ordenTabla.ts`, con los mismos vectores
// (`docus-funciones.json`).

// TipoDeOrden es por qué se ordena una columna.
type TipoDeOrden string

// Los cuatro del menú. OrdenAuto mira qué hay en la columna.
const (
	OrdenAuto   TipoDeOrden = "auto"
	OrdenTexto  TipoDeOrden = "texto"
	OrdenNumero TipoDeOrden = "numero"
	OrdenFecha  TipoDeOrden = "fecha"
)

var (
	reSobraCifra = expresion.Perezosa(`['’%‰\p{Sc}]`)
	reMoneda     = expresion.Perezosa(`(?i)^(?:EUR|USD|GBP|CHF)|(?:EUR|USD|GBP|CHF|kr|zł|Kč|Ft|lei|лв\.?)$`)
	reContable   = expresion.Perezosa(`^\((.+)\)$`)
	reCifra      = expresion.Perezosa(`^[+-]?[\d.,]*\d[\d.,]*$`)
	reMillares   = expresion.Perezosa(`[.,]\d{3}$`)
	reFechaISO   = expresion.Perezosa(`^(\d{4})[-/.](\d{1,2})[-/.](\d{1,2})$`)
	reFechaDia   = expresion.Perezosa(`^(\d{1,2})[-/.]\s?(\d{1,2})[-/.]\s?(\d{4}|\d{2})\.?$`)
)

// numeroDe es el número que escribe `texto` («1.234,50 €», «-3 %»), si lo es.
func numeroDe(texto string, idioma language.Tag) (float64, bool) {
	s := strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || r == 0xfeff {
			return -1 // también los de millares
		}
		if r == '−' {
			return '-'
		}
		return r
	}, reSobraCifra.ReplaceAllString(texto, ""))
	s = reMoneda.ReplaceAllString(s, "")
	if m := reContable.FindStringSubmatch(s); m != nil {
		s = "-" + m[1] // «(12)», el negativo de contabilidad
	}
	if !reCifra.MatchString(s) {
		return 0, false
	}
	// Los idiomas del catálogo que escriben el decimal con punto; los demás, con coma.
	base, _ := idioma.Base()
	punto := slices.Contains([]string{"en", "ga", "mt"}, base.String())
	p, c := strings.LastIndexByte(s, '.'), strings.LastIndexByte(s, ',')
	decimal := ""
	switch {
	case p >= 0 && c >= 0:
		decimal = map[bool]string{true: ".", false: ","}[p > c]
	case p >= 0 || c >= 0:
		signo := map[bool]string{true: ".", false: ","}[p >= 0]
		deMillares := (signo == ",") == punto
		// «1.234» son mil doscientos treinta y cuatro en español; «1.5», uno y medio en todas.
		if strings.Count(s, signo) == 1 && (!deMillares || !reMillares.MatchString(s)) {
			decimal = signo
		}
	}
	switch decimal {
	case ".":
		s = strings.ReplaceAll(s, ",", "")
	case ",":
		s = strings.Replace(strings.ReplaceAll(s, ".", ""), ",", ".", 1)
	default:
		s = strings.NewReplacer(".", "", ",", "").Replace(s)
	}
	n, err := strconv.ParseFloat(s, 64)
	return n, err == nil && !math.IsInf(n, 0)
}

// fechaDe es la fecha que escribe `texto` como AAAAMMDD, si lo es. Día primero, como en toda
// la Unión.
func fechaDe(texto string) (float64, bool) {
	s := strings.TrimSpace(texto)
	var m []string
	if iso := reFechaISO.FindStringSubmatch(s); iso != nil {
		m = iso[1:]
	} else if dia := reFechaDia.FindStringSubmatch(s); dia != nil {
		m = []string{dia[3], dia[2], dia[1]}
	} else {
		return 0, false
	}
	a, _ := strconv.Atoi(m[0])
	mes, _ := strconv.Atoi(m[1])
	d, _ := strconv.Atoi(m[2])
	if len(m[0]) == 2 {
		if a += 1900; a < 1970 {
			a += 100
		}
	}
	if f := time.Date(a, time.Month(mes), d, 0, 0, 0, 0, time.UTC); int(f.Month()) != mes || f.Day() != d {
		return 0, false // 31/02
	}
	return float64(a*10000 + mes*100 + d), true
}

// tipoDeColumna es el que cumplen TODAS sus celdas con algo escrito.
func tipoDeColumna(valores []string, idioma language.Tag) TipoDeOrden {
	con, fechas, numeros := 0, 0, 0
	for _, v := range valores {
		if strings.TrimSpace(v) == "" {
			continue
		}
		con++
		if _, ok := fechaDe(v); ok {
			fechas++
		}
		if _, ok := numeroDe(v, idioma); ok {
			numeros++
		}
	}
	switch {
	case con == 0:
		return OrdenTexto
	case fechas == con:
		return OrdenFecha
	case numeros == con:
		return OrdenNumero
	}
	return OrdenTexto
}

// OrdenDeFilas son los índices de `valores` ordenados. Lo vacío y lo que no se entiende como
// número o fecha queda al final en los dos sentidos, en su orden.
func OrdenDeFilas(valores []string, tipo TipoDeOrden, desc bool, idioma language.Tag) []int {
	if tipo == OrdenAuto {
		tipo = tipoDeColumna(valores, idioma)
	}
	claves := make([]float64, len(valores))
	var con, sin []int
	for i, v := range valores {
		ok := false
		switch tipo {
		case OrdenFecha:
			claves[i], ok = fechaDe(v)
		case OrdenNumero:
			claves[i], ok = numeroDe(v, idioma)
		case OrdenTexto, OrdenAuto:
			ok = strings.TrimSpace(v) != ""
		}
		if ok {
			con = append(con, i)
		} else {
			sin = append(sin, i)
		}
	}
	if tipo == OrdenTexto {
		textos := make([]string, len(con))
		for k, i := range con {
			textos[k] = strings.TrimSpace(valores[i])
		}
		orden := make([]int, 0, len(valores))
		for _, k := range OrdenDeTextos(textos, desc, idioma) {
			orden = append(orden, con[k])
		}
		return append(orden, sin...)
	}
	slices.SortStableFunc(con, func(a, b int) int {
		v := 0
		switch {
		case claves[a] < claves[b]:
			v = -1
		case claves[a] > claves[b]:
			v = 1
		}
		if desc {
			return -v
		}
		return v
	})
	return append(con, sin...)
}
