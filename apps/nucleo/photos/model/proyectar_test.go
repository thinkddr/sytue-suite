// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package model

import "testing"

func TestUnaMallaNoTieneMasNudosDeLosQueCaben(t *testing.T) {
	malla := func(columnas, filas int) Receta {
		p := Paso{Tipo: PasoMalla, Params: map[string]float64{"columnas": float64(columnas), "filas": float64(filas)}}
		p.Puntos = make([]float64, columnas*filas*NumerosPorNudo)
		return Receta{Version: 1, Pasos: []Paso{p}}
	}
	if err := malla(16, 9).Valida(); err != nil {
		t.Errorf("de 144 nudos: %v", err)
	}
	if malla(12, 13).Valida() == nil {
		t.Error("de 156 nudos no cabe")
	}
}
