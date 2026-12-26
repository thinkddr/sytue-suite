// SPDX-License-Identifier: Apache-2.0
// SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos

package formula

import (
	"fmt"
	"html"
	"slices"
	"strconv"
	"strings"
)

// coloresODF son los colores de sección con el valor con el que los reconoce Calc.
var coloresODF = map[string]string{
	"#000000": "#000000", "#2563EB": "#0000ff", "#0891B2": "#00ffff", "#16A34A": "#00ff00",
	"#DB2777": "#ff00ff", "#DC2626": "#ff0000", "#FFFFFF": "#ffffff", "#CA8A04": "#ffff00",
}

// ColorDeODF es el nombre, dentro de una máscara, del color de una sección de ODF; "" si no
// es de los que tienen nombre.
func ColorDeODF(hex string) string {
	hex = strings.ToLower(hex)
	for _, n := range []string{"Black", "Blue", "Cyan", "Green", "Magenta", "Red", "White", "Yellow"} {
		if coloresODF[coloresMascara[strings.ToLower(n)]] == hex {
			return n
		}
	}
	return ""
}

// EstiloODF es una máscara como estilo de datos de ODF (`number:*-style`): uno por sección, y
// el último, que lleva el nombre, dice con `style:map` cuándo tocan los demás.
func EstiloODF(nombre, mascara string) string {
	mascara = strings.Map(func(r rune) rune {
		if r < 0x20 {
			return -1 // no cabe en un XML
		}
		return r
	}, mascara)
	textos := SeccionesDeMascara(mascara)
	secs := seccionesDe(mascara)
	ultima := min(len(secs), 4) - 1
	if ultima < 0 {
		return ""
	}
	conds := condicionesODF(textos[:ultima+1], secs)
	var b, mapas strings.Builder
	for i := range ultima {
		sub := nombre + "P" + strconv.Itoa(i)
		b.WriteString(seccionODF(sub, secs[i], `style:volatile="true"`, ""))
		mapas.WriteString(`<style:map style:condition="value()` + html.EscapeString(conds[i]) + `" style:apply-style-name="` + sub + `"/>`)
	}
	return b.String() + seccionODF(nombre, secs[ultima], "", mapas.String())
}

// condicionesODF es cuándo toca cada sección menos la última: lo que dice entre corchetes o,
// si no dice nada, positivos, negativos y ceros.
func condicionesODF(textos []string, secs []seccion) []string {
	out := []string{">0", "<0", "=0"}
	if len(textos) == 2 {
		out[0] = ">=0"
	}
	for i, t := range textos {
		if i >= len(out) || secs[i].condicion == nil {
			continue
		}
		for _, trozo := range strings.Split(t, "[") {
			dentro, _, _ := strings.Cut(trozo, "]")
			if m := reCondicion.FindStringSubmatch(dentro); m != nil {
				out[i] = strings.Replace(m[1], "<>", "!=", 1) + m[2]
				break
			}
		}
	}
	return out
}

func textoODF(s string) string {
	if s == "" {
		return ""
	}
	return `<number:text>` + html.EscapeString(s) + `</number:text>`
}

func seccionODF(nombre string, sec seccion, atributos, cola string) string {
	tipo, cuerpo := "number", ""
	switch sec.clase {
	case sFecha:
		tipo, cuerpo = fechaODF(sec.fichas)
	case sTexto:
		tipo = "text"
		for _, f := range sec.fichas {
			if f.t == fTexto {
				cuerpo += `<number:text-content/>`
			} else {
				cuerpo += textoODF(f.s)
			}
		}
	default:
		cuerpo = numeroODF(sec.fichas)
		if slices.ContainsFunc(sec.fichas, func(f ficha) bool { return f.t == fPct }) {
			tipo = "percentage"
		}
	}
	if c := coloresODF[sec.color]; c != "" {
		cuerpo = `<style:text-properties fo:color="` + c + `"/>` + cuerpo
	}
	if atributos != "" {
		atributos = " " + atributos
	}
	if sec.idioma != "" && sec.clase == sFecha {
		atributos += ` number:language="` + sec.idioma + `"`
	}
	if tipo == "time" && slices.ContainsFunc(sec.fichas, func(f ficha) bool { return f.t == fTotal }) {
		atributos += ` number:truncate-on-overflow="false"`
	}
	e := `number:` + tipo + `-style`
	return `<` + e + ` style:name="` + nombre + `"` + atributos + `>` + cuerpo + cola + `</` + e + `>`
}

