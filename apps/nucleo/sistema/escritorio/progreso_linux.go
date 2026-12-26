// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

//go:build linux && !android

package escritorio

// fijarVentana: aquí el icono es de la app y no de la ventana.
func fijarVentana(uintptr) {}

// progreso pinta la barra en el lanzador de Plasma, de Ubuntu y de Dash to Dock, en la misma
// señal que la insignia. El GNOME de serie no la enseña.
func progreso(id string, fraccion float64) error {
	if pintarLanzador(id, func(l lanzador) lanzador { return l.conFraccion(fraccion) }) != nil {
		return ErrNoDisponible
	}
	return nil
}
