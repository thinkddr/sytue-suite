// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package analisis

import "time"

// # Los periodos contados desde hoy (`sheets/periodos.ts`)
//
// «Hoy», «la semana pasada»… con los nombres de Excel (`timePeriod`), y las cuentas de
// calendario sobre números de serie que piden. La semana empieza en lunes. Dan lo mismo
// que la web con los vectores de `calcus-funciones.json` y de `dinamica.json`.

// Periodos son los de una regla de formato condicional por fechas y PeriodosFiltro, los de un
// filtro de fechas de una tabla dinámica, que además tiene trimestres y años.
var (
	Periodos = []string{
		"today", "yesterday", "tomorrow", "last7Days", "lastWeek", "thisWeek", "nextWeek",
		"lastMonth", "thisMonth", "nextMonth",
	}
	PeriodosFiltro = []string{
		"today", "yesterday", "tomorrow", "thisWeek", "lastWeek", "nextWeek",
		"thisMonth", "lastMonth", "nextMonth", "thisQuarter", "lastQuarter", "nextQuarter",
		"thisYear", "lastYear", "nextYear", "yearToDate",
	}
)

// segundosDia y no `Sub(…).Hours()`: una duración de Go no pasa de 292 años.
const segundosDia = 86400

// FechaDeSerial es el año, el mes (0 a 11) y el día de un número de serie. Hasta el 60
// falta el día fantasma de 1900.
func FechaDeSerial(n int) (a, m, d int) {
	base := 30
	if n < 61 {
		base = 31
	}
	f := time.Date(1899, 12, base, 0, 0, 0, 0, time.UTC).AddDate(0, 0, n)
	return f.Year(), int(f.Month()) - 1, f.Day()
}

// SerialDeFecha es el número de serie de un día; el mes puede pasarse de 0 a 11 y arrastra
// el año.
func SerialDeFecha(a, m, d int) int {
	f := time.Date(a, time.Month(m+1), d, 0, 0, 0, 0, time.UTC)
	n := int((f.Unix() - time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC).Unix()) / segundosDia)
	if n < 61 {
		return n - 1
	}
	return n
}

// DiaDeSemana es 0 el lunes y 6 el domingo.
func DiaDeSemana(serial int) int { return ((serial+5)%7 + 7) % 7 }

// SerialDeHoy es el número de serie del día en curso.
func SerialDeHoy() int {
	t := time.Now()
	return SerialDeFecha(t.Year(), int(t.Month())-1, t.Day())
}

// TramoDePeriodo es el primer y el último número de serie de un periodo, contado desde
// `hoy`.
func TramoDePeriodo(p string, hoy int) (desde, hasta int) {
	lunes := hoy - DiaDeSemana(hoy)
	a, m, _ := FechaDeSerial(hoy)
	mes := func(i int) (int, int) { return SerialDeFecha(a, m+i, 1), SerialDeFecha(a, m+i+1, 0) }
	trimestre := func(i int) (int, int) {
		primero := m - m%3 + 3*i
		return SerialDeFecha(a, primero, 1), SerialDeFecha(a, primero+3, 0)
	}
	anio := func(i int) (int, int) { return SerialDeFecha(a+i, 0, 1), SerialDeFecha(a+i, 11, 31) }
	switch p {
	case "yesterday":
		return hoy - 1, hoy - 1
	case "tomorrow":
		return hoy + 1, hoy + 1
	case "last7Days":
		return hoy - 6, hoy
	case "lastWeek":
		return lunes - 7, lunes - 1
	case "thisWeek":
		return lunes, lunes + 6
	case "nextWeek":
		return lunes + 7, lunes + 13
	case "lastMonth":
		return mes(-1)
	case "thisMonth":
		return mes(0)
	case "nextMonth":
		return mes(1)
	case "lastQuarter":
		return trimestre(-1)
	case "thisQuarter":
		return trimestre(0)
	case "nextQuarter":
		return trimestre(1)
	case "lastYear":
		return anio(-1)
	case "thisYear":
		return anio(0)
	case "nextYear":
		return anio(1)
	case "yearToDate":
		return SerialDeFecha(a, 0, 1), hoy
	}
	return hoy, hoy
}