func fechaODF(fichas []ficha) (tipo, cuerpo string) {
	tipo = "time"
	var b strings.Builder
	for i, f := range fichas {
		if f.t == fFecha || f.t == fTotal {
			if strings.ContainsRune("ymd", f.c) && (f.c != 'm' || !esMinutoODF(fichas, i)) {
				tipo = "date"
			}
			b.WriteString(parteODF(fichas, i))
		} else if f.t != fDecimas {
			b.WriteString(textoODF(literalODF(f)))
		}
	}
	return tipo, b.String()
}

func esMinutoODF(fichas []ficha, i int) bool {
	return fichas[i].n <= 2 && (fichas[i].t == fTotal || esMinuto(fichas, i))
}

// parteODF es el elemento de una parte de la fecha o de la hora: «mmm» es
// `<number:month number:textual="true"/>`.
func parteODF(fichas []ficha, i int) string {
	f := fichas[i]
	var elemento, atributos string
	largo := f.n > 1
	switch f.c {
	case 'y':
		elemento, largo = "year", f.n > 2
	case 'm':
		elemento = "minutes"
		if !esMinutoODF(fichas, i) {
			elemento, largo = "month", f.n == 2 || f.n == 4
			if f.n > 2 {
				atributos = ` number:textual="true"`
			}
		}
	case 'd':
		elemento = "day"
		if f.n > 2 {
			elemento, largo = "day-of-week", f.n > 3
		}
	case 'h':
		elemento = "hours"
	case 's':
		elemento = "seconds"
	case 'a':
		elemento, largo = "am-pm", false
	default:
		return ""
	}
	if largo {
		atributos += ` number:style="long"`
	}
	if f.c == 's' && i+1 < len(fichas) && fichas[i+1].t == fDecimas {
		atributos += ` number:decimal-places="` + strconv.Itoa(fichas[i+1].n) + `"`
	}
	return `<number:` + elemento + atributos + `/>`
}

func literalODF(f ficha) string {
	switch f.t { //nolint:exhaustive // las demás llevan su texto
	case fPunto, fComa:
		return string(f.c)
	case fBarra:
		return "/"
	case fPct:
		return "%"
	}
	return f.s
}

// numeroODF es una sección de número: lo que va delante de las cifras, las cifras en un solo
// elemento y lo que va detrás. Lo que va entre ellas («000-00») queda incrustado por su
// posición, contada desde la coma.
func numeroODF(fichas []ficha) string {
	if ini, barra, fin, den, ok := huecoFraccion(fichas); ok {
		return fraccionODF(fichas, ini, barra, fin, den)
	}
	esCifra := func(f ficha) bool { return f.t == fDig || f.t == fPunto || f.t == fComa || f.t == fExp }
	primera := slices.IndexFunc(fichas, func(f ficha) bool { return f.t == fDig || f.t == fPunto })
	var antes, despues strings.Builder
	lit := func(b *strings.Builder, fs []ficha) {
		for _, f := range fs {
			if f.t == fGeneral {
				b.WriteString(`<number:number number:min-integer-digits="1"/>`)
			} else {
				b.WriteString(textoODF(literalODF(f)))
			}
		}
	}
	if primera < 0 {
		lit(&antes, fichas)
		return antes.String()
	}
	fin := len(fichas)
	for fin > 0 && !esCifra(fichas[fin-1]) {
		fin--
	}
	lit(&antes, fichas[:primera])
	lit(&despues, fichas[fin:])
	return antes.String() + cifrasODF(fichas[primera:fin]) + despues.String()
}

