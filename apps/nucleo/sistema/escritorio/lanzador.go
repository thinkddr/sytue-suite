// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package escritorio

// lanzador es lo que el icono de una app enseña en el lanzador de Linux. El número y el
// progreso van por la misma señal y se mandan SIEMPRE juntos: hay lanzadores que olvidan lo
// que no llega, y una subida borraría los correos sin leer.
type lanzador struct {
	numero int
	// progreso va de 0 a 1, y conProgreso dice si hay alguno: el valor cero es no enseñar
	// nada.
	progreso    float64
	conProgreso bool
}

func (l lanzador) conNumero(n int) lanzador {
	l.numero = n
	return l
}

// conFraccion admite el -1 de [fraccionValida], que lo quita.
func (l lanzador) conFraccion(f float64) lanzador {
	l.progreso, l.conProgreso = max(f, 0), f >= 0
	return l
}

// propiedades son las de `com.canonical.Unity.LauncherEntry.Update`, con sus tipos: el
// número es int64 y el progreso, double.
func (l lanzador) propiedades() map[string]any {
	return map[string]any{
		"count": int64(l.numero), "count-visible": l.numero > 0,
		"progress": l.progreso, "progress-visible": l.conProgreso,
	}
}
