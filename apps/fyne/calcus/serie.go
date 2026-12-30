// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import (
	"encoding/json"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"git.sytue.eu/sytue/one/apps/nucleo/expresion"
	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/i18n"
	"git.sytue.eu/sytue/one/apps/nucleo/office/aspecto"
)

// # Rellenar una SERIE (`sheets/serie.ts`)
//
// Lineal, geométrica, por días, por días laborables, por meses, por años y de texto (los
// días y los meses del idioma, o un texto que acaba en número). Puro: el libro escribe lo
// que sale en una sola operación (`RellenarSerie`).

// TiposSerie son los de TIPOS_SERIE, en su orden.
var TiposSerie = []string{"linear", "growth", "day", "weekday", "month", "year", "text"}

// ordenSerie es `OrdenSerie`: con qué se rellena. Hasta nil es hasta el final de la
// selección.
type ordenSerie struct {
	Tipo  string   `json:"type"`
	Paso  float64  `json:"step"`
	Hasta *float64 `json:"stop,omitempty"`
}

func finito(n float64) bool { return !math.IsNaN(n) && !math.IsInf(n, 0) }

// esSerieDeFechas dice si escribe fechas: su resultado necesita formato de fecha.
func esSerieDeFechas(tipo string) bool {
	return tipo == "day" || tipo == "weekday" || tipo == "month" || tipo == "year"
}

// saneaSerie es `saneaSerie`: false si la orden no vale.
func saneaSerie(texto string) (ordenSerie, bool) {
	var c struct {
		Tipo  any `json:"type"`
		Paso  any `json:"step"`
		Hasta any `json:"stop"`
	}
	if json.Unmarshal([]byte(texto), &c) != nil {
		return ordenSerie{}, false
	}
	tipo, _ := c.Tipo.(string)
	paso, ok := c.Paso.(float64)
	if !ok || !contiene(TiposSerie, tipo) {
		return ordenSerie{}, false
	}
	// Un paso de fechas o de texto cuenta días, meses o puestos enteros.
	if tipo != "linear" && tipo != "growth" {
		paso = math.Trunc(paso)
	}
	o := ordenSerie{Tipo: tipo, Paso: paso}
	if h, ok := c.Hasta.(float64); ok {
		o.Hasta = &h
	}
	return o, true
}

// redondo deja un número a 15 cifras, las de una celda: sin esto 0,1 tres veces pasa de
// 0,3 y la serie se queda sin el final.
func redondo(n float64) float64 {
	r, err := strconv.ParseFloat(formula.FormatNumber(n), 64)
	if err != nil {
		return math.NaN()
	}
	return r
}

// topeSerial es el de las fechas de JavaScript (cien millones de días).
const topeSerial = 1e8

// valoresDeSerie son los valores de la serie, el primero incluido: como mucho `n`, y menos
// si antes se pasa de Hasta. Un mes o un año después de un día 31 es el último de un mes
// más corto, y el siguiente vuelve al 31: se cuenta siempre desde el primero.
func valoresDeSerie(inicio float64, o ordenSerie, n int) []float64 {
	meses := func(k float64) float64 {
		if math.Abs(inicio) > topeSerial || math.Abs(k) > topeSerial/28 {
			return math.NaN()
		}
		a, m, d := aspecto.FechaDeSerial(int(math.Floor(inicio)))
		_, _, ultimo := aspecto.FechaDeSerial(serialDeFecha(a, m+int(k)+1, 0))
		return float64(serialDeFecha(a, m+int(k), min(d, ultimo)))
	}
	en := func(i int) float64 {
		x := float64(i)
		switch o.Tipo {
		case "growth":
			return redondo(float64(inicio * math.Pow(o.Paso, x)))
		case "weekday":
			return laborable(inicio, float64(x*o.Paso))
		case "month":
			return meses(float64(x * o.Paso))
		case "year":
			return meses(float64(x*o.Paso) * 12)
		}
		return redondo(inicio + float64(x*o.Paso))
	}
	out := []float64{inicio}
	sube, baja := en(1) > inicio, en(1) < inicio
	for i := 1; i < n; i++ {
		v := en(i)
		if !finito(v) || o.Hasta != nil && (sube && v > *o.Hasta || baja && v < *o.Hasta) {
			break
		}
		out = append(out, v)
	}
	return out
}

