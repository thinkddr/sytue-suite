// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

import (
	"path/filepath"
	"slices"
	"sync"
)

// HayVistaRapida dice si el sistema enseña un fichero sin abrirlo: la Vista rápida del
// Finder o la vista previa de Archivos de GNOME. Sin ella no se enseña el botón.
func HayVistaRapida() bool { return hayVistaRapida() }

// VistaRapida enseña esos ficheros del disco empezando por el número `cual`; donde se
// puede, las flechas pasan de uno a otro.
//
// `alCerrar` (puede ser nil) se llama cuando ya no hacen falta: al cerrar la vista, si el
// sistema lo dice (macOS), o al enseñar otra cosa. Es donde se borra una copia temporal.
func VistaRapida(rutas []string, cual int, alCerrar func()) error {
	if len(rutas) == 0 || slices.ContainsFunc(rutas, func(r string) bool { return !filepath.IsAbs(r) }) {
		return ErrNoDisponible
	}
	err := vistaRapida(rutas, min(max(cual, 0), len(rutas)-1))
	if err == nil {
		vistaCambia(alCerrar)
	}
	return err
}

var (
	vistaMu      sync.Mutex
	vistaCerrada func() // lo de los ficheros que se ven ahora
)

// vistaCambia avisa de que los que se veían ya no se ven, y se queda con lo de los nuevos.
func vistaCambia(alCerrar func()) {
	vistaMu.Lock()
	antes := vistaCerrada
	vistaCerrada = alCerrar
	vistaMu.Unlock()
	if antes != nil {
		antes()
	}
}
