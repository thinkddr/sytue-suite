// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package domain

import (
	"encoding/json"
	"os"
	"testing"
)

// Los mismos casos que lee la prueba del simulador de Sytue Admin
// (apps/console/src/lib/simulador-acceso.test.ts). El simulador es una copia del
// motor en TypeScript: si uno de los dos cambia y el otro no, quien administra
// vería «se le permite» donde el login bloquea. Un caso nuevo se añade al JSON y
// lo comprueban los dos.
func TestEvaluate_CasosCompartidosConLaConsola(t *testing.T) {
	b, err := os.ReadFile("testdata/evaluate_access.json")
	if err != nil {
		t.Fatal(err)
	}
	var casos []struct {
		Nombre  string         `json:"nombre"`
		Reglas  []AccessPolicy `json:"reglas"`
		Intento AccessContext  `json:"intento"`
		Accion  AccessAction   `json:"accion"`
		Regla   string         `json:"regla"`
	}
	// encoding/json casa los nombres sin mirar mayúsculas: `includeUsers` entra en
	// IncludeUsers sin etiquetas en los tipos de dominio.
	if err := json.Unmarshal(b, &casos); err != nil {
		t.Fatal(err)
	}
	if len(casos) == 0 {
		t.Fatal("el fichero de casos está vacío: la prueba no comprobaría nada")
	}
	for _, c := range casos {
		t.Run(c.Nombre, func(t *testing.T) {
			got := EvaluateAccess(c.Reglas, c.Intento)
			if got.Action != c.Accion || got.PolicyID != c.Regla {
				t.Fatalf("acción=%q regla=%q, quiero %q y %q", got.Action, got.PolicyID, c.Accion, c.Regla)
			}
		})
	}
}
