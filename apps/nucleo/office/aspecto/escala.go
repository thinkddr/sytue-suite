// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package aspecto

import (
	"fmt"
	"math"

	"git.sytue.eu/sytue/one/apps/nucleo/formula"
	"git.sytue.eu/sytue/one/apps/nucleo/formula/analisis"
)

// La escala de tiempo (`sheets/escalaTiempo.ts`), para la app y para el papel. Un periodo es un
// entero —el año, el trimestre, el mes o el día— y la regla enseña una página de ellos. Da lo mismo
// que la web con los vectores `escala` de `calcus-funciones.json`.

// TramoFechas son los días enteros de una selección, los dos incluidos, en números de serie.
type TramoFechas struct{ Desde, Hasta int }

// UnidadesEscala son las de la regla, en el orden del selector (`PIVOT_DATES`), con sus rótulos.
var UnidadesEscala = []struct{ Valor, Clave string }{
	{"years", "pivot.group.years"},
	{"quarters", "pivot.group.quarters"},
	{"months", "pivot.group.months"},
	{"days", "pivot.group.days"},
}

// PorPagina es cuántos periodos enseña la regla a la vez.
var PorPagina = map[string]int{"years": 12, "quarters": 12, "months": 12, "days": 14}

// PeriodoDe es el periodo en el que cae un día.
func PeriodoDe(unidad string, serial int) int {
	a, m, _ := FechaDeSerial(serial)
	switch unidad {
	case "years":
		return a
	case "quarters":
		return a*4 + m/3
	case "months":
		return a*12 + m
	}
	return serial
}

// TramoDe son el primer y el último día de un periodo.
func TramoDe(unidad string, i int) TramoFechas {
	meses := map[string]int{"years": 12, "quarters": 3, "months": 1}[unidad]
	if meses == 0 {
		return TramoFechas{i, i}
	}
	return TramoFechas{SerialDeFecha(i*meses/12, i*meses%12, 1), SerialDeFecha((i+1)*meses/12, (i+1)*meses%12, 0)}
}

// PaginaDe es el primer periodo de la página de `i`: enero, el primer trimestre de cada tres
// años… Los días van de lunes a domingo, dos semanas.
func PaginaDe(unidad string, i int) int {
	n, desfase := PorPagina[unidad], 0
	if unidad == "days" {
		desfase = 5 // el número de serie 2 es un lunes
	}
	return i - ((i+desfase)%n+n)%n
}

// TramoEntre es el tramo entre dos periodos, vengan en el orden que vengan.
func TramoEntre(unidad string, a, b int) TramoFechas {
	return TramoFechas{TramoDe(unidad, min(a, b)).Desde, TramoDe(unidad, max(a, b)).Hasta}
}

// LimitesDe son del primer día al último de una columna, y si alguna celda lleva hora; false si
// no hay ninguna fecha.
func LimitesDe(valores []formula.Value) (limites TramoFechas, horas, ok bool) {
	for _, v := range valores {
		n, esFecha := analisis.EsSerial(v)
		if !esFecha {
			continue
		}
		d := int(math.Floor(n))
		if !ok {
			limites, ok = TramoFechas{d, d}, true
		}
		limites.Desde, limites.Hasta = min(limites.Desde, d), max(limites.Hasta, d)
		horas = horas || n != float64(d)
	}
	return limites, horas, ok
}

// TramoDeCondicion es el tramo de una condición, si es un «entre» de fechas (el orden de los dos
// no importa). `leer` entiende una fecha o un número escritos.
func TramoDeCondicion(op, desde, hasta string, leer func(string) (float64, bool)) (TramoFechas, bool) {
	if op != "between" {
		return TramoFechas{}, false
	}
	a, okA := leer(desde)
	b, okB := leer(hasta)
	_, fechaA := analisis.EsSerial(a)
	_, fechaB := analisis.EsSerial(b)
	if !okA || !okB || !fechaA || !fechaB {
		return TramoFechas{}, false
	}
	return TramoFechas{int(min(a, b)), int(max(a, b))}, true
}

// TramoDeDinamica es el que filtra un campo de una tabla dinámica.
func TramoDeDinamica(d analisis.Dinamica, campo int) (TramoFechas, bool) {
	for _, f := range d.DateFilters {
		if f.Field == campo {
			return TramoFechas{f.From, f.To}, true
		}
	}
	return TramoFechas{}, false
}

// FechasEscala es lo que enseña una escala de tiempo.
type FechasEscala struct {
	Activa  bool        // lo que filtra sigue en la hoja
	Campo   string      // su nombre
	Limites TramoFechas // del primer día al último que hay, si `Hay` alguno
	Hay     bool
	Horas   bool
	Filtra  *TramoFechas // nil = todas las fechas
}

// Primero es el primer periodo de la página que se ve sin haber pasado ninguna: la de lo elegido o,
// si no hay nada, la última con fechas.
func (f FechasEscala) Primero(unidad string) int {
	if f.Filtra != nil {
		return PaginaDe(unidad, PeriodoDe(unidad, f.Filtra.Desde))
	}
	return PaginaDe(unidad, PeriodoDe(unidad, max(f.Limites.Hasta, 1)))
}

// ---- los rótulos ----

// RotuloCorto es el de un periodo en la regla, lo más corto que se entiende bajo su grupo.
func RotuloCorto(unidad string, i int, r analisis.RotulosDinamica, region formula.Region) string {
	switch unidad {
	case "years":
		return fmt.Sprint(i)
	case "quarters":
		return r.Quarter(i%4 + 1)
	case "months":
		return r.Month(i%12 + 1)
	}
	return mascaraPeriodo("d", unidad, i, region)
}

// RotuloLargo es el de un periodo por sí solo («enero 2026»).
func RotuloLargo(unidad string, i int, r analisis.RotulosDinamica, region formula.Region) string {
	switch unidad {
	case "years":
		return fmt.Sprint(i)
	case "quarters":
		return r.Quarter(i%4+1) + " " + fmt.Sprint(i/4)
	case "months":
		return mascaraPeriodo("mmmm yyyy", unidad, i, region)
	}
	return r.Day(float64(i))
}

// GrupoPeriodo es bajo qué rótulo va un periodo: su año, o el mes de un día; un año no lleva.
func GrupoPeriodo(unidad string, i int, region formula.Region) string {
	switch unidad {
	case "years":
		return ""
	case "days":
		return mascaraPeriodo("mmm yyyy", unidad, i, region)
	}
	return mascaraPeriodo("yyyy", unidad, i, region)
}

func mascaraPeriodo(mascara, unidad string, i int, region formula.Region) string {
	s, _ := formula.ConMascara(mascara, float64(TramoDe(unidad, i).Desde), region)
	return s
}

// RotuloTramo es el tramo en palabras: por sus periodos si los cubre enteros; si no, por sus
// días.
func RotuloTramo(unidad string, t TramoFechas, r analisis.RotulosDinamica, region formula.Region) string {
	a, b := PeriodoDe(unidad, t.Desde), PeriodoDe(unidad, t.Hasta)
	x, y := r.Day(float64(t.Desde)), r.Day(float64(t.Hasta))
	if TramoEntre(unidad, a, b) == t {
		x, y = RotuloLargo(unidad, a, r, region), RotuloLargo(unidad, b, r, region)
	}
	if x == y {
		return x
	}
	return x + " – " + y
}
