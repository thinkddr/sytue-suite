// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package photos

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// # Editar a mano las etiquetas de una foto
//
// El servicio guarda la descripción y las etiquetas JUNTAS y sustituye el conjunto: mandar
// lo que había en pantalla borraría lo que otra sesión (o Sytue AI) escribió mientras
// tanto. Por eso se releen justo antes de guardar y aquí solo se aplica lo que se ha
// tocado. La web hace lo mismo (`lib/etiquetas.ts`), con los mismos casos
// (`testdata/galeria.json`).

// Los topes del servicio (`services/syphotos/internal/domain`).
const (
	maxEtiquetas     = 12
	maxBytesEtiqueta = 60
)

// etiquetaEscrita es una escrita a mano: sin almohadilla ni espacios de más, y dentro del
// tope.
func etiquetaEscrita(texto string) string {
	e := strings.Join(strings.Fields(strings.TrimLeft(strings.TrimSpace(texto), "#")), " ")
	for len(e) > maxBytesEtiqueta {
		_, n := utf8.DecodeLastRuneInString(e)
		e = strings.TrimRight(e[:len(e)-n], " ")
	}
	return e
}

func tieneEtiqueta(lista []string, e string) bool {
	return slices.ContainsFunc(lista, func(x string) bool { return strings.EqualFold(x, e) })
}

// sinEtiqueta quita una; si ya no está, no cambia nada.
func sinEtiqueta(actuales []string, e string) []string {
	return slices.DeleteFunc(slices.Clone(actuales), func(x string) bool { return strings.EqualFold(x, e) })
}

// conEtiqueta añade una; false, no cabe ni una más. La que ya está (con otras mayúsculas)
// no cambia nada.
func conEtiqueta(actuales []string, texto string) ([]string, bool) {
	e := etiquetaEscrita(texto)
	if e == "" || tieneEtiqueta(actuales, e) {
		return actuales, true
	}
	if len(actuales) >= maxEtiquetas {
		return nil, false
	}
	return append(slices.Clone(actuales), e), true
}

// conPropuestas suma las que propone Sytue AI a las que ya hay: volver a describir una
// foto no puede llevarse las que alguien escribió a mano.
func conPropuestas(actuales, nuevas []string) []string {
	for _, n := range nuevas {
		if con, cabe := conEtiqueta(actuales, n); cabe {
			actuales = con
		}
	}
	return actuales
}

// mismasEtiquetas dice si dos conjuntos dicen lo mismo, en el orden que sea.
func mismasEtiquetas(a, b []string) bool {
	return len(a) == len(b) && !slices.ContainsFunc(a, func(x string) bool { return !tieneEtiqueta(b, x) })
}
