// SPDX-License-Identifier: Apache-2.0
// Copyright (c) 2026 Daniel Delgado Ramos

package mail

import (
	"encoding/json"
	"os"
	"testing"
)

func TestCategoriasDeBandejaSonLasDeLaWeb(t *testing.T) {
	crudo, err := os.ReadFile("testdata/categorias-bandeja.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Casos []struct {
			Nombre   string           `json:"nombre"`
			De       string           `json:"de"`
			NombreDe string           `json:"nombre_de"`
			Asunto   string           `json:"asunto"`
			Extracto string           `json:"extracto"`
			Esperado CategoriaBandeja `json:"esperado"`
		} `json:"casos"`
	}
	if err := json.Unmarshal(crudo, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Casos) < 15 {
		t.Fatalf("solo %d vectores de categorías", len(doc.Casos))
	}
	for _, c := range doc.Casos {
		t.Run(c.Nombre, func(t *testing.T) {
			if got := ClasificarMensaje(c.De, c.NombreDe, c.Asunto, c.Extracto); got != c.Esperado {
				t.Errorf("ClasificarMensaje(%q, %q, %q) = %q, quería %q", c.De, c.NombreDe, c.Asunto, got, c.Esperado)
			}
		})
	}
}

func TestFormatoContadorNoLeidos(t *testing.T) {
	for in, quiero := range map[int]string{
		-1: "0", 0: "0", 7: "7", 99: "99", 100: "99+", 512: "99+",
	} {
		if got := FormatoContadorNoLeidos(in); got != quiero {
			t.Errorf("FormatoContadorNoLeidos(%d) = %q, quería %q", in, got, quiero)
		}
	}
}
