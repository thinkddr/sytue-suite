// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package analisis

import (
	"fmt"
	"math"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
)

// La HOJA DE PREVISIÓN: la gemela de `packages/office/src/editor/sheets/prevision.ts`, con los
// mismos vectores (testdata/prevision.json). Allí está explicado; los nombres son los mismos.

const (
	// MaxPeriodosPrevistos es cuántos se prevén como mucho.
	MaxPeriodosPrevistos = 1000
	maxEstacion          = 8760
)

// OrdenPrevision es el JSON del comando `forecast`.
type OrdenPrevision struct {
	Time       string   `json:"time"`                 // «Ventas!A1:A25», las fechas; sin hoja, la activa
	Values     string   `json:"values"`               // y los valores
	Periods    int      `json:"periods,omitempty"`    // cuántos se prevén; 0, un tercio de los que hay
	Confidence *float64 `json:"confidence,omitempty"` // la de los límites, entre 0 y 1; nil, sin límites
	Season     *int     `json:"season,omitempty"`     // cada cuántos se repite el patrón: 0, nunca; nil, el que se detecte
	Zeros      bool     `json:"zeros,omitempty"`      // los que faltan cuentan como cero; si no, se interpolan
	Agg        int      `json:"agg,omitempty"`        // los de una misma fecha, como en FORECAST.ETS; 0, la media
	Bars       bool     `json:"bars,omitempty"`       // con columnas en vez de líneas
	Stats      bool     `json:"stats,omitempty"`      // con las medidas del modelo al lado
}

// Sanear quita lo que no vale, que es como si no se hubiera pedido.
func (o OrdenPrevision) Sanear() OrdenPrevision {
	if o.Periods < 1 || o.Periods > MaxPeriodosPrevistos {
		o.Periods = 0
	}
	if o.Confidence != nil && (*o.Confidence <= 0 || *o.Confidence >= 1) {
		o.Confidence = nil
	}
	if o.Season != nil && (*o.Season < 0 || *o.Season == 1 || *o.Season > maxEstacion) {
		o.Season = nil
	}
	if o.Agg < 2 || o.Agg > 7 {
		o.Agg = 0
	}
	return o
}

// SeriePrevista es una serie leída de la hoja: en orden y con un valor por fecha.
type SeriePrevista struct {
	Titulos [2]string // sus encabezados; "" sin ellos
	Xs, Ys  []float64
	Linea   formula.LineaTiempo
}

// PeriodosPorDefecto son los que se prevén si no se dice.
func PeriodosPorDefecto(n int) int {
	return min(MaxPeriodosPrevistos, max(1, int(math.Floor(float64(n)/3+0.5))))
}

// LeerSerie es la serie de esas celdas o qué falla: «time», las fechas, o «values», los valores.
// Con texto en la primera celda de alguna de las dos, es su encabezado.
func LeerSerie(tiempo, valores []formula.Value, agg int) (s SeriePrevista, mal string) {
	if len(tiempo) != len(valores) || len(tiempo) == 0 {
		return s, "values"
	}
	desde := 0
	for i, v := range []formula.Value{tiempo[0], valores[0]} {
		if t, ok := v.(string); ok && t != "" {
			s.Titulos[i], desde = t, 1
		}
	}
	var pares []formula.Instante
	for i := desde; i < len(tiempo); i++ {
		if valores[i] == "" {
			continue // aún no hay valor: también las celdas vacías de debajo
		}
		x, ok := tiempo[i].(float64)
		if !ok {
			return s, "time"
		}
		v, ok := valores[i].(float64)
		if !ok {
			return s, "values"
		}
		pares = append(pares, formula.Instante{X: x, V: v})
	}
	s.Xs, s.Ys = formula.JuntarInstantes(pares, agg)
	linea, ok := formula.LineaDeTiempo(s.Xs)
	if !ok {
		return s, "time"
	}
	s.Linea = linea
	return s, ""
}

// ultima es el paso de la última fecha.
func (s SeriePrevista) ultima() int { return s.Linea.Posiciones[len(s.Xs)-1] }

// MaxEstacion es el mayor periodo de estacionalidad con esos datos: tienen que caber dos.
func (s SeriePrevista) MaxEstacion() int { return min(maxEstacion, (s.ultima()+1)/2) }

// RotulosPrevision son los encabezados de la tabla, en el idioma de quien la hace.
type RotulosPrevision struct{ Time, Value, Forecast, Low, High, Stat string }