// laborable es el día de lunes a viernes que cae `k` después de `inicio`.
func laborable(inicio, k float64) float64 {
	if k == 0 {
		return inicio
	}
	if math.Abs(inicio) > topeSerial || math.Abs(k) > topeSerial {
		return math.NaN()
	}
	s, pasos := int(math.Floor(inicio)), int(k)
	base := s
	// Desde un sábado o un domingo se cuenta desde el viernes de antes (o el lunes, hacia
	// atrás).
	if w := aspecto.DiaDeSemana(s); w > 4 {
		if base = s - (w - 4); pasos < 0 {
			base = s + (7 - w)
		}
	}
	dia := aspecto.DiaDeSemana(base)
	total := dia + pasos
	semanas := int(math.Floor(float64(total) / 5))
	return float64(base - dia + semanas*7 + (total - semanas*5))
}

var reAcabaEnNumero = expresion.Perezosa(`(?s)^(.*?)(\d{1,15})$`)

// textosDeSerie son los textos de una serie: si `inicio` es de una de las `listas` (días y
// meses del idioma) sigue por ella dando la vuelta y con las mayúsculas que traía; si acaba
// en número, el número sigue («Fase 1», «Fase 2») con sus ceros delante. Nil si no es de
// ninguna serie.
func textosDeSerie(inicio string, paso, n int, listas [][]string) []string {
	t := strings.TrimSpace(inicio)
	for _, l := range listas {
		i := slices.IndexFunc(l, func(x string) bool { return strings.EqualFold(x, t) })
		if i < 0 {
			continue
		}
		out := make([]string, n)
		for k := range out {
			out[k] = conMayusculasDe(t, l[((i+k*paso)%len(l)+len(l))%len(l)])
		}
		return out
	}
	m := reAcabaEnNumero.FindStringSubmatch(inicio)
	if m == nil {
		return nil
	}
	base, err := strconv.Atoi(m[2])
	if err != nil {
		return nil
	}
	out := []string{}
	for k := range n {
		v := base + k*paso
		if v < 0 {
			break
		}
		s := strconv.Itoa(v)
		out = append(out, m[1]+strings.Repeat("0", max(0, len(m[2])-len(s)))+s)
	}
	return out
}

func conMayusculasDe(modelo, texto string) string {
	if utf8.RuneCountInString(modelo) > 1 && modelo == strings.ToUpper(modelo) && modelo != strings.ToLower(modelo) {
		return strings.ToUpper(texto)
	}
	primera, _ := utf8.DecodeRuneInString(modelo)
	_, ancho := utf8.DecodeRuneInString(texto)
	if s := string(primera); s != strings.ToLower(s) {
		return strings.ToUpper(texto[:ancho]) + texto[ancho:]
	}
	return strings.ToLower(texto[:ancho]) + texto[ancho:]
}

// listasDelIdioma son los días y los meses de un idioma, largos y cortos, para
// textosDeSerie.
func listasDelIdioma(l i18n.Locale) [][]string {
	largos, cortos := i18n.WeekdaysLong(l), i18n.WeekdaysShort(l)
	mesesL, mesesC := make([]string, 12), make([]string, 12)
	for i := range 12 {
		t := time.Date(2024, time.Month(i+1), 1, 0, 0, 0, 0, time.UTC)
		mesesL[i], mesesC[i] = i18n.FormatMonth(l, t), i18n.FormatMonthShort(l, t)
	}
	return [][]string{largos[:], cortos[:], mesesL, mesesC}
}

var reLiteralesMascara = expresion.Perezosa(`"[^"]*"|\\.|\[[^\]]*\]`)

// esFormatoDeFecha dice si el formato pone fechas: el propio, o una máscara con el día o el
// año.
func esFormatoDeFecha(f *FormatoNum) bool {
	return f != nil && (f.ID == "date" ||
		f.ID == "custom" && strings.ContainsAny(strings.ToLower(reLiteralesMascara.ReplaceAllString(f.Mascara, "")), "dy"))
}

