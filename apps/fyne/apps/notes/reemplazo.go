// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package notes

import "slices"

// REEMPLAZAR EN TODO EL CUADERNO (reemplazo del texto: `testdata/reemplazo.json`, los mismos
// casos que la web).

// reemplazarEnHTML cambia todas las coincidencias del TEXTO de un cuerpo —nunca una dirección
// ni un atributo— con la regla de «Buscar en la nota», y dice cuántas eran. Lo puesto toma el
// formato de la primera letra que sustituye.
func reemplazarEnHTML(fuente, q, nuevo string, mayus bool) (string, int) {
	if q == "" {
		return fuente, 0
	}
	d := LeerNota(fuente)
	hallados := coincidenciasDoc(d, q, mayus)
	// Lo que esta vista no sabe reescribir entero no se reescribe.
	if len(hallados) == 0 || !d.Fiel() {
		return fuente, 0
	}
	for _, h := range slices.Backward(hallados) {
		d.reemplazar(h[0], h[1], nuevo)
	}
	return d.HTML(), len(hallados)
}

// reemplazarEnTexto es lo mismo en un texto sin formato: el título.
func reemplazarEnTexto(s, q, nuevo string, mayus bool) (string, int) {
	r := []rune(s)
	rangos := rangosDe(r, q, mayus)
	for _, h := range slices.Backward(rangos) {
		r = slices.Replace(r, h[0], h[1], []rune(nuevo)...)
	}
	return string(r), len(rangos)
}
