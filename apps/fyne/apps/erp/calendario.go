// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package erp

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Un modelo con fechas, visto por meses: el espejo de `lib/calendario.ts`, con los mismos
// casos (`testdata/calendario.json`).

// modelosCalendario son los que se miran por fechas. Es una lista y no «cualquiera con una
// fecha»: una factura tiene fecha y nadie la busca en un calendario.
var modelosCalendario = []string{"ausencia", "turno", "intervencion", "evento"}

// ConCalendario dice si el modelo tiene vista de calendario.
func ConCalendario(m Modelo) bool {
	return slices.Contains(modelosCalendario, m.Clave) && tieneCampo(m, "fecha_inicio")
}

// diaDe es el día, en `zona`, de una fecha («2026-11-25») o de un instante RFC 3339; "" si
// no es ninguno.
func diaDe(valor any, zona *time.Location) string {
	s, _ := valor.(string)
	if _, err := time.Parse(time.DateOnly, s); err == nil {
		return s
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return ""
	}
	return t.In(zona).Format(time.DateOnly)
}

// SumarMeses pasa de «2026-11» y cuántos meses a «2026-12».
func SumarMeses(mes string, n int) string {
	a, m, _ := strings.Cut(mes, "-")
	anio, _ := strconv.Atoi(a)
	num, _ := strconv.Atoi(m)
	total := anio*12 + num - 1 + n
	return fmt.Sprintf("%04d-%02d", total/12, total%12+1)
}

// DiasDelMes son las semanas enteras (de lunes a domingo) que tocan ese mes.
func DiasDelMes(mes string) []string {
	primero, _ := diaUTC(mes + "-01")
	d := primero.AddDate(0, 0, -(int(primero.Weekday())+6)%7)
	siguiente := primero.AddDate(0, 1, 0)
	var dias []string
	for ; d.Before(siguiente) || len(dias)%7 != 0; d = d.AddDate(0, 0, 1) {
		dias = append(dias, d.Format(time.DateOnly))
	}
	return dias
}

// RepartirEnDias pone cada registro en todos los días que ocupa. Si el fin falta o va antes
// que el principio, ocupa solo el primero. Los que no tienen fecha se cuentan aparte.
func RepartirEnDias(registros []Registro, dias []string, zona *time.Location) (porDia map[string][]Registro, sinFecha int) {
	porDia = map[string][]Registro{}
	ordenados := slices.Clone(registros)
	inicio := func(r Registro) string { s, _ := r.Data["fecha_inicio"].(string); return s }
	slices.SortStableFunc(ordenados, func(a, b Registro) int {
		return cmp.Or(cmp.Compare(inicio(a), inicio(b)), cmp.Compare(a.ID, b.ID))
	})
	for _, r := range ordenados {
		desde := diaDe(r.Data["fecha_inicio"], zona)
		if desde == "" {
			sinFecha++
			continue
		}
		hasta := diaDe(r.Data["fecha_fin"], zona)
		for _, d := range dias {
			if d == desde || (d > desde && hasta != "" && d <= hasta) {
				porDia[d] = append(porDia[d], r)
			}
		}
	}
	return porDia, sinFecha
}
