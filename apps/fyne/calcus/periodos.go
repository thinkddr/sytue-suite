// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calcus

import "time"

// # Los periodos de una regla de formato condicional por fechas (`sheets/periodos.ts`)
//
// «Hoy», «la semana pasada»… con los nombres de Excel (`timePeriod`), y las cuentas de
// calendario sobre números de serie que piden. La semana empieza en lunes. Dan lo mismo
// que la web con los vectores de `calcus-funciones.json`.

var periodos = []string{
	"today", "yesterday", "tomorrow", "last7Days", "lastWeek", "thisWeek", "nextWeek",
	"lastMonth", "thisMonth", "nextMonth",
}

// segundosDia y no `Sub(…).Hours()`: una duración de Go no pasa de 292 años.
const segundosDia = 86400

// fechaDeSerial es el año, el mes (0 a 11) y el día de un número de serie. Hasta el 60
// falta el día fantasma de 1900.
func fechaDeSerial(n int) (a, m, d int) {
	base := 30
	if n < 61 {
		base = 31
	}
	f := time.Date(1899, 12, base, 0, 0, 0, 0, time.UTC).AddDate(0, 0, n)
	return f.Year(), int(f.Month()) - 1, f.Day()
}

// serialDeFecha es el número de serie de un día; el mes puede pasarse de 0 a 11 y arrastra
// el año.
func serialDeFecha(a, m, d int) int {
	f := time.Date(a, time.Month(m+1), d, 0, 0, 0, 0, time.UTC)
	n := int((f.Unix() - time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC).Unix()) / segundosDia)
	if n < 61 {
		return n - 1
	}
	return n
}

// diaDeSemana es 0 el lunes y 6 el domingo.
func diaDeSemana(serial int) int { return ((serial+5)%7 + 7) % 7 }

// serialDeHoy es el número de serie del día en curso.
func serialDeHoy() int {
	t := time.Now()
	return serialDeFecha(t.Year(), int(t.Month())-1, t.Day())
}

// tramoDePeriodo es el primer y el último número de serie de un periodo, contado desde
// `hoy`.
func tramoDePeriodo(p string, hoy int) (desde, hasta int) {
	lunes := hoy - diaDeSemana(hoy)
	a, m, _ := fechaDeSerial(hoy)
	mes := func(i int) (int, int) { return serialDeFecha(a, m+i, 1), serialDeFecha(a, m+i+1, 0) }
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
	}
	return hoy, hoy
}