// serieArrastrada es lo que escribe arrastrar unas celdas: `cuantas` textos detrás de las
// `semillas`, que van en el orden en que se arrastra (al subir o ir a la izquierda, `atras`,
// del revés). nil si no hacen una serie, y entonces se copian.
func serieArrastrada(semillas []formula.Value, fecha bool, cuantas int, atras bool, listas [][]string) []string {
	uno := 1
	if atras {
		uno = -1
	}
	if ns, ok := todosSon[float64](semillas); ok {
		return numerosArrastrados(ns, fecha, cuantas, float64(uno))
	}
	ts, ok := todosSon[string](semillas)
	if !ok || slices.Contains(ts, "") {
		return nil
	}
	if len(ts) > 1 {
		if uno, ok = pasoDeTextos(ts[0], ts[1], listas); !ok {
			return nil
		}
	}
	sale := textosDeSerie(ts[0], uno, len(ts)+cuantas, listas)
	if len(sale) < len(ts) || !slices.Equal(sale[:len(ts)], ts) {
		return nil
	}
	return sale[len(ts):]
}

func todosSon[T any](vs []formula.Value) ([]T, bool) {
	out := make([]T, len(vs))
	for i, v := range vs {
		x, ok := v.(T)
		if !ok {
			return nil, false
		}
		out[i] = x
	}
	return out, true
}

func numerosArrastrados(ns []float64, fecha bool, cuantas int, uno float64) []string {
	n := len(ns)
	o, hay := ordenSerie{Tipo: "day", Paso: uno}, fecha
	if n > 1 {
		o = serieSugerida(ns[0], ns[1], fecha)
		hay = slices.Equal(ns, valoresDeSerie(ns[0], o, n))
	}
	switch {
	case hay:
		return mapear(valoresDeSerie(ns[0], o, n+cuantas)[n:], formula.FormatNumber)
	case n > 1 && !fecha:
		return recta(ns, cuantas)
	}
	return nil
}

// recta son los puntos que siguen en la que mejor pasa por los que hay.
func recta(ys []float64, cuantas int) []string {
	n := float64(len(ys))
	mx, my := (n-1)/2, 0.0
	for _, y := range ys {
		my += y
	}
	my /= n
	xy, xx := 0.0, 0.0
	for i, y := range ys {
		d := float64(i) - mx
		xy += float64(d * (y - my))
		xx += float64(d * d)
	}
	out := make([]string, cuantas)
	for i := range out {
		out[i] = formula.FormatNumber(my + float64(xy/xx*(n+float64(i)-mx)))
	}
	return out
}

// pasoDeTextos es de cuánto en cuánto va una serie que empieza por esos dos textos.
func pasoDeTextos(a, b string, listas [][]string) (int, bool) {
	en := func(l []string, x string) int {
		return slices.IndexFunc(l, func(t string) bool { return strings.EqualFold(t, strings.TrimSpace(x)) })
	}
	for _, l := range listas {
		if i, j := en(l, a), en(l, b); i >= 0 && j >= 0 {
			return j - i, true
		}
	}
	m, o := reAcabaEnNumero.FindStringSubmatch(a), reAcabaEnNumero.FindStringSubmatch(b)
	if len(m) == 0 || len(o) == 0 || m[1] != o[1] {
		return 0, false
	}
	x, errX := strconv.Atoi(m[2])
	y, errY := strconv.Atoi(o[2])
	return y - x, errX == nil && errY == nil
}

// serieSugerida es la serie que sugieren las dos primeras celdas (número o texto; `b` nil
// si no hay segunda): con dos números, la diferencia; con dos fechas del mismo día del mes,
// los meses que las separan; con un texto, el siguiente.
func serieSugerida(a, b any, esFecha bool) ordenSerie {
	x, ok := a.(float64)
	if !ok {
		return ordenSerie{Tipo: "text", Paso: 1}
	}
	y, hayB := b.(float64)
	if !esFecha {
		if !hayB {
			return ordenSerie{Tipo: "linear", Paso: 1}
		}
		return ordenSerie{Tipo: "linear", Paso: redondo(y - x)}
	}
	if !hayB || math.Abs(x) > topeSerial || math.Abs(y) > topeSerial {
		return ordenSerie{Tipo: "day", Paso: 1}
	}
	a1, m1, d1 := aspecto.FechaDeSerial(int(math.Floor(x)))
	a2, m2, d2 := aspecto.FechaDeSerial(int(math.Floor(y)))
	meses := (a2-a1)*12 + m2 - m1
	switch {
	case d1 != d2 || meses == 0:
		return ordenSerie{Tipo: "day", Paso: redondeoJS(y - x)}
	case meses%12 == 0:
		return ordenSerie{Tipo: "year", Paso: float64(meses / 12)}
	}
	return ordenSerie{Tipo: "month", Paso: float64(meses)}
}
