// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package auditlog

// RegistroDePrueba es un registro sin base para las pruebas de los servicios: lo
// que habría escrito se lee con la función que devuelve, que vacía la cola. Sin
// él, una prueba de un servicio solo podía comprobar que la regla casa con una
// ruta, no que el handler anota lo que dice anotar.
func RegistroDePrueba() (*Registro, func() []Evento) {
	r := NuevoRegistro(nil, nil)
	return r, func() []Evento {
		var out []Evento
		for {
			select {
			case e := <-r.cola:
				out = append(out, e)
			default:
				return out
			}
		}
	}
}