func cifrasODF(fichas []ficha) string {
	enteros, minEnteros, dec, minDec, escala := 0, 0, 0, 0, 1
	agrupa, trasPunto := false, false
	var exp *ficha
	var dentro []incrustado
	for i, f := range fichas {
		switch f.t {
		case fPunto:
			trasPunto = true
		case fExp:
			exp = &fichas[i]
		case fComa:
			if slices.ContainsFunc(fichas[i:], func(x ficha) bool { return x.t == fDig }) && !trasPunto {
				agrupa = true
			} else {
				escala *= 1000
			}
		case fDig:
			if trasPunto {
				dec++
			} else {
				enteros++
			}
			if trasPunto && f.c == '0' {
				minDec = dec
			} else if !trasPunto && (f.c == '0' || minEnteros > 0) {
				minEnteros++
			}
		default:
			if !trasPunto {
				dentro = append(dentro, incrustado{enteros, literalODF(f)})
			}
		}
	}
	atr := fmt.Sprintf(` number:decimal-places="%d" number:min-decimal-places="%d" number:min-integer-digits="%d"`,
		dec, minDec, minEnteros)
	if exp != nil {
		return `<number:scientific-number` + atr + fmt.Sprintf(` number:min-exponent-digits="%d" number:exponent-interval="%d" number:forced-exponent-sign="%t"/>`,
			exp.n, max(enteros, 1), exp.mas)
	}
	if agrupa {
		atr += ` number:grouping="true"`
	}
	if escala > 1 {
		atr += ` number:display-factor="` + strconv.Itoa(escala) + `"`
	}
	if len(dentro) == 0 {
		return `<number:number` + atr + `/>`
	}
	return `<number:number` + atr + `>` + incrustadosODF(dentro, enteros) + `</number:number>`
}

// incrustado es un texto entre las cifras, detrás de las `tras` primeras.
type incrustado struct {
	tras int
	s    string
}

// incrustadosODF los escribe por su posición desde la coma, uno por posición.
func incrustadosODF(dentro []incrustado, enteros int) string {
	var b strings.Builder
	for i := 0; i < len(dentro); i++ {
		d := dentro[i]
		for i+1 < len(dentro) && dentro[i+1].tras == d.tras {
			i++
			d.s += dentro[i].s
		}
		b.WriteString(`<number:embedded-text number:position="` + strconv.Itoa(enteros-d.tras) + `">` + html.EscapeString(d.s) + `</number:embedded-text>`)
	}
	return b.String()
}

func fraccionODF(fichas []ficha, ini, barra, fin int, den float64) string {
	enteros := ""
	var antes, despues strings.Builder
	for i, f := range fichas {
		switch {
		case i < ini && f.t == fDig:
			n := 0
			if f.c == '0' {
				n = 1
			}
			enteros = ` number:min-integer-digits="` + strconv.Itoa(n) + `"`
		case i < ini && enteros == "":
			antes.WriteString(textoODF(literalODF(f)))
		case i >= fin:
			despues.WriteString(textoODF(literalODF(f)))
		}
	}
	cifras := func(fs []ficha) int {
		return max(len(slices.DeleteFunc(slices.Clone(fs), func(f ficha) bool { return f.t != fDig })), 1)
	}
	denom := ` number:min-denominator-digits="` + strconv.Itoa(cifras(fichas[barra:fin])) + `"`
	if den > 0 {
		denom += ` number:denominator-value="` + strconv.Itoa(int(den)) + `"`
	}
	return antes.String() + `<number:fraction` + enteros + ` number:min-numerator-digits="` + strconv.Itoa(cifras(fichas[ini:barra])) + `"` + denom + `/>` + despues.String()
}
