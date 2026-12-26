// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

// Package numfmt es el FORMATO DE NÚMERO de una celda de Sytue Sheets en cada región: los
// presets de `sheets/format.ts`, que son máscaras, y las personalizadas. El gemelo de la web
// es packages/formula/src/formatos.ts.
//
// Vive en el núcleo, al lado del motor de fórmulas, porque lo necesitan dos sitios que
// tienen que dar el MISMO texto: la celda que pinta Calcus y la hoja que descarga el
// servicio de Docs (Markdown, HTML y PDF). Dos copias de quinientas líneas de
// redondeos y fechas divergen en el primer caso raro (docs/CONVENTIONS.md §13.2).
package numfmt

import (
	"math"
	"math/big"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// ConMascara aplica un formato personalizado a un número, en español. El color es el de un
// `[Rojo]` de la máscara, o "". Las máscaras las interpreta el motor de fórmulas, que las usa
// en TEXT.
func ConMascara(mascara string, n float64) (texto, color string) {
	return formula.ConMascara(mascara, n, formula.RegionDe("es").Region)
}

// Mascara es la de un formato con nombre en una región, con `d` decimales; "" si es General.
func Mascara(r *formula.RegionHoja, id string, d int, mascara string) string {
	dec := ""
	if d > 0 {
		dec = "." + strings.Repeat("0", d)
	}
	switch id {
	case "number":
		return "0" + dec
	case "thousands":
		return "#,##0" + dec
	case "currency":
		return strings.ReplaceAll(r.Euros, "#,##0", "#,##0"+dec)
	case "percent":
		return "0" + dec + r.Porcentaje + "%"
	case "date":
		return r.Fecha
	case "custom":
		return mascara
	}
	return ""
}

// Aplicar es AplicarEn en español, que es como salen las descargas.
func Aplicar(id string, d int, mascara string, n float64) (texto, color string) {
	return AplicarEn(formula.RegionDe("es"), id, d, mascara, n)
}

// AplicarEn es `verNumero`: el número con el formato `id` —general, number, thousands,
// currency, percent, date o custom—, con `d` decimales y, en `custom`, la máscara. El color es
// el de un `[Rojo]` de máscara, o "".
func AplicarEn(r *formula.RegionHoja, id string, d int, mascara string, n float64) (texto, color string) {
	m := Mascara(r, id, d, mascara)
	fuera := id == "date" && (n < 1 || math.Floor(n) > maxSerialFecha)
	if m == "" || fuera || math.IsNaN(n) || math.IsInf(n, 0) {
		return Ver(r, n), ""
	}
	return formula.ConMascara(m, n, r.Region)
}

// Ver es `verValor`: un valor sin formato, como se lee en una celda en General.
func Ver(r *formula.RegionHoja, v formula.Value) string {
	switch v := v.(type) {
	case float64:
		return strings.Replace(formula.FormatNumber(v), ".", r.Decimal, 1)
	case bool:
		en := formula.Display(v)
		if aqui := r.Funciones[en]; aqui != "" {
			return aqui
		}
		return en
	}
	return formula.Display(v)
}

// NumeroES es `Intl.NumberFormat('es-ES')` con d decimales fijos: coma decimal, punto
// de millares y el signo de los negativos (también el del cero negativo, como Intl).
//
// `agrupar` enciende los millares, y `minimo` es cuántas cifras tiene que haber por
// encima del primer grupo para separarlo: 1 es `useGrouping: 'always'` y 2 es el
// mínimo de es-ES (`'auto'`), por el que 1234 sale sin punto.
func NumeroES(n float64, d, esc int, agrupar bool, minimo int) string {
	signo := ""
	if n < 0 || math.Signbit(n) {
		signo = "-"
	}
	ent, dec := fijo(math.Abs(n), d, esc)
	if agrupar && len(ent) >= 3+minimo {
		ent = millares(ent, ".")
	}
	if dec != "" {
		return signo + ent + "," + dec
	}
	return signo + ent
}

// fijo es `x.toFixed(d)` sobre el valor EXACTO de x·10^esc, con x ≥ 0: la mitad se
// redondea hacia arriba, que es lo que hacen `toFixed` y el `halfExpand` de Intl. No
// vale `strconv`, que redondea los empates exactos al par (0,125 → «0.12»).
func fijo(x float64, d, esc int) (ent, dec string) {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		x = 0 // nunca llega (lo filtran quienes llaman), pero un pánico aquí cierra la app
	}
	const prec = 512 // 53 bits de mantisa + 10^108 caben de sobra
	v := new(big.Float).SetPrec(prec).SetFloat64(x)
	if k := d + esc; k > 0 {
		v.Mul(v, new(big.Float).SetPrec(prec).SetInt(new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(k)), nil)))
	}
	i, _ := v.Int(nil) // trunca: x ≥ 0
	resto := new(big.Float).SetPrec(prec).Sub(v, new(big.Float).SetPrec(prec).SetInt(i))
	if resto.Cmp(big.NewFloat(0.5)) >= 0 {
		i.Add(i, big.NewInt(1))
	}
	s := i.String()
	if d == 0 {
		return s, ""
	}
	if len(s) <= d {
		s = strings.Repeat("0", d-len(s)+1) + s
	}
	return s[:len(s)-d], s[len(s)-d:]
}

// RedondearJS es `Math.round`: la mitad va hacia +∞, no hacia el par ni lejos de cero.
func RedondearJS(x float64) float64 {
	f := math.Floor(x)
	if x-f >= 0.5 {
		return f + 1
	}
	return f
}

// millares mete el separador cada tres cifras desde la derecha.
func millares(cifras, sep string) string {
	var b strings.Builder
	for i, r := range cifras {
		if i > 0 && (len(cifras)-i)%3 == 0 {
			b.WriteString(sep)
		}
		b.WriteRune(r)
	}
	return b.String()
}

const maxSerialFecha = 2_958_465 // 9999-12-31