// Las medidas del modelo, en el orden de FORECAST.ETS.STAT.
var medidasPrevision = []string{"α", "β", "γ", "MASE", "SMAPE", "MAE", "RMSE"}

// TablaPrevista son los textos de la tabla, con sus fórmulas.
type TablaPrevista struct {
	Filas   [][]string // desde A1, con su encabezado: fecha, valor, previsión y sus dos límites
	Medidas [][]string // las medidas del modelo, con su encabezado; nil sin ellas
	Hay     int        // las filas con lo que ya había
}

// TablaPrevision es `tablaPrevision`.
func TablaPrevision(o OrdenPrevision, s SeriePrevista, t RotulosPrevision) TablaPrevista {
	n, huecos, season, completar := len(s.Xs), 1, 1, 1
	if o.Confidence != nil {
		huecos = 3
	}
	if o.Season != nil {
		season = *o.Season
	}
	if o.Zeros {
		completar = 0
	}
	datos := fmt.Sprintf("$B$2:$B$%d,$A$2:$A$%d", n+1, n+1)
	modelo := fmt.Sprintf("%d,%d", season, completar)
	titulo := func(suyo, porDefecto string) string {
		if suyo == "" {
			suyo = porDefecto
		}
		return formula.TextoForzado(suyo)
	}
	cabecera := []string{
		titulo(s.Titulos[0], t.Time), titulo(s.Titulos[1], t.Value),
		titulo("", t.Forecast), titulo("", t.Low), titulo("", t.High),
	}
	out := TablaPrevista{Filas: [][]string{cabecera[:2+huecos]}, Hay: n}
	for i, x := range s.Xs {
		v := formula.FormatNumber(s.Ys[i])
		fila := append(make([]string, 0, 2+huecos), formula.FormatNumber(x), v)
		// En líneas, la previsión sale del último valor: si no, quedaría suelta.
		enlace := ""
		if i == n-1 && !o.Bars {
			enlace = v
		}
		for range huecos {
			fila = append(fila, enlace)
		}
		out.Filas = append(out.Filas, fila)
	}
	periodos := o.Periods
	if periodos == 0 {
		periodos = PeriodosPorDefecto(n)
	}
	for k := 1; k <= periodos; k++ {
		f := n + 1 + k
		fila := []string{
			formula.FormatNumber(s.Linea.Instante(s.ultima() + k)), "",
			fmt.Sprintf("=FORECAST.ETS(A%d,%s,%s)", f, datos, modelo),
		}
		if o.Confidence != nil {
			margen := fmt.Sprintf("FORECAST.ETS.CONFINT(A%d,%s,%s,%s)", f, datos, formula.FormatNumber(*o.Confidence), modelo)
			fila = append(fila, fmt.Sprintf("=C%d-%s", f, margen), fmt.Sprintf("=C%d+%s", f, margen))
		}
		out.Filas = append(out.Filas, fila)
	}
	if o.Stats {
		out.Medidas = [][]string{{titulo("", t.Stat), titulo("", t.Value)}}
		for i, m := range medidasPrevision {
			out.Medidas = append(out.Medidas, []string{m, fmt.Sprintf("=FORECAST.ETS.STAT(%s,%d,%s)", datos, i+1, modelo)})
		}
	}
	return out
}

// Rango es el del gráfico de la tabla.
func (t TablaPrevista) Rango() string {
	return "A1:" + extremoA1(len(t.Filas[0]), len(t.Filas))
}

// ColumnasDePrevision son las de una zona que parecen las fechas y los valores: la primera que va
// a un paso constante y la siguiente que es de números.
func ColumnasDePrevision(z formula.Rect, leer func(c, f int) formula.Value) (tiempo, valores int, ok bool) {
	columna := func(c int) []formula.Value {
		out := make([]formula.Value, 0, z.R2-z.R1+1)
		for f := z.R1; f <= z.R2; f++ {
			out = append(out, leer(c, f))
		}
		return out
	}
	for c := z.C1; c <= z.C2; c++ {
		t := columna(c)
		if _, mal := LeerSerie(t, t, 0); mal != "" {
			continue
		}
		for d := c + 1; d <= z.C2; d++ {
			if _, mal := LeerSerie(t, columna(d), 0); mal == "" {
				return c, d, true
			}
		}
	}
	return 0, 0, false
}
