// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package main

import "testing"

// enLaTiendaDeApple son los productos que Sytue One puede llevar dentro con la etiqueta
// `conjunto` (decisión del dueño, 2026-12-06). Mail, Calendar, Rooms y Cast van en sus
// propias apps: meterlos aquí es lo que App Review leería como lanzador (4.2).
var enLaTiendaDeApple = map[string]bool{
	"docs": true, "sheets": true, "slides": true, "pdf": true, "notes": true,
	"drive": true, "photos": true, "bases": true, "erp": true,
}

// TestElConjuntoSoloLlevaLoDecidido: cada sección de Sytue One es uno de los productos
// decididos, una sola vez, con su marca y con qué montarla. Corre con y sin la etiqueta
// (`go test -tags goolm,conjunto ./cmd/hub/`): sin ella no hay ninguna.
func TestElConjuntoSoloLlevaLoDecidido(t *testing.T) {
	vistas := map[string]bool{}
	for _, s := range secciones {
		switch {
		case !enLaTiendaDeApple[s.Producto]:
			t.Errorf("Sytue One lleva %q, que no es uno de los productos decididos", s.Producto)
		case vistas[s.Producto]:
			t.Errorf("Sytue One lleva %q dos veces", s.Producto)
		case s.Marca.Clave() != s.Producto:
			t.Errorf("la sección %q lleva la marca de %q", s.Producto, s.Marca.Clave())
		case s.Traductor == nil || s.Montar == nil:
			t.Errorf("la sección %q no dice cómo traducirse o montarse", s.Producto)
		}
		vistas[s.Producto] = true
	}
}
