// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package calendario

import (
	"slices"
	"sync/atomic"
	"time"
)

// # Qué día empieza la semana y cómo se dice la hora
//
// Son ajustes que cambian casi todo lo que se pinta —rejillas, mini-mes, fichas,
// recordatorios— y los leen funciones sueltas que no tienen la Pantalla a mano. Como en la
// web (`ajustarFechas` de dates.ts), viven en el paquete: hay una persona por proceso.
var (
	semanaDesde atomic.Int32 // el `time.Weekday` en que empieza; el cero es domingo
	formatoHora atomic.Int32
	diasVista   atomic.Int32
)

const (
	horaAuto int32 = iota
	hora24
	hora12
)

func init() { ajustarFechas(AjustesPorDefecto()) }

// ajustarFechas pone los de la persona: al entrar, al cambiarlos y en cada pintado.
func ajustarFechas(a Ajustes) {
	semanaDesde.Store(int32(a.PrimerDia)) //nolint:gosec // LeerAjustes solo deja 0, 1 y 6
	diasVista.Store(int32(a.DiasVista))   //nolint:gosec // LeerAjustes solo deja de 2 a 6
	switch a.FormatoHora {
	case "12":
		formatoHora.Store(hora12)
	case "24":
		formatoHora.Store(hora24)
	default:
		formatoHora.Store(horaAuto)
	}
}

// marcaFechas junta los dos que cambian lo pintado sin que cambie nada más: va en las
// claves de lo que se conserva entre repintados.
func marcaFechas() [2]int32 { return [2]int32{semanaDesde.Load(), formatoHora.Load()} }

// diasDeVista son los de la vista de varios días.
func diasDeVista() int { return int(diasVista.Load()) }

// InicioSemana es el primer día de la semana de `t`, a la misma hora (`startOfWeek` de
// dates.ts): lunes salvo que Ajustes diga domingo o sábado. Es LA regla de «primer día de
// la semana» del paquete; la usan la rejilla del mes, el rango de la semana, la semana
// plegada del teléfono y sus teclas Inicio/Fin. Lo que es de la norma y no de quien mira
// (el BYDAY de una regla, el número ISO) sigue contando desde el lunes.
func InicioSemana(t time.Time) time.Time {
	return t.AddDate(0, 0, -((int(t.Weekday()) - int(semanaDesde.Load()) + 7) % 7))
}

// numeroSemana es el número ISO 8601 de la semana que empieza en `inicio`: el de su
// jueves, que es el día que la norma usa para decidir de qué semana es. Con la semana en
// lunes es el de siempre; en domingo o en sábado, el de la semana que tiene casi entera.
func numeroSemana(inicio time.Time) int {
	jueves := inicio.AddDate(0, 0, (int(time.Thursday)-int(inicio.Weekday())+7)%7)
	_, n := jueves.ISOWeek()
	return n
}

// enOrdenDeSemana gira los nombres de los días, que el catálogo da de lunes a domingo.
func enOrdenDeSemana(nombres [7]string) []string {
	n := (int(semanaDesde.Load()) + 6) % 7
	return slices.Concat(nombres[n:], nombres[:n])
}
