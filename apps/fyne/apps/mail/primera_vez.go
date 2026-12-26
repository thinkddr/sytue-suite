// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import "slices"

// limitePrimeraVez es lo que se pide a cada búsqueda.
const limitePrimeraVez = 50

// Encontrado es un mensaje que ha devuelto la búsqueda de una dirección.
type Encontrado struct {
	Hilo, De string
	Para     []string
}

// EsPrimeraVez dice si lo encontrado deja afirmar que con esa dirección no se había hablado
// fuera de este hilo. En la duda, no: decir «es la primera vez» de alguien conocido enseña a
// no hacer caso del aviso.
//
// Casos con la web en testdata/primera-vez.json.
func EsPrimeraVez(encontrados []Encontrado, hilo, direccion string) bool {
	quien := mismaDireccion(direccion)
	es := func(d string) bool { return mismaDireccion(d) == quien }
	deOtro := func(e Encontrado) bool { return e.Hilo != hilo }
	if quien == "" || slices.ContainsFunc(encontrados, func(e Encontrado) bool {
		return deOtro(e) && (es(e.De) || slices.ContainsFunc(e.Para, es))
	}) {
		return false
	}
	// Con la página llena y todo de este hilo, lo de fuera puede estar en la siguiente.
	return len(encontrados) < limitePrimeraVez || slices.ContainsFunc(encontrados, deOtro)
}
