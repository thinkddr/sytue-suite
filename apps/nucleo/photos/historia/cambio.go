// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package historia

import (
	"reflect"
	"slices"
	"strings"

	"git.sytue.eu/sytue/one/apps/nucleo/photos/arbol"
	"git.sytue.eu/sytue/one/apps/nucleo/photos/model"
)

// Lo que puede haber pasado en un momento.
const (
	Principio   = "principio"
	Poner       = "poner"
	Quitar      = "quitar"
	Cambiar     = "cambiar"
	Ordenar     = "ordenar"
	Varios      = "varios"
	Restablecer = "restablecer"
	Restaurar   = "captura"
	Seleccionar = "seleccion"
	DeAyudas    = "ayudas"
	DeEstados   = "estados"
	DeGuardadas = "selecciones"
)

// EnSuSitio es la parte de un paso que se mueve, se gira o se estira.
const EnSuSitio = "sitio"

// Cambio es lo que pasó, para decirlo: a qué paso y, si fue en una sola cosa suya, en cuál.
type Cambio struct {
	Que   string
	Paso  model.Paso
	Parte string
}

var deSitio = []string{
	"x", "y", "ancho", "alto", "angulo", "tamanyo", "estirar", "inclinar", "dx", "dy", "escala", "escalay",
}

// QueCambio dice qué pasó en un momento, comparado con el de antes. Sin él, es el principio.
func QueCambio(antes *Momento, m Momento) Cambio {
	switch {
	case m.Captura != "":
		return Cambio{Que: Restaurar}
	case antes == nil:
		return Cambio{Que: Principio}
	}
	a, b := antes.Receta, m.Receta
	if len(b.Pasos) == 0 && len(a.Pasos) > 1 {
		return Cambio{Que: Restablecer}
	}
	if c := enLosPasos(a.Pasos, b.Pasos); c.Que != "" {
		return c
	}
	switch {
	case !reflect.DeepEqual(a.Estados, b.Estados):
		return Cambio{Que: DeEstados}
	case !reflect.DeepEqual(a.Selecciones, b.Selecciones):
		return Cambio{Que: DeGuardadas}
	case !reflect.DeepEqual(a.Seleccion, b.Seleccion):
		return Cambio{Que: Seleccionar}
	}
	return Cambio{Que: DeAyudas}
}

// suelto es un paso sin los que lleva dentro.
type suelto struct {
	paso  model.Paso
	clave string
}

func sueltos(pasos []model.Paso) (todos []suelto) {
	for _, p := range pasos {
		solo := p
		solo.Pasos = nil
		todos = append(todos, suelto{p, solo.Canonica()})
		todos = append(todos, sueltos(p.Pasos)...)
	}
	return todos
}

// sinLos quita de `de` una vez cada uno de `otros`.
func sinLos(de, otros []suelto) (quedan []suelto) {
	cuantos := map[string]int{}
	for _, x := range otros {
		cuantos[x.clave]++
	}
	for _, x := range de {
		if cuantos[x.clave] > 0 {
			cuantos[x.clave]--
			continue
		}
		quedan = append(quedan, x)
	}
	return quedan
}

// enLosPasos compara dos listas; sin nada que decir, lo devuelve vacío.
func enLosPasos(a, b []model.Paso) Cambio {
	for len(a) > 0 && len(b) > 0 && reflect.DeepEqual(a[0], b[0]) {
		a, b = a[1:], b[1:]
	}
	for len(a) > 0 && len(b) > 0 && reflect.DeepEqual(a[len(a)-1], b[len(b)-1]) {
		a, b = a[:len(a)-1], b[:len(b)-1]
	}
	if len(a)+len(b) == 0 {
		return Cambio{}
	}
	habia, hay := sueltos(a), sueltos(b)
	nuevos, quitados := sinLos(hay, habia), sinLos(habia, hay)
	// Recortar o girar mueve además todo lo que va encima.
	for _, de := range [][]suelto{nuevos, quitados} {
		for _, x := range slices.Backward(de) {
			if x.paso.EsDeGeometria() {
				return Cambio{Que: Cambiar, Paso: x.paso}
			}
		}
	}
	switch n, q := len(nuevos), len(quitados); {
	case n+q == 0:
		return Cambio{Que: Ordenar}
	case q == 0 && unoSolo(nuevos):
		return con(Poner, nuevos[0].paso)
	case n == 0 && unoSolo(quitados):
		return con(Quitar, quitados[0].paso)
	case n == 1 && q == 1 && nuevos[0].paso.Tipo == quitados[0].paso.Tipo:
		return Cambio{Que: Cambiar, Paso: nuevos[0].paso, Parte: parteDe(quitados[0].paso, nuevos[0].paso)}
	}
	return Cambio{Que: Varios}
}

// unoSolo dice si es uno, con todo lo que lleve dentro.
func unoSolo(x []suelto) bool { return len(sueltos([]model.Paso{x[0].paso})) == len(x) || len(x) == 1 }

// con: un deslizador no se pone ni se quita, se mueve; y un retoque se hace.
func con(que string, p model.Paso) Cambio {
	if arbol.EsAjuste(p) || (que == Poner && !p.EsCapa()) {
		que = Cambiar
	}
	return Cambio{Que: que, Paso: p}
}

// parteDe es en qué se diferencian: un parámetro, un campo o su sitio. Si es en más de una cosa, nada.
func parteDe(a, b model.Paso) string {
	var distintas []string
	va, vb := reflect.ValueOf(a), reflect.ValueOf(b)
	for i := range va.NumField() {
		nombre := nombreDe(va.Type().Field(i))
		if nombre == "params" || nombre == "pasos" || reflect.DeepEqual(va.Field(i).Interface(), vb.Field(i).Interface()) {
			continue
		}
		distintas = append(distintas, nombre)
	}
	for _, x := range [][2]map[string]float64{{a.Params, b.Params}, {b.Params, a.Params}} {
		for k, v := range x[0] {
			if w, hay := x[1][k]; (!hay || v != w) && !slices.Contains(distintas, k) {
				distintas = append(distintas, k)
			}
		}
	}
	switch {
	case len(distintas) == 1 && distintas[0] != "x" && distintas[0] != "y":
		return distintas[0]
	case !slices.ContainsFunc(distintas, func(k string) bool { return !slices.Contains(deSitio, k) }):
		return EnSuSitio
	}
	return ""
}

func nombreDe(f reflect.StructField) string {
	nombre, _, _ := strings.Cut(f.Tag.Get("json"), ",")
	return nombre
}
